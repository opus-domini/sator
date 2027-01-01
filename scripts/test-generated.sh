#!/usr/bin/env bash
# Run the same documented first build as a user, including the actual SPA.
set -euo pipefail

binary="$1"
if [[ "$binary" != /* ]]; then
	binary="$PWD/$binary"
fi
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/generated.XXXXXXXX")"
trap 'rm -rf "$work"' EXIT

# Both Go guides should point to the directory exercised by the web build below.
dist=internal/ui/dist
if ! grep -Eq "ui/ +//go:embed .*$dist$" docs/stacks/go.md || ! grep -Fq "$dist/.gitkeep" docs/stacks/go-recipes.md; then
	echo "Go layout and recipe must name the embedded output $dist" >&2
	exit 1
fi

# Exercise the exact copyable lab, including a direct visit without its setup.
awk '
	/^## / { lab = ($0 == "## Break a link") }
	lab && /^```bash$/ { block = 1; next }
	block && /^```$/ { exit }
	block { print }
' docs/guides/verification.md > "$work/break-link.sh"
test -s "$work/break-link.sh"
cd "$work"
# Give projects using --git-init=false a parent Git root outside Sator's .work/ ignore rule.
git init -q -b main

check_project() {
	local name="$1"
	shift
	"$binary" new "$name" --git-init=false "$@"
	test ! -e "$name/.git"
	faber -C "$name" check
	faber -C "$name" adr check 0001
	# Require evidence from each check before installing any dependencies.
	env -i PATH="" "$binary" check "$name" --only go.direct-import
	env -i PATH="" "$binary" check "$name" --only go.toolchain
	make -C "$name" tidy
	if [[ -f "$name/internal/ui/embed.go" ]]; then
		test ! -e "$name/internal/ui/dist/index.html"
		make -C "$name" test
	fi
	make -C "$name" ci-fast
}

# Mutate the actual response tags without changing the Go field names.
check_status_contract() (
	cd "$1"
	local dto=internal/api/dto.go field
	local -a test_status=(scripts/go-test-nonempty.sh TestServerHealthEndpoints -count=1 -run '^TestServerHealthEndpoints$' ./internal/api)
	cp "$dto" "$work/status-dto.go"
	"${test_status[@]}" | tail -1
	for field in version timestamp; do
		sed "s/json:\"$field\"/json:\"renamed\"/" "$work/status-dto.go" >"$dto"
		if "${test_status[@]}" >"$work/status-failure" 2>&1; then
			echo "Status contract missed the renamed $field key in $1" >&2
			exit 1
		fi
		grep -Fq "status $field =" "$work/status-failure" || { cat "$work/status-failure" >&2; exit 1; }
		echo "Detected the renamed $field key in $1"
	done
	cp "$work/status-dto.go" "$dto"
	"${test_status[@]}" | tail -1
)

# After scaffolding, the native service checks need neither generator on PATH.
"$binary" new pulse --stack typescript
(
	cd pulse
	faber check
	faber adr check 0001
	mkdir -p "$work/tools" "$work/home"
	for tool in node npm git sh make; do
		ln -s "$(command -v "$tool")" "$work/tools/$tool"
	done
	bare=(env -i HOME="$work/home" PATH="$work/tools" npm_config_cache="$(npm config get cache)")
	"${bare[@]}" npm ci --no-audit --prefer-offline
	"${bare[@]}" make ci-full

	# Each negative control must fail for the intended reason.
	expect_failure() {
		local explanation="$1"
		shift
		if "$@" > "$work/rejection" 2>&1; then
			printf 'Unexpected pass: %s\n' "$*" >&2
			exit 1
		fi
		grep -F "$explanation" "$work/rejection" || { cat "$work/rejection" >&2; exit 1; }
	}

	npm test -- 'status uses'
	expect_failure 'No passing tests matched' npm test -- 'absent case'
	printf "import { test } from 'node:test';\ntest.skip('deliberately skipped', () => {});\n" > test/skip.test.ts
	expect_failure 'No passing tests matched' npm test -- 'deliberately skipped'
	rm test/skip.test.ts
	printf "import { test } from 'node:test';\ntest('deliberate failure', () => { throw new Error('failure control'); });\n" > test/fail.test.ts
	expect_failure 'failure control' npm test -- 'deliberate failure'
	rm test/fail.test.ts
	cp docs/_sidebar.md "$work/sidebar"
	echo '- [Overview](/)' > docs/_sidebar.md
	expect_failure 'No local sidebar links' make docs-check
	cp "$work/sidebar" docs/_sidebar.md
	echo '- [Missing](/missing-page.md)' >> docs/_sidebar.md
	expect_failure 'missing file missing-page.md' make docs-check
	mv "$work/sidebar" docs/_sidebar.md
	echo '# Orphan' > docs/orphan.md
	expect_failure 'Orphaned docs page: orphan.md' make docs-check
	rm docs/orphan.md
	make docs-check

	# Run each mutation alone so a rejected neighbor cannot hide a missed import.
	reject_import() {
		local file="$1" rule="${2:-domain(local-imports)}"
		expect_failure "$rule" "${bare[@]}" make lint
		grep -Fq "$file:" "$work/rejection" || { cat "$work/rejection" >&2; exit 1; }
		rm "$file"
	}
	mkdir -p src/health/nested

	# The compiler follows explicit module imports outside the tsconfig include glob.
	cp src/health/status.ts "$work/status.ts"
	for ext in mts cts; do
		module=src/health/nested/load.$ext
		output="load.${ext%ts}js"
		printf "import './nested/load.%s';\n" "$ext" | cat - "$work/status.ts" > src/health/status.ts
		echo "void import('node:http');" > "$module"
		"${bare[@]}" make typecheck build
		grep -Fq "./nested/$output" dist/health/status.js
		grep -Fq 'node:http' "dist/health/nested/$output"
		reject_import "$module"

		echo "void require('node:http');" > "$module"
		reject_import "$module" 'typescript(no-require-imports)'

		# A sibling import and the same external dependency in HTTP code are legal.
		printf "void import('./policy.%s');\n" "$ext" > "$module"
		echo 'const allowed = true; void allowed;' > "src/health/nested/policy.$ext"
		echo "void import('node:http');" > "src/http/allowed.$ext"
		"${bare[@]}" make ci-full
		rm "$module" "src/health/nested/policy.$ext" "src/http/allowed.$ext"
	done
	mv "$work/status.ts" src/health/status.ts

	for ext in ts mts cts; do
		declaration=src/health/nested/shape.d.$ext
		echo "export type Transport = import('node:http').Server;" > "$declaration"
		reject_import "$declaration"
	done

	probe=src/health/nested/forbidden.ts
	# Oxlint's built-in restriction skips require when the file binds the name.
	cat > "$probe" <<'TS'
const require = process.getBuiltinModule('node:module').createRequire(import.meta.url);
export const http = require('node:http');
TS
	"${bare[@]}" make typecheck
	reject_import "$probe"
	while IFS= read -r statement; do
		printf '%s\n' "$statement" > "$probe"
		reject_import "$probe"
	done <<'TS'
export type Transport = import('node:http').Server;
export const load = () => import(`node:http`);
import type { DatabaseSync } from 'node:sqlite'; export type DB = DatabaseSync;
export * from 'node:http';
export { createServer } from 'node:http';
export const load = () => import('node:http');
export const load = (name: string) => import(name);
export const load = (file: string) => import(`./${file}`);
export const load = (require: NodeJS.Require) => require('node:http');
declare const require: NodeJS.Require; export const load = () => require('node:http');
export const load = (require: NodeJS.Require) => require?.('node:http');
export const load = (require: NodeJS.Require) => (require!)('node:http');
export const load = (require: NodeJS.Require) => (require as NodeJS.Require)('node:http');
import '../status.ts';
import './child/../../status.ts';
import './..?x';
import './..#x';
import './.. ';
import './%2e%2e/status.ts';
import './..\\status.ts';
import './.\t./status.ts';
import './a\vb.ts';
import './a\fb.ts';
import './a\u0085b.ts';
import './a\u2028b.ts';
import './a\u2029b.ts';
TS
	printf "export const load = () => require('node:http');\n" > "$probe"
	reject_import "$probe" 'typescript(no-require-imports)'

	cat > src/health/allowed.ts <<'TS'
import type { status } from './status.ts';
export type Local = typeof status;
export { status as check } from './status.ts';
export * from './status.ts';
export const load = () => import('./status.ts');
export const template = () => import(`./status.ts`);
const value = 'node:http';
export { value };
export const checkRole = (policy: { require: (key: string) => void }) => policy.require('read');
TS
	echo "export type Transport = import('node:http').Server;" > src/http/allowed.ts
	"${bare[@]}" make typecheck lint
	rm src/health/allowed.ts src/http/allowed.ts

	# Copy each upgrade probe from the actual localized overview.
	"$binary" new pulse --stack typescript --dir "$work/pt" --lang pt-BR
	for service in "$work/pulse" "$work/pt"; do
		(
			cd "$service"
			if [[ "$service" == "$work/pt" ]]; then
				"${bare[@]}" npm ci --no-audit --prefer-offline
			fi
			probe=src/health/import-check.ts
			for block in 1 2; do
				awk -v want="$block" '
					/^```typescript$/ { n++; copying = n == want; next }
					copying && /^```$/ { exit }
					copying { print }
				' docs/architecture/overview.md > "$probe"
				test -s "$probe"
				if [[ "$block" == 1 ]]; then
					grep -Fq "typeof import('./status.ts').status" "$probe"
					"${bare[@]}" make typecheck lint
				else
					grep -Fq "import('node:http').Server" "$probe"
					reject_import "$probe"
				fi
			done
			"${bare[@]}" make ci-full
		)
	done

	# Verify the documented Day-2 portal handoff stays compatible with native docs-check.
	faber docs init
	faber docs check
	faber check
	make docs-check
)

check_project health
(
	cd health
	PATH="$(dirname "$binary"):$PATH"
	export PATH
	page=docs/getting-started/quickstart.md
	cp "$page" ../original.md
	mkdir -p .work/tmp
	echo 'unrelated work' > ../unrelated.md
	cp ../unrelated.md .work/tmp/quickstart.md
	bash ../break-link.sh > ../lab.log
	grep -F 'missing file' ../lab.log | grep -F "$page"
	test "$(grep -Fc '1 TestDocsSidebar* test(s) passed' ../lab.log)" -eq 2
	cmp "$page" ../original.md
	cmp .work/tmp/quickstart.md ../unrelated.md

	mv "$page" ../missing.md
	if bash ../break-link.sh > ../no-page.log 2>&1; then
		echo "The sidebar lab accepted a missing source page" >&2
		exit 1
	fi
	grep -F "Missing $page" ../no-page.log
	test ! -e "$page"
	cmp .work/tmp/quickstart.md ../unrelated.md

	# Restore the page and verify the documented Day-2 portal handoff in a Go project.
	mv ../missing.md "$page"
	faber docs init
	faber docs check
	faber check
	make docs-check
)
check_project standalone --storage
check_project pg-job --daemon --storage postgres
check_project cobra --cli --api --storage
check_project status-api --api --docs-lang pt-BR
check_status_contract status-api
check_project time --web --daemon --omarchy --storage --specs-lang pt-BR
check_status_contract time
(
	cd time
	scripts/go-test-nonempty.sh TestServerHealthDegradedOnStorageError -count=1 -run '^TestServerHealthDegradedOnStorageError$' ./internal/api | tail -1
	test -s "$dist/index.html"
	compgen -G "$dist/assets/*.js" >/dev/null
	git add -A -- .
	test "$(git ls-files -- "$dist")" = "$dist/.gitkeep"
	git ls-files --error-unmatch web/package-lock.json web/public/.gitkeep
	touch "$dist/obsolete"
	make clean
	test "$(ls -A "$dist")" = .gitkeep
	make test
	make -n run | awk '/npm .* run build/ { web=NR } /go run .* daemon/ { server=NR } END { exit !(web && web < server) }'
	make build
	test -s "$dist/index.html"
	compgen -G "$dist/assets/*.js" >/dev/null
	git diff --exit-code -- "$dist"
	test -z "$(git ls-files --others --exclude-standard -- "$dist")"
)

# The optional daemon changes the CLI entrypoint. Only storage adds a pinger.
make -n -C cobra run | grep -F './cmd/cobra serve'
make -n -C time run | grep -F './cmd/time daemon'
grep -E 'Store[[:space:]]+health\.Pinger' time/internal/daemon/daemon.go
"$binary" new worker --daemon --git-init=false
test -s worker/internal/daemon/daemon.go
if grep -Fq 'health.Pinger' worker/internal/daemon/daemon.go; then
	echo "Storage-free daemon unexpectedly requires a pinger" >&2
	exit 1
fi

# An explicit wizard request overrides the name, non-TTY streams and CI defaults.
export CI=true SATOR_NON_INTERACTIVE=1 TERM=dumb
"$binary" new demo --dry-run </dev/null >plan 2>automatic
test ! -s automatic
"$binary" new demo --dry-run --interactive </dev/null >plan 2>explicit
grep -F 'Sator Interactive Project Wizard' explicit
test ! -e demo
