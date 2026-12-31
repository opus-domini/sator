# How Sator works

Sator is a static Go binary with both starter stacks embedded via `go:embed`. It validates configuration in a pure domain package, renders every file in memory before touching disk, writes files atomically inside a confined `os.Root`, and delegates workflow setup to `faber init`.

```mermaid
sequenceDiagram
  accTitle: What sator new does, in order
  accDescr: CLI resolves flags and defaults, then spec normalizes and validates the config. Scaffold checks target readiness, renders all templates in memory and probes Faber. A dry run returns the plan and faber_ready status without touching disk. A real run writes files atomically through safefs, initializes Git when requested and runs faber init.
  participant C as cli
  participant S as spec
  participant T as templates
  participant F as scaffold + safefs
  participant B as faber
  C->>S: Normalize & validate
  C->>F: Generate(cfg, opts)
  F->>T: Render in memory
  F->>B: Probe version --json
  alt --dry-run
    F-->>C: Plan + files + faber_ready
  else Real write (Faber ready)
    F->>F: os.Root + atomic rename
    F->>F: Optional git init
    F->>B: faber init (langs)
    F-->>C: Result + NextSteps
  end
```

## Package map

| Location | Responsibility |
|---|---|
| `cmd/sator` | Thin entrypoint; delegates directly to `internal/cli.Execute(ctx)` |
| `pkg/sator` | Public version, commit and `ErrUsage` sentinel error; never imports `internal/` |
| `internal/cli` | Cobra commands, flag parsing, TTY wizard, human/JSON formatting and exit codes (`0`, `1`, `64`) |
| `internal/check` | Offline review of explicit claims, bounded reads via `safefs`, local Go parsing and structured evidence |
| `internal/scaffold` | Target readiness checks, refusal of targets that already use Faber (`ErrTargetAdopted`), cross-stack `--force` guard, confined batch write, optional Git init and Faber handoff |
| `internal/templates` | Embedded Go and TypeScript templates (`[[ ]]` delimiters, `missingkey=error`, `go/format.Source`, deterministic sort) |
| `internal/spec` | Pure configuration defaults, Go/TS naming and module validation, Go version floors and BCP-47 normalization |
| `internal/safefs` | Confined filesystem I/O using `os.OpenRoot`, ancestor/leaf symlink rejection and atomic temp-file rename |
| `internal/contract` | Repository-wide Docsify sidebar, link, anchor, test-citation and claims-table verification |
| `internal/versions` | Offline version-pin inventory, cross-file copy checks, prose pin hygiene and `THIRD_PARTY_NOTICES` verification |

```mermaid
flowchart TB
  accTitle: Imports point down
  accDescr: The entrypoint delegates to cli. Generation uses scaffold and templates. Inspection uses check and reads through safefs without calling the generator.
  subgraph ENTRY["Entry"]
    direction LR
    CMD("<b>cmd/sator</b><br/>main"):::entry --> CLI("<b>internal/cli</b><br/>Commands, wizard, JSON"):::entry
  end
  subgraph ORCH["Orchestration"]
    direction LR
    SCF("<b>internal/scaffold</b><br/>Target checks, Git, Faber"):::action --> TPL("<b>internal/templates</b><br/>Embedded Go & TS starters"):::action
    CHK("<b>internal/check</b><br/>Read-only review"):::action
  end
  subgraph DOMAIN["Domain & I/O"]
    direction LR
    SPC("<b>internal/spec</b><br/>Defaults & validation"):::core ~~~ SFS("<b>internal/safefs</b><br/>os.Root & atomic writes"):::core
  end
  subgraph PUBLIC["Contract"]
    PKG("<b>pkg/sator</b><br/>Version & ErrUsage"):::data
  end
  ENTRY --> ORCH --> DOMAIN --> PUBLIC
  class ENTRY,ORCH,DOMAIN,PUBLIC group
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
  classDef group fill:none,stroke:#64748b,stroke-width:1px,stroke-dasharray:4 4
```

Strict allowlist `depguard` rules (`list-mode: strict`) in `.golangci.yml` enforce these boundaries on every `make lint`, with one explicit allowlist per package so any unapproved new import fails immediately.

## Safety and rendering guarantees

- **Confined writes (`internal/safefs`):** Every generated file is written through an `os.Root` handle anchored at the target directory. Before writing, `RejectAncestorSymlinks` walks every path component with `root.Lstat`, `WriteFileAtomic` rejects leaf symlinks and directories, creates a `crypto/rand`-suffixed temporary file with `O_CREATE|O_EXCL`, sets explicit permissions and swaps via `root.Rename`. See [ADR 0003](adr/0003-confined-filesystem-writes.md).
- **Safe template rendering (`internal/templates`):** Templates use `[[ ]]` delimiters so GitHub Actions `${{ }}` expressions never collide with Go templates, enable `Option("missingkey=error")` so undefined fields fail immediately, sort outputs deterministically, escape Go and JSON strings with dedicated helpers and format every generated `.go` file through `go/format.Source`.
- **AST-verified diagrams:** Every generated Go project includes `docs/architecture/overview.md` with a Mermaid dependency graph. A contract test renders all `2^6 = 64` Go capability combinations, parses every generated non-test `.go` file with `go/parser.ParseFile(..., ImportsOnly)` and asserts 1-to-1 equality between the real Go imports and the rendered Mermaid edges.
- **Mutation-tested starters:** Sator does not merely assert that templates compile. Golden tests inject compiling illegal imports (confirming `depguard` rejects each with the exact rule ID), mutate health handlers seven ways (confirming generated tests catch liveness/readiness/redaction regressions) and run generated TypeScript checks under `env -i` with no `sator` or `faber` binary on `PATH`.

## Review after handoff

The [check command](../reference/cli.md#sator-check) goes from the CLI to `internal/check` without passing through scaffold, templates or generation defaults. It reads the module's own declarations and keeps gaps separate from contradictions. A stale import arrow can be reported even if another package could not be read. The independent generator test still requires complete graph equality. [ADR 0005](adr/0005-inspect-live-go-claims.md) describes the boundary and its trade-offs.

## Claims and their proofs

Every claim this documentation makes about Sator's mechanics is backed by a Go test or fuzzer that fails if the invariant breaks.

| Claim | Proof |
|---|---|
| All 64 Go capability combinations generate Mermaid diagrams matching real `go/parser` imports | `TestRenderProjectArchitectureOverviewAllCombinations` (`internal/templates`) |
| The reviewer checks all solid arrows across the bilingual starter matrix and works without tools after handoff | `TestCheckGeneratedProjects` and `TestCheckAfterHandoff` (`internal/cli`) |
| A test-only import cannot support a production claim and gaps preserve independent findings | `TestStaleImports` and `TestIndependentEvidence` (`internal/check`) |
| An exact Go pin below the module minimum is a finding. A newer release passes and floating selectors stay unassessed | `TestGoToolchain`, `TestToolchainInputs` and `TestToolchainMinimum` (`internal/check`) |
| Reviewers can distinguish skipped, contradicted and incomplete checks in the same report | `TestCheckToolchainCoverage` and `TestCheckMixedResults` (`internal/cli`) |
| A selected review requires evidence from that check, rejects ambiguous selectors and completes both IDs | `TestCheckOnly`, `TestCheckOnlyUsage` and `TestCheckOnlyCompletion` (`internal/cli`) |
| Unsafe, oversized and ambiguous inputs cannot earn a clean diagram review | `TestMissingAndUnsafeInput`, `TestSourceBudget` and `TestDiagramSelection` (`internal/check`) |
| Generated Go profiles across all 4 SQL engines and full capabilities compile, test and pass `golangci-lint` | `TestGoldenGeneratedProjectsCompileTestAndLint` (`internal/scaffold`) |
| Compiling illegal imports in `internal/health`, `internal/api` and `pkg/` fail the exact generated `depguard` rule | `TestGoldenImportBoundaries` (`internal/scaffold`) |
| Seven mutations to `/livez`, `/readyz` and `/api/v1/status` (including DB error leaks) are caught by generated tests | `TestGoldenHealthContract` (`internal/scaffold`) |
| Renamed, skipped or failing sidebar tests are rejected by `scripts/go-test-nonempty.sh` | `TestGoldenDocsGate` (`internal/scaffold`) |
| Rendered file order is deterministic and special characters in descriptions are safely escaped | `TestRenderProjectDeterministicOrder` and `TestRenderProjectEscapesSpecialDescription` (`internal/templates`) |
| SQLite `.gitignore` rules are emitted only when SQLite is paired with HTTP or a daemon | `TestRenderProjectGitignoreSQLiteFiles` (`internal/templates`) |
| Starter templates never bundle Faber-managed skills or `.faber.json` | `TestStarterWorkflowOwnership` (`internal/templates`) |
| Confined writes reject ancestor and leaf symlinks and write atomically via `os.Root` | `TestSymlinkAndDirectoryDefenses`, `TestWriteFileAtomicAndReadRegularNoSymlink` and `FuzzCleanRel` (`internal/safefs`) |
| `--dry-run` writes nothing to disk and non-empty targets fail without `--force` | `TestGenerateDryRunDoesNotWriteDisk` and `TestGenerateRefusesNonEmptyDirectoryWithoutForce` (`internal/scaffold`) |
| `--force` restores executable bits and blocks symlink targets | `TestGenerateForceRestoresExecutableBitAndBlocksSymlink` (`internal/scaffold`) |
| A directory that already uses Faber is refused before any write, with or without `--force` | `TestGenerateRefusesAdoptedTarget` (`internal/scaffold`) |
| Real generation runs `faber init` and reports an actionable retry command on initialization failure | `TestFaberInEveryProject` and `TestFaberInitializationFailure` (`internal/scaffold`) |
| Project names, modules, Go version floors, storage engines and BCP-47 tags are validated and fuzzed | `TestProjectConfigValidationErrors`, `TestProjectConfigStorageEngines`, `TestLanguageNormalizationValidationAndPTBRHelpers` and `FuzzValidate` (`internal/spec`) |
| `--web` enables `--api` and `--omarchy` enables `--cli` automatically | `TestProjectConfigNormalizeWebEnablesAPI` (`internal/spec`) |
| CLI exit codes (`0`, `1`, `64`), `--json` error envelopes, stack restrictions and arg normalization hold | `TestCLIUsageExitCodesAndCompletion`, `TestCLIAgentJSONContractDryRunErrorsAndEnvSafety`, `TestStackSelection` and `FuzzNormalizeArgs` (`internal/cli`) |
| Documented CLI outputs, JSON contracts and `depguard` failure snippets match the real binary | `TestDocumentedWorkflow` (`internal/cli`) |
| Sator's own docs sidebar, links, anchors, cited tests and this table match the repository | `TestDocsSidebar` and `TestDocsReferences` (`internal/contract`) |
| Every pinned toolchain, CI action and starter version is listed once, stays in sync across copies and is never hardcoded in living prose | `TestEveryWrittenVersionIsListed`, `TestCopiesOfAVersionAgree` and `TestDocsNameNoPinnedVersion` (`internal/versions`) |
| `THIRD_PARTY_NOTICES` matches every Go module linked into the `sator` binary | `TestNoticesCoverWhatTheBinaryLinks` (`internal/versions`) |

In addition to Go tests, `make ci-full` executes `scripts/test-install.sh` (installer checksum and tamper protection), `scripts/test-generated.sh` (clean `env -i` Go, embedded web and TypeScript verification plus `faber adr check 0001`, `faber docs init`, `faber docs check` and 7 negative controls), `examples/flag-service/run.sh` (the `flags-boundary` YAML rule and 3 Go mutations) and `examples/pulse-service/run.sh` (the TypeScript expiry boundary and Oxlint domain rule mutations).

**Next:** [Releasing and verification](releasing.md) · [Architecture decisions](adr/)
