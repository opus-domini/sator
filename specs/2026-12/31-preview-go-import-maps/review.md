<!-- faber:review v8 en -->

# Review — preview go import maps

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**An invalid language can be hidden and two source files can share one reported location**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 386962f
- **Limit** Linux only. I used independent disposable modules and did not replay the full sample from [EV-001](execution.md#ev-001).

### Findings

- [ ] [REV-001](#rev-001) (blocker): A later language value hides an invalid or missing argument
- [ ] [REV-002](#rev-002) (blocker): JSON evidence can point to the wrong Go file

### Criteria

- **Failed** AC-02 ([REV-002](#rev-002)): Ordinary repeated imports, variants, nested targets, a similar module prefix and permuted selections gave the expected locations and identical Markdown. A non-UTF-8 filename silently redirected one pair to the wrong file.
- **Failed** AC-03 ([REV-001](#rev-001)): Unsafe, missing, nested and excessive inputs failed without partial results. Invalid language arguments followed by a valid one bypassed the usage check and opened the module.
- **Passed** AC-01, AC-04

## 2. Evaluations

### EVAL-001

**An invalid language can be hidden and two source files can share one reported location**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on 386962f
- **Limit** Linux only. I used independent disposable modules and did not replay the full sample from [EV-001](execution.md#ev-001).

<!-- faber:reviewed content sha256:799fddb9957cdf6809b7f1a2f99e22eae37c9b0120d7ab8639f5762847a37f78 after EV-001 -->

#### Findings

##### REV-001

**A later language value hides an invalid or missing argument**

- **Severity** blocker
- **Where** `internal/cli/map.go:36–44,59`

`sator map --from . --lang fr --lang=en` exits 0 on a valid module and 1 on a missing directory, in text and JSON. An empty `--lang=` or `--lang --json` before `--lang=en` has the same defect. Reversing the language values gives 64. Only the last value survives, so invalid input reaches the filesystem despite FR-01.

- **Fix** Validate each supplied value before inspection or reject repeated `--lang`. Test invalid and missing values followed by a valid one against a missing root. Require exit 64 and the usage envelope with `--json`.

##### REV-002

**JSON evidence can point to the wrong Go file**

- **Severity** blocker
- **Where** `internal/check/map.go:70–75` and `internal/cli/map.go:51–52`

I created two Go files with filename bytes `626164ff2e676f` and `626164efbfbd2e676f`. Each imports a different local target on line 2. `sator map --from . --json` exits 0 and gives both paths as the second name. Opening the first reported location leads to the other import. JSON replaces invalid UTF-8 with a replacement character, breaking FR-03.

- **Fix** Reject a source evidence path that cannot round-trip through JSON before returning any proposal. Test the two distinct filenames on Unix, including the valid replacement character as a control, and verify a single operational error without partial output.

#### Criteria

- **Failed** AC-02 ([REV-002](#rev-002)): Ordinary repeated imports, variants, nested targets, a similar module prefix and permuted selections gave the expected locations and identical Markdown. A non-UTF-8 filename silently redirected one pair to the wrong file.
- **Failed** AC-03 ([REV-001](#rev-001)): Unsafe, missing, nested and excessive inputs failed without partial results. Invalid language arguments followed by a valid one bypassed the usage check and opened the module.
- **Passed** AC-01: The copied command checked three selected sources and four arrows in each language, with a root, duplicate target basenames and a leaf. Adding one import to each source separately exposed all six changes. Each reversal restored a clean review.
- **Passed** AC-04: With an empty PATH, 256 selected sources with 128-byte labels and 512 arrows used 46,117 diagram bytes and passed 768 exact claims. One more target or one more edge gave exit 1 in both formats, preserving the overview. The local renderer drew all nodes and arrows. Reading the widest diagram requires zoom.

#### Checks

I compared `fb899e1..386962f` with the approved scope, plan and [EV-001](execution.md#ev-001). The nonempty runner passed `TestImportMap`, `TestNeverOpenFIFO`, `TestMapCommand` and `TestCheckExactUsage`. They check cancellation, limits, FIFO handling, flag errors and copied commands. `make test-short`, `make ci-fast` (90.0% coverage), `make test-portal`, `faber docs check` and `git diff --check` passed in the review. I compared compiled output with known import lines and checked the rendered labels and edge counts in both languages, on isolated leaves and at the combined limits. The extra invalid argument and filename cases above escaped the existing tests.
