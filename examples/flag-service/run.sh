#!/usr/bin/env bash
# Run from a Sator checkout. Edit only the new, disposable application.
set -euo pipefail
binary="$1"
mode="$2"
example="$PWD/examples/flag-service"
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/lesson.XXXXXXXX")"
if [[ "$mode" == test ]]; then
	trap 'rm -rf "$work"' EXIT
fi
app="$work/flag-service"
"$binary" new flag-service --dir "$app" --module example.com/flag-service --cli --api --storage
cp -R "$example/_app/internal/." "$app/internal/"
cd "$app"

# Register the two entry points in the generated composition code.
awk '
	/^import \($/ { print; print "\t\"time\""; imports++; next }
	/addGrouped\(root, groupCore, newServeCmd\(\)\)/ {
		print "\taddGrouped(root, groupCore, newServeCmd(), newFlagCmd(time.Now))"; commands++; next
	}
	{ print }
	/srv := api.NewServer\(addr, store\)/ {
		print "\t\t\tsrv.RegisterFlags(store, time.Now)"; routes++
	}
	END { if (commands != 1 || routes != 1 || imports != 1) exit 1 }
' internal/cli/cli.go > "$work/cli.go"
mv "$work/cli.go" internal/cli/cli.go
gofmt -w internal/cli/cli.go

# Use the exact lint rule printed in the guide.
awk '
	/^```yaml$/ { copying=1; next }
	/^```$/ { copying=0 }
	copying { print "        " $0 }
' "$example/../../docs/stacks/go-architecture.md" > "$work/rule.yml"
grep -q '^        flags-boundary:$' "$work/rule.yml"
awk 'NR==FNR { rule = rule $0 ORS; next }
	/^        pkg-no-internal:$/ { printf "%s", rule; inserted++ }
	{ print }
	END { if (inserted != 1) exit 1 }
' "$work/rule.yml" .golangci.yml > "$work/lint.yml"
mv "$work/lint.yml" .golangci.yml

# Apply the guide's import map to the full example, then review it offline.
overview=docs/architecture/overview.md
awk '
	/^### Review the feature imports$/ { section=1; next }
	section && /^```text$/ { copying=1; next }
	copying && /^```$/ { closed=1; exit }
	copying { print }
	END { if (!closed) { print "Missing feature map in the guide" > "/dev/stderr"; exit 1 } }
' "$example/../../docs/guides/first-feature.md" > "$work/arrows"
for caller in CLI API ADAPTER; do
	grep -Fxq "  $caller --> FLAGS" "$work/arrows" || { echo "Missing $caller --> FLAGS in the feature guide" >&2; exit 1; }
done
awk 'NR==FNR { arrows = arrows $0 ORS; next }
	/^  classDef entry / { print arrows; inserted++ }
	{ print }
	END { if (inserted != 1) exit 1 }
' "$work/arrows" "$overview" > "$work/extended.md"
mv "$work/extended.md" "$overview"
review_imports() {
	env -i PATH="" "$binary" check --only go.direct-import
}
review_imports | tee "$work/clean.log"
grep -Fxq '  go.direct-import · clean · 10 checked · 0 findings' "$work/clean.log"

make tidy ci-fast
./scripts/go-test-nonempty.sh TestExpiry -count=1 -run '^TestExpiry$' ./internal/flags
./scripts/go-test-nonempty.sh TestFlagDecisions -count=1 -run '^TestFlagDecisions$' ./internal/cli
./scripts/go-test-nonempty.sh TestLookupFailure -count=1 -run '^TestLookupFailure$' ./internal/cli
./scripts/go-test-nonempty.sh TestFlagService -count=1 -run '^TestFlagService$' ./internal/cli

if [[ "$mode" == test ]]; then
	cp "$overview" "$work/original.md"
	sed 's/API --> FLAGS/FLAGS --> API/' "$work/original.md" > "$overview"
	status=0
	review_imports > "$work/reversed.log" || status=$?
	[[ $status == 1 ]]
	grep -Fxq '  go.direct-import · findings · 10 checked · 1 finding' "$work/reversed.log"
	line="$(grep -Fn 'FLAGS --> API' "$overview" | cut -d: -f1)"
	grep -F "$overview:$line  No direct import of internal/api in internal/flags" "$work/reversed.log"
	mv "$overview" "$work/reversed.md"
	status=0
	review_imports > "$work/missing.log" || status=$?
	[[ $status == 1 ]]
	grep -Fx '  go.direct-import · no coverage · 0 checked · 0 findings' "$work/missing.log"
	grep -Fq 'No architecture overview to check.' "$work/missing.log"
	env -i PATH="" "$binary" check --only go.toolchain
	mv "$work/original.md" "$overview"
	review_imports | cmp "$work/clean.log" -

	# Equality is the only instant that distinguishes these two policies.
	cp internal/flags/flags.go "$work/strict.go"
	sed 's/now.Before(\*f.ExpiresAt)/!now.After(*f.ExpiresAt)/' "$work/strict.go" > internal/flags/flags.go
	if ./scripts/go-test-nonempty.sh TestExpiry -count=1 -run '^TestExpiry$' ./internal/flags > "$work/deadline.log" 2>&1; then
		echo "the expiry test missed an inclusive deadline" >&2
		exit 1
	fi
	grep -Eq -- '--- FAIL: TestExpiry/at ' "$work/deadline.log" || { cat "$work/deadline.log"; exit 1; }
	mv "$work/strict.go" internal/flags/flags.go
	cp internal/api/flags.go "$work/api.go"
	sed 's/"active": active/"Active": active/' "$work/api.go" > internal/api/flags.go
	if ./scripts/go-test-nonempty.sh TestFlagDecisions -count=1 -run '^TestFlagDecisions$' ./internal/cli > "$work/key.log" 2>&1; then
		echo "the transport test missed a renamed JSON key" >&2
		exit 1
	fi
	grep -q 'http returned .*Active.*want active=' "$work/key.log" || { cat "$work/key.log"; exit 1; }
	mv "$work/api.go" internal/api/flags.go
	cat > internal/flags/leak.go <<'GO'
package flags

import "net/http"

// Method is a deliberate transport dependency.
const Method = http.MethodGet
GO
	if make lint > "$work/lint.log" 2>&1; then
		echo "flags must reject HTTP dependencies" >&2
		exit 1
	fi
	grep -Eq 'flags/leak\.go:.*net/http.*flags-boundary.*depguard' "$work/lint.log" || { cat "$work/lint.log"; exit 1; }
	echo 'Verified the running service, expiry boundary, JSON keys and flags-boundary'
else
	printf 'Explore the service in %s\n' "$app"
fi
