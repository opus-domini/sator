<!-- faber:review v8 en -->

# Review — select one go check

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Each selected Go check requires its own evidence and Sator verifies its 11 import arrows**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 21b8d3d
- **Limit** I ran the checks on Linux. The package comparison covers the executable built for that platform.
- **Limit** I used a fresh generated module for the input matrix. I did not repeat the pilot corpus run from [EV-002](execution.md#ev-002).

### Findings

- [ ] [REV-001](#rev-001) (suggestion): Shell completion offers a second use of the single-use flag

### Criteria

- **Passed** AC-01–AC-04

## 2. Evaluations

### EVAL-001

**Each selected Go check requires its own evidence and Sator verifies its 11 import arrows**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 21b8d3d
- **Limit** I ran the checks on Linux. The package comparison covers the executable built for that platform.
- **Limit** I used a fresh generated module for the input matrix. I did not repeat the pilot corpus run from [EV-002](execution.md#ev-002).

<!-- faber:reviewed content sha256:ae58118dd51bb06de540ca01cff883df1bf61aab332256d815845af16aa09c36 after EV-002 -->

#### Findings

##### REV-001

**Shell completion offers a second use of the single-use flag**

- **Severity** suggestion
- **Where** `internal/cli/check.go:43`

`sator __complete check --only go.toolchain --o` still proposes `--only`. Cobra treats the string array as repeatable. The command correctly rejects the second selection with exit 64.

- **Fix** Consider hiding the flag after the first selection in completion. Keep the duplicate rejection and check both forms of the flag in `TestCheckOnlyCompletion`.

#### Criteria

- **Passed** AC-01: Both selections produced one clean result on the generated API with storage. Removing or retitling the overview gave `no_coverage`, an unknown node gave `incomplete` and a stale arrow gave `findings`. All four import reviews exited 1. Restoring the page reproduced the original report byte for byte.
- **Passed** AC-02: All 72 invocations with invalid, empty, missing or repeated selections and different JSON flag positions returned one usage error on stdout, exit 64 and no module opens. Combined reviews kept both results and succeeded on a valid pin alone.
- **Passed** AC-03: With empty `PATH`, inotify showed only the module root, `go.mod` and `mise.toml` opened for the pin. The import review opened the module, overview and relevant source paths and skipped `mise.toml`. Malformed TOML, symlinks and FIFOs left unrelated checks intact.
- **Passed** AC-04: `make -j2 self-check` built the missing binary. The eight local packages and 11 arrows matched `go list -deps ./cmd/sator`. Reversing the CLI import failed at line 19 and retitling the diagram failed for no coverage. The pin stayed clean. Restoring the page passed. Five generated Go projects passed both selections before setup. Native Go, web and TypeScript workflows passed.

#### Checks

I read the complete diff from `0480476` and tested a clean detached checkout. `make test-short`, `make ci-full` (88.6% coverage), `make test-portal`, `shellcheck scripts/test-generated.sh` and `git diff --check 0480476` passed. I followed the links from the rendered eight-node diagram through the CLI reference to the guide. Across 49 pairs of overview and pin inputs I checked each selected exit, count, status and diagnostic against the expected result and compared all 98 JSON rows with their combined equivalents. Text output also had to agree. Separate nonempty runs of `TestCheckOnly`, `TestCheckOnlyUsage` and `TestCheckOnlyCompletion` passed, covering mutations, error envelopes and the two ID candidates.
