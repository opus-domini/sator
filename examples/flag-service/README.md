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

# Verify the service, import boundaries, behavior changes and two map mistakes
make test-example
```

The harness inserts the three new import arrows from the [feature guide](../../docs/guides/first-feature.md) into the generated overview. From the directory printed by `make example`, run `sator check --only go.direct-import` to verify all eleven arrows. The service itself needs neither Sator nor Faber for `make ci-fast`.

In test mode the harness reverses the HTTP arrow, removes the overview with a working toolchain pin, then restores the original report. It also changes exclusive expiry `<` to `<=` and renames JSON `"active"` to `"Active"`. Each change must fail for its expected reason.

The final exercise adds an independent `internal/client` and a child of `internal/cli`. The flags package can import the client. The service still builds when flags imports `internal/cli/child` and `net/http`, but lint must reject both with the `flags-boundary` rule.
