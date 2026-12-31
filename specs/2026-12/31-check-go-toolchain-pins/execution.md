<!-- faber:execution v8 en -->

# Execution — check go toolchain pins

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:aef681bf83d94e2f3ce1a8666e5f05e2335e31cfd7534414a0dc075b4aca1cb1
     plan.md sha256:eedbe1cb5e044732962e2b59229ab5c450dea221e5dea1dbe6436a01a374ceab -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Compare exact pins and expose the scope of both checks | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Compare exact pins and expose the scope of both checks

- [x] M01.TASK01 (IMP-01): Add TOML parsing to `internal/check`, `go.mod`, notices and the lint allowlist · [EV-001](#ev-001)
- [x] M01.TASK02: Combine results and cover the CLI, offline controls and bilingual generation matrix · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-02): Update the README, portal, CLI reference, Day 2 guide and proof table · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `make test-short` on version controls and replay 182 file pairs offline · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `make ci-fast` on mixed reports and test both outputs with empty PATH · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Run `make test-short` on TOML, secrets, symlinks, selectors and size limits · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` and verify both checks across 18 snapshots from four projects · [EV-001](#ev-001)
- [x] FINAL02: Read the rendered reference and compare the example and limitations to real output · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**Compare the project pin to its own minimum and keep skipped checks visible**

- **Recorded** 2026-12-31 on 723b9e9, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `TestGoToolchain` initially reproduced `no_coverage` for lower pins. `make test-short` now passes the lower, equal, newer, double-digit patch, two-part minimum and suggested toolchain controls. With empty PATH all 182 isolated pairs from ten histories matched the independent TOML and numeric expectations, including exactly five lower pins in three episodes.
- **Passed** M01.VAL02: `make ci-full` included a passing `ci-fast` and the bilingual matrix verified both checks on 128 generated projects. Real empty-PATH runs matched text and JSON for one skipped check, two skips, two findings and incomplete evidence alongside a finding. A missing overview did not hide a lower pin.
- **Passed** M01.VAL03: `make test-short` passed the case-sensitive TOML, selector, duplicate, malformed input, unsupported minimum, symlink and oversize controls. The binary accepted a 2 MiB configuration, rejected one extra byte, a FIFO and a symlink, and exposed no value from a broken environment section. Input digests remained unchanged.
- **Passed** M01.CLOSE01: `make ci-full` passed with 88.4% coverage and zero lint issues. `make test-portal` and `git diff --check` passed.
- **Passed** FINAL01: Full CI passed, including generated apps, installer, example mutations and vulnerability checks. Five offline runs per snapshot across 18 snapshots from four projects returned byte-identical JSON per snapshot with unchanged files and modification times. They detected the same two stale arrows and three pin episodes. The historical samples overlap the pair survey and do not measure adoption.
- **Passed** FINAL02: Read the rendered portal, guide, CLI contract and proof table. `TestDocumentedWorkflow` raised and restored the patch minimum as well as changing and restoring an arrow. Each edit produced the expected finding and each restoration recovered the original JSON. The local Sator checkout exercised just the pin, as indicated by the import row.
