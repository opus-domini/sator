<!-- faber:execution v8 en -->

# Execution — exercise exact go reviews

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:b960141feaeafff06ae15be5a60d640ecc7c4a0af01285f56510537817cbf25d
     plan.md sha256:5da56ca8452708f8e45234f35b96e13c56e11e775e374fc773e3b59501d4d663 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Exercise the complete review in two working projects | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Exercise the complete review in two working projects

- [x] M01.TASK01 (IMP-01): Select eight production sources in the self-check and explain the policy · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Exercise the three additions, extend the printed command and test a legal import · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Align the feature guide and example instructions with both reviews · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `make self-check` before, during and after independent mutations · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02, AC-03): Run `make test-example` and `make example` · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-02, AC-03): Run `make docs-check` and verify the native application in isolation · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and check that the retained overview renders the new package · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Guard the repository and show permitted but undocumented imports**

- **Recorded** 2026-12-31 on a68c379, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The local dependencies of `cmd/sator` matched the eight selected sources. In a detached checkout, `make self-check` found each of the eleven separately removed arrows and a new direct import from either leaf, with the expected source and target each time. The original and restored runs checked nineteen claims with no findings.
- **Passed** M01.VAL02: `make test-example` and `make example` passed. The six original selections found the three callers at lines 9, 10 and 10. The copied seven-source command passed all eighteen checks with only Sator on PATH. Lint and all eleven arrows accepted a client import. The exact review identified `internal/flags/client.go:3`. Restoration matched the prior report. The earlier application and map controls passed.
- **Passed** M01.VAL03: `make docs-check` passed within `make ci-fast`. `make test-generated` passed. The retained Go service passed its own `make ci-fast` using `GOPROXY=off` and `GOTOOLCHAIN=local` with neither Sator nor Faber on PATH. Both previews matched the feature imports and the new leaf.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.2% coverage, zero lint issues and nineteen self-check claims. ShellCheck, `faber docs check`, `faber check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. In a browser the retained service rendered the seven packages and eleven arrows, including the flags node and its three incoming dependencies. The optional command was present.

### EV-002

**Check the shell structure of the feature command**

- **Recorded** 2026-12-31 on 588c37b
- **Reopened** M01.TASK02, M01.VAL02, M01.VAL03 ([REV-001](review.md#rev-001)): The selection reader still accepted all flags when the new line lacked a continuation. A damaged copy of the harness passed its test mode while the command would stop early.
- **Also reopened** M01.CLOSE01, FINAL01

### EV-003

**Verify the feature selection as one command**

- **Recorded** 2026-12-31 on 588c37b, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK02
- **Passed** M01.VAL02: For [REV-001](review.md#rev-001), the damaged harness passed before the fix and now rejects the missing continuation. An isolated trial rejected all six deleted continuations and nine extra-token or extra-line edits before invoking Sator. The valid input preserved its arguments. `make test-example` and `make example` passed, including the three callers, the client import and restoration. The copied command returned the same eighteen-claim report.
- **Passed** M01.VAL03: `make test-generated` and `make docs-check` within `make ci-fast` passed. The retained application passed its own fast gate offline without Sator or Faber on PATH.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.2% coverage, zero lint issues and nineteen claims. ShellCheck, `faber docs check`, `faber check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. The new retained example rendered seven nodes, eleven edges and the review command in its native portal.
