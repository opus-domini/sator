<!-- faber:execution v8 en -->

# Execution — cover typescript module extensions

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:01afe0b66fed0e83e9e9023e087094f1b8518782cd7cfae48b5f106f0cc566e0
     plan.md sha256:64791936c8a087a925356c811f2ca686a1867144c9d4553e95e3d866a694df21 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Match the TypeScript modules used by the domain | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Match the TypeScript modules used by the domain

- [x] M01.TASK01 (IMP-01): Extend the generated Oxlint override to all three suffixes · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Exercise compiled and declaration imports and independent controls · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update the two localized overviews and working lesson · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Run `make test-generated` with separate mutations · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02, AC-03): Run `make test-example` and a fresh isolated application trial · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Check both language outputs and their upgrade instructions · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check`, ShellCheck on edited scripts and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and confirm the updated pattern in the rendered TypeScript guidance · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Enforce local imports in TypeScript module and declaration files**

- **Recorded** 2026-12-31 on b36111b, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The new `make test-generated` control first failed because the old linter accepted the emitted module. After the change both status references and their `.mjs` and `.cjs` targets were present. Lint rejected the HTTP import and direct require separately for each suffix and the three declaration probes. Both valid siblings passed the compiled loopback test. The localized service checks passed.
- **Passed** M01.VAL02: `make test-example` caught all six separate edits across health and flags and ran the full native gate after restoration. Fresh isolated Portuguese services generated from the branch and from the prior release with only the documented override change rejected both explicit module imports and external type queries. The local and transport controls passed in both services.
- **Passed** M01.VAL03: The nonempty runner passed `TestStarterADRFormatAndTypeScriptHardening` and `TestStarterWorkflowOwnership`. `make docs-check` passed within `make ci-fast`. Both generated pages contained the same scope and their working upgrade probes.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.2% coverage, zero lint issues and nineteen import claims. Both edited scripts passed ShellCheck. `faber docs check`, `faber check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. In a browser the reference and both localized overviews showed the brace pattern. The two generated pages also displayed the flags example, local and remote type probes and a working diagram.
