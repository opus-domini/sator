# Build a Go service

Start `flag-service` with HTTP and SQLite, then check whether it can take traffic. [Install Sator](installation.md) first.

## 1. Create the project

Start in a directory where you keep projects. Have Git, Make, Bash and curl ready. **Linux race tests need cgo and a C compiler.** The next step uses mise or the same tools installed manually.

```bash
sator new flag-service --cli --api --storage
cd flag-service
```

The three flags add a command line, HTTP and SQLite. To inspect the paths before creating anything, append `--dry-run --json` to the first command.

## 2. Build and check the project

Review `mise.toml`. With mise activated, run `mise install`. Without mise, install the pinned versions of Go, golangci-lint and govulncheck manually. If mise is installed but inactive, prefix the following commands with `mise exec --`.

```bash
make tidy
make ci-fast
```

Look for `bin/flag-service` after the build. The native tests and linter check the generated code.

## 3. Make the first request

Start the service with `make run`. It listens on loopback and creates the ignored file `flag-service.db`. In another terminal, run

```bash
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:8080/api/v1/status
```

Both probes return `200` with an empty body. The third request shows `"status":"ok"` and `"storage":"ok"` in JSON.

If `/livez` returns `200` and `/readyz` returns `503`, the server is responding but SQLite failed its check. Inspect `/api/v1/status` and the [local settings](../application/infrastructure.md#run-the-service-locally). Stop the server with Ctrl+C.

**[Build your first feature](../guides/first-feature.md)** to test a flag at its exact expiry time. Run `make example` in a **Sator checkout**. It creates a separate application and leaves this project untouched.

For your own project, review the files and follow your Git policy for the baseline commit. [Trace startup](../application/scaffolding.md) or [prove a check works](../guides/verification.md).

## Customize your next project

For a smaller start, use `sator new my-tool` or explore `sator new --interactive`. Run each example from the parent directory. One chooses a PostgreSQL adapter and an embedded web UI. The other sets English documentation and Brazilian Portuguese specifications.

```bash
sator new billing-api --module github.com/acme/billing-api --cli --storage postgres --web
sator new orders-api --api --docs-lang en --specs-lang pt-BR
```

With `--web`, provision Node and npm and run `make build-web` before the first Go build.
