<!-- faber:execution v8 en -->

# Execution — verify http status contract

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:7d5b359a91a028cc2107a2848aae971bf82cd6c2a0429dc88dad58b01526544d
     plan.md sha256:b9c713842f79f8f1d7b0e50f21449f398accbedb519e6f8be1c9069269daa20d -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Verify the Go and React status exchange | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Verify the Go and React status exchange

- [x] M01.TASK01 (IMP-01): Share wire assertions across success and storage failure in `assets/api/server_test.go.tmpl` · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Check status responses and replace the export-only test in `assets/web/spa/src/App*.tsx.tmpl` · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Add mutation controls, localized quickstarts and a guide to testing contracts · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run the generated `TestServerHealthEndpoints` before and after both tag mutations · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `make test-web` and `make build-web` on the generated app · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-03): Verify localized guidance and native independence · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Run `make test-generated test-example` and `make test-portal` · [EV-003](#ev-003)
- [x] FINAL02: Compare a live loopback diagnostic response with the status rendered by its embedded SPA · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Verify the emitted status keys and the real rendered response**

- **Recorded** 2027-01-01 on 57f5ee0, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestServerHealthEndpoints passed through the generated nonempty runner. Renaming version and timestamp separately failed for the intended field in each of two fresh services, with and without storage. Both restored handlers passed. TestServerHealthDegradedOnStorageError passed against the failing store.
- **Passed** M01.VAL02: make test-web passed all 11 mounted UI cases. make build-web passed strict TypeScript and Vite. Restoring the previous fetch logic with the same status role failed 10 cases, including ok (undefined) and a 503 stuck at loading. Restoring the new client returned 11 passes.
- **Passed** M01.VAL03: TestStatusContractGuidance covered nine combinations. The 64-combination architecture test passed. Built and tested a fresh web project with neither generator on PATH. make docs-check and faber docs check passed. Read both rendered Go pages.
- **Passed** M01.CLOSE01: make ci-fast passed with 91.6% coverage as part of ci-full. ShellCheck on scripts/test-generated.sh and git diff --check passed.
- **Passed** FINAL01: make ci-full release-check and make test-portal passed, including generated projects, both examples and the vulnerability scan.
- **Passed** FINAL02: Compared the loopback response with a browser loading the embedded Go binary. The page showed ok (dev), then unavailable after renaming version on the wire, then ok (dev) on restoration. With a failing storage double, the HTTP 503 yielded degraded (dev) without the private marker.
- **Observed** M01.VAL03: The first checks rejected an ambiguous citation to a generated test, the order of checks when a service field leaked connection details, and a version-like UI fixture. Replaced the citation with a runnable command, checked the leak before decoding fields and used a descriptive build label. TestGoldenHealthContract and TestEveryWrittenVersionIsListed then passed without exemptions.

### EV-002

**Align browser timestamp validation and test all visible text**

- **Recorded** 2027-01-01 on af8c08e
- **Reopened** M01.TASK02, M01.VAL02, M01.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): The mounted app accepted timestamps the Go contract rejects. Emitting raw errors next to the status passed the existing tests.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Enforce canonical dates and check the whole mounted component**

- **Recorded** 2027-01-01 on af8c08e, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002))
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): Three mounted date cases failed before the width check. make test-web and make build-web now pass all 15 cases and type checking. Restoring the old client failed 14. A sibling error element passed the earlier suite, failed the new private marker check and passed again on removal, including when project metadata contained the marker prefix.
- **Passed** M01.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): The generated app passed native ci-fast without the generators. Repeated the guidance, architecture, golden health and version inventory tests with the nonempty runner. The rendered Go recipe names each generated probe and the docs and navigation checks passed.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): make ci-fast passed within ci-full with 91.6% coverage. git diff --check passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): make ci-full release-check passed including the two response key mutations in each service and both feature lessons. make test-portal passed.
- **Passed** FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002)): The Go handler test and the embedded browser both rejected five real response mutations covering nonzero and zero milliseconds, two extended years and an impossible date. Restoration returned ok (dev). The HTTP 503 from a failing store still displayed degraded (dev).
