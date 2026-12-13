#!/usr/bin/env bash
# Run from a Sator checkout. Edit only the new, disposable TypeScript service.
set -euo pipefail
binary="$1"
mode="${2:-test}"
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

cat > .oxlintrc.json <<'JSON'
{
  "categories": { "correctness": "error" },
  "overrides": [
    {
      "files": ["src/health/**/*.ts", "src/flags/**/*.ts"],
      "rules": {
        "no-restricted-imports": ["error", {
          "patterns": [
            {
              "regex": "^[^.]|^[.][.]/|/[.][.]/",
              "message": "Keep domain rules independent. Pass data in from HTTP or infrastructure."
            }
          ]
        }]
      }
    }
  ]
}
JSON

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
	mv "$work/strict.ts" src/flags/active.ts

	printf "import 'node:http';\n" | cat - src/flags/active.ts > "$work/leak.ts"
	mv "$work/leak.ts" src/flags/active.ts
	if make lint > "$work/lint.log" 2>&1; then
		echo "flags must reject node:http imports" >&2
		exit 1
	fi
	grep -F 'no-restricted-imports' "$work/lint.log" || { cat "$work/lint.log"; exit 1; }
	echo 'Verified the TypeScript service, expiry boundary, and Oxlint domain rule'
else
	printf 'Explore the TypeScript service in %s\n' "$app"
fi
