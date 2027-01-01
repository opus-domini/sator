<!-- faber:execution v8 en -->

# Execution — summarize go reviews in ci

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:53d16adb3d7c8ce75b0bd471ebba9b98f79bdbdac38d5c961c0d297ae81ce172
     plan.md sha256:7626f5196a26a05df6eca27e38712846e3eb913ec858c5a24afeec23c0c0e8c1 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Summarize a proposed merge | 6 of 6 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Summarize a proposed merge

- [x] M01.TASK01 (IMP-01): Update `.github/workflows/ci.yml` and add `.github/scripts/review-imports.sh` · [EV-005](#ev-005)
- [x] M01.TASK02 (IMP-02): Test snapshot selection and summary rendering in `scripts/test-pr-review.sh` and `Makefile` · [EV-005](#ev-005)
- [x] M01.TASK03 (IMP-03): Document usage in the Day-2 guide, architecture page and repository command list · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Exercise the helper with `make test-pr-review` · [EV-005](#ev-005)
- [x] M01.VAL02 (AC-03): Run the documented review on real archives · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass · [EV-005](#ev-005)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full release-check` and `make test-portal` and inspect the rendered guide · [EV-005](#ev-005)
- [x] FINAL02: Check tracked branch snapshots and run Faber structural checks on the four specs · [EV-005](#ev-005)

## 2. Evidence

### EV-001

**Verify the proposed merge and make missing evidence visible in CI**

- **Recorded** 2027-01-01 on 3251871, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: make test-pr-review, ShellCheck and actionlint passed. The two-parent checkout kept a staged change intact. A truncated history, swapped parents, invalid source, invalid JSON and hostile labels could not produce a verdict. Tested a new claim, inherited and resolved findings, withdrawal, no coverage, lost coverage and the sample limit. Ran the workflow step with a temporary summary file and confirmed its unavailable message on the wrong event.
- **Passed** M01.VAL02: Replayed ten merged pull requests from two Go modules on separate copies and matched their import changes against an independent read of the source. Two changed the graph and one introduced two contradictions. This was a retrospective exercise. Ran the documented shell snippet on clean, regressed, missing and unreadable inputs. make docs-check and faber docs check passed.
- **Passed** M01.CLOSE01: make ci-fast passed in ci-full with 91.6% coverage. git diff --check and git diff --cached --check passed.
- **Passed** FINAL01: make ci-full release-check and make test-portal passed. Inspected the rendered Day-2 guide, including the shell recipe, review decisions and live adoption criteria, and the architecture page with the isolated index explanation.
- **Passed** FINAL02: Compared the tracked implementation with 9604154. Both had 11 Go import pairs and 19 exact checks across the eight selected packages with no contradictions. Verified the paths, upstream counts and toolchain in an empty environment. The Faber requirements, plan and execution checks passed for all four specs, with review checks for the first three and ADR 0009 recognized.
- **Observed** M01.VAL01: A tracked import marked export-ignore disappeared from the initial Git archive and the fixture counted zero additions. Checking out the tracked trees with private indexes recovered the addition. A fake no_regressions report with incomplete coverage also passed the first filter. The helper now rejects it before publishing any text.

### EV-002

**Reopen summary scheduling, classification checks and count formatting**

- **Recorded** 2027-01-01 on b1496c7
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): The job would skip an available explanation after self-check failed. Earlier coverage did not constrain the claimed repairs and inherited findings. The numeric spelling of one checked count produced a summary larger than a megabyte.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Publish the advisory result before required checks and validate the evidence on both sides**

- **Recorded** 2027-01-01 on b1496c7, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK01, M01.TASK02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003))
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): Before the fix a new stale arrow failed self-check before the summary. After reordering, ran the workflow shell and make ci-fast on three disposable merges. The extra arrow produced a new contradiction, a missing overview produced incomplete evidence and a broken build produced unavailable. All three still failed the required gate. make test-pr-review, ShellCheck and actionlint passed. Seven inconsistent classifications now fail with empty output. The original padded input shrank from 1,200,219 bytes of Markdown to 218. The regression test pads both counts.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): make ci-fast passed as part of ci-full with 91.6% coverage. git diff --check and git diff --cached --check passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): make ci-full release-check and make test-portal passed. Confirmed the recipe and private index description in the rendered guide and architecture page.
- **Passed** FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): The tracked implementation preserved 11 pairs and 19 exact checks on Sator. Faber checked the four sets of records and ADR 0009. Matched the real helper against CLI JSON for 400 ordered combinations of four import sets and five overview states on either side. There were 192 incomplete, 105 without regressions on covered pages, 87 regressions and 16 import-only comparisons.

### EV-004

**Check the source pairs behind the reported findings**

- **Recorded** 2027-01-01 on d4ded0f
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006)): The helper displayed a resolved contradiction without a matching new import. It accepted gaps in a covered snapshot and treated external paths as package selectors.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-005

**Tie the diagram claims to their source changes and check relative package names**

- **Recorded** 2027-01-01 on d4ded0f, uncommitted
- **Repairs** [EV-004](#ev-004)
- **Done** M01.TASK01, M01.TASK02 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006))
- **Passed** M01.VAL01 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006)): make test-pr-review, ShellCheck and actionlint passed. Captured a repair with the real CLI, then mutated its pair, imports, gaps, classification and paths. The valid repair and a root import were reported. Invalid reports failed with empty output. A separate probe initially accepted 30 of 34 mutations on five comparisons. It rejected all 34 after the fix. Repeated the three workflow failures and retained both summaries and failed gates.
- **Passed** M01.CLOSE01 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006)): make ci-fast passed within ci-full with 91.6% coverage. git diff --check and git diff --cached --check passed.
- **Passed** FINAL01 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006)): make ci-full release-check and make test-portal passed. Repeated the guide commands and checked the rendered guide and architecture page.
- **Passed** FINAL02 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006)): The tracked implementation retained all 19 exact checks. The four sets of Faber records and ADR 0009 passed structural checks. Confirmed all 400 synthetic summaries and bounded a comparison of 8,192 added and 8,192 removed imports to 356 bytes. Reconstructed merge objects from the ten historical comparisons. Six summaries covered only imports, three found no new contradictions on covered overviews and one showed new contradictions.
