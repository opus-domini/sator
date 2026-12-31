<!-- faber:execution v8 en -->

# Execution — verify fresh go import maps

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:d7bdd6ed63dfac88e946db0a05e7aa09203f52213f47249fb695787c9d846bbe
     plan.md sha256:7377b8f4e77d41a88930ad2b9500aa28712f9031e2428461a1d3c2d5059b1ada -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Verify fresh Go projects before the first edit | 0 of 7 | M01.TASK01–TASK03, M01.VAL01–VAL03, M01.CLOSE01 |
| FINAL: Final Validation | 0 of 1 | FINAL01 |

### M01: Verify fresh Go projects before the first edit

- [ ] M01.TASK01 (IMP-01): Align the generated map, command and template checks in both languages · reopened in [EV-002](#ev-002)
- [ ] M01.TASK02 (IMP-02): Check actual source directories against the printed selection and test a dashed mutation · reopened in [EV-002](#ev-002)
- [ ] M01.TASK03 (IMP-03): Update the guide, published reports and example harness · reopened in [EV-002](#ev-002)
- [ ] M01.VAL01 (AC-01, AC-02): Exercise the template and CLI matrices and the extended storage trial · reopened in [EV-002](#ev-002)
- [ ] M01.VAL02 (AC-03, AC-04): Run `TestStarterAdapterArrow` through the nonempty runner and `make docs-check` · reopened in [EV-002](#ev-002)
- [ ] M01.VAL03 (AC-02, AC-04): Run `make test-generated test-example` · reopened in [EV-002](#ev-002)
- [ ] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · reopened in [EV-002](#ev-002)

### FINAL: Final Validation

- [ ] FINAL01: Run `make test-portal` and inspect the import diagram of a generated project with all capabilities · reopened in [EV-002](#ev-002)

## 2. Evidence

### EV-001

**Verify every generated Go source with the command printed beside its map**

- **Recorded** 2026-12-31 on 54682a8, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The solid-only equality test rejected the old adapter arrows. The nonempty runner then passed `TestRenderProjectArchitectureOverviewAllCombinations`, `TestCheckGeneratedProjects`, `TestRenderProjectArchitectureOverview` and `TestStarterWorkflowOwnership`. The extended trial repeated all 320 fresh projects. Every documented command matched the independent directory list and passed with empty PATH, covering 2,558 arrows and 2,176 source selections.
- **Passed** M01.VAL02: `TestStarterAdapterArrow` failed first on the old maps, then passed in both languages via the nonempty runner. Changing only the storage arrow left four valid claims and caused one exact finding in the command. Restoration recovered the original JSON. `TestCheckExact`, `TestCheckOnly` and `make docs-check` also passed.
- **Passed** M01.VAL03: `make test-generated test-example` passed. Five generated Go configurations verified 2, 4, 4, 8 and 13 arrows before dependency installation. The feature lesson verified 11 arrows and detected a reversal and missing coverage. The native Go, web and TypeScript checks and both lessons passed their controls.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.1% coverage and no lint issues. `faber docs check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. Initialized the portal in a separate generated Portuguese project with all options, ran `faber docs check` and inspected it in a browser at 1366 by 768. The nine nodes and 13 arrows fit at natural size. Omarchy stood alone and the two storage callers pointed to the adapter.

### EV-002

**Reopen the fresh starter command after independent review**

- **Recorded** 2026-12-31 on f0df4ae
- **Reopened** M01.TASK01–TASK03, M01.VAL01–VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): An accepted module can overlap a standard or third-party import. A broken line continuation can also evade the selection test. Resolve the generation contract in a linked specification before verifying both cases.
- **Also reopened** M01.CLOSE01, FINAL01
