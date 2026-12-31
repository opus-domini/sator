# Prove your checks fail

A teammate renames a test and CI stays green. Did the new test pass, or did the old filter select nothing?

A green check is only useful when you know what turns it red. Every Sator project ships native checks you can verify by deliberately introducing a broken link, a misspelled test filter, or a faulty health probe.

## Native check matrix

Run `faber check` in either stack to verify the workflow files. All application checks below run with native tools alone—neither Sator nor Faber is required on `PATH`.

| Command | Go | TypeScript (preview) |
|---|---|---|
| `make lint` | `golangci-lint` (23 linters + `depguard` package boundaries) | Oxlint (`domain/local-imports` and `typescript/no-require-imports` in protected directories) |
| `make test` | `go test -race -shuffle=on` | Node native TypeScript source tests |
| `make docs-check` | Go `TestDocsSidebar` checks sidebar links and orphans | `scripts/docs-check.mjs` checks sidebar links and orphans |
| `make ci-fast` | Format, `go vet`, lint, coverage, docs check, build (plus web checks with `--web`) | Typecheck, lint, tests, docs check, JS build |
| `make ci-full` | `ci-fast` plus `govulncheck` | `ci-fast` plus live loopback test of compiled `dist/main.js` |

Generated GitHub Actions run `ci-fast` on pull requests. On pushes to `main`, Go adds `govulncheck` and TypeScript runs `ci-full`.

## Establish a baseline

Use a disposable Go project outside any existing Git checkout so parent ignore rules cannot hide files:

```bash
sator new review-lab --git-init=false
cd review-lab
make docs-check
```

Look for `1 TestDocsSidebar* test(s) passed` near the end of the output.

## Break a link

**Use only the [disposable project from the baseline](#establish-a-baseline).** Keep this exercise out of an active repository.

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

Run this Bash block together from `review-lab`. It requires a passing test, moves a linked page into a unique directory, proves `make docs-check` catches the missing target, and restores the page on exit.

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

Look for a **missing file** error naming `docs/getting-started/quickstart.md` between two passing runs. In a TypeScript project, adding `- [Missing](/missing.md)` to `docs/_sidebar.md` and running `make docs-check` produces the same rejection via `scripts/docs-check.mjs`.

## Catch an empty test filter

Both stacks reject filters that match zero passing tests—and reject skipped tests.

**Go:** Run `go-test-nonempty.sh` with a deliberately misspelled regex to simulate a renamed test:

```bash
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebaar$' ./internal/contract
```

**Expect exit 1.** Plain `go test -run` can exit `0` when zero tests match; the wrapper fails unless at least one top-level test matching the literal prefix passes (subtests and skipped tests do not satisfy it). Fix the spelling and run again:

```bash
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$' ./internal/contract
```

**TypeScript:** The first command matches a real test; the second fails with `No passing tests matched`:

```bash
npm test -- 'unready'
npm test -- 'absent case'
```

## Mutate health probes and JSON contracts

In a Go service generated with `--api --storage` (such as `orders` from [Your first project](../getting-started/quickstart.md)), run the storage-degradation test directly:

```bash
./scripts/go-test-nonempty.sh TestServerHealthDegradedOnStorageError \
  -count=1 -run '^TestServerHealthDegradedOnStorageError$' ./internal/api
```

In a disposable copy, apply one mutation at a time, re-run the command to verify failure, then restore the code:

| Deliberate mutation | What the generated test catches |
|---|---|
| Route `/livez` to `s.handleReadiness` in `internal/api/server.go` | A database outage now falsely kills liveness (`/livez` must return `200` without pinging storage). |
| Set `payload.Status = "ok"` after `payload := toHealthResponse(report)` | `/api/v1/status` returns HTTP `503` while its JSON body falsely claims `"ok"`. |
| Rename the `storage` JSON tag to `db` in `internal/api/dto.go` | Wire contract drift—the test decodes raw JSON independently of the DTO struct. |

**Next:** [Build your first feature](first-feature.md) · [Day-2 ownership and Faber](day-two.md) · [How Sator works](../internals/architecture.md)
