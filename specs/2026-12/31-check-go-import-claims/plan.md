<!-- faber:plan v8 en -->

# Plan — check Go import claims

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:9ca1fc380e551ae4c103375e5f58d23f9c19291acca1ca912e6dd8c73a684db2
     scope sha256:1de72fa1c2790f6e21fe3e060ae2733627e9440210ae6a9682bcef165bfcfdff
     bound sha256:21066873336b8c9c601994666598f0b97afc35c8218a8b0a1c110b7c88a99786 -->

## 1. Summary and Goal

Give reviewers a local check of hand-maintained package arrows. Make the limits of every result visible.

## 2. Decisions and Parts

### Parts

- **Inspection** — `internal/check` reads one module, resolves a small diagram grammar and compares source imports. It returns a report without printing.
- **File access** — `internal/safefs` supplies confined reads. Reject nonregular input before opening and check the opened file. Limit file sizes, directory entries, total work and report size.
- **CLI** — `internal/cli` owns arguments, display, the JSON document and process result. Keep the entrypoint and public contract free of inspection details.
- **Proof** — Exercise real generation at the CLI boundary. Preserve the existing independent template equality checks.

### Decisions

#### DEC-02

**Verify solid arrows from the declared mapping**

- **Affects** FR-02, FR-03, NG-01
- **Decided by** Agent

Recognize a single fenced flowchart with the exact starter title and legend in either language. Gather labels before resolving arrows. Read only the referenced source packages and parse import declarations, excluding hidden files, underscore files, test files and other modules. Use the module path and the complete target label. This implements [REC-01](research.md).

**Alternative** Reuse the generator's graph. Its fixed ID map and equality requirement would break on renamed nodes and intentional omissions. Keep [REC-02](research.md) independent and respect [REC-03](research.md).

#### DEC-03

**Require evidence to exit successfully**

- **Affects** FR-04, FR-05, RISK-03
- **Decided by** Agent

Three independent blind reviews challenged API design, runtime safety and daily usefulness in a Tier 1 challenge. In one cross-examination all supported this order. Incomplete evidence takes precedence over findings, then no coverage, then a clean result. Retain individual contradictions. A completed review emits one report, including on exit 1. Operational errors keep the usual error envelope.

**Alternative** Exit 0 for any finished review. This hides an empty or partial review in scripts. The check remains a manual choice.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` after the web lifecycle review at `6d8ad4f`

Prove the comparison and failure behavior before exposing it. Exercise the command on clean starters, an edited starter and historical snapshots. Document only results callers can reproduce.

### Open risks

- A changed legend or complex diagram can require manual review. Revisit the grammar if the pilot needs repository-specific aliases.
- Check a stable checkout. The command promises neither an atomic snapshot of concurrent edits nor a platform build.
- Evidence of retained contradictions in one project cannot establish adoption across teams.

## 4. Milestones

### M01: Check explicit claims against bounded local source

#### M01 Tasks

- M01.TASK01: Add the report, diagram reader and source comparison under `internal/check`
- M01.TASK02: Enforce file kinds and bounded access with `internal/safefs` and add adversarial tests
- M01.TASK03 (IMP-01): Register the package in `.golangci.yml`, `AGENTS.md` and ADR 0005

#### M01 Validations

- M01.VAL01 (AC-02): Run `make test-short` with stale, test-only, alias and extra-import controls
- M01.VAL02 (AC-03): Exercise absent, ambiguous, partial and nested input in `make test-short`
- M01.VAL03 (AC-05): Run link, special file, cancellation and budget cases in `make test-short`

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber adr check 0005` and `git diff --check` pass

### M02: Make the review available from the terminal

#### M02 Tasks

- M02.TASK01: Wire `check` into `internal/cli` and the CLI allowlist with report and exit tests
- M02.TASK02: Test the bilingual matrix and edited starters via `internal/cli` and generated checks
- M02.TASK03 (IMP-02): Update README, portal, CLI reference, Day 2 guide and internals with examples

#### M02 Validations

- M02.VAL01 (AC-01): Run `make ci-fast` for the matrix and `make test-generated` for native checks
- M02.VAL02 (AC-04): Run `make ci-fast` and exercise `bin/sator check` with an empty PATH
- M02.VAL03 (AC-02, AC-03, AC-05): Check mixed reports and compare historical snapshots read-only

#### M02 Closure criteria

- M02.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision including a local real-world pilot
- FINAL02: Read rendered documentation and compare it with the command and remaining risks
