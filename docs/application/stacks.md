# Choose a project stack

**Which process serves the request?** [Install Sator](../getting-started/installation.md) and check `sator new --help` for the TypeScript preview flag `--stack`.

| Project | First command | What runs |
|---|---|---|
| [Go HTTP service](../getting-started/quickstart.md) · default stack | `sator new ledger --api` | A Go binary |
| [Go with an embedded UI](scaffolding.md) | `sator new portal --web` | A Go binary serving built React assets |
| [TypeScript HTTP service](../getting-started/typescript.md) · preview | `sator new pulse --stack typescript` | Node.js running `dist/main.js` |

`--web` embeds a browser UI in Go. The standalone Node.js service includes HTTP and accepts no [Go capability flags](scaffolding.md).

## Where does a new rule go?

For a rule such as “an expired flag is off”, name the package after the decision. Keep the clock, database and HTTP server outside it.

| Responsibility | Go | TypeScript |
|---|---|---|
| Add the expiry decision | `internal/flags/` | `src/flags/` |
| Map a request | `internal/api/` with `--api` | `src/http/server.ts` |
| Restrict imports | depguard in `.golangci.yml` | `.oxlintrc.json` |
| Test the rule | `go test ./internal/flags` | `npm test -- 'expiry'` with a matching test |

The starters include a `health` example. [Follow the Go exercise](../guides/first-feature.md) to add `flags` or [trace the TypeScript request](../getting-started/typescript.md#_3-follow-the-readiness-decision) before adding your own domain.

## One rule across stacks

A broken menu link should stop a change. Run `make docs-check` in a disposable starter.

```mermaid
flowchart LR
  accTitle: How each stack catches a broken menu link
  accDescr: Make runs a named Go test in one project and a Node script in the other. Both fail when the sidebar points to a missing page.
  A("make docs-check"):::entry
  G("<b>Go</b><br/>TestDocsSidebar"):::go
  T("<b>TypeScript</b><br/>scripts/docs-check.mjs"):::ts
  X("<b>Fail the build</b><br/>Missing page"):::stop
  A --> G --> X
  A --> T --> X
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef go fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef ts fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

Add `- [Missing](/missing.md)` to `docs/_sidebar.md`. Run the command again and look for the missing page. Remove the line and verify that the check passes again.

## After generation

Run the project's native tests. The generated files belong to your team. For shared engineering practices, opt in to Faber with `sator new orders --api --with-faber` or run `faber init` later.
