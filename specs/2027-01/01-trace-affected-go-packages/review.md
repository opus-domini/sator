<!-- faber:review v8 en -->

# Review — trace affected go packages

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Affected now quotes failed paths, but six other commands changed their error output**

- **Verdict** blocked · [EVAL-002](#eval-002)
- **Reviewed** 2027-01-01 on c774dcb
- **Limit** I tested on Linux and read the aggregate replay results in [EV-003](execution.md#ev-003). I used synthetic modules for the independent comparisons.

### Findings

- [ ] [REV-002](#rev-002) (blocker): The shared repair changes the error output of six commands outside the approved scope
- [x] [REV-001](#rev-001) (blocker): A failed directory open repeats the file name with raw control characters · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Affected now quotes failed paths, but six other commands changed their error output | 2027-01-01 on c774dcb | blocked | 1 |
| [EVAL-001](#eval-001) An invalid module path can split the affected diagnostic across terminal lines | 2027-01-01 on 224554d | blocked | 1 |

## 2. Evaluations

### EVAL-001

**An invalid module path can split the affected diagnostic across terminal lines**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on 224554d
- **Limit** I ran the binary on Linux. For the 881 historical comparisons I inspected the aggregate evidence from [EV-001](execution.md#ev-001). My independent replay used synthetic modules.

<!-- faber:reviewed content sha256:5a56f9a0eda067a26c029d4c7ad3640843fc0839fb608189bab66a6cf86fb8b8 after EV-001 -->

#### Findings

##### REV-001

**A failed directory open repeats the file name with raw control characters**

- **Severity** blocker
- **Where** `internal/cli/affected.go:40-42`, `internal/check/check.go:170-172` and `internal/safefs/safefs.go:26-32`

I passed a regular file with a newline in its name as the base, then as the head. The first copy of its name was quoted. The wrapped error printed it again with a literal newline. Missing paths and paths through a regular file behaved the same. All 24 combinations of side, failure and control character emitted the original newline, carriage return, tab or escape in human diagnostics. This violates the safe display required by NFR-02.

- **Fix** Escape control characters throughout the affected diagnostic, including the underlying error. Preserve exit 1 and the JSON envelope. Test both roots with a missing path and a real file containing a control character in its name.

#### Criteria

- **Failed** AC-04 ([REV-001](#rev-001)): The invalid directory diagnostics exposed raw control characters. The exit codes and single JSON envelopes were correct. Unusual source names were escaped, and unsafe files, malformed modules, exhausted budgets and cancellation yielded no partial inventory. Both output formats failed on a full device.
- **Passed** AC-01: Forward and reverse comparisons distinguished same-length edits, renames, root and variant files, additions and removals. Timestamp-only changes, broken tests, skipped directories, nested modules and assets left the comparison empty.
- **Passed** AC-02: An independent forward search matched all 2,026 importer rows in 310 comparisons, including 208 shorter base paths and 1,062 head ties. I compared the complete ordered rows, including physical lines under line directives. Cycles, missing targets and deleted packages were present.
- **Passed** AC-03: With an empty PATH I reproduced the guide exactly. Empty, test-only, unresolved and consumer-free cases kept their distinct text and JSON groups. Unreadable diagram and pin fixtures did not affect the result.

#### Checks

I read `ecd2e77..224554d` and [EV-001](execution.md#ev-001). All seven focused tests passed through `scripts/go-test-nonempty.sh`. `make ci-fast` passed with 92.4% coverage and 19 exact imports. `make test-pr-review`, `make test-portal` and `git diff --check` passed. I inspected the rendered guide, reference and architecture page. I compared all file changes and first hops against generated fixtures, cross-checked 30 results with `review`, `why` and `impact`, and tested both sides of the 10,000-entry, 2,048-package and 8,192-pair limits. I captured stdout, stderr and the exit code separately for every failing directory selection.

### EVAL-002

**Affected now quotes failed paths, but six other commands changed their error output**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on c774dcb
- **Limit** I tested on Linux and read the aggregate replay results in [EV-003](execution.md#ev-003). I used synthetic modules for the independent comparisons.

<!-- faber:reviewed content sha256:16cab467c760541543060f1516b9c57586605dfd63a1cf181478346a3d895535 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I reproduced the 24 raw diagnostics at `224554d`. The repair in [EV-003](execution.md#ev-003) now prints the selected path once and quotes all controls in both formats. I verified 48 additional selections, including invalid UTF-8 and Unicode line separators. Exit 1, the operational error code and the empty opposite stream were preserved.

##### REV-002

**The shared repair changes the error output of six commands outside the approved scope**

- **Severity** blocker
- **Where** `internal/check/check.go:170-177` and `internal/safefs/safefs.go:31-33`

NG-02 requires other commands to retain their outputs. I compared `ecd2e77`, `224554d` and `c774dcb`. Even `sator inspect missing --json` now drops the operation and resolved path from `error.message`. For ordinary missing directories, files and paths through files, all 24 selections across `check`, `inspect`, `map`, `review`, `why` and `impact` changed in both human and JSON output. Their error codes, envelope fields and valid-directory controls stayed consistent.

- **Fix** Keep the safe diagnostic within `affected` for this change. Compare the other commands against the preceding revision with ordinary missing roots and regular files. Give a shared diagnostic change its own scope and checks.

#### Criteria

- **Passed** AC-01: File additions, removals, same-size edits, variants and root changes matched both directions. I verified exclusions and timestamps again.
- **Passed** AC-02: All 2,026 witnesses matched my independent first-hop and physical-line calculations over 310 directed comparisons, including ties, shorter base paths and cyclic imports.
- **Passed** AC-03: I reran the guide with an empty PATH and matched its output. Empty groups, test-only edits, unreachable consumers, missing targets and unreadable diagram and pin fixtures behaved as specified.
- **Passed** AC-04: The repaired query escaped unusual source and directory names and distinguished usage errors from operational failures. Unsafe sources, invalid modules, cancellation and excess entries, packages and imports yielded no partial inventory. Both formats reported a failed write.

#### Checks

I reviewed `224554d..c774dcb`, [EV-002](execution.md#ev-002) and [EV-003](execution.md#ev-003), built all three revisions and compared the captured streams and exit codes. The ten focused tests passed through `scripts/go-test-nonempty.sh`. `make ci-fast` passed with 92.4% coverage and 19 exact checks. `make test-pr-review`, `make test-portal` and `git diff --check` passed.
