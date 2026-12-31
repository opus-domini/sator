<!-- faber:execution v8 en -->

# Execution — review separate import pages

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:abb2222cac51666dc410e799ea5299b00bc95a169b9c9ce21f4df9f105308a4b
     plan.md sha256:e221b14a1f9bfc64e2dfb143afd8ff3bc1d2457bf2a2538b7dc9ac60c9440647 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Preview and require one page | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Preview and require one page

- [x] M01.TASK01 (IMP-01): Select and read a single page within the module · [EV-003](#ev-003)
- [x] M01.TASK02 (IMP-02): Connect both commands and the proposal · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Show a two-page review and propose ADR 0008 · [EV-003](#ev-003)
- [x] M01.VAL01 (AC-01, AC-02, AC-03): Exercise two independent documents and physical evidence · [EV-003](#ev-003)
- [x] M01.VAL02 (AC-01, AC-04): Probe selector syntax and confined reads · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-02, AC-03, AC-05): Follow the guide with a fresh module and two existing summaries · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and `make ci-full` including the generated and example checks · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Keep one named import page independent of the overview**

- **Recorded** 2026-12-31 on 6d3606b, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `TestPageCommand` failed against the old binary interface. All 17 nonempty checks now pass, including `TestImportPage`, `TestPageCommand`, `TestMapCommand`, `TestCheckGeneratedProjects` and `TestCheckExact`. On disposable copies of eleven modules, 345 printed commands passed in Bash with only Sator on PATH. The 1,396 pairs matched the independent inventory. Each source detected a new import and recovered. All 251 non-leaf pages located an edited arrow at its own line.
- **Passed** M01.VAL02: `TestPageSelection`, `TestPageBoundaries` and `TestNeverOpenFIFO` passed. Linux file watches on module inputs confirmed 42 invalid invocations exited 64 without opening go.mod. Five previews opened only go.mod and the source among watched files, even with links or nested paths. A valid named review skipped the default and pin. Three unsafe reviews refused to open the page.
- **Passed** M01.VAL03: Copied the guide's commands in a fresh service. The five-arrow summary and three-claim API review passed independently. A new allowed import passed native lint and tests but failed the API review at client.go:3. Restoration passed. Two existing summaries in scratch copies retained 11 and 43 valid claims while the new pages checked 3 and 34. The latter summary first needed two stale arrows removed. Both detected and recovered from independent edits. Docs checks and `faber adr check 0008` passed.
- **Passed** M01.CLOSE01: `make ci-fast` passed within the full gate with 90.5% coverage and zero lint issues. `faber docs check` and `git diff --check` passed.
- **Passed** FINAL01: `make ci-full` passed, including generated applications, both examples, the installer and the vulnerability check. `make test-portal` passed. The generated scratch portal needed the documented `faber docs init` step to serve the Markdown. After initialization, the sidebar opened the new page with three nodes, two arrows and the exact command.

### EV-002

**Recheck independent findings and the paths in the reference**

- **Recorded** 2026-12-31 on 0b398d6
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01 ([REV-001](review.md#rev-001)): An unknown endpoint or duplicate ID erased a valid stale-arrow finding in ordinary reviews. In 80 isolated variants across two page choices, languages, line endings and orientations, the exact review kept the finding every time and the ordinary review lost it every time.
- **Reopened** M01.TASK03, M01.VAL03 ([REV-002](review.md#rev-002)): The exact review reference still directed readers to the overview for every stale arrow. The CLI reported the selected page.
- **Also reopened** M01.CLOSE01, FINAL01

### EV-003

**Keep resolved arrows and report the actual page**

- **Recorded** 2026-12-31 on 0b398d6, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001)): The new `TestDiagramPartialClaims` and extended `TestPageCommand` failed before the repair. All 19 nonempty checks now pass, including ordinary and exact reports for an unrelated duplicate ID and a missing node. Both formats keep the stale arrow and identify the gap. All 80 ordinary and 80 exact trials now preserve the finding while reporting incomplete. Ambiguous whole pages remain ineligible.
- **Passed** M01.VAL03 ([REV-002](review.md#rev-002)): Corrected the exact review reference. Browser navigation from the guide to the updated instructions and back passed. Both modes point to the chosen Markdown line. Exact mode also points to the missing import at internal/api/dto.go:4. Repeated the full 345-source inventory, 42 invalid page cases, both existing summaries and the generated guide after the repair. All passed, as did `make docs-check` and `faber adr check 0008`.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): `make ci-fast` within `make ci-full` passed with 90.5% coverage, zero lint issues and 19 self-check claims. `faber docs check`, `faber check` and `git diff --check` passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): `make test-portal`, `make ci-full release-check` and all five targets of `make fuzz` passed. The parser fuzz test checks each surviving arrow and the location and category of local node gaps.
