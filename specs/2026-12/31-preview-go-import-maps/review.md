<!-- faber:review v8 en -->

# Review — preview go import maps

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Invalid language inputs stop before inspection and source locations identify the right file**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on 7d22f3c
- **Limit** Linux only. I tested disposable modules with known imports and did not repeat the full inventory from [EV-003](execution.md#ev-003).

### Findings

- [x] [REV-001](#rev-001) (blocker): A later language value hides an invalid or missing argument · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): JSON evidence can point to the wrong Go file · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Invalid language inputs stop before inspection and source locations identify the right file | 2026-12-31 on 7d22f3c | approved | — |
| [EVAL-001](#eval-001) An invalid language can be hidden and two source files can share one reported location | 2026-12-31 on 386962f | blocked | 2 |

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

### EVAL-002

**Invalid language inputs stop before inspection and source locations identify the right file**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 7d22f3c
- **Limit** Linux only. I tested disposable modules with known imports and did not repeat the full inventory from [EV-003](execution.md#ev-003).

<!-- faber:reviewed content sha256:e93738ae4ebf3a4fc1345ee7b5be6b4e703442c1f0cfa2d1366328c8df8825ef after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-003](execution.md#ev-003) rejects multiple language arguments. I ran 42 invalid invocations against existing and missing roots with an empty PATH. All returned 64, including a missing value before `--json` and a valid language afterward. Each JSON failure was one usage error.
- **Resolved** [REV-002](#rev-002): I repeated the two colliding filenames from [EVAL-001](#eval-001). The shared reader in [EV-003](execution.md#ev-003) now rejects the invalid byte in both output modes. Exact review reports `invalid_filename` with no false finding. Removing the invalid file preserved the valid U+FFFD name and its import at line 2.

#### Criteria

- **Passed** AC-01: In both languages the copied command checked a root, two more sources and four arrows, including distinct targets with the same basename. It detected each of six added imports in turn, including the leaf's first, and passed after every reversal.
- **Passed** AC-02: The JSON locations matched the known first physical lines across build variants, repeats, a nested target and a similar external prefix. Reversing the selection preserved Markdown. Tests and hidden sources were ignored. An isolated leaf had an empty import array.
- **Passed** AC-03: Usage and operational failures were distinct. The cancellation, symlink, FIFO, nested source, malformed code, size and filename cases returned no partial map. Invalid names outside the selected source files did not interfere.
- **Passed** AC-04: I rendered a 46,117-byte diagram with 256 selected sources and 512 arrows. All labels matched and 768 exact claims passed. Adding one target or edge gave exit 1 without changing the overview. The widest drawing still needs zoom.

#### Checks

I reviewed `386962f..7d22f3c`, [EV-002](execution.md#ev-002) and [EV-003](execution.md#ev-003). The nonempty runner passed `TestImportMap`, `TestNeverOpenFIFO`, `TestMapCommand`, `TestMapFilenameEvidence` and `TestCheckExactUsage`. The new controls require usage before a missing root and distinguish a valid U+FFFD name from a malformed one. `make test-short`, `make ci-fast` (90.1% coverage), `make test-portal`, `faber docs check` and `git diff --check` passed. I tested the compiled binary with an empty PATH and verified the bilingual, isolated and boundary diagrams in a separate local portal.
