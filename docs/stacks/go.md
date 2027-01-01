# Go scaffolds and options

Go is the default stack. Start with the smallest binary you need, compose capabilities with flags, and own every generated file after day one.

```bash
sator new flag-service --cli --api --storage --dry-run --json
```

Every configuration includes the [Faber workflow](../guides/day-two.md). Native Go builds, tests, lint rules and documentation checks run with zero dependency on Sator or Faber.

## Create and run in 60 seconds

Have [Sator and Faber](../getting-started/installation.md), Git, Make, Bash and curl ready. Race tests on Linux need cgo and a C compiler.

```bash
sator new flag-service --cli --api --storage
cd flag-service
```

Match the Go and `golangci-lint` versions in `mise.toml` (run `mise install` after reviewing the file). Then resolve dependencies and run the fast gate:

```bash
make tidy
make ci-fast
```

`make tidy` populates `go.sum` for the enabled adapters (`cobra` and `modernc.org/sqlite`). `make ci-fast` formats, vets, lints (including `depguard` import rules), runs race tests with coverage, checks docs navigation and builds `bin/flag-service`.

Start the service with `make run`. In this configuration it runs `serve` on `127.0.0.1:8080` and creates an ignored `flag-service.db`. In another terminal:

```bash
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz
curl -s http://127.0.0.1:8080/api/v1/status
```

`/livez` and `/readyz` return empty `200 OK` responses. `/api/v1/status` returns JSON:

```json
{"service":"flag-service","version":"dev","status":"ok","storage":"ok","timestamp":"2026-12-13T12:00:00Z"}
```

The generated [HTTP contract test](go-recipes.md#verify-the-status-response) checks the response keys through the real handler. The embedded app displays a healthy or degraded status with the build version. A failed request or an invalid diagnostic shows `unavailable`.

If liveness succeeds while readiness returns `503`, check [running locally](go-recipes.md#run-the-service-locally). Stop the server with Ctrl+C.

## Base vs full-stack layout

The base scaffold (`sator new demo`) uses only the Go standard library. Build it with `make build && ./bin/demo` — it prints `demo dev (ok)` and exits.

```text
demo/                             Base Go program (stdlib only)
├── cmd/demo/main.go              Minimal entrypoint
├── internal/health/              Pure health report with explicit time
├── internal/contract/            Docsify sidebar and orphan-page gate
├── pkg/demo/                     Public version, commit and sentinel errors
├── scripts/go-test-nonempty.sh   Fails when a filtered test run matches zero tests
└── docs/                         Quickstart, architecture and ADR 0001
```

Adding `--cli --api --storage --web --daemon --omarchy` composes clean, isolated packages without changing the base contract:

```text
atlas/                            All 6 Go capabilities composed
├── cmd/atlas/main.go             Delegates directly to internal/cli
├── internal/
│   ├── cli/                      Grouped Cobra commands, JSON errors and completions
│   ├── api/                      Stdlib net/http server, probes and DTO mapping
│   ├── storage/sqlite/           Isolated SQLite adapter (or postgres, mysql, mariadb)
│   ├── ui/                       //go:embed wrapper serving internal/ui/dist
│   ├── daemon/                   Signal-driven background lifecycle
│   ├── omarchy/                  Embedded QML bar plugin (@APP_BIN@)
│   ├── health/                   Pure domain check + storage Pinger contract
│   └── contract/                 Docs sidebar integrity test
├── web/                          Vite + React + TypeScript SPA with Vitest
├── packaging/systemd/            User systemd unit (atlas.service)
├── pkg/atlas/                    Dependency-free public package
└── .golangci.yml                 23 linters + dynamic depguard import rules
```

## Add capabilities

Combine flags freely when generating:

| Option | What it adds | Where to look |
|---|---|---|
| `--cli` | Grouped Cobra commands (`version`, `doctor`, `completion`, plus `serve`/`daemon` when combined) | `internal/cli/` |
| `--api` | Hardened `net/http` server with `/livez`, `/readyz` and `/api/v1/status` | `internal/api/` |
| `--storage` | Isolated SQL adapter: `sqlite` (default when bare), `postgres`, `mysql`, `mariadb`, or `none` | `internal/storage/<engine>/` and `internal/health/storage.go` |
| `--web` | Vite + React + TypeScript SPA embedded into the Go binary via `//go:embed`. Implies `--api` | `web/` and `internal/ui/` |
| `--daemon` | Graceful background lifecycle and a `systemd` user service unit | `internal/daemon/` and `packaging/systemd/` |
| `--omarchy` | Omarchy desktop bar QML plugin calling `<name> version`. Implies `--cli` | `internal/omarchy/plugin/` |

Storage provides connection pooling, timeouts, nil-safe teardown and readiness pings. You own your schema, queries and migrations. `--web` requires Node.js and npm at build time and produces a single self-contained binary at runtime; `web/package.json` pins exact direct versions (no `^` ranges), and running `make web-install` generates `web/package-lock.json` so committing it lets CI switch to `npm ci` automatically. See [work on the embedded SPA](go-recipes.md#work-on-the-embedded-spa) or compare with the [standalone TypeScript stack](typescript.md).

## Why these opinions?

Sator picks boring, maintainable defaults and enforces their boundaries mechanically:

| Decision | Why Sator chose it | How to swap on Day 2 |
|---|---|---|
| Standard `net/http` (`ServeMux`) | Go 1.22+ method and path-parameter routing handles most APIs with zero framework lock-in and direct `httptest` coverage. | Replace the handler in `internal/api/server.go`; `internal/health` and `internal/storage` stay untouched. |
| Pure-Go `modernc.org/sqlite` | Ships a `CGO_ENABLED=0` static binary with SQLite enabled, serialized to one writer and a 5s busy timeout. | Switch drivers inside `internal/storage/sqlite/` or generate with `--storage postgres` / `mysql` / `mariadb`. |
| Native `pgxpool` & tuned MySQL/MariaDB | Explicit connect timeouts (`5s`), `ParseTime`, bounded pools (`25` open / `5` idle) and redacted health errors. | Tune pool settings in `internal/storage/<engine>/store.go`. |
| Embedded Vite + React (`--web`) | Ships one executable for internal tools and single-node apps without managing separate static hosting. | Delete `internal/ui/` and deploy `web/` independently whenever your UI outgrows the Go binary. |
| 23-linter `.golangci.yml` with `depguard` | Keeps HTTP, Cobra and SQL out of health diagnostics and production build metadata. | Check the [package scopes](go-architecture.md#see-what-the-scaffold-enforces) and [add a rule](go-architecture.md#protect-a-new-package) for each new domain. |
| `scripts/go-test-nonempty.sh` | Go exits `0` when `-run` matches zero tests; the wrapper turns silent non-runs and skips into failures. | Keep for focused test commands in CI and agent instructions. |

## Who starts the process?

When multiple runtime capabilities are enabled, the first matching row owns process startup:

| Selected options | Entry point | How to run |
|---|---|---|
| `--daemon` (with or without `--api`) | `internal/daemon` owns the lifecycle (via `daemon` subcommand when `--cli` is set) | `make run` |
| `--cli --api` | `serve` opens storage, wires HTTP and handles graceful shutdown | `make run` |
| `--api` without `--cli` or `--daemon` | `cmd/<name>` wires the server directly | `make run` |
| `--cli` only | Cobra dispatches commands | `./bin/<name> --help` |
| Base program | `cmd/<name>` prints diagnostics once and exits | `./bin/<name>` |

With `--cli --api --daemon`, `serve` remains available when you want to run HTTP directly without the daemon loop.

## Try a multi-capability preview

```bash
sator new billing-api --module github.com/acme/billing-api \
  --cli --storage postgres --web --dry-run --json
```

Expect `"api"` in `capabilities` because `--web` implies `--api`. Notice `mise.toml` also pins Node.js and npm when `--web` is enabled. After real generation, set `BILLING_API_DSN` before running `make run`.

**Next:** [Go architecture](go-architecture.md) · [Go recipes](go-recipes.md) · [Build your first feature](../guides/first-feature.md)
