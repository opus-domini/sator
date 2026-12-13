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
"$binary" new flag-service --dir "$app" --module example.com/flag-service --git-init=false --cli --api --storage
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
' "$example/../../docs/application/architecture.md" > "$work/rule.yml"
grep -q '^        flags-boundary:$' "$work/rule.yml"
awk 'NR==FNR { rule = rule $0 ORS; next }
	/^        pkg-no-internal:$/ { printf "%s", rule; inserted++ }
	{ print }
	END { if (inserted != 1) exit 1 }
' "$work/rule.yml" .golangci.yml > "$work/lint.yml"
mv "$work/lint.yml" .golangci.yml
make tidy ci-fast
./scripts/go-test-nonempty.sh TestExpiry -count=1 -run '^TestExpiry$' ./internal/flags
./scripts/go-test-nonempty.sh TestFlagDecisions -count=1 -run '^TestFlagDecisions$' ./internal/cli
./scripts/go-test-nonempty.sh TestLookupFailure -count=1 -run '^TestLookupFailure$' ./internal/cli
./scripts/go-test-nonempty.sh TestFlagService -count=1 -run '^TestFlagService$' ./internal/cli

if [[ "$mode" == test ]]; then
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
