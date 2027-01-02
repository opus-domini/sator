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
| `internal/check` | Offline import map previews, review of explicit claims, bounded reads via `safefs`, local Go parsing and structured evidence |
| `internal/scaffold` | Target readiness checks, refusal of targets that already use Faber (`ErrTargetAdopted`), cross-stack `--force` guard, confined batch write, optional Git init and Faber handoff |
| `internal/templates` | Embedded Go and TypeScript templates (`[[ ]]` delimiters, `missingkey=error`, `go/format.Source`, deterministic sort) |
| `internal/spec` | Pure configuration defaults, Go/TS naming and module validation, Go version floors and BCP-47 normalization |
| `internal/safefs` | Confined filesystem I/O using `os.OpenRoot`, ancestor/leaf symlink rejection and atomic temp-file rename |
| `internal/contract` | Repository-wide Docsify sidebar, link, anchor, test-citation and claims-table verification |
| `internal/versions` | Offline version-pin inventory, cross-file copy checks, prose pin hygiene and `THIRD_PARTY_NOTICES` verification |

See [Sator's Go imports](../architecture/overview.md) to trace the commands through these packages. The repository's `make self-check` builds Sator and checks the complete sets of direct module imports for all eight packages linked into the CLI. Keep the selection in the Makefile in sync with the production packages when the layout changes.

Strict allowlist `depguard` rules (`list-mode: strict`) in `.golangci.yml` enforce these boundaries on every `make lint`, with one explicit allowlist per package so any unapproved new import fails immediately.

## Safety and rendering guarantees

- **Confined writes (`internal/safefs`):** Every generated file is written through an `os.Root` handle anchored at the target directory. Before writing, `RejectAncestorSymlinks` walks every path component with `root.Lstat`, `WriteFileAtomic` rejects leaf symlinks and directories, creates a `crypto/rand`-suffixed temporary file with `O_CREATE|O_EXCL`, sets explicit permissions and swaps via `root.Rename`. See [ADR 0003](adr/0003-confined-filesystem-writes.md).
- **Safe template rendering (`internal/templates`):** Templates use `[[ ]]` delimiters so GitHub Actions `${{ }}` expressions never collide with Go templates, enable `Option("missingkey=error")` so undefined fields fail immediately, sort outputs deterministically, escape Go and JSON strings with dedicated helpers and format every generated `.go` file through `go/format.Source`.
- **Module paths** — Before the Faber probe, compare the selected starter’s production imports with its rendered Go packages. Reject an external dependency that would be mistaken for a local package. See [ADR 0007](adr/0007-classify-starter-imports.md).
- **AST-verified diagrams:** Every generated Go project includes `docs/architecture/overview.md` with a Mermaid dependency graph. A contract test renders all `2^6 = 64` Go capability combinations, parses every generated non-test `.go` file with `go/parser.ParseFile(..., ImportsOnly)` and asserts 1-to-1 equality between the real Go imports and the rendered Mermaid edges.
- **Mutation-tested starters:** Sator does not merely assert that templates compile. Golden tests inject compiling illegal imports (confirming `depguard` rejects each with the exact rule ID), mutate health handlers seven ways (confirming generated tests catch liveness/readiness/redaction regressions) and run generated TypeScript checks under `env -i` with no `sator` or `faber` binary on `PATH`.

## Review after handoff

The [inspect command](../reference/cli.md#sator-inspect) uses one snapshot of the production declarations. It counts each import pair once and intersects those pairs with resolved solid arrows. The page check can assess the same claim several times. Only the intersection measures how many distinct imports appear. An incomplete page withholds that count.

The [review command](../reference/cli.md#sator-review) inventories each selected module once, compares the declared pairs and evaluates a page against that inventory. An invalid source aborts the comparison. An incomplete diagram leaves the source changes available but prevents classification of findings. [ADR 0009](adr/0009-review-go-module-pairs.md) explains why callers provide directories.

For each added import the comparison looks for a path in the base. For removals it searches the head. It groups changes by source to reuse a breadth-first walk of the opposite tree. Each indirect result keeps just the distance and first hop. An unscanned endpoint prevents a conclusion about reachability.

The [map command](../reference/cli.md#sator-map) reads selected packages directly. It assembles a full proposal before printing it, so a missing file or exhausted budget cannot produce a partial diagram. It shares the module reader, import evidence and literal legends with the checker.

The [check command](../reference/cli.md#sator-check) goes from the CLI to `internal/check` without passing through scaffold, templates or generation defaults. It reads the module's own declarations and keeps gaps separate from contradictions. A stale import arrow can be reported even if another package could not be read. The independent generator test still requires complete graph equality. [ADR 0005](adr/0005-inspect-live-go-claims.md) describes the boundary and its trade-offs.

`why` follows the same inventory forward from an importer. `impact` works backward from a target. A breadth-first search visits each reachable package once in lexical neighbor order. One import per reached package is enough to reconstruct a shortest path even when several paths converge.

The [affected command](../reference/cli.md#sator-affected) compares module-relative paths and SHA-256 digests of the bytes passed to the Go parser. The digests stay in memory. Each tree starts a reverse walk from every changed package present in that tree. The first visit records a nearest changed target and the first import toward it. Keeping the walks separate prevents paths that combine imports from different revisions.

## Claims and their proofs

Every claim this documentation makes about Sator's mechanics is backed by a Go test or fuzzer that fails if the invariant breaks.

| Claim | Proof |
|---|---|
| Two stable trees expose import changes, withdrawn claims and incomplete evidence even at equal counts | `TestReviewSources`, `TestReviewBoundaries` and `TestReviewClaims` (`internal/check`) |
| Review reports inherited issues without failing the change and returns one JSON report on regressions | `TestReviewCommand` (`internal/cli`) |
| Import paths and reverse distances retain physical evidence across cycles, ties and missing endpoints | `TestWhy`, `TestImpact` and `TestPathBoundaries` (`internal/check`) |
| Both path queries distinguish an empty answer from invalid usage and unavailable source | `TestPathCommands` (`internal/cli`) |
| A comparison identifies production edits, keeps the nearest unchanged importers across trees and refuses unreliable inputs | `TestAffectedFiles`, `TestAffectedPaths` and `TestAffectedBoundaries` (`internal/check`) |
| Changed files and importers have separate lists, safe file display and advisory exit codes | `TestAffectedCommand` (`internal/cli`) |
| Failed module opens preserve the filesystem cause | `TestOpenModuleErrors` (`internal/check`) |
| Go inspections quote the selected directory once in text and JSON errors | `TestInspectionDirectoryErrors` (`internal/cli`) |
| All 64 Go capability combinations generate Mermaid diagrams matching real `go/parser` imports | `TestRenderProjectArchitectureOverviewAllCombinations` (`internal/templates`) |
| A starter's printed exact command covers every non-test source, and a dashed wiring line cannot hide a missing adapter arrow | `TestCheckGeneratedProjects` and `TestStarterAdapterArrow` (`internal/cli`) |
| The reviewer checks all solid arrows across the bilingual starter matrix and works without tools after handoff | `TestCheckGeneratedProjects` and `TestCheckAfterHandoff` (`internal/cli`) |
| Previewed sources and physical import locations agree with a subsequent exact review | `TestImportMap` (`internal/check`) |
| Larger maps change direction without changing import evidence | `TestImportMapLayout` (`internal/check`) |
| A named import page has independent evidence, locations and module boundaries | `TestImportPage` and `TestPageBoundaries` (`internal/check`) |
| Both commands carry the selected page and reject repeated or unsafe arguments | `TestPageCommand` and `TestPageSelection` (`internal/cli`) |
| An exact selection catches undocumented direct dependencies even for a previously isolated package | `TestExactImports` (`internal/check`) |
| The CLI can verify a copied preview offline and report omitted imports | `TestMapCommand` and `TestCheckExact` (`internal/cli`) |
| A test-only import cannot support a production claim and gaps preserve independent findings | `TestStaleImports` and `TestIndependentEvidence` (`internal/check`) |
| An exact Go pin below the module minimum is a finding. A newer release passes and floating selectors stay unassessed | `TestGoToolchain`, `TestToolchainInputs` and `TestToolchainMinimum` (`internal/check`) |
| Reviewers can distinguish skipped, contradicted and incomplete checks in the same report | `TestCheckToolchainCoverage` and `TestCheckMixedResults` (`internal/cli`) |
| Discovery counts distinct declared pairs shown on one page and preserves the inventory on page errors | `TestInspect` and `TestInspectBoundaries` (`internal/check`) |
| Inspection suggests real package names and distinguishes observations from failed queries | `TestInspectCommand` (`internal/cli`) |
| A direct change carries evidence from the opposite tree even if the diagram is incomplete | `TestReviewRoutes` (`internal/check`) |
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
| Go module paths must leave the selected starter's external production imports outside its namespace | `TestRenderProjectModuleCollisions` (`internal/templates`) |
| A module collision stops preview and generation before writes and suggests a replacement | `TestCLIModuleCollision` (`internal/cli`) |
| Project names, modules, Go version floors, storage engines and BCP-47 tags are validated and fuzzed | `TestProjectConfigValidationErrors`, `TestProjectConfigStorageEngines`, `TestLanguageNormalizationValidationAndPTBRHelpers` and `FuzzValidate` (`internal/spec`) |
| `--web` enables `--api` and `--omarchy` enables `--cli` automatically | `TestProjectConfigNormalizeWebEnablesAPI` (`internal/spec`) |
| CLI exit codes (`0`, `1`, `64`), `--json` error envelopes, stack restrictions and arg normalization hold | `TestCLIUsageExitCodesAndCompletion`, `TestCLIAgentJSONContractDryRunErrorsAndEnvSafety`, `TestStackSelection` and `FuzzNormalizeArgs` (`internal/cli`) |
| Documented CLI outputs, JSON contracts and `depguard` failure snippets match the real binary | `TestDocumentedWorkflow` (`internal/cli`) |
| Sator's own docs sidebar, links, anchors, cited tests and this table match the repository | `TestDocsSidebar` and `TestDocsReferences` (`internal/contract`) |
| Every pinned toolchain, CI action and starter version is listed once, stays in sync across copies and is never hardcoded in living prose | `TestEveryWrittenVersionIsListed`, `TestCopiesOfAVersionAgree` and `TestDocsNameNoPinnedVersion` (`internal/versions`) |
| `THIRD_PARTY_NOTICES` matches every Go module linked into the `sator` binary | `TestNoticesCoverWhatTheBinaryLinks` (`internal/versions`) |

The [pull request summary](../guides/day-two.md#use-the-json-report-in-a-pull-request) runs outside the inspection engine. `.github/scripts/review-imports.sh` verifies both merge parents and checks out the target and merge in temporary directories with private Git indexes. This keeps tracked sources even when `export-ignore` excludes them from archives.

The helper runs `review` and `affected` against those copies. It uses `jq` to check the candidate groups against the module, package counts and import changes. Only bounded selectors, fixed labels and counts reach the summary. A failed second query leaves the primary result visible with a warning. A failed primary comparison produces only an unavailable notice. The pull request supplies the binary, so reviewers still need independent checks. `make test-pr-review` tests this integration on disposable merges and runs as part of `make ci-full`.

In addition to Go tests, `make ci-full` exercises the installer checksum and tamper checks in `scripts/test-install.sh`. The generated projects run under `env -i` in `scripts/test-generated.sh`, including Go, embedded web and TypeScript verification, `faber adr check 0001`, `faber docs init`, `faber docs check` and negative controls.

The [feature guide](../guides/first-feature.md) supplies the new import arrows for `examples/flag-service/run.sh`. That lesson exercises a reversed import and a missing diagram alongside the deadline, JSON key and `flags-boundary` mutations. The TypeScript lesson in `examples/pulse-service/run.sh` tests the expiry boundary and Oxlint domain rule.

**Next:** [Releasing and verification](releasing.md) · [Architecture decisions](adr/)
