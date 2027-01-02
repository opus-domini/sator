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

- [x] M01.TASK01 (IMP-01): Extend `internal/check/` with file comparisons and reverse searches · [EV-005](#ev-005)
- [x] M01.TASK02 (IMP-02): Expose `affected` in `internal/cli/{cli,affected,affected_test}.go` · [EV-005](#ev-005)
- [x] M01.TASK03 (IMP-03): Update the README, docs landing page, Day-2 guide, reference and architecture page · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `TestAffectedFiles` and `TestSourceBudget` with the nonempty runner · [EV-005](#ev-005)
- [x] M01.VAL02 (AC-02): Run `TestAffectedPaths`, `TestImpact` and `TestReviewRoutes` with the same runner · [EV-005](#ev-005)
- [x] M01.VAL03 (AC-03, AC-04): Run `TestAffectedCommand` and `TestAffectedBoundaries` with the nonempty runner · [EV-005](#ev-005)
- [x] M01.VAL04 (AC-02, AC-04): Exercise the built binary against a separate graph calculation · [EV-005](#ev-005)
- [x] M01.CLOSE01: `make ci-fast`, `make test-pr-review` and `git diff --check` pass · [EV-005](#ev-005)

### FINAL: Final Validation

- [x] FINAL01: Replay all 881 comparable snapshots and check selected consumers and file evidence · [EV-005](#ev-005)
- [x] FINAL02: Run `make test-portal`, verify the guide with the binary and inspect rendered pages · [EV-005](#ev-005)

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

### EV-002

**Remove the repeated unsafe path from failed directory opens**

- **Recorded** 2027-01-01 on 80a0ee9
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01–VAL04 ([REV-001](review.md#rev-001)): The failed module open echoed an unquoted path after a quoted one on both sides. Recheck the shared module opener and the CLI boundary.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Keep module directory failures on one line**

- **Recorded** 2027-01-01 on 80a0ee9, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01, M01.TASK02 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001)): TestAffectedFiles and TestSourceBudget passed after the repair. The production file comparison and budget are unchanged.
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001)): TestAffectedPaths, TestImpact and TestReviewRoutes passed again through the nonempty runner. Compared 245 changes with why and verified 7,077 random import changes.
- **Passed** M01.VAL03 ([REV-001](review.md#rev-001)): TestAffectedDirectoryErrors caught 24 raw diagnostics before the repair. It and both affected boundary and CLI tests passed after the shared module opener retained the cause and named the selected directory once. Both OpenDir tests passed. Rechecked 216 bad directory selections across seven commands in text and JSON on Linux.
- **Passed** M01.VAL04 ([REV-001](review.md#rev-001)): Rechecked all 1,322 importer witnesses in 360 comparisons. At 2,048 packages the longest chain reached 2,047. At 8,192 pairs the longest route reached 512. Both scans refused one extra item without a partial report.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): make ci-fast passed with 92.4% coverage and 19 exact checks. make test-pr-review, shellcheck on both summary scripts, faber docs check and git diff --check passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): The same 881 historical comparisons passed again after the directory repair. Verified 2,314 changed files and 1,649 importer rows independently. Retested 24 inspection examples, all eleven proposed pages and their negative controls.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): Reproduced the ledger example, ran make test-portal and read the guide, reference and architecture page rendered by agent-browser after the fix.

### EV-004

**Limit this correction to the affected command**

- **Recorded** 2027-01-01 on b0dedef
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01–VAL04 ([REV-002](review.md#rev-002)): The shared repair in [EV-003](#ev-003) changed other commands outside NG-02. Preserve those diagnostics in this scope. Review the common directory handling separately.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-005

**Preserve other query outputs and escape affected diagnostics**

- **Recorded** 2027-01-01 on b0dedef, uncommitted
- **Repairs** [EV-004](#ev-004)
- **Done** M01.TASK01, M01.TASK02 ([REV-002](review.md#rev-002))
- **Passed** M01.VAL01 ([REV-002](review.md#rev-002)): The source opener and filesystem implementation match ecd2e77 again. TestAffectedFiles and TestSourceBudget passed through the nonempty runner.
- **Passed** M01.VAL02 ([REV-002](review.md#rev-002)): TestAffectedPaths, TestImpact and TestReviewRoutes all passed. Another run matched 245 changed pairs against why and 7,077 changes against an independent calculation.
- **Passed** M01.VAL03 ([REV-002](review.md#rev-002)): Compared all 640 failing directory outputs from check, inspect, map, why, review and impact with a build of ecd2e77. Every byte matched. All 80 bad affected selections were escaped with matching text and JSON messages. TestAffectedDirectoryErrors, TestAffectedCommand and TestAffectedBoundaries passed.
- **Passed** M01.VAL04 ([REV-002](review.md#rev-002)): Repeated 360 synthetic comparisons, the chain of 2,048 packages and the graph of 8,192 pairs. All importer rows matched. Crossing either ceiling by one still returned only an operational error.
- **Passed** M01.CLOSE01 ([REV-002](review.md#rev-002)): make ci-fast passed with 92.4% statement coverage and 19 exact checks. make test-pr-review, faber docs check and git diff --check passed.
- **Passed** FINAL01 ([REV-002](review.md#rev-002)): Compared 2,314 changed files and 1,649 importers over the full 881 eligible transitions after limiting the repair. Rechecked the 24 suggested commands, eleven maps and corresponding mutation controls.
- **Passed** FINAL02 ([REV-002](review.md#rev-002)): Ran make test-portal again and inspected all three rendered pages with agent-browser. The guide and the production-only edit example matched byte for byte.
