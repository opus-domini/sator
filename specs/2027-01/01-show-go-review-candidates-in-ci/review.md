<!-- faber:review v8 en -->

# Review — show go review candidates in ci

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The summary accepts impossible importers and can mistake missing changes for an empty result**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on 92fd46d
- **Limit** Local merges and reports only. I inspected the aggregate replay for [EV-001](execution.md#ev-001) without repeating all 881 pairs. Hosted CI and reviewer decisions remain untested.

### Findings

- [ ] [REV-001](#rev-001) (blocker): An unresolved target can become a scanned package or hide a real change
- [ ] [REV-002](#rev-002) (blocker): The helper accepts an unchanged importer when neither tree has any imports
- [ ] [REV-003](#rev-003) (blocker): Excluded Go files and package directories can supply candidate evidence

### Criteria

- **Failed** AC-03 ([REV-001](#rev-001), [REV-002](#rev-002), [REV-003](#rev-003)): Invalid primary comparisons emitted no summary. Failed, truncated and concatenated candidate documents produced the warning. The inconsistent reports above still displayed candidates or claimed there were no changes.
- **Passed** AC-01, AC-02

## 2. Evaluations

### EVAL-001

**The summary accepts impossible importers and can mistake missing changes for an empty result**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on 92fd46d
- **Limit** Local merges and reports only. I inspected the aggregate replay for [EV-001](execution.md#ev-001) without repeating all 881 pairs. Hosted CI and reviewer decisions remain untested.

<!-- faber:reviewed content sha256:07ba311183b829192c813d98ad89e82ff2702002115d2df21da226bbb04e440a after EV-001 -->

#### Findings

##### REV-001

**An unresolved target can become a scanned package or hide a real change**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:109–134`

On a merge that removed `b`, added `d` and kept `a` importing `b`, both inventories had three packages and the same import pairs. I cleared only `changed` and `importers` in the second report. The summary said `No non-test Go files changed` alongside `Unscanned targets · 0 in base · 1 in head`. In a separate merge the helper accepted `ghost` as either a modified package or an unchanged importer while both reports listed it as unresolved in both trees.

- **Fix** Reject a package claimed as present and unresolved in the same tree. Check that newly unresolved targets are explained by package removals or added imports and that disappearing targets have the reverse explanation. Mutate a real package swap and preserve the primary summary with a warning.

##### REV-002

**The helper accepts an unchanged importer when neither tree has any imports**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:120–127`

I added a constant in `a` in a module with three packages and zero local import pairs. Adding just one first hop from `b` to `a` to the second report produced `Unchanged importers · 1` and the name `b`. Every such importer needs at least one distinct pair common to both inventories.

- **Fix** Bound the importer count by the common pair count as well as the unchanged package count. Test zero shared pairs and a valid group that reaches the bound.

##### REV-003

**Excluded Go files and package directories can supply candidate evidence**

- **Severity** blocker
- **Where** `.github/scripts/review-imports.sh:84–97` and `.github/scripts/review-imports.sh:122`

Changing only the reported source basename to `_skip.go` or `.skip.go` still produced candidate counts for a changed file and for an importer. A modified package called `vendor`, `testdata`, `node_modules` or `demo/_hidden` also appeared. The scanner excludes these inputs in `productionFile` and `skipDirectory`.

- **Fix** Match the scanner exclusions for changed files, importer locations and scanned package directories. Preserve the root selector, legitimate unusual filenames and excluded names used as unresolved import targets. Add negative controls for both kinds of location.

#### Criteria

- **Failed** AC-03 ([REV-001](#rev-001), [REV-002](#rev-002), [REV-003](#rev-003)): Invalid primary comparisons emitted no summary. Failed, truncated and concatenated candidate documents produced the warning. The inconsistent reports above still displayed candidates or claimed there were no changes.
- **Passed** AC-01: The local ledger example showed the direct CLI importer before the indirect command with zero changed pairs. A test-only edit produced the explicit empty result. The guide retains the full test suite.
- **Passed** AC-02: Valid additions, removals, unscanned targets and omitted counts matched the CLI. Three names appeared for 4,096 changes and for 2,047 importers, leaving 4,093 and 2,044 more respectively. Disjoint inventories of 8,192 pairs per side retained both primary groups and unresolved counts. A filename with backticks and a newline stayed out of the summary. The integration tests verified diagram findings and cleanup.

#### Checks

I read the approved records, the diff from `1ae9c5f` and the workflow. `make test-pr-review`, `make ci-fast`, `make ci-full release-check`, `make test-portal`, `shellcheck` on both scripts and `git diff --check` passed. I checked the rendered guide and architecture page with `agent-browser`. In a detached checkout I compared real two-parent merges with both commands and replaced only the second output for negative controls. A merge over `c96b09f` matched the recorded summary byte for byte, with eleven checked claims per side, three changed packages and two importers.
