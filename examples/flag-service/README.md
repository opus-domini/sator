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

# Verify the service, import boundaries, behavior changes and the diagram before and after edits
make test-example
```

The harness first checks the unmodified diagram. Its eight arrows still pass. The optional exact review identifies three missing imports of `internal/flags`. The harness adds the [feature guide's arrows](../../docs/guides/first-feature.md#review-the-feature-imports) and adds `internal/flags` to the printed selection.

From the directory printed by `make example`, run the command in `docs/architecture/overview.md`. Expect eighteen checks covering eleven arrows and seven packages. Compare with `sator check --only go.direct-import` for the eleven arrows alone. The service itself needs neither Sator nor Faber for `make ci-fast`.

In test mode the harness reverses the HTTP arrow and removes the overview while keeping a valid toolchain pin. It restores the map and verifies the original report. It also changes exclusive expiry `<` to `<=` and renames JSON `"active"` to `"Active"`. Each edit must fail for its expected reason.

The final exercise adds an independent `internal/client` and a child of `internal/cli`. The flags package can import the client. Native lint and the eleven arrows pass. The exact review reports the missing dependency at `internal/flags/client.go:3` and returns to clean when the import disappears. The service still builds when flags imports `internal/cli/child` and `net/http`, but lint must reject both with the `flags-boundary` rule.
