<!-- faber:execution v8 en -->

# Execution — distinguish import diagrams

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:2df589cc40a8521ee8816f108db0ce6ce564f1289dc9393daebab8def7d2fe82
     plan.md sha256:8bdba6396244f85ffd18dd88d2294aa0b19de0e0f4a92d845ecea5787a1319ef -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Distinguish accessible titles without losing import evidence | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Distinguish accessible titles without losing import evidence

- [x] M01.TASK01 (IMP-01): Qualify every explicitly named preview · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Inspect qualified maps and report stale qualifiers · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Align CLI help, the day-two guide and the reference · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `TestImportPageTitles` and `TestPageCommand` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `TestImportTitleReview`, `TestDiagramSelection` and `TestPageCommand` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Run the copied guide commands and build both pages in the site that rejected a duplicate title · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full release-check` and `make test-portal` · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Verify named diagrams in a portal that requires distinct titles**

- **Recorded** 2026-12-31 on 3a6ac9d
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `TestImportPageTitles` and `TestPageCommand` first failed with plain titles. Both passed via the nonempty runner. Compared 24 text and JSON outputs using en, pt and pt-BR with the default and seven explicit choices, including a shared basename, case variants and a 128-byte path. All 48 ordinary and exact checks passed without modifying the selected page.
- **Passed** M01.VAL02: `TestImportTitleReview` first missed the qualified map, then reproduced a toolchain-only pass when just the marker remained. It now passes with `TestDiagramSelection` and `TestPageCommand`. In 336 combined mutations the gap and independent finding were on the physical title and arrow lines. Every restored page passed. Linux file watches confirmed that a stale qualifier did not open the file it named. Repeated 42 invalid selector cases and both modes on 80 partial maps.
- **Passed** M01.VAL03: Copied and ran the day-two commands in a new Go service. The detail check caught an import that passed native lint and tests. In the existing portal, the overview and detail passed 43 and 34 checks on a disposable copy. Its build produced 153 files and all eight portal tests passed. On loopback the browser opened two distinct enlarged diagrams and returned to the overview. The new service also rendered its qualified title with two arrows.
- **Passed** M01.CLOSE01: `make ci-fast` within `make ci-full` passed with 90.5% coverage, zero lint issues and 19 self-check claims. `faber docs check`, `faber check` and `git diff --check` passed.
- **Passed** FINAL01: `make ci-full release-check`, `make test-portal` and all five targets of `make fuzz` passed. Across disposable copies of eleven modules, all 345 named selections agreed with the independent inventory of 1,396 pairs. Each detected an added import and passed after restoration. All 251 non-leaf cases identified a stale arrow. Trials ran locally on Linux.
