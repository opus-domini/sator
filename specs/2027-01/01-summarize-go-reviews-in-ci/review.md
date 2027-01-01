<!-- faber:review v8 en -->

# Review — summarize go reviews in ci

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The advisory summary checks the evidence for repairs and preserves required failures**

- **Verdict** approved · [EVAL-003](#eval-003)
- **Reviewed** 2027-01-01 on bbb25a5
- **Limit** I ran local Linux merges and the workflow shell. Hosted pull requests and live reviewer decisions remain unobserved.
- **Limit** I replayed the nine Sator comparisons and checked anonymized evidence for the second project. I inspected the full gate and browser results in the execution logs.
- **Limit** The report checks the default overview and selected JSON fields. The local binary supplies the underlying evidence. The summary cannot authenticate a pull request or establish that every import belongs in the architecture.

### Findings

- [x] [REV-001](#rev-001) (blocker): A diagram regression skips the summary that would explain it · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): A report can claim a repair or an inherited finding without earlier evidence · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (blocker): A checked count bypasses the summary size bound · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (blocker): The reported import changes can contradict each other or the claimed repair · resolved in [EVAL-003](#eval-003)
- [x] [REV-005](#rev-005) (blocker): A gap in covered evidence can appear as a completed repair · resolved in [EVAL-003](#eval-003)
- [x] [REV-006](#rev-006) (blocker): An absolute path or parent traversal can appear as a package name · resolved in [EVAL-003](#eval-003)

### Criteria

- **Passed** AC-01–AC-03

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-003](#eval-003) The advisory summary checks the evidence for repairs and preserves required failures | 2027-01-01 on bbb25a5 | approved | — |
| [EVAL-002](#eval-002) The summary survives failed gates but accepts contradictory evidence and invalid paths | 2027-01-01 on 9e9b2b5 | blocked | 3 |
| [EVAL-001](#eval-001) CI skips the summary on a contradictory overview and accepts misleading or unbounded reports | 2027-01-01 on be06495 | blocked | 3 |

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

### EVAL-002

**The summary survives failed gates but accepts contradictory evidence and invalid paths**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on 9e9b2b5
- **Limit** I ran the workflow shell and gates locally on Linux, without a hosted pull request or live reviewer observations.
- **Limit** For the second retrospective project I checked only anonymized results. For the full gate and browser checks I inspected execution logs.

<!-- faber:reviewed content sha256:c248015781b9d660f461c262d8b4fe47f6b587a2c25376f6c3ee643da51ec61a after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I ran the reordered workflow shell from [EV-003](execution.md#ev-003) before `make ci-fast` on three disposable merges. A stale arrow, a missing overview and a broken build produced a contradiction, incomplete evidence and an unavailable review respectively. All three gates still exited 2 and left the summary intact. A previous binary in the failed build did not supply a verdict.
- **Resolved** [REV-002](#rev-002): [EV-003](execution.md#ev-003) now rejects the original no-coverage repair, a clean base with an inherited claim and a repair that overlaps a withdrawal. I retested them with empty standard output and a failing status, plus separate controls for duplicate classifications and insufficient checked counts.
- **Resolved** [REV-003](#rev-003): With the [EV-003](execution.md#ev-003) formatting change, 1,200,000 redundant zeros on either one or both counts yielded the same 218 bytes as the canonical JSON.

##### REV-004

**The reported import changes can contradict each other or the claimed repair**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:48-63,77-89` and `docs/reference/cli.md:54-56`

I caused a real stale `cmd/sator` to `internal/safefs` arrow and fixed it by adding the import. Changing only the added target to `internal/spec` in the report still printed one resolved finding. The helper also accepted a duplicated addition, one pair both added and removed, a zero head import count alongside an addition, and an inherited stale pair that appeared in the source changes.

- **Fix** Check distinct source pairs, disjoint additions and removals, and consistency with the import totals. For this default overview, require an added pair for every resolved stale arrow and reject a stale pair that the same report says is present. Test the real repair as a positive control and mutate one field at a time.

##### REV-005

**A gap in covered evidence can appear as a completed repair**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:39-45,68-76`

Adding a limit gap to either covered snapshot of the real repair left the successful summary and one resolved finding intact. Populating `head.unclassified` with that same finding also returned 0. The CLI only classifies a repair when both sides support the comparison.

- **Fix** Reject a covered clean or findings snapshot with gaps, and reject unclassified findings on a completed comparison. Keep the valid no-coverage and incomplete reports working.

##### REV-006

**An absolute path or parent traversal can appear as a package name**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:37-38` and `internal/check/exact.go:16-20`

I changed the source on the added pair and the corresponding resolved pair to `../outside/file.go` and then to an absolute filename. Both appeared literally in the summary. The character allowlist accepts paths outside the module selector grammar.

- **Fix** Check bounded module-relative components and allow the special root selector `.`. Test both path mutations and a legitimate root pair.

#### Criteria

- **Failed** AC-02 ([REV-004](#rev-004), [REV-005](#rev-005), [REV-006](#rev-006)): The original failures are fixed. Further mutations of real CLI output still produced false repairs, inconsistent source deltas and out-of-scope filenames.
- **Passed** AC-01: In a depth-two clone with divergent parents, only the topic import appeared against the first parent. The target branch import remained unchanged. Swapped parents and a mismatched merge yielded no verdict. Dirty staged and untracked files stayed isolated and the temporary directories were removed.
- **Passed** AC-03: I replayed the guide recipe on all nine Sator revisions and matched the anonymized rows. The ten records still cover two projects. The unchanged guide separates historical comparison from live decisions. Generated files and existing required checks remain intact.

#### Checks

I compared `be06495..9e9b2b5`, [EV-003](execution.md#ev-003) and the earlier review. `make ci-fast` passed with 91.6% coverage and 19 exact claims. `make test-pr-review`, ShellCheck, actionlint and `git diff --check` passed. I extracted the actual workflow shell, compared summary files before and after each failed gate and used a real repaired overview as a control for the JSON mutations.

### EVAL-003

**The advisory summary checks the evidence for repairs and preserves required failures**

- **Verdict** approved
- **Reviewed** 2027-01-01 on bbb25a5
- **Limit** I ran local Linux merges and the workflow shell. Hosted pull requests and live reviewer decisions remain unobserved.
- **Limit** I replayed the nine Sator comparisons and checked anonymized evidence for the second project. I inspected the full gate and browser results in the execution logs.
- **Limit** The report checks the default overview and selected JSON fields. The local binary supplies the underlying evidence. The summary cannot authenticate a pull request or establish that every import belongs in the architecture.

<!-- faber:reviewed content sha256:01c282bef25e3f143218abe772c65ecca74ead3bf231f78fe8eff4fe51a579c8 after EV-005 -->

#### Findings

- **Resolved** [REV-004](#rev-004): I repeated the stale arrow repair with [EV-005](execution.md#ev-005). Adding the matching import produced one resolved finding. A changed target, duplicate addition, overlapping removal, missing addition, inconsistent total and inherited contradictions on changed pairs all failed with empty output.
- **Resolved** [REV-005](#rev-005): Using the same real [EV-005](execution.md#ev-005) repair as a control, I inserted a gap or an unclassified finding separately on each side. Each mutation failed without a summary. Missing coverage still gave import-only or incomplete evidence as appropriate.
- **Resolved** [REV-006](#rev-006): With [EV-005](execution.md#ev-005), absolute paths, parent traversal, empty components, a nested dot, a trailing component dot and a newline failed without output. The root selector passed. Uncontrolled module names and physical filenames stayed out of Markdown.

#### Criteria

- **Passed** AC-01: A depth-two clone with divergent parents counted only the topic addition against the first parent. Dirty staged and untracked sources did not affect it. Swapped parents, a wrong merge, missing history and invalid source yielded no verdict. The index and cleanup checks passed.
- **Passed** AC-02: A mixed merge showed one new, one inherited, one resolved and one withdrawn claim together with one addition and one removal. A second fixture with 8,192 additions and 8,192 removals printed three samples per group in 388 bytes. The workflow reported a contradiction, a lost overview and a failed build before the required checks failed. Invalid report mutations produced no partial verdict.
- **Passed** AC-03: The guide recipe reproduced all nine Sator records. The ten anonymized rows cover two projects and agree with the retrospective outcomes. I compared the unchanged guide, required CI checks, starter files and CLI with [EVAL-002](#eval-002). The guide retains a separate live adoption exercise.

#### Checks

I reviewed `9e9b2b5..bbb25a5` and [EV-005](execution.md#ev-005). `make ci-fast` passed with 91.6% coverage and 19 exact claims. `make test-pr-review`, ShellCheck, actionlint and `git diff --check` passed. I ran 21 negative controls on a real repair report and checked for both rejection and empty output. On three disposable failures I ran the extracted workflow step, confirmed `make self-check` failed and compared the summary before and after the failure.
