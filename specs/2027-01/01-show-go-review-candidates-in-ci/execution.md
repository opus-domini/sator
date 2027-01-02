<!-- faber:execution v8 en -->

# Execution — show go review candidates in ci

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:856b93162e1650e8276292185a81e8fae6c5bdb7102c3a39d04f853fe776c788
     plan.md sha256:e48da205da0b0277e7c8e02703b9d19dfc0bd0b46f36cc1f614856f9f99afc7c -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Report bounded review candidates in the existing job | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Report bounded review candidates in the existing job

- [x] M01.TASK01 (IMP-01): Extend `.github/scripts/review-imports.sh` to consume both reports · [EV-003](#ev-003)
- [x] M01.TASK02 (IMP-02): Add real merges and negative controls to `scripts/test-pr-review.sh` · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Update `docs/guides/day-two.md` and `docs/internals/architecture.md` · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Exercise real commits through `make test-pr-review` · [EV-003](#ev-003)
- [x] M01.VAL02 (AC-02, AC-03): Mutate each report independently through `make test-pr-review` · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-01, AC-02): Compare the rendered lists against the local replay · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast`, `shellcheck` on both scripts and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Compare a local merge of this branch with its actual base using both CLI commands · [EV-003](#ev-003)
- [x] FINAL02: Run `make ci-full release-check`, `make test-portal` and inspect the rendered guidance · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Show bounded candidates without suppressing the primary review**

- **Recorded** 2027-01-01 on 49188d4, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The new expectations failed on the earlier helper. make test-pr-review then passed with real tracked merges, test-only and implementation changes, added and deleted packages, direct and indirect importers, a hostile filename, and bounded groups with unscanned targets.
- **Passed** M01.VAL02: The integration tests rejected invalid primary input with no partial summary. Advisory failure, even with a valid-looking document, left primary evidence intact. Invalid names, malformed records, inconsistent counts, duplicate groups, an importer cycle and missing locations produced only the fixed candidate warning.
- **Passed** M01.VAL03: Supplied the paired reports from 881 eligible comparisons to the actual helper on disposable merges. The counts and first three names matched the CLI in order. The 230 truncated groups reported the remaining number. No module or file paths appeared. The largest summary was 790 bytes.
- **Passed** M01.CLOSE01: make ci-fast passed inside ci-full with 92.4% coverage and 19 exact checks. shellcheck passed on both scripts and git diff --check passed.
- **Passed** FINAL01: Compared a local two-parent merge over c96b09f with both standalone reports. It showed eleven verified arrows in each tree, no changed import pairs, three changed packages and two unchanged importers. A 2,048-package chain listed 2,047 consumers. Replacing both full inventories with disjoint sets of 8,192 imports per side yielded a 2,365-byte summary.
- **Passed** FINAL02: make ci-full release-check, faber docs check and make test-portal passed. Matched the ledger excerpt against an actual merge summary and inspected the rendered guide and architecture page with agent-browser. This covers local behavior. Hosted CI follows publication of the branch.

### EV-002

**Recheck candidate membership, shared pairs and scanned paths**

- **Recorded** 2027-01-01 on 2183fc6
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01–VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): The first evaluation found that the helper could display a scanned package listed as unresolved, invent importers without shared pairs or accept excluded sources. Reproduce these failures with actual merge reports and verify the corrected summary on the same inputs.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Cross-check package changes, shared imports and source locations**

- **Recorded** 2027-01-01 on 2183fc6, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01, M01.TASK02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003))
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): The new zero-pair control failed on the previous helper. make test-pr-review then passed on real merges including a package swap and its reverse, a legitimate importer at the shared-pair limit, an excluded unresolved target and the original diagram and grouping cases.
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): The helper rejected 24 inconsistent supplements on disposable merges, including 22 it had previously accepted. The primary Markdown remained identical. Tests cover missing targets in either tree, the number of shared pairs, excluded source locations, changed import files and the tree of each witness. Invalid primary input still yields no summary.
- **Passed** M01.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): Replayed all 881 paired reports through the corrected helper. Both lists matched the CLI in order, all 230 truncated groups included the remainder, no raw file or module names appeared and the largest summary was 790 bytes.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): make ci-fast passed through ci-full at 92.4% coverage and 19 exact checks. shellcheck on both scripts and git diff --check passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): The proposed merge over c96b09f again matched the two commands and the original expected summary byte for byte. Eleven claims on each side, no import changes, three changed packages and two unchanged importers. A 2,048-package chain showed 2,047 importers. A swap of 4,096 packages with 8,192 disjoint pairs per side yielded a 2,365-byte summary.
- **Passed** FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): make ci-full release-check, faber docs check and make test-portal passed. Rechecked the ledger example against the helper and inspected the rendered guide and architecture with agent-browser. Hosted execution follows publication.
