<!-- faber:execution v8 en -->

# Execution — guard exact go imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:ae9ce65d3ac4699088a97a7e6e880528713d672d47ae139ec7d15d7fa13db51d
     plan.md sha256:b5a49c8646d9e5b9ff071222bfb317b8fb33285038fdf4a6ae259a3e06251b54 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Require complete outgoing imports for selected sources | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Require complete outgoing imports for selected sources

- [x] M01.TASK01 (IMP-01): Extend `internal/check` and its diagram, source and confinement tests · [EV-005](#ev-005)
- [x] M01.TASK02 (IMP-02): Wire selector parsing and reports in `internal/cli` and cover usage errors · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update the CLI reference, Day-2 guide and ADR catalog with ADR 0006 · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-03, AC-04): Exercise the command with `make test-short` · [EV-005](#ev-005)
- [x] M01.VAL02 (AC-02, AC-05): Run `TestExactImports` through `scripts/go-test-nonempty.sh` · [EV-005](#ev-005)
- [x] M01.VAL03 (AC-01, AC-02, AC-03, AC-04, AC-05): Run `make ci-fast` and a compiled mutation · [EV-005](#ev-005)
- [x] M01.CLOSE01: `make ci-fast`, `faber adr check 0006` and `git diff --check` pass · [EV-005](#ev-005)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and verify all criteria against the final diff · [EV-005](#ev-005)

## 2. Evidence

### EV-001

**Selected packages expose missing imports while summary maps remain usable**

- **Recorded** 2026-12-31 on fc61e78, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `make test-short` passed. The nonempty runner executed `TestCheckExact` and `TestCheckExactUsage` separately. In a fresh API and storage starter, two selections and four arrows passed. Deleting the API to health arrow left three true arrows but exact review exited 1 at `internal/api/dto.go:4`.
- **Passed** M01.VAL02: The nonempty runner passed `TestExactImports` with literal and starter labels, bilingual maps, a root package, a leaf, physical lines, ambiguous nodes, unreadable sources and exhausted limits. Initially the test expected a short label instead of the literal `extra` destination. Corrected the expectation and reran it.
- **Passed** M01.VAL03: `make ci-fast` passed with 89.1% coverage and zero lint issues. With an empty PATH on a copy of Sator, `bin/sator check --exact internal/check --json` checked 12 claims. Removing `CHECK --> SAFEFS` left 10 true arrows and produced one exact finding at `internal/check/check.go:15` across three importing files. Restoring it restored the original JSON. File hashes stayed unchanged during each check.
- **Passed** M01.CLOSE01: `make ci-fast`, `faber adr check 0006`, `faber docs check` and `git diff --check` passed. The default self-check verified 11 arrows.
- **Passed** FINAL01: `make test-portal` passed after retrying with the standard browser temp directory. The first Chrome launch exceeded the Unix socket path limit with a long custom TMPDIR. Reviewed AC-01 through AC-05 against the tests and mutation results.

### EV-002

**Reproduce lost evidence in a partially verifiable review**

- **Recorded** 2026-12-31 on d19bdd4
- **Reopened** M01.TASK01, M01.VAL02, M01.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): An independent CLI control reproduced both blockers. Removing or duplicating a source ID discarded an unrelated stale arrow. A 129-byte import path hid a short omission whether sorted before or after it. All four runs returned incomplete with no findings.
- **Also reopened** M01.CLOSE01, FINAL01

### EV-003

**Preserve independent evidence across ambiguous nodes and unsupported targets**

- **Recorded** 2026-12-31 on d19bdd4, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01
- **Passed** M01.VAL01: `make test-short` and separate nonempty runs of `TestCheckExact` and `TestCheckExactUsage` passed.
- **Passed** M01.VAL02: `TestExactImports` failed first on the two new cases. The nonempty runner then passed it and `TestDiagramSelection`. [REV-001](review.md#rev-001) now keeps the independent arrow while skipping sets with unresolved destinations. [REV-002](review.md#rev-002) keeps representable omissions, counts them against the common limit and leaves incomplete sets uncounted.
- **Passed** M01.VAL03: `make ci-fast` passed with 89.2% coverage and zero lint issues. Repeating all four [EV-002](#ev-002) cases with the compiled CLI preserved each finding. Deleting the Sator arrow still gave 10 true arrows and one selected omission. An offline trial in copies of 11 modules with independent maps detected a synthetic dependency in each of 345 sources and returned to the original report after each restoration.
- **Passed** M01.CLOSE01: `make ci-fast`, `faber adr check 0006`, `faber docs check` and `git diff --check` passed on the repair.
- **Passed** FINAL01: `make test-portal` passed. Compared AC-01 through AC-05 with the revised checks, including unknown endpoints, mixed targets and the shared budget.

### EV-004

**Disambiguate the module root in diagnostic sentences**

- **Recorded** 2026-12-31 on 31086b2
- **Reopened** M01.TASK01, M01.VAL01, M01.VAL02 ([REV-003](review.md#rev-003)): The literal source marker and the sentence terminator read as a parent path. Keep the directory marker in structured fields and clarify the diagnostic text.
- **Also reopened** M01.CLOSE01, FINAL01

### EV-005

**Describe the root in prose while keeping its selector in structured paths**

- **Recorded** 2026-12-31 on 31086b2, uncommitted
- **Repairs** [EV-004](#ev-004)
- **Done** M01.TASK01
- **Passed** M01.VAL01: `make test-short`, `TestCheckExact` and `TestCheckExactUsage` passed. With an empty PATH, the CLI now says “in the module root.” and reports `from` as `.` in JSON. Both runs exited 1 for the missing arrow.
- **Passed** M01.VAL02: The root diagnostic test failed on the old sentence. `TestExactImports` then passed through the nonempty runner, covering root sources, destinations and missing nodes for [REV-003](review.md#rev-003).
- **Passed** M01.VAL03: After an interrupted run, `make ci-fast` completed with 89.3% coverage and zero lint issues. The original Sator mutation, four partial evidence controls and 345 offline checks with individual mutations and restorations passed again.
- **Passed** M01.CLOSE01: `make ci-fast`, `faber adr check 0006`, `faber docs check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed and a final comparison against AC-01 through AC-05 confirmed that the change only clarifies text.
