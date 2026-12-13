# Application architecture

**A flag expires at noon. What should the CLI and HTTP return at exactly noon?** Both should say it is off. Give that decision to the domain and let each caller translate the answer.

| Design question | Guideline |
|---|---|
| Where does the rule live? | Keep it with the business concept and its tests. |
| What do callers supply? | Pass data such as the current time. Keep HTTP, SQL and process setup at the edges. |
| How do we protect that boundary? | Try a forbidden import and check that the build rejects it. |

[Compare the starter layouts](stacks.md#where-does-a-new-rule-go) · [Trace a TypeScript request](../getting-started/typescript.md#_3-follow-the-readiness-decision)

## Organize by the decision

**Go example** · The [flag service](../guides/first-feature.md) adds one rule to the [HTTP starter](scaffolding.md). Run `make example` in a Sator checkout to follow along.

```text
internal/
  flags/           decides whether a flag is active
  api/             translates HTTP requests and responses
  cli/             parses arguments, prints results, wires the service
  storage/sqlite/  understands rows, SQL and driver errors
```

Passing `now` into `Active` lets the test cover that instant directly.

```go
type Flag struct {
    Enabled   bool
    ExpiresAt *time.Time
}

func (f Flag) Active(now time.Time) bool {
    return f.Enabled && (f.ExpiresAt == nil || now.Before(*f.ExpiresAt))
}
```

`now.Before` excludes equality. [Change the comparison and run `TestExpiry`](../guides/first-feature.md) to see the exact deadline fail. A disabled flag stays off. Without an expiry, the enabled state decides. These cases need no clock, server or database.

## Draw two different arrows

**Who imports whom?** Follow the solid arrows to the packages Go needs at compile time. The CLI wires the HTTP handler to a SQLite store. All three packages import `flags`.

**Who calls whom?** Read the sequence from top to bottom. During a lookup, `Evaluate` calls `Find` through the supplied `Reader`. The adapter returns a `Flag`. The evaluator checks whether it is active. For the `always` fixture in the [example service](../guides/first-feature.md), it returns `true`.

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

Changing the SQL driver affects the adapter. Changing the expiry policy affects `flags`. The interface between them lets you test each change on its own.

The code that **needs a lookup** can declare its contract in `internal/flags`.

```go
type Reader interface {
    Find(ctx context.Context, key string) (Flag, error)
}
```

One concrete connection can satisfy several small interfaces. The HTTP health endpoint needs a ping. The flag evaluator needs a lookup. The caller that opens a connection owns its lifetime. Adding a query should leave the health double alone.

Start with a function if you already have the record in memory. Introduce `Reader` only when a caller needs to fetch one. Translate a missing row into a meaningful error in the adapter. Leave HTTP status codes, JSON and CLI exit codes at the edges.

## Protect a new package

A new directory does not inherit another package's lint rules. Add a rule under `linters.settings.depguard.rules` using your module path. For this example, a rule like this catches a dependency on the adapter even if no SQL driver is imported directly.

```yaml
flags-boundary:
  files:
    - "**/internal/flags/**"
  deny:
    - pkg: example.com/flag-service/internal/storage
      desc: the caller supplies a flags.Reader
    - pkg: example.com/flag-service/internal/api
      desc: HTTP belongs at the edge
    - pkg: example.com/flag-service/internal/cli
      desc: the CLI calls flags
    - pkg: net/http
      desc: keep HTTP out of flag decisions
    - pkg: github.com/spf13/cobra
      desc: keep command parsing at the edge
    - pkg: database/sql
      desc: the adapter translates rows
```

In a disposable copy, introduce a valid use of `http.MethodGet` in `flags`. Run `make lint` and look for **the file, import and specific rule**. A compilation error from an import cycle would tell you nothing about this check. Remove the violation and rerun the gate.

## When the shape should differ

- A CLI that transforms a local string may need only one function and a focused test.
- An existing project may group its packages under `internal/domain/`. Protect the actual paths and keep working.
- When a second domain appears, [review the direction of change](evolution.md) before introducing a coordinator.
