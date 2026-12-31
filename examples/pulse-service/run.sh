#!/usr/bin/env bash
# Run from a Sator checkout. Edit only the new, disposable TypeScript service.
set -euo pipefail
binary="$1"
mode="${2:-test}"
guide="$PWD/docs/guides/first-feature.md"
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/ts-lesson.XXXXXXXX")"
if [[ "$mode" == test ]]; then
	trap 'rm -rf "$work"' EXIT
fi
app="$work/pulse"
"$binary" new pulse --stack typescript --dir "$app"
cd "$app"

mkdir -p src/flags
cat > src/flags/active.ts <<'TS'
export function active(enabled: boolean, now: number, expiresAt?: number): boolean {
  return enabled && (expiresAt === undefined || now < expiresAt);
}
TS

cat > test/flags.test.ts <<'TS'
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { active } from '../src/flags/active.ts';

test('expiry excludes the deadline', () => {
  const noon = Date.parse('2026-01-01T12:00:00Z');
  assert.equal(active(true, noon - 1, noon), true);
  assert.equal(active(true, noon, noon), false);
  assert.equal(active(true, noon + 1, noon), false);
  assert.equal(active(true, noon), true);
  assert.equal(active(false, noon), false);
});
TS

# Extend the starter's own policy with the list from the feature guide.
awk '
	/^### 3\. Protect the directory/ { section=1; next }
	section && /^```json$/ { copying=1; next }
	copying && /^```$/ { exit }
	copying { print }
' "$guide" > "$work/domains.json"
node --input-type=module - "$work/domains.json" <<'JS'
import assert from 'node:assert/strict';
import { readFileSync, writeFileSync } from 'node:fs';
const config = JSON.parse(readFileSync('.oxlintrc.json', 'utf8'));
const domains = JSON.parse(readFileSync(process.argv[2], 'utf8'));
const policy = config.overrides.find(entry => entry.files.includes('src/health/**/*.{ts,cts,mts}'));
assert.deepEqual(domains, [...policy.files, 'src/flags/**/*.{ts,cts,mts}'], 'Check the domain list in the feature guide');
policy.files = domains;
writeFileSync('.oxlintrc.json', JSON.stringify(config, null, 2) + '\n');
JS

npm ci --no-audit --prefer-offline
make ci-full
npm test -- 'expiry'

if [[ "$mode" == test ]]; then
	cp src/flags/active.ts "$work/strict.ts"
	sed 's/now < expiresAt/now <= expiresAt/' "$work/strict.ts" > src/flags/active.ts
	if npm test -- 'expiry' > "$work/deadline.log" 2>&1; then
		echo "the expiry test missed an inclusive deadline" >&2
		exit 1
	fi
	grep -Fq 'ERR_ASSERTION' "$work/deadline.log"
	grep -Eq 'true.*!==.*false' "$work/deadline.log"
	mv "$work/strict.ts" src/flags/active.ts

	reject_http() {
		local file="$1"
		if make lint > "$work/lint.log" 2>&1; then
			echo "$file must reject node:http imports" >&2
			exit 1
		fi
		grep -F 'domain(local-imports)' "$work/lint.log" || { cat "$work/lint.log"; exit 1; }
		grep -Fq "$file:" "$work/lint.log" || { cat "$work/lint.log"; exit 1; }
	}
	for file in src/flags/active.ts src/health/status.ts; do
		cp "$file" "$work/original.ts"
		printf "import 'node:http';\n" | cat - "$work/original.ts" > "$file"
		reject_http "$file"
		mv "$work/original.ts" "$file"

		for ext in mts cts; do
			probe="${file%/*}/probe.$ext"
			echo "void import('node:http');" > "$probe"
			reject_http "$probe"
			rm "$probe"
		done
	done
	make ci-full
	echo 'Verified the TypeScript service, expiry boundary and both Oxlint domains'
else
	printf 'Explore the TypeScript service in %s\n' "$app"
fi
