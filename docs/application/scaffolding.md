# Scaffolding a Go application

Looking for Node.js? [Compare the starters](stacks.md) or [run the TypeScript service](../getting-started/typescript.md).

**Who opens the database?** In the [HTTP quickstart](../getting-started/quickstart.md), `serve` opens SQLite and closes it on shutdown. The readiness check only needs permission to ping it.

```bash
sator new flag-service \
  --cli --api --storage \
  --dry-run
```

[Files and dependencies](#layers-and-capabilities) · [Import rules](#enforced-boundaries-depguard) · [First rule](architecture.md)

## Layers and Composition Roots

Here `make run` starts **serve**. Adding `--daemon` keeps `serve` available but changes `make run` to start **daemon**. On that path, `internal/daemon` opens and closes the store for the same HTTP handler.

<div class="mermaid-pair">

```mermaid
flowchart TB
  accTitle: 1. Start the service
  accDescr: In the CLI and HTTP starter, serve opens and closes storage. With the optional daemon command, internal/daemon owns that work instead. Both paths start the same HTTP server.
  CMD(["cmd/&lt;name&gt;"]):::entry --> CLI("<b>internal/cli</b><br/>Select a command"):::action
  CLI --> S("<b>serve</b><br/>CLI opens DB"):::action
  CLI --> D("<b>daemon (optional)</b><br/>Daemon opens DB"):::action
  S --> API("<b>internal/api</b><br/>Start HTTP server"):::core
  D --> API
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

```mermaid
flowchart TB
  accTitle: 2. Check the running service
  accDescr: Liveness returns 200 without calling storage. Readiness checks the configured database and returns 200 on success or 503 on failure.
  LIVE(["GET /livez"]):::entry --> UP("<b>200</b><br/>Process up"):::core
  READY(["GET /readyz"]):::entry --> P{{"Storage ping"}}:::gate
  P -->|Pass| OK("<b>200</b><br/>Take traffic"):::core
  P -->|Fail| ERR("<b>503</b><br/>Pause traffic"):::stop
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

</div>

The startup code owns the connection lifetime. Keeping `Close` out of `health.Pinger` means a request can check a shared connection without being able to close it. The cost is a little wiring in each startup path.

### HTTP probes

| GET | Question | Healthy | Database ping fails |
|---|---|---|---|
| `/livez` | Is the HTTP server responding? | `200` | `200`, no database call |
| `/readyz` | Can it take traffic? | `200` | `503` until the next successful ping |
| `/api/v1/status` | What failed? | `200` with JSON | `503` with `"status":"degraded"` and `"storage":"error"` |

Both probes return empty bodies. Without storage, readiness succeeds as soon as the server responds. With storage, readiness and diagnostics each give the ping up to 500 ms. Startup opens the store before serving HTTP.

A database outage should pause new traffic without restarting a responsive process. [Simulate an outage and recovery](../guides/verification.md#break-the-response-while-keeping-the-status).

## Decide what to generate

Choose a process first. Add storage when state has to survive a restart.

| What will run? | Where to look |
|---|---|
| CLI with HTTP | `cmd/<name>` delegates to `internal/cli`. The `serve` command starts the server. |
| Background service | `--daemon` adds `internal/daemon` and a user unit. Without `--cli`, `cmd/<name>` starts the daemon directly. |
| HTTP without CLI or daemon | `cmd/<name>` opens any configured store and starts `internal/api`. |
| No CLI, daemon or HTTP | `cmd/<name>` reports health and version. Networked stores need a configured DSN for the probe. |

See [addresses and DSNs](infrastructure.md#run-the-service-locally). The generated `docs/architecture/overview.md` shows the imports for your selection. Flag expiry belongs in [a separate package](architecture.md#organize-by-the-decision) once you add that feature.

## Layers and Capabilities

Preview the exact file list for your flags with `sator new demo --dry-run --json`. After generation your team owns every file.

For `flag-service`, `<name>` is `flag-service` and `<pkg>` is `flagservice`. The base has no third-party Go dependencies.

| Flag | Files added | Generated paths | Requirements and dependencies |
|---|---|---|---|
| *(base)* | 23 | `cmd/<name>/main.go`, `pkg/<pkg>/{version, version_test}.go`, `internal/health/{health, health_test}.go`, `docs/` (Markdown guides and ADR 0001), `go.mod`, `mise.toml`, `.golangci.yml`, `Makefile`, `.github/workflows/ci.yml`, `AGENTS.md`, `README.md`, `LICENSE`, `.editorconfig`, `.gitignore`, and the native test guards | Go `1.27.5`, `golangci-lint` `2.15.0`, and `govulncheck` `1.10.0`. |
| `--cli` | +6 | `internal/cli/{cli, help, version, doctor, completion, cli_test}.go` | `github.com/spf13/cobra v1.10.2` |
| `--api` | +3 | `internal/api/{dto, server, server_test}.go` | Standard library (`net/http`) |
| `--storage [engine]` | +3 | `internal/health/storage.go` (probe) + `internal/storage/<engine>/{store, store_test}.go` (`sqlite` default when value omitted, `postgres`, `mysql`, `mariadb`) | `sqlite`: `modernc.org/sqlite v1.63.0`; `postgres`: `github.com/jackc/pgx/v5 v5.11.0`; `mysql`/`mariadb`: `github.com/go-sql-driver/mysql v1.9.3` |
| `--web` | +11 (+14 total if `--api` omitted) | `internal/ui/{embed.go, dist/index.html}`, `web/{package.json, tsconfig.json, vite.config.ts, vitest.config.ts, index.html, .gitignore, src/{main.tsx, App.tsx, App.test.tsx}}` | Auto-enables `--api`. Pins Node `26.14.0` + npm `12.2.3` in `mise.toml` (and Node `26.14.0` in `ci.yml`); React `19.2`, Vite `7`, Vitest `4`, TypeScript `5.9` in `web/package.json`. |
| `--daemon` | +3 | `internal/daemon/{daemon, daemon_test}.go`, `packaging/systemd/<name>.service` | No extra Go dependencies |
| `--omarchy` | +5 (+11 total if `--cli` omitted) | `internal/omarchy/{embed, embed_test}.go`, `internal/omarchy/plugin/{manifest.json, Service.qml, BarWidget.qml}` | Auto-enables `--cli`. No extra Go dependencies. |

`--web` needs HTTP to serve the embedded bundle. `--omarchy` needs the CLI because the bar plugin invokes `version`.

**Generated CI.** Pull requests and pushes to `main` run `make ci-fast` and retain coverage for seven days. On `main` the second job runs `make vuln` after the first passes. Actions use read-only contents access, no persisted checkout credentials and mutable major tags. Pin full SHAs if required by your team.

## Enforced Boundaries (depguard)

Run `make lint` to check the imports. Startup code can import a storage adapter to open it. Only the adapter may import the driver in production code.

| Generated rule | What it rejects |
|---|---|
| `pkg-no-internal` | `pkg/<pkg>` importing any project `internal` package |
| `health-boundary` | Diagnostics importing CLI, HTTP, storage, daemon, UI, Omarchy, `net/http` or Cobra. Also blocks `database/sql` when storage is absent. |
| `<engine>-adapter-boundary` with storage | `database/sql` or the driver outside `internal/storage/<engine>` in non-test files |

The starter enables 23 linters. Its entry point may wire the application directly, so Sator’s own `cmd-layer` rule would be too restrictive. [Try a forbidden import](architecture.md#protect-a-new-package) to prove a rule works.

## Design Choices and Rationales

### Private diagnostics and public metadata

`pkg/<pkg>` exposes version, commit and shared errors. `internal/health` builds a report with an explicit time. CLI `doctor` checks health without opening a database. HTTP adds the storage probe when configured.

### Stdlib `net/http` and Isolated DTOs

`http.ServeMux` handles method and path routing. An explicit response mapping in `internal/api/dto.go` keeps private details out of JSON at the cost of a small mapper. Test `Handler()` with `httptest` and shutdown with a real listener. The header timeout and shutdown window are each five seconds.

### Pure-Go Storage Engines and `CGO_ENABLED=0`

`make build` uses `CGO_ENABLED=0` and `-trimpath`. Race tests on Linux still need cgo and a C compiler. Each store must implement `health.Pinger`.

| Engine | Starter choice | Test locally |
|---|---|---|
| SQLite | One connection and a five-second busy timeout serialize writes. Review WAL and foreign keys before relying on them. | `:memory:` or a temporary file |
| PostgreSQL | Native `pgxpool` with a five-second default connection timeout | Set `FLAG_SERVICE_TEST_POSTGRES_DSN` for a live ping |
| MySQL or MariaDB | Separate adapters, `ParseTime`, five-second dial timeout, 25 open / 5 idle connections and a 30-minute lifetime | Set `FLAG_SERVICE_TEST_MYSQL_DSN` or `FLAG_SERVICE_TEST_MARIADB_DSN` |

The test variable prefix is the uppercased project name with hyphens replaced by underscores.

### Zero-TUI Agent-First CLI

Cobra groups help and writes to injectable streams. The generated CLI uses exit codes `0`, `1` and `64`. With `--json`, errors go to stdout without a hint. Only `doctor` returns JSON on success. Previews and ANSI styling belong to Sator itself.

### Embedded `web/` SPA via `internal/ui`

`make build-web` replaces the placeholder in `internal/ui/dist`. The placeholder lets Go tests compile before npm runs. `make build` refreshes the bundle, and `make ci-fast` also runs Vitest. You deploy one binary. Client-side history routes need extra handling.

### Embedded Omarchy Plugin and Systemd Daemon

`make install-omarchy` installs the binary and copies the QML plugin from source, substituting the installed path for `@APP_BIN@`. An embed test checks the assets. The application runs separately from the plugin.

The user unit in `packaging/systemd/` starts the daemon. It handles `SIGINT` and `SIGTERM`. Only a daemon built with `--storage` exposes `daemon.Config.Store`. Tests can inject a `health.Pinger` there to avoid live services.

### Pinned Toolchain with `mise.toml`

Keep the Go pin, tooling and CI versions aligned whenever you update a generated project.

## Generated Testing Baseline

Go tests run with `-race -shuffle=on`. Start with the test closest to the behavior you changed.

| Starter test file | Verified boundary |
|---|---|
| `pkg/<pkg>/version_test.go` *(base)* | Unstamped `Version()` falls back to a non-empty default (`dev`) |
| `internal/health/health_test.go` *(base)* | Deterministic `health.Check` with injected `time.Time` and default fallbacks. With storage, check absent, successful and canceled probes |
| `internal/contract/docs_test.go` *(base)* | `TestDocsSidebar`, confined via `os.OpenRoot`: no broken link in `docs/_sidebar.md` or a linked directory index, and no orphan `.md` page (body links and anchors are not checked) |
| `internal/cli/cli_test.go` (`--cli`) | In-memory `bytes.Buffer` tests for `version`, grouped `--help`, `doctor --json`, exit `64`, and `cliErrorEnvelope` |
| `internal/api/server_test.go` (`--api`) | Liveness isolation, readiness failure and recovery, safe diagnostic JSON, graceful shutdown over TCP |
| `internal/storage/<engine>/store_test.go` (`--storage`) | SQLite `:memory:` + `t.TempDir()` + empty DSN rejection; Postgres/MySQL/MariaDB `ParseConfig`, canceled-context `Open`, nil-safety, and optional `*_TEST_*_DSN` live ping |
| `internal/daemon/daemon_test.go` (`--daemon`) | Context cancellation and clean shutdown (`:memory:` for SQLite; `stubStore{}` for networked engines) |
| `web/src/App.test.tsx` (`--web`) | Vitest suite wired into `make test-web` and `make ci-fast` |
| `internal/omarchy/embed_test.go` (`--omarchy`) | Verifies `manifest.json`, `Service.qml`, and `BarWidget.qml` are embedded and non-empty |

The 65% coverage floor applies across packages and excludes `cmd/`. A well-tested package can hide gaps in another. Keep behavior out of `main` and test the failure path. Add a native fuzz target before expecting `make fuzz` to exercise inputs.
