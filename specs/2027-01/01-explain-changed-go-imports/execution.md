<!-- faber:execution v8 en -->

# Execution — explain changed go imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:5f956c3793f49f8b984aa72c83d20929682a431de3316ee46f45704a3ef1289a
     plan.md sha256:2a0754a3caf3fba4e565845c54efae54b4200817261bdafc37ed14c55b32a442 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Explain each added or removed direct import | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Explain each added or removed direct import

- [x] M01.TASK01 (IMP-01): Share ordered traversal and test change evidence in `internal/check/` · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Render and test the opposite tree in `internal/cli/{review,review_test}.go` · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update the README, Day-2 guide, CLI reference and internal architecture page · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Run `TestReviewRoutes` and `TestReviewSources` through the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-01, AC-02, AC-03): Run `TestReviewCommand`, `TestWhy` and `TestImpact` with the same runner · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Run `make test-pr-review` and test maximum deltas in both directions · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Replay the eleven-project sample and compare changed pairs with independent paths · [EV-001](#ev-001)
- [x] FINAL02: Run `make test-portal` and check the guide example and rendered reference · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Report opposite-tree paths beside import changes**

- **Recorded** 2027-01-01 on 49af912, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestReviewRoutes and TestReviewSources passed through the nonempty runner. Compared equal paths, lexical ties, repeated sources, cycles, absent and self endpoints against expected locations and swapped trees.
- **Passed** M01.VAL02: TestReviewCommand, TestWhy and TestImpact each passed through the nonempty runner. A separate graph walk checked 7,077 changes across 160 random module pairs in both directions, including 433 self cases and 3,138 absent cases.
- **Passed** M01.VAL03: make test-pr-review passed on disposable merges. Opposing cycles of 2,048 packages per tree and 8,192 changes in each direction produced 3,359,536 JSON bytes in 0.90 seconds locally. Verified the first hop and distance for every change. The tests refused canceled output and retained changes with incomplete pages.
- **Passed** M01.CLOSE01: make ci-fast passed with 92.0% statement coverage and 19 exact checks. git diff --check and faber docs check passed.
- **Passed** FINAL01: Replayed 881 comparable first-parent transitions from eleven local projects. All prior fields and exit codes matched the installed build. All 245 changed pairs matched an independent path walk and why, including 41 indirect routes. Three other transitions lacked a matching module.
- **Passed** FINAL02: make test-portal passed. Recreated both examples with the binary and verified the lines against the guide. Read the rendered guide, reference and architecture page using agent-browser.
