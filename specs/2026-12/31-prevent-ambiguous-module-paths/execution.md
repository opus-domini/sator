<!-- faber:execution v8 en -->

# Execution — prevent ambiguous module paths

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:92b3773377354abc4cb39f18eb2aeac18a8c2a982003692f2fbd4b709996e6a2
     plan.md sha256:fa1ab944662b366b095ebf969b17807d1200bd38824e621b2f3210bd97603fd3 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Protect the generation boundary | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Protect the generation boundary

- [x] M01.TASK01 (IMP-01): Validate the rendered package set and external imports without I/O · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Exercise CLI failure and recovery · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Explain the rule and its cost · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Run `TestRenderProjectModuleCollisions` and `TestCheckGeneratedProjects` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-01, AC-03): Run `TestCLIModuleCollision` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-02, AC-03): Run `make docs-check` and `make test-generated` · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and verify the documented recovery with the built CLI · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Reject only demonstrated external import collisions before handoff**

- **Recorded** 2026-12-31 on 756db16, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The new renderer and CLI tests failed before the fix. Both passed with the nonempty runner, as did `TestCheckGeneratedProjects`, the domain validation and environment tests. In seven profiles, all 76 overlaps returned 64 for preview and creation (152 refusals). All 122 controls generated a project and passed the literal Bash command with only Sator on PATH.
- **Passed** M01.VAL02: `TestCLIModuleCollision` passed the missing-Faber, forced-target, inherited driver prefix, usage envelope and recovery checks. A separate probe recorded no Git or Faber call in either refusal and detected Faber in a successful preview.
- **Passed** M01.VAL03: `make docs-check`, `make test-generated` and `faber adr check 0007` passed. The reference describes both standard and driver conflicts, the override and valid alternatives.
- **Passed** M01.CLOSE01: After separating two proof rows by owning package, `make ci-fast` passed with 90.2% coverage and no lint issues. `faber docs check`, `faber check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed with seven ADRs. The built CLI emitted identical JSON errors for the two modes. The suggested `--module example.com/orders` produced a working API and the printed command checked seven claims with no findings.
