<!-- faber:requirements v8 en -->

# Requirements — show Go review candidates in CI

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:c2db4b7136456ce2a089e10a78ee2f9c80c9ba53dc29eaa48e23169112bc2f89
     bound sha256:ef911ad0337d78322e4d377989326cd5d652a300b4c0c951e8d42b006698180b -->

## 1. Problem and Scope (Including Out of Scope)

The [pull request summary](../01-summarize-go-reviews-in-ci/requirements.md) can report zero direct import changes when several production packages changed. Reviewers cannot see which unchanged callers to inspect next. The [consumer query](../01-trace-affected-go-packages/requirements.md) answers that second question locally.

- G-01: Bring selected review candidates to the existing Sator pull request job.
- G-02: Retain trustworthy diagram evidence and distinguish absence of evidence from an empty comparison.
- NG-01: No new gates, job permissions, generated project changes, CLI contracts, test selection, comments or publication outside the existing job summary.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Run `affected` for the same verified base and proposed merge as `review`. Show non-test Go package counts and up to three names per group for changed packages and unchanged importers in command order. Show how many were omitted and flag unscanned targets. See [REC-01](research.md) and [REC-02](research.md).
- FR-02 (G-02): Retain the primary review verdict, order of execution, existing examples and unavailable handling. Show an explicit candidate warning on query failure, malformed candidate output or inconsistent displayed groups. A missing or invalid primary report must never yield a candidate-only summary. See [REC-03](research.md).
- FR-03 (G-01, G-02): Explain how to follow up locally and why the candidates cannot establish runtime effects or tests to skip.
- NFR-01 (G-02): Preserve the read-only advisory job and snapshot cleanup. Print only fixed copy, bounded numeric counts and validated portable package names. Exclude raw command output, file names, module names and diagnostics.

## 3. Acceptance Criteria

- AC-01 (FR-01, FR-03): Show callers even when imports do not change
  - Given tracked copies with stable imports and a non-test Go edit
  - When the pull request helper compares the target and merge
  - Then the summary names the changed package and unchanged direct and indirect importers
  - And test-only changes yield an explicit empty result with no implication about which tests to skip

- AC-02 (FR-01, FR-02, NFR-01): Keep evidence bounded and separate
  - Given additions, removals, unscanned targets, many candidates and hostile file names
  - When the helper renders the comparison
  - Then counts and bounded examples agree with the CLI, including the omitted counts
  - And the existing diagram findings and import changes remain visible with no arbitrary text

- AC-03 (FR-02, NFR-01): Surface unavailable evidence
  - Given a broken, partial or inconsistent second report
  - When the helper still has a usable primary report
  - Then it shows that primary result and an explicit warning without candidate numbers
  - And failure of the primary comparison still prevents any partial summary

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **CI** — Extend the existing summary helper.
- IMP-02 (FR-01, FR-02, NFR-01): **Tests** — Exercise real merges and independently invalid reports.
- IMP-03 (FR-03): **Docs** — Update the review workflow and internal design notes.

- RISK-01: A malformed or misleading advisory report hides valid evidence.
  - Mitigation (FR-02): Isolate its failure from the primary verdict.
- RISK-02: Raw source-controlled text might become Markdown.
  - Mitigation (NFR-01): Reuse the package name restrictions and render counts from validated lists.
