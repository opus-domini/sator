<!-- faber:review v8 en -->

# Review — summarize go reviews in ci

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**CI skips the summary on a contradictory overview and accepts misleading or unbounded reports**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on be06495
- **Limit** I tested the workflow commands on Linux and checked the scheduling rule against GitHub documentation. I did not run a hosted pull request or observe live adoption.
- **Limit** I replayed the nine Sator comparisons. For the second project I verified the anonymized comparison record against [EV-001](execution.md#ev-001) without accessing the source.
- **Limit** I inspected results in the local `make ci-full release-check` and portal logs. I reran the fast gate and summary tests independently.

### Findings

- [ ] [REV-001](#rev-001) (blocker): A diagram regression skips the summary that would explain it
- [ ] [REV-002](#rev-002) (blocker): A report can claim a repair or an inherited finding without earlier evidence
- [ ] [REV-003](#rev-003) (blocker): A checked count bypasses the summary size bound

### Criteria

- **Failed** AC-02 ([REV-001](#rev-001), [REV-002](#rev-002), [REV-003](#rev-003)): The workflow can suppress a real contradiction. Invalid classifications can appear as repairs and the Markdown length can exceed a megabyte.
- **Passed** AC-01, AC-03

## 2. Evaluations

### EVAL-001

**CI skips the summary on a contradictory overview and accepts misleading or unbounded reports**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on be06495
- **Limit** I tested the workflow commands on Linux and checked the scheduling rule against GitHub documentation. I did not run a hosted pull request or observe live adoption.
- **Limit** I replayed the nine Sator comparisons. For the second project I verified the anonymized comparison record against [EV-001](execution.md#ev-001) without accessing the source.
- **Limit** I inspected results in the local `make ci-full release-check` and portal logs. I reran the fast gate and summary tests independently.

<!-- faber:reviewed content sha256:86f796465d686f1d3cf404cae0430acd593e5a76358f6b2c22aaf3000399b5ac after EV-001 -->

#### Findings

##### REV-001

**A diagram regression skips the summary that would explain it**

- **Severity** blocker
- **Where** `.github/workflows/ci.yml:46-50` and `Makefile:179-190,197`

In a disposable Sator merge I added `CMD --> SAFEFS` to the overview. `make ci-fast` built the CLI and then exited 2 at `self-check` with one finding. The helper reported one new contradiction. The event-only condition inherits [the default success check](https://docs.github.com/en/actions/reference/workflows-and-actions/expressions#status-check-functions), so the job skips that summary and its unavailable message.

- **Fix** Let the advisory step run on uncancelled pull requests even if the gate fails. Verify a successful local build before using its binary. Keep the failed gate red and test this ordering with a contradictory overview.

##### REV-002

**A report can claim a repair or an inherited finding without earlier evidence**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:54-71`

Starting from the valid fixture, I set the base to zero checked claims with `no_coverage` and supplied one resolved pair. The helper exited 0 and printed one repair. It also accepted a clean base and a head finding labelled inherited, and counted a withdrawn pair as resolved when the same pair appeared in both lists.

- **Fix** Check the base, head and classification lists together before publishing. Reject impossible inherited or resolved findings and overlaps between withdrawals and repairs. Add negative controls that require nonzero status and empty output.

##### REV-003

**A checked count bypasses the summary size bound**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:39-42,68`

I replaced one checked count in the valid report with the number 1 followed by a decimal point and 1,200,000 zeros. The numeric checks passed. `jq` preserved the input spelling, so the helper returned success and printed 1,200,219 bytes even with every sample empty.

- **Fix** Render both counts as normalized integers or reject oversized numeric spellings. Exercise the helper with a long equivalent count and assert a byte bound.

#### Criteria

- **Failed** AC-02 ([REV-001](#rev-001), [REV-002](#rev-002), [REV-003](#rev-003)): The workflow can suppress a real contradiction. Invalid classifications can appear as repairs and the Markdown length can exceed a megabyte.
- **Passed** AC-01: The depth-two and export-ignore controls passed. A separately staged invalid source and an untracked file did not affect my merge review or the index. Wrong parents, a mismatched merge, a source symlink and truncated history produced no verdict. The temporary snapshots were removed.
- **Passed** AC-03: The guide recipe preserved clean, regressed, missing-overview and source-error outcomes. All nine Sator replays matched the recorded rows. The ten anonymized results span two projects, with two changed graphs and two new contradictions. The guide distinguishes live reviewer decisions from historical replay. The existing gates and generated workflows remain intact.

#### Checks

I read the whole `3251871..be06495` diff and the approved records. `make ci-fast`, `make test-pr-review`, `faber docs check`, ShellCheck, actionlint and `git diff --check` passed on the original change. In disposable fixtures I checked the failing gate against the direct summary, rejected unsafe labels, replayed the guide and measured the oversized result with `wc -c`. The existing tests missed the three cases above.
