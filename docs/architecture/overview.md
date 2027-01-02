# Sator's Go imports

Start at `cmd/sator`. For `sator inspect` and the other Go review commands, follow `cli` to `check` and then `safefs`. For `sator new`, follow `cli` to `scaffold`, which renders the project and writes it through `safefs`. These commands share file access rules. Inspecting an existing module never needs the templates or a generator configuration.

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

Run `make self-check` from the Sator checkout. It builds the current binary and checks the eleven arrows on this page. The Makefile also names each of the eight packages in the binary with `--exact`. Together they account for nineteen claims. If `internal/safefs` or `pkg/sator` gains its first direct module import, the check points to the new line. The test helpers in `internal/contract` and `internal/versions` sit outside the binary.

After a refactor, inspect the code before changing the diagram. For example, `./bin/sator map --from internal/check --json` shows where each dependency first appears. Use `make lint` to check whether it belongs there. If a package moves or a new package joins the binary, update the map and the explicit list in `make self-check` together. Deleting a node from this page alone leaves its selection in place and fails the check.

See [package responsibilities and evidence](../internals/architecture.md#package-map) and [how to select one check](../reference/cli.md#select-one-check).
