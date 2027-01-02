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

- [x] M01.TASK01 (IMP-01): Extend `.github/scripts/review-imports.sh` to consume both reports · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Add real merges and negative controls to `scripts/test-pr-review.sh` · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update `docs/guides/day-two.md` and `docs/internals/architecture.md` · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Exercise real commits through `make test-pr-review` · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02, AC-03): Mutate each report independently through `make test-pr-review` · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-01, AC-02): Compare the rendered lists against the local replay · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `shellcheck` on both scripts and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Compare a local merge of this branch with its actual base using both CLI commands · [EV-001](#ev-001)
- [x] FINAL02: Run `make ci-full release-check`, `make test-portal` and inspect the rendered guidance · [EV-001](#ev-001)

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
