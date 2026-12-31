# Go architecture

**Who closes the database?** The code that opens it. In the [Go quickstart](go.md#create-and-run-in-60-seconds), `serve` owns the connection. It passes the HTTP server a `health.Pinger` with one method, `Ping(context.Context) error`. A request can check the connection without being able to close it.

## Follow startup and readiness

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

[Changing the flags](go.md#who-starts-the-process) can move startup to `main` or `internal/daemon`. The HTTP handler keeps the same narrow contract. Each startup path owns wiring and closing the store.

| GET | Healthy | Storage ping fails |
|---|---|---|
| `/livez` | `200` | `200`, no database call |
| `/readyz` | `200` | `503` until the next successful ping |
| `/api/v1/status` | `200` with JSON | `503` with `"status":"degraded"` and `"storage":"error"` |

Both probes return empty bodies. The HTTP server sets `ReadHeaderTimeout: 5s`, shuts down gracefully within `5s`, and allows `500ms` per storage ping. `health.Report.WithStorage` redacts raw driver errors so connection strings and credentials never reach `/api/v1/status`. Without storage, the server is ready as soon as it responds. See [prove checks fail](../guides/verification.md).

## See what the scaffold enforces

| Choice | Why it matters | Where to verify |
|---|---|---|
| Public build metadata | Callers can read the version without pulling in the application | `public-metadata` restricts production imports. `pkg-no-internal` also covers tests and subpackages. |
| Private health report with explicit time | Tests control the clock and substitute a pinger | `health-boundary` keeps transports and adapters out of `internal/health` |
| Standard `net/http` with explicit DTO mapping | Internal fields can change independently of public JSON | `internal/api/dto.go` and handler tests with `httptest` |
| Isolated storage driver | Queries and driver errors stay in the adapter | Engine-specific `depguard` rule restricts SQL and driver imports outside `internal/storage/` |

Run `make lint` for each Go build configuration you support. The rules apply to files in the active build, including files with the `// Code generated … DO NOT EDIT.` header. The starter sets `linters.exclusions.generated: disable` to keep those imports visible to `depguard`. Other linters can also report issues in generated files. Fix the generator or limit any exception to the specific linter and path.

In the public metadata package, production files can use the linter's `$gostd` set except for the `net/http` and `database/sql` trees. Imports from the module's `cmd/`, `internal/` and `pkg/` trees are blocked. External tests can import the metadata package itself.

The pinned linter recognizes standard packages by prefix. If you use a dotless module name like `netbox`, the `net` prefix can let an import such as `netbox/shared` through. Review new local trees outside the three protected ones and extend the rule when needed.

## Extend the design with a feature

The [first feature guide](../guides/first-feature.md) adds `internal/flags` to a generated service so a feature flag can expire without knowing about SQLite or HTTP.

Start with `Flag.Active(now)` for a record in memory. When the rule needs a lookup, let the caller declare the narrow operation it needs:

```go
type Reader interface {
    Find(ctx context.Context, key string) (Flag, error)
}
```

**Imports** show who depends on the contract. **Calls** show which implementation runs during a lookup. SQLite imports `flags` to return a `Flag`. During a request, `flags.Evaluate` calls the supplied SQLite reader.

<div class="mermaid-pair">

```mermaid
flowchart TB
  accTitle: Go imports
  accDescr: The CLI imports the API, SQLite and flags. Both the API and SQLite depend on flags. The flags package imports neither of them.
  CLI("<b>cli</b><br/>Wire the service"):::entry
  API("api"):::action
  SQL("storage/sqlite"):::data
  F("<b>flags</b><br/>Flag · Reader · Evaluate"):::core
  CLI --> API
  CLI --> F
  CLI --> SQL
  API --> F
  SQL --> F
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

```mermaid
sequenceDiagram
  accTitle: One lookup
  accDescr: The HTTP handler calls Evaluate. The evaluator asks the SQLite store to find a flag through Reader and returns the decision to the handler.
  participant A as Handler
  participant F as flags
  participant S as SQLite
  A->>F: Evaluate
  F->>S: Find
  S-->>F: Flag
  F-->>A: true
```

</div>

Changing the driver affects only the adapter. Changing the deadline affects only `flags`. One store satisfies both `flags.Reader` and `health.Pinger`, so adding a query leaves health tests untouched.

## Protect a new package

Add this rule under `linters.settings.depguard.rules` in `.golangci.yml`. Replace `example.com/flag-service` with your module path. Use both entries for each package tree. The trailing `$` selects the package itself. The slash selects its children. For example, `internal/cli/child` is forbidden and `internal/client` remains available.

```yaml
flags-boundary:
  files:
    - "**/internal/flags/**"
  deny:
    - pkg: example.com/flag-service/internal/storage$
      desc: the caller supplies a flags.Reader
    - pkg: example.com/flag-service/internal/storage/
      desc: the caller supplies a flags.Reader
    - pkg: example.com/flag-service/internal/api$
      desc: HTTP belongs at the edge
    - pkg: example.com/flag-service/internal/api/
      desc: HTTP belongs at the edge
    - pkg: example.com/flag-service/internal/cli$
      desc: the CLI calls flags
    - pkg: example.com/flag-service/internal/cli/
      desc: the CLI calls flags
    - pkg: net/http$
      desc: keep HTTP out of flag decisions
    - pkg: net/http/
      desc: keep HTTP out of flag decisions
    - pkg: github.com/spf13/cobra$
      desc: keep command parsing at the edge
    - pkg: github.com/spf13/cobra/
      desc: keep command parsing at the edge
    - pkg: database/sql$
      desc: the adapter translates rows
    - pkg: database/sql/
      desc: the adapter translates rows
```

In a disposable copy, reference `http.MethodGet` inside `internal/flags`. Run `make lint` and confirm `depguard` names the file, forbidden import and `flags-boundary`. A Go compiler import-cycle error proves something different. Remove the violation and re-run `make lint`.

**Next:** [Go recipes](go-recipes.md) · [Build your first feature](../guides/first-feature.md) · [Day-2 ownership](../guides/day-two.md)
