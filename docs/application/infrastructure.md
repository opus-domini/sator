# Infrastructure recipes

These recipes use Go. The [TypeScript service](../getting-started/typescript.md) has its own process entry point, import rules and Make targets.

Choose the smallest boundary for the change. Start with [the rule and its caller](architecture.md), then add only the adapters you need. Use troubleshooting for build and runtime failures.

[Storage](#add-a-query-without-changing-unrelated-callers) · [HTTP](#add-an-http-endpoint) · [CLI](#add-a-cobra-command) · [Web](#work-on-the-embedded-spa) · [Omarchy](#change-the-omarchy-plugin) · [Fuzzing](#add-a-fuzz-target) · [Run locally](#run-the-service-locally)

## Add a query without changing unrelated callers

1. Write the caller against a focused interface such as `flags.Reader`. Pass `context.Context` first. Keep the lifetime of the connection with the code that opened it.
2. Implement the query in `internal/storage/<engine>/`. Keep SQL, driver types and migration logic there. Translate `sql.ErrNoRows` or `pgx.ErrNoRows` into a meaningful domain error.
3. Add a compile-time check such as `var _ flags.Reader = (*Store)(nil)` in the adapter. Never add a flag query to a health double.
4. Test the query on SQLite with `:memory:` or `t.TempDir()`. For networked engines use a dedicated test database and the corresponding `<ENV_PREFIX>_TEST_{POSTGRES,MYSQL,MARIADB}_DSN`. Missing credentials leave that integration unverified.
5. Wire one store into the callers in the composition code. Test missing records separately from database failures. For changes spanning two writes, [decide who owns the transaction](evolution.md#keep-a-transaction-inside-one-adapter).

## Transport and integration recipes

### Add an HTTP endpoint

With `--api`, keep the wire format in `internal/api`. A flag record can change without changing the public response.

1. Define request and response types in `dto.go` or a resource file. Map domain results explicitly with a function such as `toFlagResponse`.
2. Register `s.mux.HandleFunc("GET /api/v1/flags/{id}", s.handleGetFlag)` in `Server.routes()`. Pass `r.Context()` into the evaluator. Map `flags.ErrNotFound` to `404` and keep driver details private.
3. Exercise `srv.Handler()` in `server_test.go` with `httptest.NewRequestWithContext` and `httptest.NewRecorder`. Check the body and status for success, malformed input and storage failure. Close any response bodies you open.

### Add a Cobra command

With `--cli`, build a `*cobra.Command` in `internal/cli/<cmd>.go` and register it with `addGrouped(root, groupCore, ...)` in `newRoot()`. For a starter without HTTP, first declare `groupCore = "core"` alongside `groupSetup` and add `&cobra.Group{ID: groupCore, Title: "CORE COMMANDS"}` to `root.AddGroup(...)`.

| Contract | Implementation | Check through `execute(ctx, &out, &errBuf, args)` |
|---|---|---|
| Arguments | Use `noArgs` or `exactArgs(n)`. Wrap usage errors with `buildinfo.ErrUsage`. | Expect success `0`, operational failure `1` and bad usage `64`. |
| Output | Use `writeJSON` with `cmd.OutOrStdout()`. Return errors to `execute` for the JSON envelope. | With `--json`, parse stdout and require empty stderr. |

Keep subcommands non-interactive. Direct writes to process streams or calls to `os.Exit` bypass the tests in `internal/cli/cli_test.go`.

### Work on the embedded SPA

**Why is the old page still there?** With `--web`, `make run` embeds the last files on disk. For live changes, open the URL printed by Vite.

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

- **Develop.** Start `make run` and `make dev-web` in separate terminals. Edit `web/src/`. The proxy in `web/vite.config.ts` forwards `/api`, `/livez` and `/readyz` to the default Go address.
- **Test.** Add Vitest cases in `web/src/*.test.tsx` and run `make test-web`.
- **Ship.** Run `make build` and try the compiled binary. Vite empties the tracked output directory on each build. To refresh `make run`, use `make build-web` and restart the service.

### Change the Omarchy plugin

With `--omarchy`, edit `manifest.json`, `Service.qml` and `BarWidget.qml` in `internal/omarchy/plugin/`. Check each embedded file in `internal/omarchy/embed_test.go`.

Keep `@APP_BIN@` in QML. When ready to install locally, `make install-omarchy` builds and installs the executable, stamps the configured path and runs `omarchy-shell shell rescanPlugins`.

### Add a fuzz target

The starter includes `make fuzz` and no fuzz functions. Once you have a parser such as `flags.ParseFlagKey`, add a target in its external test package. This example requires every accepted key to be nonempty.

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

Seed edge cases with `f.Add`. They replay in `make test` and `make ci-fast`. Search for new cases with `make fuzz FUZZ_TIME=30s`. If Go finds a failure, fix the bug and keep the input from `testdata/fuzz/<FuzzName>/` as a regression test.

Use real boundaries such as `httptest`, SQLite `:memory:`, `t.TempDir()` and `bytes.Buffer`. A test without assertions can raise coverage past the starter’s 65% floor and still earn a `MAJOR` finding in review.

## Verification Loop in Practice

Use these commands during daily feature work in a generated repository:

```bash
# 1. Run one focused test without silent zero-test false positives
./scripts/go-test-nonempty.sh TestCheckHealth -count=1 -run '^TestCheckHealth$' ./internal/health

# 2. Fast inner loop (-short -race -shuffle=on)
make test-short

# 3. Exercise native Fuzz* targets on demand (default FUZZ_TIME=15s)
make fuzz FUZZ_TIME=30s

# 4. Inspect uncovered branches locally (.work/tmp/coverage.html, prints file:// URL)
make coverage-html

# 5. Format, tidy, and run the exact Pull Request CI gate locally
make fix && make ci-fast
```

Make targets · Audit rules

### Run the Service Locally

`make run` exists only with `--api`, `--web`, or `--daemon`. It runs `go run ./cmd/<name>` plus the subcommand below and blocks in the foreground; `<name>` is the project name, `--web` implies `--api`, and `--omarchy` implies `--cli`. The first matching row applies:

| Capabilities | Subcommand | Listen address | Database (with `--storage`) |
|---|---|---|---|
| `--cli` with `--daemon` | `daemon` | `--addr` flag (with `--api`) | `--db` flag (SQLite) or `--dsn` flag |
| `--cli` with `--api` | `serve` | `--addr` flag | `--db` flag (SQLite) or `--dsn` flag |
| `--daemon` without `--cli` | None | Fixed (with `--api`) | Fixed `<name>.db` (SQLite) or `$<ENV_PREFIX>_DSN` |
| `--api` without `--cli` or `--daemon` | None | `$<ENV_PREFIX>_ADDR` | `$<ENV_PREFIX>_DB` (SQLite) or `$<ENV_PREFIX>_DSN` |

The address defaults to `127.0.0.1:8080`, the SQLite path to `<name>.db`, and `--dsn` to `$<ENV_PREFIX>_DSN`.

- **Check readiness.** With `--api`, run `curl -i http://127.0.0.1:8080/readyz`. For a `503`, inspect `/api/v1/status`. [See how the probes differ](scaffolding.md#http-probes).
- **SQLite file:** `<name>.db` is relative to the working directory, so `make run` creates it in the repository root. The generated `.gitignore` ignores `/<name>.db` and its `-journal`, `-wal`, and `-shm` sidecar files, but not a different path you pass with `--db` or `<ENV_PREFIX>_DB`. For throwaway sessions, use `:memory:`: with `--cli`, run the subcommand directly with `--db :memory:`; without `--cli` or `--daemon`, set `<ENV_PREFIX>_DB=:memory:` before `make run`.
- **Networked engines:** set the DSN before `make run`, for example `BILLING_API_DSN='postgres://user:pass@127.0.0.1:5432/billing' make run` for a project named `billing-api`. Without it, the process exits with `postgres dsn must not be empty` (or the `mysql`/`mariadb` equivalent).
- **Flags:** `make run` passes no arguments; to change `--addr`, `--db`, or `--dsn`, run the subcommand directly, for example `go run ./cmd/<name> serve --addr 127.0.0.1:9090`.
