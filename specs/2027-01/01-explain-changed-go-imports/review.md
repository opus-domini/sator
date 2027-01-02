<!-- faber:review v8 en -->

# Review — explain changed go imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Changed imports keep their locations and explain the path in the other tree**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on 8b50c06
- **Limit** I verified the saved reports and witnesses for the eleven-project replay in [EV-001](execution.md#ev-001). I ran the binary independently on disposable modules on Linux. I did not reopen the original repositories.

### Findings

No findings.

### Criteria

- **Passed** AC-01–AC-03

## 2. Evaluations

### EVAL-001

**Changed imports keep their locations and explain the path in the other tree**

- **Verdict** approved
- **Reviewed** 2027-01-01 on 8b50c06
- **Limit** I verified the saved reports and witnesses for the eleven-project replay in [EV-001](execution.md#ev-001). I ran the binary independently on disposable modules on Linux. I did not reopen the original repositories.

<!-- faber:reviewed content sha256:5cb2d1639891dddc92f5e53cfc21c156e25bccbda9dbac5d6bf9a1d9839bf820 after EV-001 -->

#### Criteria

- **Passed** AC-01: With two equal three-hop paths, both comparison directions selected `a` before `z` and agreed with `why --base`. The declaring file and physical line survived a forged `//line` and a swap of the two copies.
- **Passed** AC-02: Text and JSON distinguished disconnected endpoints, missing source or target, missing both and a scanned self-import. A self-import with no scanned package in the other tree named that package once. Unresolved targets stayed visible in the declaring copy.
- **Passed** AC-03: The comparison reuses one search per source and keeps only a distance and first hop for each route. Opposing cycles of 2,048 packages yielded 8,192 correct changes each way. The CLI rejected an 8,193rd pair. Interrupting two runs with `SIGTERM` returned only cancellation errors. An incomplete page kept the source delta, and the advisory summary preserved diagram outcomes.

#### Checks

I read the diff from `1ac0f22` to `8b50c06`. Eight focused tests passed with the nonempty runner and `-race`, covering review, path boundaries, `why` and `impact`. An independent enumeration of simple paths checked all 4,608 changes across the 512 directed graphs on three packages against their complements. The saved results retained the earlier fields and exit codes in 881 comparable transitions. All 245 additions and removals matched their `why` evidence, including 41 indirect paths. `make ci-fast` passed with 92.0% coverage and 19 checked claims. `git diff --check`, `make test-pr-review`, `make fuzz PKG_LIST=./internal/check FUZZ_TIME=3s` and `make test-portal` passed. I reproduced both guide examples with the binary and read the rendered guide, CLI reference and architecture page.
