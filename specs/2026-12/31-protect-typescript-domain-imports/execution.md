<!-- faber:execution v8 en -->

# Execution — protect typescript domain imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:6753fc67eee58b3d745d7a02daa414f5d97ec06640bb037379000adaced0e4b6
     plan.md sha256:62ee9591af19c8a96eb65af8b2c9986fe2ca12b0d2b5d2021e7847db9359dcb9 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Enforce and teach the domain boundary | 8 of 8 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Enforce and teach the domain boundary

- [x] M01.TASK01 (IMP-01): Exercise generated rules and render a local plugin through `internal/templates` · [EV-003](#ev-003)
- [x] M01.TASK02 (IMP-02): Update the pulse-service lesson, README and public and generated guides · [EV-003](#ev-003)
- [x] M01.TASK03: Verify native isolation and both language recipes in the integration suite · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `make test-generated` and verify the original leak and path controls · [EV-003](#ev-003)
- [x] M01.VAL02 (AC-02): Check permitted forms, an unprotected HTTP file and two protected domains · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-03): Run the printed probes in both languages and isolated native `make ci-full` · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Run `make test-example` and prove a mismatched guide fails in a clean checkout · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-portal`, script checks and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` after the last edit and verify no dependency or Go starter changes · [EV-003](#ev-003)
- [x] FINAL02: Inspect the rendered guides and compare their claims with the locked linter's results · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Oxlint now catches the compiled HTTP leak while accepting local type queries**

- **Recorded** 2026-12-31 on ab2d72a, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `make test-generated` rejected all 22 isolated violations at the intended file and rule. The previously clean nested fixture type-checked, then lint reported both lines. The locked linter caught all 13 original negatives and all 37 negatives in a separate expanded matrix.
- **Passed** M01.VAL02: All five original and 17 expanded allowed cases passed. `make typecheck lint` accepted local syntax and an HTTP query outside the domains. `make test-example` rejected Node imports independently in the flags and health files.
- **Passed** M01.VAL03: Both printed probes worked in English and Portuguese. After removal each service passed `make ci-full` under `env -i` with only Node, npm, Git, sh and Make on PATH. Fresh en, pt-BR and pt services kept identical manifests and locks.
- **Passed** M01.VAL04: `make test-example` caught the inclusive deadline and both import violations, then restored a clean lint run. In a disposable checkout a changed guide glob failed the list assertion and removing the type visitor failed `make test-generated`.
- **Passed** M01.CLOSE01: `make ci-fast` passed inside the full gate. `make test-portal`, ShellCheck on both edited scripts, `node --check` on the rule and `git diff --check` passed.
- **Passed** FINAL01: `make ci-full` passed with 88.6% coverage, 26 expected domain and require diagnostics across the controls, and no reported vulnerabilities. No dependency or Go assets changed. `TestStackSelection` verified the plugin stays out of embedded web.
- **Passed** FINAL02: Inspected the stack page, first feature, verification and rationale at 1366 by 768. Both generated portals showed the two source examples. Oxlint accepted the local query and rejected the external one with domain(local-imports).

### EV-002

**Reopen direct require checks for locally bound calls**

- **Recorded** 2026-12-31 on 7a93e01
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01, M01.VAL02 ([REV-001](review.md#rev-001)): A bound require loaded Node HTTP and passed service CI. Check locally bound calls, keep property calls valid and clarify which rule reports each case.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Reject bound require calls without duplicating the built-in rule**

- **Recorded** 2026-12-31 on 7a93e01, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01, M01.TASK02 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001)): The createRequire fixture passed lint before the change. `make test-generated` now type-checks it, then rejects it and five more locally bound variants at the expected file. Removing the call visitor reproduced the original failure in a disposable checkout.
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001)): A separate 28-case check produced exactly one diagnostic on each of 22 restricted calls or assignments and none on six other forms, including an ordinary method. The path matrix kept 17 allowed cases and rejected all 37 violations.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): `make ci-fast` passed in the full gate. `make test-portal`, ShellCheck on both scripts, `node --check` and `git diff --check` passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): `make ci-full` passed at 88.6% coverage with 32 intended diagnostics, including both health and flags. Three fresh language selections kept the original manifests and lockfiles. Go assets remain unchanged.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): Inspected the public stack page and both generated portals at 1366 by 768. The documented distinction held in the 28-case check with 15 local-rule and seven built-in diagnostics.
