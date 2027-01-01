<!-- faber:review v8 en -->

# Review — explain go import paths

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**`why` and `review` now reject adjacent base options and accept explicit directory paths**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2027-01-01 on b1b4a25
- **Limit** I ran Linux checks against two synthetic graphs and local fixtures. I did not replay the historical trees in [EV-003](execution.md#ev-003) or repeat the full fuzz run.

### Findings

- [x] [REV-001](#rev-001) (blocker): `why` can take the second `--base` as the first flag’s directory · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) `why` and `review` now reject adjacent base options and accept explicit directory paths | 2027-01-01 on b1b4a25 | approved | — |
| [EVAL-001](#eval-001) An adjacent duplicate `--base` can make `why` compare the wrong directories | 2027-01-01 on d69ebdd | blocked | 1 |

## 2. Evaluations

### EVAL-001

**An adjacent duplicate `--base` can make `why` compare the wrong directories**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on d69ebdd
- **Limit** I tested on Linux with two synthetic modules. I did not replay the historical trees in [EV-001](execution.md#ev-001).
- **Limit** I inspected the `make fuzz` log for [EV-001](execution.md#ev-001). My own checks used the seed cases and an independent graph calculation.

<!-- faber:reviewed content sha256:080949a1e1279bac47bc175f4db8be755a0793fb13fa75ef33f8fcb4e0e0b013 after EV-001 -->

#### Findings

##### REV-001

**`why` can take the second `--base` as the first flag’s directory**

- **Severity** blocker
- **Where** `internal/cli/cli.go:143-154` and `internal/cli/paths.go:42-48`

I put the same module in `.`, `before` and `./--base`. Only `./--base` declared an import from `a` to `b`. `sator why a b --base --base before --json` exited 0 with `direct` in the base and `no_path` in the head. The parser consumed the second flag as a value and treated `before` as the head. Without `./--base`, the command exited 1. The form `--base --base=before` also succeeded when a directory named `--base=before` existed.

- **Fix** Reject a bare `--base` immediately followed by `--base` or `--base=…` before opening either tree. Exercise both forms with and without matching directory names. Require exit 64, one usage error in JSON mode and empty stderr in that mode. Keep an explicit path such as `--base=./--base` valid.

#### Criteria

- **Failed** AC-03 ([REV-001](#rev-001)): Twelve combinations with two complete base flags were rejected. Adjacent flags could select an unintended directory. Root imports, build variants, test exclusions, split endpoints, missing packages and unsafe input checks passed.
- **Failed** AC-04 ([REV-001](#rev-001)): With empty `PATH`, the guide output matched both text examples byte for byte and left the files unchanged. Both help pages explained scope and exits. The duplicate flag case returned 0 or 1 where usage requires 64.
- **Passed** AC-01: Adding and removing the shortcut switched the witness between the physical line in the Windows file and the lexical winner of the tie. All 1,064 ordered queries on the two synthetic modules matched the expected path, physical lines and status, including 127 disconnected pairs.
- **Passed** AC-02: All 41 reverse lists matched independently calculated distances, order, first imports and direct and indirect counts. Self-loops, cycles, diamonds and disconnected packages introduced no extra rows.

#### Checks

I read `96b5850..d69ebdd` and ran `TestWhy`, `TestImpact`, `TestPathBoundaries` and `TestPathCommands` through `scripts/go-test-nonempty.sh`. All passed. `make ci-fast` passed with 91.6% coverage and 19 exact import checks. `git diff --check`, `faber docs check` and `make test-portal` passed. I read the rendered guide, CLI reference and architecture page. An independent Floyd-Warshall calculation checked the binary against graphs of 9 and 32 packages. Separate probes rejected a FIFO, symlinked source and module marker, malformed Go, excessive depth and oversized input without a partial report. The adjacent flag probes exposed [REV-001](#rev-001).

### EVAL-002

**`why` and `review` now reject adjacent base options and accept explicit directory paths**

- **Verdict** approved
- **Reviewed** 2027-01-01 on b1b4a25
- **Limit** I ran Linux checks against two synthetic graphs and local fixtures. I did not replay the historical trees in [EV-003](execution.md#ev-003) or repeat the full fuzz run.

<!-- faber:reviewed content sha256:e13695e144df3706233033bb8ced4eb715a6a4df5829f1bc7fd060f5cb39e009 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-003](execution.md#ev-003) repairs the ambiguity reopened in [EV-002](execution.md#ev-002). I repeated the original failing commands. Both exited 64 with or without matching directories. Across 144 calls to `why` and `review`, adjacent options consistently produced usage errors. Each JSON error was a single document with empty stderr. All 60 controls with explicit directory names selected the expected trees.

#### Criteria

- **Passed** AC-01: Adding and removing the shortcut changed the winning path and its physical source location. The 1,064 ordered queries still matched the independent shortest paths, lexical tie choices and physical locations, including 127 pairs with no route.
- **Passed** AC-02: All 41 reverse lists matched the expected distances, order, counts and first steps. Cycles and diamonds produced no duplicate or self entries.
- **Passed** AC-03: Complete and adjacent duplicate flags failed. Root imports and mutually exclusive build variants counted. Test imports did not. Split endpoints failed and double absence was named only opposite a complete tree. Invalid selectors, malformed source, a FIFO, symlinked files and excess input yielded no partial answer.
- **Passed** AC-04: With empty `PATH`, the guide commands matched both examples byte for byte and the inputs stayed unchanged. Help explained the scope. Answered queries including `no_path` returned 0, inspection failures returned 1 and invalid usage returned 64 with clean JSON.

#### Checks

I read `d69ebdd..b1b4a25`. Nine focused tests passed under `scripts/go-test-nonempty.sh` with `-race`, including the new `TestPathCommands/adjacent_base_flags` case. Binary probes covered `--base ./--base`, joined values, the `--` terminator, missing values on `check` and `map`, and literal descriptions on `new --dry-run`. I repeated the Floyd-Warshall calculation on 9 and 32 packages. `make ci-fast` passed with 91.6% coverage and 19 exact import checks. `git diff --check`, `faber execution check`, `faber docs check` and `make test-portal` passed. I read the rendered guide, architecture and updated CLI reference.
