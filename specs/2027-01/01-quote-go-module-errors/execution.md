<!-- faber:execution v8 en -->

# Execution — quote go module errors

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:7274af47ddf4822dfc0f7a78a0f5524247ffa90f3b391c4560b8eedfffecf48c
     plan.md sha256:e28d773186b4fcdafe9522fb6f853252cc4920d6b9f50fa93b8537fce1b05640 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Name module roots once and preserve the cause | 6 of 6 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Name module roots once and preserve the cause

- [x] M01.TASK01 (IMP-01): Update `internal/safefs/safefs.go` and `internal/check/check.go` and their tests · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Move the failed-open cases from `internal/cli/affected_test.go` into a shared test · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Document operational error messages in `docs/reference/cli.md` · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `TestInspectionDirectoryErrors` through the nonempty runner before and after the correction · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `TestOpenModuleErrors` and `TestOpenDirAndCleanRel` · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-pr-review` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Compare successful human and JSON results with the previous build for all seven commands · [EV-001](#ev-001)
- [x] FINAL02: Run `faber docs check` and read the rendered error reference · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Use one quoted directory and preserve the filesystem cause**

- **Recorded** 2027-01-01 on c8215aa, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestInspectionDirectoryErrors detected 231 repeated paths in the earlier implementation. The nonempty runner then passed all combinations across seven inspection commands, including both roots of comparisons, in text and JSON. Tested ordinary names, control characters and invalid bytes on Linux.
- **Passed** M01.VAL02: TestOpenModuleErrors failed on the regular file before the correction. It and TestOpenDirAndCleanRel and TestOpenDirUnopenableDirectoryNamesPathOnce passed using the nonempty runner as a non-root user. Missing, non-directory and permission causes all matched.
- **Passed** M01.CLOSE01: make ci-fast passed at 92.4% coverage and 19 exact checks after separating the two package citations in the proofs table. make test-pr-review and git diff --check passed.
- **Passed** FINAL01: Compared 20 successful queries byte for byte with the previous binary, covering text and JSON for all seven commands. Verified 216 failed selections including unreadable directories in both formats. Additional cases with invalid UTF-8 and Unicode controls stayed on a single line.
- **Passed** FINAL02: TestDocsReferences, faber docs check and make test-portal passed. Inspected the rendered error envelope and both proof rows via agent-browser.
