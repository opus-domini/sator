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

- [x] M01.TASK01 (IMP-01): Update `.github/workflows/ci.yml` and add `.github/scripts/review-imports.sh` · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Test snapshot selection and summary rendering in `scripts/test-pr-review.sh` and `Makefile` · [EV-001](#ev-001)
- [x] M01.TASK03 (IMP-03): Document usage in the Day-2 guide, architecture page and repository command list · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Exercise the helper with `make test-pr-review` · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-03): Run the documented review on real archives · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full release-check` and `make test-portal` and inspect the rendered guide · [EV-001](#ev-001)
- [x] FINAL02: Check tracked branch snapshots and run Faber structural checks on the four specs · [EV-001](#ev-001)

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
