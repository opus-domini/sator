<!-- faber:execution v8 en -->

# Execution — trace affected go packages

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:4419da01251a39dad3545ffcc227f5c82af92d85fbfd3082b50eef6bd928f00c
     plan.md sha256:2e585c943593224da235d749c5aad1cd3c79e6a9c05e6337f03d0668b77b2144 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Identify changed Go packages and explain their unchanged consumers | 8 of 8 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Identify changed Go packages and explain their unchanged consumers

- [x] M01.TASK01 (IMP-01): Extend `internal/check/` with file comparisons and reverse searches · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Expose `affected` in `internal/cli/{cli,affected,affected_test}.go` · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update the README, docs landing page, Day-2 guide, reference and architecture page · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `TestAffectedFiles` and `TestSourceBudget` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `TestAffectedPaths`, `TestImpact` and `TestReviewRoutes` with the same runner · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03, AC-04): Run `TestAffectedCommand` and `TestAffectedBoundaries` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-02, AC-04): Exercise the built binary against a separate graph calculation · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-pr-review` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Replay all 881 comparable snapshots and check selected consumers and file evidence · [EV-001](#ev-001)
- [x] FINAL02: Run `make test-portal`, verify the guide with the binary and inspect rendered pages · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Trace changed production files to their importers**

- **Recorded** 2027-01-01 on df20415, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestAffectedFiles and TestSourceBudget passed through the nonempty runner. The two directions distinguished names, bytes, variant files and same-size edits. Timestamp drift and excluded files left the result unchanged.
- **Passed** M01.VAL02: TestAffectedPaths, TestImpact and TestReviewRoutes passed through the nonempty runner. Checked distance and head preference, lexical target and first hop, a base-only route to a deleted package, cycles, unresolved imports and physical lines.
- **Passed** M01.VAL03: TestAffectedCommand and TestAffectedBoundaries passed through the nonempty runner. Checked empty lists, source privacy, escaped paths, default head, completion, exit codes 0, 1 and 64, canceled input, unsafe files, invalid modules, failed reads and writer failures.
- **Passed** M01.VAL04: An independent search per changed target matched all 1,322 importers across 360 random comparisons. A 2,048-package chain reached distance 2,047. A second graph with 8,192 pairs reached 512. Exceeding either bound by one returned a single error with exit 1.
- **Passed** M01.CLOSE01: make ci-fast passed with 92.4% statement coverage and 19 exact checks. make test-pr-review, faber docs check and git diff --check passed.
- **Passed** FINAL01: Compared all 881 eligible transitions against file paths and blob identities from Git and a separate traversal. All 2,314 file changes and 1,649 unchanged importer rows matched. Rechecked 245 paths with why, 24 inspection suggestions and 11 map previews with missing-import controls in isolated copies.
- **Passed** FINAL02: make test-portal passed. Reproduced the guide with unchanged import pairs and a modified ledger under an empty PATH. Matched the binary output in the guide and inspected the rendered guide, reference and architecture page using agent-browser.
