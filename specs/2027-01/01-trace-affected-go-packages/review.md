<!-- faber:review v8 en -->

# Review — trace affected go packages

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**An invalid module path can split the affected diagnostic across terminal lines**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on 224554d
- **Limit** I ran the binary on Linux. For the 881 historical comparisons I inspected the aggregate evidence from [EV-001](execution.md#ev-001). My independent replay used synthetic modules.

### Findings

- [ ] [REV-001](#rev-001) (blocker): A failed directory open repeats the file name with raw control characters

### Criteria

- **Failed** AC-04 ([REV-001](#rev-001)): The invalid directory diagnostics exposed raw control characters. The exit codes and single JSON envelopes were correct. Unusual source names were escaped, and unsafe files, malformed modules, exhausted budgets and cancellation yielded no partial inventory. Both output formats failed on a full device.
- **Passed** AC-01–AC-03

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
