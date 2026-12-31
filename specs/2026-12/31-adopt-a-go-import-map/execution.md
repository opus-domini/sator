<!-- faber:execution v8 en -->

# Execution — adopt a go import map

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:eed94ad6fcf2f7a3d638e8b57478908762c1ffaecc12c74aa76f79754ad0c6d7
     plan.md sha256:5aafaf4c080dae00b978d1ce7d14fe91dc01566f02d84b86d71478c141db807d -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Review one real dependency without a public label | 8 of 8 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Review one real dependency without a public label

- [x] M01.TASK01 (IMP-01): Update legend validation and exercise full, short and mixed legends · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Update help, human output, Day 2 and the reference with CLI tests · [EV-001](#ev-001)
- [x] M01.TASK03: Prove the same example and its reversal in actual module source copies · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run focused bilingual and ambiguity tests and reverse the short map · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `make docs-check` and try the help recipe with no tools on PATH · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Exercise mixed results and both selectors in real CLI tests · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Run the 128 generated cases and compare historical and current reports · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` and `make fuzz` on the completed change · [EV-001](#ev-001)
- [x] FINAL02: Inspect both rendered pages and reject a mismatched example in a disposable checkout · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Adopt and qualify the first covered check**

- **Recorded** 2026-12-31 on a5dd83e, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestInternalOnlyMap, TestConflictingLegends and TestDiagramSelection passed through the non-empty test wrapper. They cover both languages, unused and forward public labels, short and full maps, reversal and competing adjacent legend text. Before the change a valid short map returned unknown_mapping.
- **Passed** M01.VAL02: make docs-check and TestDocumentedWorkflow passed. Copied the identical help and guide recipe into ten isolated module source samples with no public tree. With an empty PATH all ten checked one real import, reported the reversed arrow on line 7, then returned clean after restoration. Paths, contents and timestamps stayed unchanged across each review.
- **Passed** M01.VAL03: TestCheckToolchainCoverage, TestCheckMixedResults and TestCheckOnly passed through the wrapper. On eleven local modules the human reports qualified exactly eight clean combined summaries and none of 22 focused summaries. All 18 reports without map coverage pointed to help.
- **Passed** M01.VAL04: TestCheckGeneratedProjects passed 128 cases. Compared combined and both selected JSON reports against the pre-change executable on 182 pin inputs, 18 targeted snapshots and eleven current modules. All 633 outputs and exit codes agreed byte for byte with an empty PATH.
- **Passed** M01.CLOSE01: make ci-fast as part of make ci-full, make test-portal and git diff --check passed.
- **Passed** FINAL01: make ci-full passed with 88.8% coverage, generated and example checks, install tests and no govulncheck findings. All five make fuzz targets passed for 15 seconds each.
- **Passed** FINAL02: Verified the Day-2 guide and CLI reference at 1366 by 768. A new project rendered the copied snippet with both nodes and the arrow in the page and fullscreen, passed faber docs check and verified its import offline. In a separate checkout make docs-check rejected a changed snippet and a missing coverage qualifier separately, then passed on restoration.
