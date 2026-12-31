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

overview=docs/architecture/overview.md
review_imports() {
	env -i PATH="" "$binary" check --only go.direct-import
}

# Read the source arguments from the overview without executing Markdown.
review_selected() {
	local -a args
	local fence='' expected='^sator check( --exact [a-z0-9/-]+)+$'
	{
		# Let read join the escaped newlines in this single command.
		# shellcheck disable=SC2162
		read -a args
		IFS= read -r fence || fence=""
	} < <(sed -n '/^sator check --exact /,/^```$/p' "$overview")
	if [[ "$fence" != '```' || ! "${args[*]}" =~ $expected ]]; then
		echo 'Incomplete review command in the feature overview' >&2
		return 1
	fi
	env -i PATH="" "$binary" check "${args[@]:2}"
}

# All original arrows still hold, but three callers gained an import.
review_imports | grep -Fx '  go.direct-import · clean · 8 checked · 0 findings'
status=0
review_selected > "$work/added.log" || status=$?
[[ $status == 1 ]]
grep -Fx '  go.direct-import · findings · 14 checked · 3 findings' "$work/added.log"
for caller in internal/api internal/cli internal/storage/sqlite; do
	line="$(grep -Fn '"example.com/flag-service/internal/flags"' "$caller/flags.go" | cut -d: -f1)"
	grep -F "$caller/flags.go:$line  Undocumented direct import of internal/flags in $caller." "$work/added.log"
done

# Apply the guide's map and keep the new leaf in the review selection.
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
	$1 == "--exact" && $2 == "internal/health" { print "  --exact internal/flags \\"; selected++ }
	{ print }
	END { if (inserted != 1 || selected != 1) exit 1 }
' "$work/arrows" "$overview" > "$work/extended.md"
mv "$work/extended.md" "$overview"
review_selected | tee "$work/selected.log"
grep -Fxq '  go.direct-import · clean · 18 checked · 0 findings' "$work/selected.log"
review_imports | tee "$work/clean.log"
grep -Fxq '  go.direct-import · clean · 11 checked · 0 findings' "$work/clean.log"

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
	grep -Fxq '  go.direct-import · findings · 11 checked · 1 finding' "$work/reversed.log"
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

	# client is a sibling of cli. Only the latter and its children are forbidden.
	mkdir -p internal/client internal/cli/child
	for name in client cli/child; do
		printf 'package %s\n\n// Result is a local response.\ntype Result struct{}\n' "${name##*/}" > "internal/$name/result.go"
	done
	cat > internal/flags/client.go <<'GO'
package flags

import "example.com/flag-service/internal/client"

var _ client.Result
GO
	make lint
	review_imports | cmp "$work/clean.log" -
	status=0
	review_selected > "$work/client.log" || status=$?
	[[ $status == 1 ]]
	grep -Fx '  go.direct-import · findings · 18 checked · 1 finding' "$work/client.log"
	grep -F 'internal/flags/client.go:3  Undocumented direct import of internal/client in internal/flags.' "$work/client.log"
	mv internal/flags/client.go "$work/client.go"
	review_selected | cmp "$work/selected.log" -

	cat > internal/flags/leak.go <<'GO'
package flags

import (
	"net/http"

	"example.com/flag-service/internal/cli/child"
)

var _ = http.MethodGet
var _ child.Result
GO
	make fmt-check build
	if make lint > "$work/lint.log" 2>&1; then
		echo "flags must reject HTTP and CLI dependencies" >&2
		exit 1
	fi
	for dependency in net/http example.com/flag-service/internal/cli/child; do
		grep -F 'flags/leak.go:' "$work/lint.log" | grep -F "import '$dependency' is not allowed from list 'flags-boundary'" | grep -F '(depguard)' || {
			echo "Missing flags-boundary diagnostic for $dependency" >&2
			cat "$work/lint.log"
			exit 1
		}
	done
	echo 'Verified the running service, expiry boundary, JSON keys and flags-boundary'
else
	printf 'Explore the service in %s\n' "$app"
fi
