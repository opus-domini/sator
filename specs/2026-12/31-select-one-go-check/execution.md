<!-- faber:execution v8 en -->

# Execution — select one go check

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:844b0f9602dc7a8279e9de24f3252ea102c7939aac9951001fda45581b32107a
     plan.md sha256:3c37069eb698ffa43f047001926c7be67defef11c57221c148b56035aecc64b9 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Expose and verify a focused review | 6 of 6 | — |
| M02: Apply the review to Sator itself | 5 of 5 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Expose and verify a focused review

- [x] M01.TASK01: Add selection in `internal/check` and `internal/cli` with independent mutation tests · [EV-004](#ev-004)
- [x] M01.TASK02 (IMP-01): Update command help, README, Day 2 guide, CLI reference and proof table · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `make test-short` on a missing, retitled, broken, stale and restored map · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `make ci-fast` on JSON errors, flags, exact IDs and default coverage · [EV-004](#ev-004)
- [x] M01.VAL03 (AC-03): Observe opens for each selection and run with missing tools and broken inputs · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass · [EV-004](#ev-004)

### M02: Apply the review to Sator itself

- [x] M02.TASK01 (IMP-03): Replace the chart with `docs/architecture/overview.md` and update navigation · [EV-002](#ev-002)
- [x] M02.TASK02 (IMP-02): Wire Makefile, `AGENTS.md` and `scripts/test-generated.sh` to the current binary · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-04): Compare the map to `go list` and mutate a disposable copy in `make self-check` · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-03, AC-04): Run `make test-generated` and verify native builds remain independent · [EV-002](#ev-002)
- [x] M02.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass · [EV-002](#ev-002)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` and recheck isolated reads on the integrated binary · [EV-004](#ev-004)
- [x] FINAL02: Verify the rendered guide, import map and CLI reference against working commands · [EV-004](#ev-004)

## 2. Evidence

### EV-001

**Require evidence from a single named check without reading unrelated inputs**

- **Recorded** 2026-12-31 on e37d47e, uncommitted
- **Done** M01.TASK01, M01.TASK02
- **Passed** M01.VAL01: `TestCheckOnly` initially failed with exit 64. `make test-short` now passes the generated API and storage exercise. A stale arrow yields findings, a broken target yields incomplete, and a removed or retitled diagram gives no coverage. Restoring the map reproduced the original clean report even with malformed TOML.
- **Passed** M01.VAL02: `make ci-fast` passed, including the default combined matrix, both exact IDs, completions and all usage errors. The missing value in `check --only --json` initially swallowed the JSON flag. It now returns one usage envelope with exit 64. A valid pin can still satisfy the general review when the diagram is absent.
- **Passed** M01.VAL03: Observed actual file opens with inotify on an isolated starter and empty PATH. The toolchain selection opened the root, go.mod and mise.toml only. The import selection opened the module, overview and relevant production sources without opening mise.toml. Separate malformed-input controls did not affect the other check.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 88.6% coverage and no lint issues after extracting the module reader. `make test-portal` and `git diff --check` passed.

### EV-002

**Exercise the import review on Sator's own package map and on fresh Go starters**

- **Recorded** 2026-12-31 on 95544c0, uncommitted
- **Done** M02.TASK01, M02.TASK02
- **Passed** M02.VAL01: A new detached checkout with no bin/sator passed `make -j2 self-check`. Eight package nodes and 11 distinct arrows matched the import pairs from `go list` on Linux. Reversing the CLI to check edge failed on the exact source line, and changing the title failed for no coverage while the pin stayed healthy. Restoring the page passed. Removed the disposable checkout.
- **Passed** M02.VAL02: `make ci-full` ran `make test-generated`. Five fresh Go applications passed both selections separately before setup with empty PATH. Native Go, embedded web and standalone TypeScript build and test workflows passed. `shellcheck scripts/test-generated.sh` passed.
- **Passed** M02.CLOSE01: The first CI run caught a missing navigation category. Registered the architecture directory under the reference section. Three focused docs contract tests passed, including rejection of a misplaced map. `make ci-full` passed with 88.6% coverage and no lint issues. `make test-portal` and `git diff --check` passed.
- **Passed** FINAL01: Full CI passed including installation, examples and the vulnerability scan. Inotify confirmed isolated reads again. On the 18 pilot exports and 182 two-file inputs each selected row matched the combined result exactly and produced the correct individual exit code. These test sets overlap.
- **Passed** FINAL02: Read the guide, CLI reference, internals link and new map in the portal. Inspected the diagram inline at 1366 by 768 and in fullscreen. The documented command output passed in `TestDocumentedWorkflow`. The page explains that checking existing arrows cannot detect omissions.

### EV-003

**Align shell suggestions with the single-use selector**

- **Recorded** 2026-12-31 on 9701a14
- **Reopened** M01.TASK01, M01.VAL02 ([REV-001](review.md#rev-001)): Completion offered a second --only even though a second selection is invalid. Verify both value forms and preserve usage errors.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-004

**Offer the selector once and keep both ID completions**

- **Recorded** 2026-12-31 on 9701a14, uncommitted
- **Repairs** [EV-003](#ev-003)
- **Done** M01.TASK01 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001)): `TestCheckOnlyCompletion` failed when the flag was offered twice, then caught a parsing error caused by Cobra parsing twice during completion. The final callback collects values and validates only on execution. The completion, usage and selected-check tests passed through nonempty filters. The binary still suggests --json and rejects repeated --only with one JSON usage error and exit 64.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): `make ci-full` included a passing `ci-fast` with 88.6% coverage and zero lint issues. `make test-portal` and `git diff --check` passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): Integrated checks passed. Inotify confirmed separate input sets. Both selections matched their combined rows on the 200 test inputs. The map comparison and the two self-check mutations passed again in a detached checkout.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): The unchanged rendered examples still match `TestDocumentedWorkflow`. The CLI lists a single --only ID and both value forms complete without advertising another selection or emitting parser diagnostics.
