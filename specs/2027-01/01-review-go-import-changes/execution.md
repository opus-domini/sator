<!-- faber:execution v8 en -->

# Execution — review go import changes

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:3e6fa5066cb0e004c1e5e1d1730069444e71e9d25c50cc8aef543e1c39e09c74
     plan.md sha256:d3f028ba651c34952055ffd3c9fd80855bf17b51510638bdfd9a474bc8496292 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Compare two module trees | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Compare two module trees

- [x] M01.TASK01 (IMP-01): Share the bounded reader and compare module evidence in `internal/check` · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Expose the comparison through `internal/cli/cli.go` and `review.go` · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Describe review in the README and the guide, architecture and CLI pages · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-04): Exercise discovery and comparison boundaries · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02, AC-03): Exercise changing claims and loss of scope · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-05): Verify CLI integration and the documented example · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` and `make test-portal` on the integrated change · [EV-002](#ev-002)
- [x] FINAL02: Compare real historical revisions from two local projects against independent evidence · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Distinguish changed imports, withdrawn promises and unreliable evidence**

- **Recorded** 2027-01-01 on 9604154, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The nonempty runner passed TestReviewSources and TestReviewBoundaries. A swap kept two imports on each side while changing the two pairs. The binary also rejected a FIFO within five seconds and refused a tree with 10,001 extra entries.
- **Passed** M01.VAL02: TestReviewClaims passed under the nonempty runner. Duplicate arrows collapsed to one finding. Withdrawing a stale claim yielded no resolution. A mismatched named title returned incomplete with the source changes intact.
- **Passed** M01.VAL03: TestReviewCommand passed. With an empty PATH, the guide reproduction identified the new CLI import on line 2 and left both trees unchanged. All four make docs-check filters passed, as did faber adr check 0009.
- **Passed** M01.CLOSE01: The ci-fast prerequisite of make ci-full passed with 91.1% coverage. Faber navigation and git diff --check passed.
- **Passed** FINAL02: Compared 27 Sator parent pairs and 651 pairs in a second Go project, including both merge parents. All additions, removals and physical locations matched independent scans of the source text. The installed previous checker agreed on findings for the individual trees. Among 54 single-parent graph changes in the second history, 44 preserved the entire focused check result.
- **Failed** FINAL01: make test-portal passed. The first make ci-full stopped during the generated TypeScript test because a local npm wrapper requires Bash, absent from the minimal test PATH.
- **Observed** FINAL02: The replay reconstructed the relevant Go and overview files from stable revisions. Historical comparisons do not measure human adoption or runtime behavior.

### EV-002

**Repeat the complete gate with the native npm entrypoint**

- **Recorded** 2027-01-01 on 9604154, uncommitted
- **Repairs** [EV-001](#ev-001)
- **Passed** FINAL01: make ci-full release-check passed with the pinned Faber, native npm and the original isolated environment. Both examples, generated variants, the vulnerability scan and GoReleaser validation passed. make test-portal passed on the same implementation in [EV-001](#ev-001).
- **Observed** FINAL02: Replayed ten integrated pull requests on complete tracked archives in two projects with empty PATH. Repeating each produced identical JSON. Two comparisons changed the graph. One of those introduced two stale arrows. These are retrospective checks, with no claim of review by live users.
