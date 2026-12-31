<!-- faber:execution v8 en -->

# Execution — keep go import maps readable

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:94163ab3927f9503e0a0d296e6233ebc7ce4381489021df45640ea7184e94cd3
     plan.md sha256:40c7fc9d66be6f6c22fe9fd3c258a9c2761d4d1bd65f99b67eb03dae9e78f80c -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Choose the direction without changing claims | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Choose the direction without changing claims

- [x] M01.TASK01 (IMP-01): Determine the header from the ordered list of new destinations · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Check either header with unchanged import rules · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Update CLI reference and day-two guide · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `TestImportMap` and `TestImportMapLayout` via the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `TestDiagramSelection` and round-trip both layouts · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Compare generated Markdown with the original browser samples · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and confirm Sator’s own review still checks all selected packages · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Use the destination count to choose a readable layout**

- **Recorded** 2026-12-31 on 6cd280e, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `TestImportMap` and `TestImportMapLayout` passed with nonempty filters. Compared human and JSON output with the old executable and independent inventories on 345 single and 277 grouped selections. Only the 62 single and 177 grouped maps with six or more destinations outside the selection changed, each by exactly the header.
- **Passed** M01.VAL02: `TestDiagramSelection` passed. The new test first failed when rechecking a rotated diagram. Both orientations now agree on stale and omitted imports. On 11 disposable modules all 345 individual proposals passed, detected one added dependency and passed again after restoration. The 256-node, 512-arrow fixture passed with 640 claims. An oversized module and invalid inputs returned errors without proposals.
- **Passed** M01.VAL03: `make docs-check` passed in ci-fast. Rendered both binaries’ output on one page. After waiting for CSS transitions, the label boxes at 1, 12 and 67 destinations measured 17, 17 and 17 px on desktop (previously 17, 8, 2). At 390 px they measured 17, 15 and 9 px (previously 17, 3, 1). These settled mobile measurements supersede the initial mid-transition sample. The largest desktop drawing required 4079 px vertically.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.2% coverage and no lint issues. `faber docs check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. Self-check reported 19 claims across all eight selected packages with zero findings.
