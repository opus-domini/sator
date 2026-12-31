# Sator's Go imports

Start at `cmd/sator`. For `sator map` and `sator check`, follow `cli` to `check` and then `safefs`. For `sator new`, follow `cli` to `scaffold`, which renders the project and writes it through `safefs`. All three commands share file access rules. Inspecting an existing module never needs the templates or a generator configuration.

```mermaid
flowchart TB
  accTitle: Go imports
  accDescr: The entrypoint imports cli. Inspection uses check and safefs. Generation uses scaffold, templates, spec and safefs. The public package is a leaf.
  CMD(["cmd/sator"]):::entry
  CLI("cli"):::entry
  CHECK("check"):::action
  SCAFFOLD("scaffold"):::action
  TEMPLATE("templates"):::action
  SAFEFS("safefs"):::core
  SPEC("spec"):::core
  PKG("pkg"):::data

  CMD --> CLI
  CLI --> CHECK
  CLI --> SCAFFOLD
  CLI --> SPEC
  CLI --> PKG
  CHECK --> SAFEFS
  SCAFFOLD --> SAFEFS
  SCAFFOLD --> TEMPLATE
  SCAFFOLD --> SPEC
  TEMPLATE --> SPEC
  SPEC --> PKG

  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

`pkg` stands for `pkg/sator`. Other packages below `cmd/sator` live under `internal/`. Solid arrows represent direct Go package imports.

## Review a change

From the Sator checkout, run `make self-check`. It builds the current binary and runs `./bin/sator check --only go.direct-import` on this page, alongside the Faber checks. Losing the diagram fails that review even if the toolchain pin still matches.

If a refactor removes an import, check whether its arrow should move or disappear. When adding a dependency, run `make lint` to check the allowlists and decide what the map should show. The default review validates the arrows you draw. Run `./bin/sator check --exact internal/check` to detect an omitted import from `internal/check` as well.

See [package responsibilities and evidence](../internals/architecture.md#package-map) and [how to select one check](../reference/cli.md#select-one-check).
