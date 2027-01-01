<!-- faber:review v8 en -->

# Review — explain go import paths

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**An adjacent duplicate `--base` can make `why` compare the wrong directories**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on d69ebdd
- **Limit** I tested on Linux with two synthetic modules. I did not replay the historical trees in [EV-001](execution.md#ev-001).
- **Limit** I inspected the `make fuzz` log for [EV-001](execution.md#ev-001). My own checks used the seed cases and an independent graph calculation.

### Findings

- [ ] [REV-001](#rev-001) (blocker): `why` can take the second `--base` as the first flag’s directory

### Criteria

- **Failed** AC-03 ([REV-001](#rev-001)): Twelve combinations with two complete base flags were rejected. Adjacent flags could select an unintended directory. Root imports, build variants, test exclusions, split endpoints, missing packages and unsafe input checks passed.
- **Failed** AC-04 ([REV-001](#rev-001)): With empty `PATH`, the guide output matched both text examples byte for byte and left the files unchanged. Both help pages explained scope and exits. The duplicate flag case returned 0 or 1 where usage requires 64.
- **Passed** AC-01, AC-02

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
