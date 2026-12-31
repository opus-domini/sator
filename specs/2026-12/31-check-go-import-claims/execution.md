<!-- faber:execution v8 en -->

# Execution — check go import claims

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:1de72fa1c2790f6e21fe3e060ae2733627e9440210ae6a9682bcef165bfcfdff
     plan.md sha256:02bb9de8181e5eb3b41f2cc1cac9d99c30872000d19519574f1e22c3e3a19bdb -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Check explicit claims against bounded local source | 7 of 7 | — |
| M02: Make the review available from the terminal | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Check explicit claims against bounded local source

- [x] M01.TASK01: Add the report, diagram reader and source comparison under `internal/check` · [EV-004](#ev-004)
- [x] M01.TASK02: Enforce file kinds and bounded access with `internal/safefs` and add adversarial tests · [EV-004](#ev-004)
- [x] M01.TASK03 (IMP-01): Register the package in `.golangci.yml`, `AGENTS.md` and ADR 0005 · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-02): Run `make test-short` with stale, test-only, alias and extra-import controls · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-03): Exercise absent, ambiguous, partial and nested input in `make test-short` · [EV-004](#ev-004)
- [x] M01.VAL03 (AC-05): Run link, special file, cancellation and budget cases in `make test-short` · [EV-004](#ev-004)
- [x] M01.CLOSE01: `make ci-fast`, `faber adr check 0005` and `git diff --check` pass · [EV-004](#ev-004)

### M02: Make the review available from the terminal

- [x] M02.TASK01: Wire `check` into `internal/cli` and the CLI allowlist with report and exit tests · [EV-002](#ev-002)
- [x] M02.TASK02: Test the bilingual matrix and edited starters via `internal/cli` and generated checks · [EV-002](#ev-002)
- [x] M02.TASK03 (IMP-02): Update README, portal, CLI reference, Day 2 guide and internals with examples · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-01): Run `make ci-fast` for the matrix and `make test-generated` for native checks · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-04): Run `make ci-fast` and exercise `bin/sator check` with an empty PATH · [EV-002](#ev-002)
- [x] M02.VAL03 (AC-02, AC-03, AC-05): Check mixed reports and compare historical snapshots read-only · [EV-004](#ev-004)
- [x] M02.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass · [EV-004](#ev-004)

### FINAL: Final Validation

- [x] FINAL01: Verify all criteria against the final revision including a local real-world pilot · [EV-004](#ev-004)
- [x] FINAL02: Read rendered documentation and compare it with the command and remaining risks · [EV-004](#ev-004)

## 2. Evidence

### EV-001

**A local Go check distinguishes missing imports from missing evidence**

- **Recorded** 2026-12-31 on dd2497d, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `make test-short` passed. `TestStaleImports` found exactly two contradictions among four direct claims, then one and zero after adding the corresponding imports. An aliased, platform-specific import counted. A test-only import did not.
- **Passed** M01.VAL02: `make test-short` passed. Missing or unrelated pages yielded no coverage. Invalid source left one independent finding and one package gap. Nested modules and ambiguous diagrams stayed incomplete. `TestDiagramSelection` caught commented and indented examples before the fix.
- **Passed** M01.VAL03: `make test-short` passed, including named pipe, symlink, unsafe label, cancellation, per-file size and cumulative byte and directory limits. Exact budgets succeeded and smaller limits produced no partial verdict.
- **Passed** M01.CLOSE01: `make ci-fast` passed with 87.8% coverage and zero lint issues. `git diff --check` passed. `faber adr check 0005 --json` returned true and the proposed decision rendered in the portal.

### EV-002

**The CLI identifies stale arrows in a live module without running project tools**

- **Recorded** 2026-12-31 on c25afa2, uncommitted
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01: `make ci-fast` passed including 128 real generations across 64 combinations per language and four storage engines. Every plain solid arrow was checked. `make test-generated` also passed, checking five Go starters with empty PATH before fetching dependencies and exercising native builds.
- **Passed** M02.VAL02: `make ci-fast` passed including text and JSON, usage and operational errors and a handoff with an empty PATH. `env -i PATH="" ./bin/sator check` on a generated API module with storage reported four checked claims, no findings and exit 0. An invalid `--dir` before `--json` now returns one usage envelope on stdout.
- **Passed** M02.VAL03: The compiled command ran five times on each of six historical snapshots with an empty PATH. Reports were byte-identical per snapshot and a digest of paths, contents and modification times was unchanged. The two earlier snapshots had zero findings among 11 and 45 arrows. All four later snapshots had the same two stale arrows among 45. A separate broken source left an independent contradiction visible with exit 1 and status `incomplete`.
- **Passed** M02.CLOSE01: `make ci-fast` passed with 88.3% coverage and zero lint issues. `make test-portal` and `git diff --check` passed.
- **Passed** FINAL01: `make ci-fast`, `make test-generated` and the six-snapshot pilot passed after the final CLI edit. These are two retained contradictions in one evolved project. Repetition measures reproducibility, not new discoveries or adoption.
- **Passed** FINAL02: The guide exercise reproduced one incorrect arrow and returned to clean after restoring it in `TestDocumentedWorkflow`. Read the rendered portal home, rationale, Day 2 guide, CLI contract, internals and ADR. Inspection remains scoped to declared arrows in a stable source tree.

### EV-003

**Reopen diagram selection and shared read limits after independent controls**

- **Recorded** 2026-12-31 on ed450e1
- **Reopened** M01.TASK01, M01.VAL02 ([REV-001](review.md#rev-001), [REV-003](review.md#rev-003)): Conflicting legends and literal Markdown blocks can make the selected diagram misleading.
- **Reopened** M01.TASK02, M01.VAL03 ([REV-002](review.md#rev-002)): An over-budget listing leaves its entries available for later directories.
- **Reopened** M02.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): Exercise mixed and historical inputs again with the corrected reader.
- **Also reopened** M01.CLOSE01, M02.CLOSE01, FINAL01, FINAL02

### EV-004

**Read actual Markdown diagrams and charge each listed entry once**

- **Recorded** 2026-12-31 on ed450e1, uncommitted
- **Repairs** [EV-003](#ev-003)
- **Done** M01.TASK01 ([REV-001](review.md#rev-001), [REV-003](review.md#rev-003))
- **Done** M01.TASK02 ([REV-002](review.md#rev-002))
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001), [REV-003](review.md#rev-003)): `TestConflictingLegends` and `TestDiagramSelection` reproduced the false verdicts before repair. `make test-short` now passes both legend orders and separators, literal HTML, indented comments, quoted diagrams and multiple candidates.
- **Passed** M01.VAL03 ([REV-002](review.md#rev-002)): `TestSharedEntryLimit` reproduced the reused budget. `make test-short` passed. Three real directories with 9,998 + 1 + 1 entries verified all three claims. With 9,999 + 2 + 1, only the first package was checked and the remaining two reported gaps.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): `make ci-full` included a passing `ci-fast` with 88.3% coverage and zero lint issues. `faber adr check 0005` and `git diff --check` passed.
- **Passed** M02.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): Five empty-PATH runs on each of six historical snapshots reproduced the prior clean and stale results without changing inputs. An invalid Go file still left one independent finding visible alongside an `invalid_go` gap on exit 1 with no stderr.
- **Passed** M02.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): `make ci-full`, `make test-portal` and `git diff --check` passed with the new reader and CLI documentation.
- **Passed** FINAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): All five native fuzz targets passed for 15 seconds each. Full CI passed including installer, emitted starters, examples and vulnerability checks. The six-snapshot pilot retained exactly two distinct stale arrows.
- **Passed** FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): Verified the rendered CLI reference against the compiled command. It explains the supported Markdown blocks and bounded source evidence. The documented mutation still passes in `make ci-full`.
