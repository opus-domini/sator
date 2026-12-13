# Flag Service Example (Go)

This example proves how a real domain feature grows inside a Sator-generated Go service (`--cli --api --storage`) without leaking HTTP, CLI, or SQLite details into domain logic.

## What it adds

Starting from a fresh `sator new flag-service --cli --api --storage` scaffold, `run.sh` overlays `_app/internal/`, wires the CLI command and HTTP route in `internal/cli/cli.go`, and installs the `flags-boundary` `depguard` rule extracted verbatim from `docs/stacks/go-architecture.md`:

- `_app/internal/flags/` — pure expiry policy (`Flag.Active(now)` and `Evaluate`) plus unit tests across `-1ns`, exact deadline, and `+1ns`.
- `_app/internal/storage/sqlite/flags.go` — SQLite implementation of `flags.Reader` mapping `sql.ErrNoRows` to `flags.ErrNotFound`.
- `_app/internal/api/flags.go` — `GET /api/v1/flags/{key}` handler sharing `flags.Evaluate`.
- `_app/internal/cli/flags.go` — `flag-service flag KEY [--json]` subcommand sharing the same evaluator.
- `_app/internal/cli/{flags_test.go,service_test.go,testdata/flags.sql}` — parity tests across CLI and HTTP plus a compiled binary integration test.

## Run from the Sator repository root

```bash
# Build a disposable working copy under .work/tmp/ and keep it to explore
make example

# Run the full verification + 3 deliberate mutations (deadline, JSON key, illegal net/http import)
make test-example
```

In `test` mode, `make test-example` verifies that `make tidy ci-fast` passes, then injects three broken mutations — changing exclusive expiry `<` to `<=`, renaming JSON `"active"` to `"Active"`, and importing `net/http` inside `internal/flags` — and requires every mutation to fail for its exact expected reason before cleaning up `.work/tmp/`.
