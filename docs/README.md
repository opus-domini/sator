# From an empty folder to a running service

Sator creates a working project with tests, dependency boundaries, CI and Markdown guides. You own the generated files and decide how the application evolves.

<nav class="learning-paths" aria-label="Choose a starter">

- [**Go service** Start a CLI and an HTTP API with SQLite.](getting-started/quickstart.md)
- [**TypeScript service** Run an HTTP service on Node.js.](getting-started/typescript.md)
- [**Compare starters** See what each option generates.](application/stacks.md)

</nav>

## Where generation ends

```mermaid
flowchart LR
  accTitle: Independent starters and optional collaboration workflow
  accDescr: Sator writes a project. Teams can run their native tests directly and optionally add the Faber workflow.
  S["sator new"]:::start --> A["Your application<br/>Code · CI · Docs"]:::app
  A --> T["Run native tests"]:::check
  A -. Optional .-> F["faber init<br/>Engineering workflow"]:::start
  classDef start fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef app fill:#302d60,stroke:#a6a1ff,color:#f8fafc
  classDef check fill:#10433f,stroke:#3dd9ae,color:#f8fafc
```

[Install Sator](getting-started/installation.md), then preview a project from your development directory.

```bash
sator new orders --api --storage --dry-run --json
```

Remove `--dry-run` to write the project. Omit `--json` for a human-readable summary. Add `--with-faber` to [adopt the optional workflow](getting-started/installation.md#optional-workflow) after generation.

[Explore application boundaries](application/architecture.md) · [Build and test a feature](guides/first-feature.md)
