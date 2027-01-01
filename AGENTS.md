# Repository Guidelines: sator

`sator` is a Go CLI that generates opinionated Go projects and standalone TypeScript services once. It can also inspect explicit claims in an existing Go module. The team owns every application file. Faber manages the shared engineering workflow in every generated project.

## Language & Conventions

- **Code, comments, CLI, Makefile, commits:** `en`
- **Living documentation (`docs/`):** `en`
- **Specs (`specs/`):** `en`
- **Generated application files (`internal/templates/assets/`):** keep code, CLI copy, Makefile targets and commits in English; localize generated `docs/` and `AGENTS.md` according to the selected `--docs-lang` / `--specs-lang` (`pt-BR` and `pt` supported).
- **Canonical Faber skills (`.agents/skills/`):** single-source English instructions; keep Faber-managed files outside `internal/templates/assets/`.

## Architecture & Enforced Boundaries

Strict allowlist `depguard` rules (`list-mode: strict`) in `.golangci.yml` enforce the package boundaries below on every `make lint` with one explicit allowlist per package. Any new cross-package dependency fails `make lint` until added explicitly to `.golangci.yml`.

- `cmd/sator/`: minimal entrypoint; delegates directly to `internal/cli.Execute(ctx)`. Never imports `internal/spec`, `internal/safefs`, `internal/templates`, `internal/scaffold` or `cobra`.
- `pkg/sator/`: public contract (version, commit, `ErrUsage`). **Never imports `internal/`.**
- `internal/safefs/`: confined file I/O using `os.OpenRoot`, ancestor/leaf symlink rejection and atomic temp-file rename. **Stdlib leaf package.**
- `internal/spec/`: pure domain config, defaults, naming/module/Go-version/storage/BCP-47 validation. **Leaf package** (never imports `cli`, `safefs`, `templates`, `scaffold` or `cobra`).
- `internal/templates/`: embedded Go and TypeScript starter templates (`[[ ]]` delimiters, `missingkey=error`, `go/format.Source`, 64-combo AST-vs-Mermaid verification). Never imports `cli`, `scaffold` or `cobra`.
- `internal/scaffold/`: target readiness, refusal of a target that already uses Faber, cross-stack `--force` refusal, confined writes, optional `git init` and Faber compatibility probe / `faber init` handoff. Never imports `cli` or `cobra`.
- `internal/check/`: offline, bounded inspection of a Go module. Uses `safefs` and parses local declarations. Never writes files, runs commands, fetches modules or imports generation packages.
- `internal/cli/`: Cobra command tree, persistent `--json`, TTY wizard on stderr, human/JSON formatting and exit codes (`0`, `1`, `64`).
- `internal/contract/`: repository-wide Docsify `docs/_sidebar.md` integrity (`TestDocsSidebar`) and link/anchor/test-citation/claims-table verification (`TestDocsReferences`).
- `internal/versions/`: offline inventory of every pinned toolchain, CI action and starter version (`TestEveryWrittenVersionIsListed`, `TestCopiesOfAVersionAgree`, `TestDocsNameNoPinnedVersion`) plus `THIRD_PARTY_NOTICES` verification (`TestNoticesCoverWhatTheBinaryLinks`). No product package imports it.

## Primary Commands (Single Interface)

Always use `Makefile` targets so local checks match CI identically:

- `make docs-serve`: serve Docsify documentation locally on loopback (`127.0.0.1:3000`) `[blocking]`.
- `make test-portal`: verify rendered Mermaid diagrams, ADR catalog and comparison matrix in a browser with `agent-browser`.
- `make build`: build the binary into `bin/sator`.
- `make test`: run Go tests with `-race -shuffle=on`.
- `make test-short`: run fast Go tests (`-short -race -shuffle=on`).
- `make test-coverage`: run tests with the minimum coverage gate (`COVERAGE_MIN=75`, profile at `.work/tmp/coverage.out`).
- `make coverage-html`: generate HTML coverage report at `.work/tmp/coverage.html`.
- `make fuzz`: run all native Go `Fuzz*` targets (`FUZZ_TIME=15s` per target).
- `make fix`: run `fmt` (`golangci-lint fmt`) and `tidy`.
- `make lint`: run `golangci-lint run` (including strict allowlist `depguard` boundaries).
- `make install-golangci-lint` / `make install-govulncheck` / `make install-agent-browser`: install the exact linter, vulnerability scanner and browser-test driver versions pinned in `Makefile`.
- `make skills-link`: link canonical `.agents/skills/*` into `.claude/skills/` for Claude Code.
- `make docs-check`: run `TestDocsSidebar`, `TestDocsReferences`, `TestDocumentedWorkflow` and `TestDocsNameNoPinnedVersion` via `scripts/go-test-nonempty.sh`.
- `make self-check`: verify Faber, documentation navigation and the complete direct imports of the eight packages in the binary with `bin/sator check --exact`. When adding or moving a production package, update both this target and `docs/architecture/overview.md`.
- `make test-install`: test source/release installer modes, completions and tampered checksum rejection in a temp dir.
- `make test-pr-review`: verify advisory import summaries on disposable merge commits with Git and `jq`.
- `make test-generated`: exercise freshly generated Go, embedded web and standalone TypeScript starters (including `env -i` isolation, `faber adr check 0001`, `faber docs init`, `faber docs check` and negative controls).
- `make example` / `make test-example`: build or mutation-test the `examples/flag-service/` (Go) and `examples/pulse-service/` (TypeScript) lessons.
- `make ci-fast`: fast Pull Request gate (`tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `build`, `self-check`).
- `make ci-full`: mainline gate (`ci-fast`, `test-install`, `test-pr-review`, `test-generated`, `test-example`, `vuln`).
- `make release-check` / `make release-snapshot`: validate `.goreleaser.yaml` or build unsigned local archives/SBOMs in `dist/`.
- `make clean`: remove `bin/`, `dist/`, `.work/tmp/` and stray root test/coverage files (preserving `.work/refs/` and `.work/notes/`).

## Starter & Faber Contract

- Every real `sator new` checks the installed Faber CLI (schema `>= 3`) before writing and runs `faber init` in the target with the selected languages. `--dry-run` soft-probes Faber without failing and reports `faber_ready` / `faber_hint`.
- Keep Faber-managed files out of `internal/templates/assets/`. Keep generated Go, embedded web and standalone TypeScript builds and checks independent of both Sator and Faber.
- Preview changes with `make build && ./bin/sator new orders --api --storage --dry-run --json`, and verify template edits in a fresh generated application.

## SDLC Workflow & Proportionality

Canonical skills live in `.agents/skills/` (`faber-requirements`, `faber-research`, `faber-plan`, `faber-execution`, `faber-review`, `faber-docs`, optional `faber-preview` and `faber-challenge`).

- **Fast track** (small localized bugfix or copy tweak): branch -> implementation + `make ci-fast` -> PR.
- **Standard track** (feature, CLI flag or starter behavior change): `faber-requirements` -> *(human gate)* -> `faber-plan` -> *(human gate)* -> `faber-execution` -> `faber-review` -> `faber-docs` -> PR.
- **Architectural track** (new stack, cross-cutting boundary or hard-to-reverse contract): standard track with Full Format `requirements.md` plus an ADR under `docs/internals/adr/`.

Keep task definitions, validations and closure criteria in `plan.md`. Track completion, reopening and supporting evidence in `execution.md`. Each independent review adds a numbered evaluation to `review.md`. Open `faber ui` to inspect the records.

## Non-Negotiable Quality, Zone, and Evidence Rules

- **A checkbox is evidence, never intent:** mark `[x]` only after verification ran after the latest edit.
- **Anti-Test-Theater and non-empty filters:** write tests that prove invariants, contracts, negative cases, mutations and `Fuzz*` targets. Run focused Go tests via `scripts/go-test-nonempty.sh <TestName> -count=1 -run '^<TestName>$' <package>`.
- **Unified local workspace (`.work/`):** `.work/` is gitignored. Write disposable outputs (logs, coverage, generated sandboxes, previews) under `.work/tmp/`, never at the repository root. Keep external references in `.work/refs/` and human-only scratch notes in `.work/notes/`.
- **Strict separation of historical records and living docs:** `specs/` holds point-in-time Markdown/Mermaid records only (no binaries or HTML); `docs/` holds current user and architecture documentation (durable images under `docs/assets/<topic>/`). Code and `docs/` never depend on `specs/`.
- **External `git worktree` only:** place worktrees as siblings outside the repo at `../.worktrees/<repo>/<slug>`, never inside the checkout.
- **Safe Git hygiene:** use a dedicated branch and Conventional Commits; never run `commit`, `push`, `tag`, `reset --hard`, `checkout --` or `amend` without explicit authorization.
