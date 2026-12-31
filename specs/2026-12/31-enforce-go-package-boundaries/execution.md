<!-- faber:execution v8 en -->

# Execution — enforce go package boundaries

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:3b578f0b43ba2b07fac993a43eae454e3b50d3052c85a3df99836d5fb37d99c5
     plan.md sha256:5ace9c9fa4d833bdaa715296279e7259305f2f7d278765c314fac9b38592b8cd -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Verify both sides of native package boundaries | 8 of 8 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Verify both sides of native package boundaries

- [x] M01.TASK01 (IMP-01): Correct generated lists and exercise compiling imports with the actual pinned linter · [EV-005](#ev-005)
- [x] M01.TASK02 (IMP-02): Extend the executable flags lesson and its source rule with sibling and descendant cases · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Align the Go guides and both languages of generated instructions with the verified policy · [EV-003](#ev-003)
- [x] M01.VAL01 (AC-01): Run TestGoldenImportBoundaries through the non-empty wrapper and check the storage variants · [EV-005](#ev-005)
- [x] M01.VAL02 (AC-02): Test legal imports and ten violations with default, netbox, runtime and errors modules · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-03): Run make test-example and break the guide rule in an isolated checkout · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Check English and Portuguese starters and both lint outcomes without Sator or Faber on PATH · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass · [EV-005](#ev-005)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` with the pinned tools and inspect generated project and example results · [EV-005](#ev-005)
- [x] FINAL02: Run `make docs-check`, inspect the rendered Go guides and verify the documented scope and limits · [EV-005](#ev-005)

## 2. Evidence

### EV-001

**Keep siblings available and enforce production boundaries with native lint**

- **Recorded** 2026-12-31 on 1cc0f60, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestGoldenImportBoundaries first caught the client false positive and five missing metadata diagnostics. The non-empty wrapper now passes both generated modules, with 14 and 15 compiling violations respectively. It also passes all nine TestGoldenGeneratedProjectsCompileTestAndLint profiles and the focused storage and overview tests.
- **Passed** M01.VAL02: Replayed the same legal controls and ten compiling violations per generated CLI with example.com/demo, netbox, runtime and errors modules. make vet passed. All four legal configurations passed lint and all 40 forbidden imports produced the expected file, dependency and rule. The original found 20 of 40 and rejected the client in all four.
- **Passed** M01.VAL03: make test-example passed. In an isolated checkout, restoring a bare CLI prefix failed the imported client control. Removing only the slash entry failed with the missing child diagnostic even though HTTP still failed lint. Restoring the guide passed both examples. The flags harness checks formatting and compilation before checking both imports.
- **Passed** M01.VAL04: Four fresh projects covered en, pt-BR and pt with SQLite, PostgreSQL, MySQL and MariaDB. Verified localized guidance and portal checks. With Sator and Faber absent from PATH and GOPROXY off, all four passed native CI with legal test imports, built with three forbidden production imports each, rejected all 12 by rule and passed lint again after restoration.
- **Passed** M01.CLOSE01: make ci-fast as part of make ci-full, make test-portal, ShellCheck on both example harnesses and scripts/test-generated.sh, and git diff --check passed.
- **Passed** FINAL01: make ci-full passed with 88.8% coverage, zero lint issues, install checks, generated Go, web and TypeScript builds, both feature examples and no govulncheck findings.
- **Passed** FINAL02: make docs-check passed. Verified the rendered Go, Go architecture and first feature guides and a generated Portuguese overview in a browser at 1366 by 768. In a disposable netbox module the linter accepted netbox/shared while go list marked it nonstandard, confirming the documented limit for other dotless paths.

### EV-002

**Reopen the native lint policy after the generated-file controls**

- **Recorded** 2026-12-31 on 351377e
- **Reopened** M01.TASK01, M01.TASK03, M01.VAL01, M01.VAL02, M01.VAL04 ([REV-001](review.md#rev-001)): [EVAL-001](review.md#eval-001) proved that the default generated-file filter suppresses depguard on files the active Go build loads. Recheck production, test and health imports with generated headers, assess the wider lint scope and describe it in both languages.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Keep compiled files marked as generated within the import rules**

- **Recorded** 2026-12-31 on 351377e, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01, M01.TASK03 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001)): Before the change, both ordinary-file controls passed and lint accepted all 29 forbidden imports after adding only the generated header. The non-empty TestGoldenImportBoundaries now passes the legal generated file and all 58 ordinary and generated diagnostics across the two modules. The nine golden profiles and the storage, locale, overview, combination and workflow tests passed.
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001)): Replayed the positive controls and ten compiling violations per module for example.com/demo, netbox, runtime and errors. All four valid projects passed vet and lint. All 40 forbidden imports failed by file, dependency and rule. In a fresh CLI, removing just the generated exclusion setting let a compiled Cobra alias pass ci-fast. Restoring the setting rejected it. A tagged alias passed with its tag inactive and failed with it active.
- **Passed** M01.VAL04 ([REV-001](review.md#rev-001)): Generated four projects in en, pt and pt-BR with the four storage engines. With GOPROXY off and both generators off PATH, native CI passed legal test imports and generated runtime/debug. All four compiled with a generated Cobra alias, SQL child and driver imports, rejected all 12 by rule and passed lint after restoration. In a separate marked file, errcheck reported an ignored Sync error only when the global filter was disabled. Returning the error passed ci-fast.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): make ci-fast within ci-full, make test-portal, ShellCheck on the three scripts and git diff --check passed. Both isolated guide mutations still failed for the intended reasons and the restored examples passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): make ci-full passed with 88.8% coverage, zero lint issues, installer and generated Go, web and TypeScript exercises, both lesson controls and no govulncheck findings.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): make docs-check passed. Inspected the Go, Go architecture and first feature guides and the generated Portuguese overview in a browser. Both generated languages explain the active build, the generated-file setting, other linters and dotless names.

### EV-004

**Reopen the generated import probes after a fixture error**

- **Recorded** 2026-12-31 on 8c97ef5
- **Reopened** M01.TASK01, M01.VAL01 ([REV-002](review.md#rev-002)): A write failure in the ordinary-files subtest reached its parent and prevented the generated-files subtest from running. A directory at the first probe path reproduced the failure and the Go parent-test warning.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-005

**Report fixture errors from the subtest that writes the file**

- **Recorded** 2026-12-31 on 8c97ef5, uncommitted
- **Repairs** [EV-004](#ev-004)
- **Done** M01.TASK01 ([REV-002](review.md#rev-002))
- **Passed** M01.VAL01 ([REV-002](review.md#rev-002)): The non-empty wrapper ran TestGoldenImportBoundaries in a detached checkout with a directory in place of internal/health/http.go and cleanup in the ordinary-files subtest. Before the repair the failure named the parent and skipped the generated-files case. With the same injected failure and the active testing.T, the ordinary subtest failed on the path, the generated subtest passed and the parent-test warning disappeared. The unmodified import suite and six other focused suites, including all storage profiles, passed.
- **Passed** M01.CLOSE01 ([REV-002](review.md#rev-002)): make ci-fast as part of ci-full, make test-portal, ShellCheck on both examples and scripts/test-generated.sh, and git diff --check passed.
- **Passed** FINAL01 ([REV-002](review.md#rev-002)): make ci-full passed with 88.8% coverage and zero lint issues. Checked the installer, generated applications, both examples and the clean govulncheck result.
- **Passed** FINAL02 ([REV-002](review.md#rev-002)): make docs-check passed. Revisited the Go and architecture guides and the first feature page in a browser. The repair touches only the fixture helper and its callers.
