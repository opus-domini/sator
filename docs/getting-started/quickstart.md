# Your first project

Preview a repository plan without touching disk, generate a runnable Go HTTP service with SQLite, and prove its native checks pass in under a minute.

## 1. Preview without writing

Run `--dry-run` from the parent directory where you keep projects. Previews work even before you install Faber.

```console
$ sator new orders --api --storage --dry-run
Planned (dry-run) orders (go)
  Module:       example.com/orders
  Target:       /home/you/orders
  Language:     en
  Capabilities: base, api, storage:sqlite
  Sator files:  29
  Workflow:     faber init

Next steps:
  Re-run without --dry-run to write files and initialize Faber
```

Add `--json` to inspect every planned path and normalized field before committing:

```bash
sator new orders --api --storage --dry-run --json
```

```json
{
  "workflow": "faber",
  "faber_ready": true,
  "target_dir": "/path/to/orders",
  "dry_run": true,
  "project": {
    "stack": "go",
    "name": "orders",
    "module": "example.com/orders",
    "api": true,
    "storage": "sqlite",
    "git_init": true
  },
  "capabilities": ["api", "storage:sqlite"],
  "files": [
    ".editorconfig",
    ".github/workflows/ci.yml",
    ".golangci.yml",
    "AGENTS.md",
    "Makefile",
    "cmd/orders/main.go",
    "internal/api/server.go",
    "internal/health/health.go",
    "internal/storage/sqlite/store.go",
    "scripts/go-test-nonempty.sh"
  ]
}
```

If `faber` is missing or outdated on `PATH`, `--dry-run --json` still exits `0`, sets `"faber_ready": false`, and populates `"faber_hint"` (text mode prints a `Hint:` line). **Removing `--dry-run` writes files**—even with `--json`—and requires Faber on `PATH`. Sator refuses any target directory that already holds `.faber.json`, with or without `--force`, so an existing project is never regenerated in place.

## 2. Choose interactive or flag-driven generation

- **Interactive wizard:** Run `sator new` with no arguments in a terminal. Sator prompts on `stderr`, validates answers, shows a summary before writing, and prints the result on `stdout`.
- **Direct flags:** Supply a lowercase kebab-case project name (such as `orders` or `billing-api`) to skip prompts automatically.

| What you want to run | Command | Result |
|---|---|---|
| Base Go binary | `sator new demo` | Prints health and version, then exits |
| Go CLI | `sator new ledger --cli` | Grouped Cobra commands and shell completions |
| Go HTTP + SQL | `sator new orders --api --storage` | Stdlib `net/http` probes + SQLite (`postgres`, `mysql`, `mariadb` also supported) |
| Go + React UI | `sator new portal --web` | Single Go binary embedding a Vite + React + TypeScript SPA |
| Node.js service (preview) | `sator new pulse --stack typescript` | Standalone TypeScript HTTP server with zero runtime npm dependencies |

Use `--web` for a React frontend served by Go; use `--stack typescript` for a standalone Node.js backend (which already includes HTTP and rejects Go-only flags). For `--daemon`, `--omarchy`, and bilingual `--docs-lang`/`--specs-lang` flags, see [Go scaffolds and options](../stacks/go.md) and the [CLI and JSON reference](../reference/cli.md).

## 3. Generate, verify, and run

Have [Sator and Faber](installation.md), Git, Go, `golangci-lint`, Make, Bash, and `curl` ready (Go's `-race` tests on Linux require a C compiler; if you use `mise`, inspect the generated `mise.toml` and run `mise install`).

```bash
sator new orders --api --storage
cd orders
make tidy
make ci-fast
```

`make tidy` resolves Go modules. `make ci-fast` verifies formatting, `go vet`, 23 linters including `depguard` import boundaries, race-detected shuffled tests with coverage, `docs-check`, and compiles `bin/orders`.

Start the service locally with `make run` (binds `127.0.0.1:8080` and creates the ignored `orders.db` file), then probe it from a second terminal:

```bash
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:8080/api/v1/status
```

Expect empty `200 OK` responses from `/livez` and `/readyz`, and `200 OK` JSON from `/api/v1/status` containing `"status":"ok"` and `"storage":"ok"`. Stop the server with `Ctrl+C`.

## Prefer TypeScript?

With Node.js and npm installed (matching the Node.js version pinned in the generated `mise.toml`), generate and verify a standalone TypeScript service in four commands:

```bash
sator new pulse --stack typescript
cd pulse
npm ci
make ci-full
```

`make ci-full` runs type checking, Oxlint import checks, source tests, docs navigation checks, compiles `dist/main.js`, and tests the live compiled process on a free loopback port. Start it with `npm start` and curl `http://127.0.0.1:8080/api/v1/status`.

**Next:** [Go scaffolds and options](../stacks/go.md) · [TypeScript service (preview)](../stacks/typescript.md) · [Build your first feature](../guides/first-feature.md)
