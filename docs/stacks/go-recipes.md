# Go infrastructure recipes

Use these recipes in a generated Go project. Each section names the Sator option that supplies its starting point.

[Storage](#add-a-query-without-changing-unrelated-callers) · [HTTP](#add-an-http-endpoint) · [CLI](#add-a-cobra-command) · [Web](#work-on-the-embedded-spa) · [Omarchy](#change-the-omarchy-plugin) · [Fuzzing](#add-a-fuzz-target) · [Run locally](#run-the-service-locally)

## Add a query without changing unrelated callers

1. Write the caller against a focused interface such as `flags.Reader`. Pass `context.Context` first. Keep connection ownership with the code that opened the store.
2. Implement the query in `internal/storage/<engine>/`. Keep SQL, driver types and migrations there. Translate `sql.ErrNoRows` or `pgx.ErrNoRows` into a domain error.
3. Add a compile-time interface assertion such as `var _ flags.Reader = (*Store)(nil)` in the adapter. Never add a feature query to a health test double.
4. Test SQLite queries with `:memory:` or `t.TempDir()`. For networked engines, use a dedicated test database and `<ENV_PREFIX>_TEST_{POSTGRES,MYSQL,MARIADB}_DSN`. Missing credentials leave live integration tests skipped.
5. Wire one store into callers at startup. Test missing records separately from database failures, and keep multi-write transactions inside a single adapter method rather than leaking `*sql.Tx` across packages.

### Storage defaults

| Engine | Default configuration | Test locally |
|---|---|---|
| SQLite | Pure-Go `modernc.org/sqlite`, 1 max open connection and `PRAGMA busy_timeout = 5000` to serialize writes. Enable WAL and `PRAGMA foreign_keys = ON` explicitly if needed. | `:memory:` or `t.TempDir()` |
| PostgreSQL | Native `pgxpool` with a 5-second default connect timeout (`ParseConfig`) | Set `FLAG_SERVICE_TEST_POSTGRES_DSN` |
| MySQL or MariaDB | Separate adapters with `ParseTime = true`, 5-second dial timeout, 25 max open / 5 idle connections and 30-minute lifetime | Set `FLAG_SERVICE_TEST_MYSQL_DSN` or `FLAG_SERVICE_TEST_MARIADB_DSN` |

These environment variable names assume a project named `flag-service`. For any other project, uppercase its name and replace hyphens with underscores.

## Transport and integration recipes

### Add an HTTP endpoint

With `--api`, keep wire types in `internal/api` so internal structs can change without breaking public JSON.

1. Define request and response types in `dto.go` or a resource file. Map domain values explicitly with a helper such as `toFlagResponse`.
2. Register `s.mux.HandleFunc("GET /api/v1/flags/{id}", s.handleGetFlag)` in `Server.routes()`. Pass `r.Context()` into the domain evaluator, map `flags.ErrNotFound` to `404` and keep driver errors private.
3. Test `srv.Handler()` in `server_test.go` using `httptest.NewRequestWithContext` and `httptest.NewRecorder`. Assert both status and body for success, malformed input and storage failure. Close every response body you open.

### Verify the status response

A change from `json:"version"` to `json:"release"` still compiles and leaves the import graph untouched. To spot it, exercise the handler and read the keys a client expects. Decoding into the server's own response type would let a producer and its test agree on the wrong key.

Run this in a generated HTTP service.

```bash
scripts/go-test-nonempty.sh TestServerHealthEndpoints -count=1 -run '^TestServerHealthEndpoints$' ./internal/api
```

In a scratch copy, rename just that tag in `internal/api/dto.go` and run the test again. It should fail on `status version`. Restore it, try the same with `timestamp` and expect `status timestamp`. Restore the original and verify the test passes. The timestamp uses RFC 3339 in UTC at second precision.

With storage, run the generated failure case as well. It checks the same core fields on a 503 and verifies that connection details stay private.

```bash
scripts/go-test-nonempty.sh TestServerHealthDegradedOnStorageError -count=1 -run '^TestServerHealthDegradedOnStorageError$' ./internal/api
```

With `--web`, run `make test-web`. Vitest mounts the actual React component and supplies responses through `fetch`. A valid 503 diagnostic shows `degraded`. A missing core field, malformed body, inconsistent HTTP status or failed request shows `unavailable`. Run `make build-web` to type-check and bundle the app.

In an existing project, start with one field the UI depends on. Assert the literal key at the HTTP boundary and exercise the rendered result when it is absent. Keep these tests in the application so they run independently of Sator.

### Add a Cobra command

With `--cli`, create a `*cobra.Command` in `internal/cli/<cmd>.go` and register it with `addGrouped(root, groupCore, ...)` in `newRoot()`. Without HTTP or a daemon, declare `groupCore = "core"` alongside `groupSetup` and add `&cobra.Group{ID: groupCore, Title: "CORE COMMANDS"}` via `root.AddGroup(...)`.

| Contract | Implementation | Verify via `execute(ctx, &out, &errBuf, args)` |
|---|---|---|
| Arguments | Use `noArgs` or `exactArgs(n)`. Wrap usage errors with `buildinfo.ErrUsage`. | Expect `0` on success, `1` on operational failure and `64` on bad usage. |
| Output | Use `writeJSON` with `cmd.OutOrStdout()`. Return errors to `execute` for the JSON envelope. | With `--json`, parse stdout and assert empty stderr. |

Keep subcommands non-interactive. Direct writes to `os.Stdout` or calls to `os.Exit` bypass `internal/cli/cli_test.go`.

### Work on the embedded SPA

With `--web`, both `make run` and `make build` compile the SPA before Go embeds it. For live edits, open the URL printed by Vite.

```mermaid
flowchart LR
  accTitle: Live development and the built binary
  accDescr: During development Vite serves web source and proxies API and health requests to the running Go service. A build replaces the distribution files before Go embeds them in the executable.
  V("<b>make dev-web</b><br/>Vite · Live reload"):::input --> P("Proxy requests<br/>/api · /livez · /readyz"):::step --> G("<b>make run</b><br/>Go · 127.0.0.1:8080"):::result
  B("<b>make build</b><br/>Runs make build-web"):::input --> D("Vite rewrites<br/>internal/ui/dist"):::step --> E("<b>Go binary</b><br/>Embedded SPA at /"):::result
  classDef input fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef step fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef result fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

- **Develop:** Run `make run` and `make dev-web` in separate terminals. Edit `web/src/`. `web/vite.config.ts` proxies `/api`, `/livez` and `/readyz` to `127.0.0.1:8080`.
- **Test:** Add Vitest cases in `web/src/*.test.tsx` and run `make test-web`.
- **Ship** with `make build` and exercise the single compiled binary. Commit `web/package-lock.json` after the first install so subsequent builds use `npm ci`.
- **Clean** with `make clean`. Git tracks only `internal/ui/dist/.gitkeep` in the output directory so Go can still compile on a fresh checkout. Vite restores the placeholder from `web/public/.gitkeep` on each build.

### Change the Omarchy plugin

With `--omarchy`, edit `manifest.json`, `Service.qml` and `BarWidget.qml` under `internal/omarchy/plugin/`. Assert every embedded file in `internal/omarchy/embed_test.go`.

Keep the `@APP_BIN@` placeholder in QML. When installing locally, `make install-omarchy` builds and installs the binary, stamps its absolute path and triggers `omarchy-shell shell rescanPlugins`.

### Add a fuzz target

Sator generates a `make fuzz` target ready for Go native fuzzers. Once you add a parser such as `flags.ParseFlagKey`, add a `Fuzz*` target in its external test package:

```go
func FuzzParseFlagKey(f *testing.F) {
	f.Add("checkout-v2")
	f.Add("")
	f.Add("../invalid")

	f.Fuzz(func(t *testing.T, raw string) {
		key, err := flags.ParseFlagKey(raw)
		if err != nil {
			return
		}
		if key == "" {
			t.Fatalf("ParseFlagKey(%q) returned empty key without error", raw)
		}
	})
}
```

Seeds added with `f.Add` replay on every `make test` and `make ci-fast`. Explore new inputs with `make fuzz FUZZ_TIME=30s`. Commit crash inputs saved under `testdata/fuzz/<FuzzName>/` as permanent regression tests.

The generated Go coverage floor is `65%` across packages outside `cmd/`. Inspect uncovered branches with `make coverage-html`. See [prove checks fail](../guides/verification.md) for focused test filters.

## Run the service locally

`make run` is generated when `--api`, `--web` or `--daemon` is enabled and runs in the foreground. The first matching row applies:

| Capabilities | Subcommand | Listen address | Database (with `--storage`) |
|---|---|---|---|
| `--cli` with `--daemon` | `daemon` | `--addr` flag (with `--api`) | `--db` flag (SQLite) or `--dsn` flag |
| `--cli` with `--api` | `serve` | `--addr` flag | `--db` flag (SQLite) or `--dsn` flag |
| `--daemon` without `--cli` | None | Fixed `127.0.0.1:8080` (with `--api`) | Fixed `<name>.db` (SQLite) or `$<ENV_PREFIX>_DSN` |
| `--api` without `--cli` or `--daemon` | None | `$<ENV_PREFIX>_ADDR` | `$<ENV_PREFIX>_DB` (SQLite) or `$<ENV_PREFIX>_DSN` |

The default address is `127.0.0.1:8080`. Verify readiness with `curl -i http://127.0.0.1:8080/readyz` (see [startup and readiness](go-architecture.md#follow-startup-and-readiness)).

- **SQLite ignore rules:** When SQLite is combined with `--api`, `--web` or `--daemon`, the generated `.gitignore` ignores `<name>.db` and its sidecar files (`-wal`, `-shm`, `-journal`) at the repository root. If you generate SQLite without an HTTP server or daemon, or store the file under another path, add the ignore rule yourself. Use `--db :memory:` with `--cli` for an ephemeral database.
- **Networked engines:** Default DSN comes from `<ENV_PREFIX>_DSN` (for example `BILLING_API_DSN`). Startup fails fast if the DSN is empty.
- **Custom arguments:** Invoke the binary or `go run` directly, such as `go run ./cmd/flag-service serve --addr 127.0.0.1:9090`.

**Next:** [TypeScript service (preview)](typescript.md) · [Day-2 ownership and escape hatches](../guides/day-two.md)
