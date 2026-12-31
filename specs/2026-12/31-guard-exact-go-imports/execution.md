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

- [x] M01.TASK01 (IMP-01): Extend `internal/check` and its diagram, source and confinement tests · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Wire selector parsing and reports in `internal/cli` and cover usage errors · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update the CLI reference, Day-2 guide and ADR catalog with ADR 0006 · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-03, AC-04): Exercise the command with `make test-short` · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02, AC-05): Run `TestExactImports` through `scripts/go-test-nonempty.sh` · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-01, AC-02, AC-03, AC-04, AC-05): Run `make ci-fast` and a compiled mutation · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber adr check 0006` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and verify all criteria against the final diff · [EV-001](#ev-001)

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
