# Build your first feature

**A checkout flag expires at noon UTC. Is it still active at exactly 12:00:00?** The rule is strict: an enabled flag works only *before* its deadline.

<figure class="time-ruler">
  <figcaption><strong>Expiry boundary</strong> · Enabled flag, noon UTC deadline</figcaption>
  <dl>
    <div><dt>−1 ns</dt><dd><strong>ON</strong> Before</dd></div>
    <div><dt>12:00</dt><dd><strong>OFF</strong> At expiry</dd></div>
    <div><dt>+1 ns</dt><dd><strong>OFF</strong> After</dd></div>
  </dl>
  <p><strong>Only the middle result changes</strong> if equality counts. The flag would stay on at noon.</p>
</figure>

Both exercises below run directly inside your own generated repository—no cloning Sator required. You write a transport-free decision, prove its deadline test fails when mutated, and lock its directory with a linter rule.

## Go: add `internal/flags` in your service

Start inside any generated Go project (such as `orders` from [Your first project](../getting-started/quickstart.md)).

### 1. Write the domain rule

Create `internal/flags/flags.go`. Accept the observation instant explicitly so tests control the clock without touching `time.Now`:

```go
package flags

import "time"

// Flag describes a feature flag with an optional UTC expiry.
type Flag struct {
	Key       string
	Enabled   bool
	ExpiresAt *time.Time
}

// Active reports whether the flag is enabled strictly before ExpiresAt.
func (f Flag) Active(now time.Time) bool {
	return f.Enabled && (f.ExpiresAt == nil || now.Before(*f.ExpiresAt))
}
```

### 2. Test and mutate the boundary

Create `internal/flags/flags_test.go`:

```go
package flags

import (
	"testing"
	"time"
)

func TestExpiry(t *testing.T) {
	noon := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		flag Flag
		now  time.Time
		want bool
	}{
		{"before deadline", Flag{Enabled: true, ExpiresAt: &noon}, noon.Add(-time.Nanosecond), true},
		{"at deadline", Flag{Enabled: true, ExpiresAt: &noon}, noon, false},
		{"after deadline", Flag{Enabled: true, ExpiresAt: &noon}, noon.Add(time.Nanosecond), false},
		{"no expiry", Flag{Enabled: true}, noon, true},
		{"disabled", Flag{Enabled: false}, noon, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.flag.Active(tc.now); got != tc.want {
				t.Fatalf("Active() = %v, want %v", got, tc.want)
			}
		})
	}
}
```

Run the focused test through the non-empty wrapper:

```bash
./scripts/go-test-nonempty.sh TestExpiry -count=1 -run '^TestExpiry$' ./internal/flags
```

Temporarily change `now.Before(*f.ExpiresAt)` to `!now.After(*f.ExpiresAt)` and re-run. Only the `at deadline` subtest should fail. Restore `now.Before(*f.ExpiresAt)` and confirm a pass.

### 3. Protect the package in `.golangci.yml`

Add the `flags-boundary` rule from [Go architecture](../stacks/go-architecture.md#protect-a-new-package) under `linters.settings.depguard.rules`, replacing `example.com/flag-service` with your module path from `go.mod`.

Prove the boundary works: add `import "net/http"` and `var _ = http.MethodGet` inside `internal/flags/flags.go`, then run `make lint`. Expect `depguard` to fail naming `flags-boundary`. Remove the leak and run `make ci-fast`.

### Full CLI + HTTP + SQLite reference example

The [complete example](https://github.com/opus-domini/sator/tree/main/examples/flag-service) wires the rule through a `flags.Reader` port, a SQLite adapter, a Cobra `flag` subcommand and `/api/v1/flags/{key}`. Run `make example` in a Sator checkout to inspect it. Run `make test-example` to verify that the tests catch an inclusive deadline, a renamed JSON key and the import changes below. The same exercise accepts an import of `internal/client` in the domain and rejects both `internal/cli/child` and `net/http`.

| Key | CLI (`flag <key> --json`) | HTTP (`GET /api/v1/flags/{key}`) |
|---|---|---|
| `always` | Exit 0, `active: true` | `200`, same decision |
| `expired` or `disabled` | Exit 0, `active: false` | `200`, same decision |
| `unknown` | Exit 1, `flag not found` | `404` |
| Existing DB missing the table | Exit 1, `lookup failed` | `500` |

### Review the feature imports

The full example adds three direct imports of `internal/flags`. Run `make example` and read the reports in order. The harness checks the original diagram **before** updating it. All eight arrows still hold. The optional command in the overview also checks the six original packages. It reports three missing imports in `flags.go`, one each in the CLI, API and SQLite adapter.

Inspect the sources before accepting the change. The CLI and API call the domain logic. The adapter uses its types and errors. For a second view, try `sator map --from internal/api --from internal/cli --from internal/storage/sqlite --json`. Read the file and line for each import. If a dependency violates a boundary, fix the code.

The harness inserts the following lines before the first `classDef` in `docs/architecture/overview.md`. If you wired the feature yourself, add only the arrows you verified.

```text
  FLAGS("flags"):::core
  CLI --> FLAGS
  API --> FLAGS
  ADAPTER --> FLAGS
```

In the retained example, the optional review command also includes `--exact internal/flags`. Run it from the example directory. Expect eighteen checks for eleven arrows and seven packages. Run `sator map --from internal/flags` to see the new package without outgoing module imports. Its first dependency will now trigger a review.

Try three changes in this disposable copy. Restore each one before continuing.

| Change | Expected result |
|---|---|
| Reverse `API --> FLAGS` | `sator check --only go.direct-import` points to the reversed line. The domain has no direct dependency on the API. |
| Move the overview aside | The same command exits 1 for missing coverage. `sator check --only go.toolchain` still passes. |
| Add a sibling `internal/client` package and import it in `internal/flags` | `make lint` still passes. The eleven arrows also pass. The exact review points to the new source line. Decide whether to document the dependency or remove it. |

`make test-example` exercises all three changes and verifies that the original reports return after restoration.

Use the [Day-2 guide](day-two.md) to adapt this review to an existing module. The service's own tests, lint and build remain independent of Sator.

## TypeScript (preview): add `src/flags` in your service

Start inside your generated TypeScript service (from [TypeScript service (preview)](../stacks/typescript.md)).

### 1. Write the rule

Create `src/flags/active.ts`. Pass both timestamps in milliseconds so the function stays pure:

```typescript
export function active(enabled: boolean, now: number, expiresAt?: number): boolean {
  return enabled && (expiresAt === undefined || now < expiresAt);
}
```

### 2. Test the exact deadline

Create `test/flags.test.ts`. The generated runner discovers new test files automatically:

```typescript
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
```

Run `npm test -- 'expiry'`. Change `<` to `<=` and repeat—only the noon assertion should fail. Restore `<` and confirm a pass.

### 3. Protect the directory in `.oxlintrc.json`

In `.oxlintrc.json`, find the override that protects `src/health/**/*.{ts,cts,mts}`. For an older `.ts`-only pattern, [update the suffix](../stacks/typescript.md#enforced-import-boundaries) first. Extend the `files` array to cover both domains. Keep the plugin and rules in place.

```json
["src/health/**/*.{ts,cts,mts}", "src/flags/**/*.{ts,cts,mts}"]
```

Temporarily add `import 'node:http';` at the top of `src/flags/active.ts` and run `make lint`. Expect `domain(local-imports)` at that file. Remove the import, repeat the experiment in `src/health/status.ts`, then restore the file. Run `make ci-full` to finish. See the [allowed import forms and upgrade checks](../stacks/typescript.md#enforced-import-boundaries) before updating Oxlint.

Want an automated reference copy? Sator also ships [`examples/pulse-service/`](https://github.com/opus-domini/sator/tree/main/examples/pulse-service), which checks expiry and tests each of `.ts`, `.cts` and `.mts` in both protected directories alongside `examples/flag-service/` whenever you run `make test-example` in a Sator checkout.

**Next:** [Prove your checks fail](verification.md) · [Go architecture](../stacks/go-architecture.md) · [TypeScript service (preview)](../stacks/typescript.md) · [Day-2 ownership and Faber](day-two.md)
