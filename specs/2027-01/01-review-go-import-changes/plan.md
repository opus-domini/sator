<!-- faber:plan v8 en -->

# Plan — review Go import changes

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:d58858cf820ee86fb616426abd4a434a6abb0b8beffd6ae2740151aa620c8b76
     scope sha256:3e6fa5066cb0e004c1e5e1d1730069444e71e9d25c50cc8aef543e1c39e09c74
     bound sha256:9249a988372501e96951b344c49bbad08790d082bb0163a8c60182b7e69854bf -->

## 1. Summary and Goal

From two stable module directories, show what changed in code and which claims need attention. Use one inventory of non-test declarations per tree.

## 2. Decisions and Parts

### Parts

- **`internal/check`** — Discover sources, evaluate page evidence and compare typed pairs.
- **`internal/cli`** — Validate input cardinality, report both sides and preserve the exit contract.
- **Guides and ADR** — Explain selection of the base, the graph limits and the regression verdict.

### Decisions

#### DEC-01

**Use separate roots and compare declarations independently of the page**

- **Affects** FR-01, NFR-01
- **Decided by** Agent

The independent challenge highlighted unchecked sources, failure on partial traversal and the cost of a whole-module scan. Share the existing reader and its limits. Keep Git and checkout preparation outside Sator. Follow [REC-01](research.md) and [REC-03](research.md).

**Alternative** Two calls to `check` suffice for an exhaustive diagram only while the selected packages remain exhaustive. A new source need not be in either diagram.

#### DEC-02

**Separate withdrawal from resolution and keep dependency changes advisory**

- **Affects** FR-02, FR-03
- **Decided by** Agent

Compare a contradiction by kind and pair within one page. Count a stale arrow as repaired only if still declared and now true. Report individual withdrawn claims, fail loss of a covered diagram and require explicit coverage in the head. Allow first adoption. Follow [REC-02](research.md).

**Alternative** Treating every unlisted import as a violation breaks the deliberate choice of a selective overview. Gating on all historical debt hides the contribution of this change.

## 3. Strategy and Order

- **Branch** `feat/review-go-architecture`, from `main`

Reproduce the blind spot, then test the inventory, comparison and CLI together. Add a runnable guide and verify data from real histories privately.

### Open risks

- Checkout changes during reads are outside the snapshot guarantee. A large or invalid module can exceed the bounds even when the selected page is small. Keep focused checks available.

## 4. Milestones

### M01: Compare two module trees

- **Delivers** An offline review with distinct code changes and documentation evidence.

#### M01 Tasks

- M01.TASK01 (IMP-01): Share the bounded reader and compare module evidence in `internal/check`
  - Cover discovery, physical evidence, exclusions, cancellations, failures and typed comparisons with tests. Add proposed ADR 0009 to `docs/internals/adr/`.
- M01.TASK02 (IMP-02): Expose the comparison through `internal/cli/cli.go` and `review.go`
  - Add CLI tests for text, JSON, help, exit codes, completion and selection guards.
- M01.TASK03 (IMP-03): Describe review in the README and the guide, architecture and CLI pages
  - Include the failure modes and demonstrate how the review differs from a single-tree check.

#### M01 Validations

- M01.VAL01 (AC-01, AC-04): Exercise discovery and comparison boundaries
  - Run `TestReviewSources` and `TestReviewBoundaries` with the nonempty runner. Include a swap at equal counts, a root, a leaf and a missing target. Reject unsafe or partial inventories.
- M01.VAL02 (AC-02, AC-03): Exercise changing claims and loss of scope
  - Run `TestReviewClaims` through the nonempty runner. Mutate locations, exact omissions, stale promises, selected pages and unknown evidence.
- M01.VAL03 (AC-05): Verify CLI integration and the documented example
  - Run `TestReviewCommand` via the nonempty runner. Exercise the binary with an empty PATH on two local copies. Verify the new command with `make docs-check` and `faber adr check 0009`.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make ci-full` and `make test-portal` on the integrated change
- FINAL02: Compare real historical revisions from two local projects against independent evidence
