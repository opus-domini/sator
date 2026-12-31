<!-- faber:execution v8 en -->

# Execution — preview go import maps

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:1c5799f6db2753acf707af3c36706a9741a1579b1381420028c1ec7130788e19
     plan.md sha256:01d6feb7acd03de688fdc444a23b0af825500839e69f88533063a839c62ea48c -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Preview and verify a selected map | 7 of 7 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Preview and verify a selected map

- [x] M01.TASK01 (IMP-01): Collect direct imports, format a supported block and test its limits and round trip · [EV-003](#ev-003)
- [x] M01.TASK02 (IMP-02): Expose `sator map`, help and the structured result and test both output modes · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Update README, Day-2 guide, architecture and reference pages · [EV-003](#ev-003)
- [x] M01.VAL01 (AC-01, AC-02, AC-03, AC-04): Run `TestImportMap` with the nonempty test runner · [EV-003](#ev-003)
- [x] M01.VAL02 (AC-01, AC-02, AC-03): Exercise `TestMapCommand` and `make test-short` · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-01, AC-02, AC-04): Try compiled previews against an independent parser inventory · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-portal` and inspect actual preview diagrams in both languages in a disposable portal · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Preview selected Go imports with the evidence and command to verify them**

- **Recorded** 2026-12-31 on 85e9c25, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The nonempty runner passed `TestImportMap` and `TestNeverOpenFIFO`. Both languages round-tripped a root, repeated imports, distinct targets sharing a basename and a leaf. The 256-node, 512-arrow proposal with maximum-length labels fit the text budget. Each one-over case returned no Markdown.
- **Passed** M01.VAL02: `TestMapCommand`, `TestCheckExactUsage`, `make test-short` and `make docs-check` passed. The initial expectation omitted the build metadata import at `internal/api/server.go:13`. Verified both targets in a fresh starter, corrected the expectation and split the proof table by test package. The CLI ran the copied command offline and detected a new dependency.
- **Passed** M01.VAL03: With empty PATH on disposable module copies, all 345 per-source previews agreed with the independent inventory on 1,396 pairs, files and lines. All passed exact review, detected one added dependency each and passed after restoration. Ten whole-module selections also round-tripped. The 702-pair selection returned only an operational error.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.0% coverage and no lint issues. `faber docs check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. A separate portal at 1366 by 768 rendered an English preview, a Portuguese preview and an isolated leaf at natural widths with 1, 6 and 0 edges. A synthetic boundary case also rendered all 256 nodes and 512 arrows. Its 45,699-character diagram passed 640 exact claims but required zoom to read.

Rendering within the text budget does not ensure readability. In a separate single-source experiment, 12 synthetic targets required 1,949 pixels of width in a top-down diagram and 377 pixels left to right. The current parser only accepts top-down import maps. Review other orientations separately.

### EV-002

**Reproduce invalid language masking and ambiguous JSON evidence**

- **Recorded** 2026-12-31 on 87da27e
- **Reopened** M01.TASK02, M01.VAL02 ([REV-001](review.md#rev-001)): An invalid or empty `--lang` followed by `--lang en` succeeded in an independent invocation. A later language should not override malformed input.
- **Reopened** M01.TASK01, M01.TASK03, M01.VAL01, M01.VAL03 ([REV-002](review.md#rev-002)): Two different file names produced the same JSON path at line 2. Reject unrepresentable paths in the shared evidence reader and explain this limitation in the reference.
- **Also reopened** M01.CLOSE01, FINAL01

### EV-003

**Keep malformed flags and unrepresentable paths out of the map**

- **Recorded** 2026-12-31 on 87da27e, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `TestImportMap`, `TestNeverOpenFIFO` and `TestMapFilenameEvidence` passed through the nonempty runner. The Linux filename control failed before the fix. [REV-002](review.md#rev-002) now returns one operational error for a non-test Go filename with invalid UTF-8. A real replacement character in the name still maps to its exact file on line 2.
- **Passed** M01.VAL02: The new language cases in `TestMapCommand` failed before the fix. The nonempty runner and `make test-short` passed after fixing [REV-001](review.md#rev-001). Invalid, empty and repeated valid values followed by another language now give exit 64 even with a missing root. Rechecked the corresponding JSON envelopes with the compiled CLI.
- **Passed** M01.VAL03: The offline comparison against the independent parser passed again for 345 packages and 1,396 import pairs, including all individual additions and restorations. Ten larger proposals passed as well. The 702-pair request returned no proposal.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 90.1% coverage and no lint issues. `faber docs check` and `git diff --check` passed.
- **Passed** FINAL01: `make test-portal` passed. The copied English, Portuguese and leaf proposals rendered again at natural width in a separate browser session.
