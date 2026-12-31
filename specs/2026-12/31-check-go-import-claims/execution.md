<!-- faber:execution v8 en -->

# Execution — check go import claims

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:1de72fa1c2790f6e21fe3e060ae2733627e9440210ae6a9682bcef165bfcfdff
     plan.md sha256:02bb9de8181e5eb3b41f2cc1cac9d99c30872000d19519574f1e22c3e3a19bdb -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Check explicit claims against bounded local source | 7 of 7 | — |
| M02: Make the review available from the terminal | 0 of 7 | M02.TASK01–TASK03, M02.VAL01–VAL03, M02.CLOSE01 |
| FINAL: Final Validation | 0 of 2 | FINAL01, FINAL02 |

### M01: Check explicit claims against bounded local source

- [x] M01.TASK01: Add the report, diagram reader and source comparison under `internal/check` · [EV-001](#ev-001)
- [x] M01.TASK02: Enforce file kinds and bounded access with `internal/safefs` and add adversarial tests · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-01): Register the package in `.golangci.yml`, `AGENTS.md` and ADR 0005 · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-02): Run `make test-short` with stale, test-only, alias and extra-import controls · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-03): Exercise absent, ambiguous, partial and nested input in `make test-short` · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-05): Run link, special file, cancellation and budget cases in `make test-short` · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber adr check 0005` and `git diff --check` pass · [EV-001](#ev-001)

### M02: Make the review available from the terminal

- [ ] M02.TASK01: Wire `check` into `internal/cli` and the CLI allowlist with report and exit tests
- [ ] M02.TASK02: Test the bilingual matrix and edited starters via `internal/cli` and generated checks
- [ ] M02.TASK03 (IMP-02): Update README, portal, CLI reference, Day 2 guide and internals with examples
- [ ] M02.VAL01 (AC-01): Run `make ci-fast` for the matrix and `make test-generated` for native checks
- [ ] M02.VAL02 (AC-04): Run `make ci-fast` and exercise `bin/sator check` with an empty PATH
- [ ] M02.VAL03 (AC-02, AC-03, AC-05): Check mixed reports and compare historical snapshots read-only
- [ ] M02.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

### FINAL: Final Validation

- [ ] FINAL01: Verify all criteria against the final revision including a local real-world pilot
- [ ] FINAL02: Read rendered documentation and compare it with the command and remaining risks

## 2. Evidence

### EV-001

**A local Go check distinguishes missing imports from missing evidence**

- **Recorded** 2026-12-31 on dd2497d, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `make test-short` passed. `TestStaleImports` found exactly two contradictions among four direct claims, then one and zero after adding the corresponding imports. An aliased, platform-specific import counted. A test-only import did not.
- **Passed** M01.VAL02: `make test-short` passed. Missing or unrelated pages yielded no coverage. Invalid source left one independent finding and one package gap. Nested modules and ambiguous diagrams stayed incomplete. `TestDiagramSelection` caught commented and indented examples before the fix.
- **Passed** M01.VAL03: `make test-short` passed, including named pipe, symlink, unsafe label, cancellation, per-file size and cumulative byte and directory limits. Exact budgets succeeded and smaller limits produced no partial verdict.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 87.8% coverage and zero lint issues. `git diff --check` passed. `faber adr check 0005 --json` returned true and the proposed decision rendered in the portal.
