# Prove a check works

A teammate renames a test. CI stays green. Did the new test pass, or did the old filter select nothing?

In this exercise you will create two different failures. First, a documentation page will disappear. Then the test itself will disappear from the filter. Use a new, disposable starter so the experiment leaves your work alone.

## Try a TypeScript filter

In the [Node starter](../getting-started/typescript.md), run `npm test -- 'unready'` and confirm a matching test passes. Change the filter to `npm test -- 'absent case'`. The runner must fail with `No passing tests matched`. A skipped test also fails to supply evidence.

The remaining lab uses Go. [Break a menu link in your starter](../application/stacks.md#one-rule-across-stacks) for a shorter exercise.

## Establish a baseline

Use [Sator](../getting-started/installation.md) with Go, Bash and Make. Start in an empty parent directory.

```bash
sator new review-lab --git-init=false
cd review-lab
make tidy
make docs-check
```

Look for `1 TestDocsSidebar* test(s) passed` near the end of the output.

## Break a link

**Use only the [disposable starter from the baseline](#establish-a-baseline).** Keep this exercise out of your own project.

```mermaid
flowchart LR
  accTitle: How to prove that the sidebar test follows a link
  accDescr: The sidebar test passes, fails on the missing page and passes again when the page returns.
  A("Baseline<br/>Test passes"):::pass --> B("Move the<br/>linked page"):::step
  B --> D("make docs-check<br/>Missing page"):::fail
  D --> E("Restore page<br/>Test passes"):::pass
  classDef pass fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef step fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef fail fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

Run this Bash block together from `review-lab`. It requires a passing test, saves the page in a unique directory and restores it on exit.

```bash
(
  set -eu
  page=docs/getting-started/quickstart.md
  test -f "$page" || { echo "Missing $page. Start with a fresh lab." >&2; exit 1; }
  make docs-check
  mkdir -p .work/tmp
  saved=$(mktemp -d .work/tmp/sidebar.XXXXXXXX)
  mv "$page" "$saved/"
  restore() {
    mv -n "$saved/quickstart.md" "$page"
    test ! -f "$saved/quickstart.md" || { echo "Page kept in $saved" >&2; exit 1; }
  }
  trap restore EXIT
  if make docs-check >"$saved/check.log" 2>&1; then
    echo "The broken link passed unexpectedly" >&2
    exit 1
  fi
  grep -F 'missing file' "$saved/check.log" | grep -F "$page"
  trap - EXIT
  restore
  make docs-check
)
```

Look for a **missing file** error naming `docs/getting-started/quickstart.md` between two passing runs. A different failure does not prove that the test followed this link.

## Miss the test

Keep the project intact. This time, use a deliberately misspelled filter to simulate a rename.

```bash
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebaar$' ./internal/contract
```

**Expected failure** — Go can report a successful package with no matching tests. The wrapper still exits `1` because no matching top-level test passed. A skipped test also fails this requirement. A passing subtest alone cannot satisfy it.

Fix the filter and run it again.

```bash
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$' ./internal/contract
```

The first argument is a literal name prefix. The anchored expression selects the exact test. `-count=1` requests a fresh run. Use one invocation per required test so a passing neighbor cannot hide an absent one.

## Break the response while keeping the status

In the [quickstart service](../getting-started/quickstart.md), simulate an outage and recovery without stopping the database.

```bash
./scripts/go-test-nonempty.sh TestServerHealthDegradedOnStorageError -count=1 -run '^TestServerHealthDegradedOnStorageError$' ./internal/api
```

In a disposable copy, try one change at a time. Rerun the check, restore the code and verify a pass before continuing.

| Change | What the test catches |
|---|---|
| In `internal/api/server.go`, route `/livez` to `s.handleReadiness` | A database failure now triggers a liveness failure. |
| Insert `payload.Status = "ok"` after `payload := toHealthResponse(report)` | `/api/v1/status` still returns `503` but its JSON claims success. |
| Rename the `storage` JSON tag to `db` in `internal/api/dto.go` | A client loses the `storage` field. The test decodes JSON independently of the DTO. |
