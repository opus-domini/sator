<!-- faber:plan v8 en -->

# Plan — show Go review candidates in CI

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:37ada8aff7b6d81e09aa2670dd551f730fbb60c9d1f80ca11b75f7faa1ffb691
     scope sha256:856b93162e1650e8276292185a81e8fae6c5bdb7102c3a39d04f853fe776c788
     bound sha256:148b837f0c50da80c3053afcba2e9230eab9440ac2781b094289da6202733595 -->

## 1. Summary and Goal

Give the maintainer a short list to investigate on a proposed merge with an unchanged import graph. Protect the existing diagram verdict when the extra query fails.

## 2. Decisions and Parts

### Parts

- **Inputs** — Reuse the two tracked snapshots already selected and checked by the helper.
- **Candidates** — Validate the second report against itself and the primary report. Produce two short lists or a precise empty result.
- **Failure** — Isolate a missing or inconsistent supplement. Only publish a completed summary with a usable primary comparison.

### Decisions

#### DEC-01

**Compose both results in the job helper**

- **Affects** FR-01, FR-03
- **Decided by** Agent

Run the two commands against the same directories. The second read keeps the queries and their exit codes independent as recommended in [REC-01](research.md). Preserve the input order in both groups and make the three-name limit visible using [REC-02](research.md). Refer readers to the local command for all evidence.

**Alternative** A new combined CLI mode or changes in the generated projects would impose this presentation on other users.

#### DEC-02

**Validate candidate names and counts before rendering**

- **Affects** FR-02, NFR-01, RISK-01, RISK-02
- **Decided by** Agent

Use the existing conservative package selector validator. Check module identity, unresolved targets, membership, uniqueness and package totals. Derive displayed counts from arrays. Render the advisory section as a unit so an invalid report gives only a fixed message after the primary summary. See [REC-03](research.md).

**Alternative** Raw CLI text includes file names. Rejecting the whole comparison for a failed advisory query would also hide independent findings.

## 3. Strategy and Order

- **Branch** `feat/go-review-adoption` at `1ae9c5f`

Begin with a disposable merge that changes only an implementation. Validate the supplement and its failure paths, then verify the documents and the summary against a merge of the branch.

### Open risks

- A locally built binary can produce plausible but incorrect evidence. The job is advisory. The helper checks consistency without performing an independent source analysis.

## 4. Milestones

### M01: Report bounded review candidates in the existing job

#### M01 Tasks

- M01.TASK01 (IMP-01): Extend `.github/scripts/review-imports.sh` to consume both reports
- M01.TASK02 (IMP-02): Add real merges and negative controls to `scripts/test-pr-review.sh`
- M01.TASK03 (IMP-03): Update `docs/guides/day-two.md` and `docs/internals/architecture.md`

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Exercise real commits through `make test-pr-review`
  - **Fails if** the wrong trees supply changes, a test-only edit counts, an importer is lost or the limits are wrong.
- M01.VAL02 (AC-02, AC-03): Mutate each report independently through `make test-pr-review`
  - **Fails if** arbitrary text reaches the summary, a failed query earns a count, an invalid comparison publishes any result or advisory failure hides a primary finding.
- M01.VAL03 (AC-01, AC-02): Compare the rendered lists against the local replay
  - **Fails if** either list disagrees with the command order or count, or omits the number of remaining entries.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `shellcheck` on both scripts and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Compare a local merge of this branch with its actual base using both CLI commands
- FINAL02: Run `make ci-full release-check`, `make test-portal` and inspect the rendered guidance
