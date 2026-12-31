<!-- faber:review v8 en -->

# Review — verify fresh go import maps

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Fresh Go projects pass the printed command and conflicting module paths stop before writes**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on fc16fc3
- **Limit** Local Linux checks on fresh projects. Browser inspection covered the Portuguese page with all options and PostgreSQL at 1366 by 768.

### Findings

- [x] [REV-001](#rev-001) (blocker): A module path can turn an external dependency into a false missing arrow · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (suggestion): The command test accepts a missing Bash continuation · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Fresh Go projects pass the printed command and conflicting module paths stop before writes | 2026-12-31 on fc16fc3 | approved | — |
| [EVAL-001](#eval-001) The printed command flags standard imports in an untouched module named net | 2026-12-31 on 4d30dee | blocked | 2 |

## 2. Evaluations

### EVAL-001

**The printed command flags standard imports in an untouched module named net**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on 4d30dee
- **Limit** Local Linux checks only. The browser inspection covered a Portuguese starter with every capability at 1366 by 768.

<!-- faber:reviewed content sha256:a6d2c1ec844452d00e1cbe0f43a12447c954cd23be80e32dfb7a887f046aff3a after EV-001 -->

#### Findings

##### REV-001

**A module path can turn an external dependency into a false missing arrow**

- **Severity** blocker
- **Where** `internal/templates/assets/base/docs/architecture/overview.md.tmpl:103`, `internal/check/imports.go:170–187`

Run `sator new demo --module net --api`. In either language the printed command exits 1 before the first edit. It reports the standard imports `net` and `net/http` in `internal/api/server.go:8–9` as missing arrows to the module root and `http`. The ordinary review passes all three arrows. The native `make tidy ci-fast` passes too. With `--module github.com/jackc --storage=postgres`, the same prefix rule reports the external PostgreSQL driver as a local package. The reference explains that rule, but the new overview offers a full check that fails on these accepted inputs.

- **Fix** Handle collisions between the module path and actual external imports before promising a clean exact check. For example, reject conflicting choices during generation with an actionable error before writing. Test both forms of collision and a nearby valid module. Keep the real arrows and every source selection.

##### REV-002

**The command test accepts a missing Bash continuation**

- **Severity** suggestion
- **Where** `internal/cli/check_test.go:75`

I removed the first continuation backslash from an extracted command. Normalizing the arguments still produced the same list. Bash checked only 14 of 22 claims and exited 127 on the next line.

- **Fix** After joining escaped newlines, reject any remaining newline before splitting the arguments.

#### Criteria

- **Failed** AC-02 ([REV-001](#rev-001)): All 2,176 selectors matched the non-test directories in the matrix. The literal Bash commands passed there, but both language versions returned false findings for the accepted module name `net`.
- **Passed** AC-01: Across 320 fresh modules, the 2,558 arrows matched the distinct local import pairs with no duplicates. Declared nodes matched the source directories, including the standalone asset package. The three possible storage callers close the stores they open.
- **Passed** AC-03: The bilingual dashed-arrow control kept four ordinary checks, reported one omitted adapter import from the command and recovered the initial JSON on restoration.
- **Passed** AC-04: The published reports matched. The feature lesson checked eleven arrows and rejected a reversal and missing coverage. Native checks passed with the generator tools absent from PATH.

#### Checks

I reviewed `477e0d7..4d30dee` and reran the seven template and CLI tests in [EV-001](execution.md#ev-001) with `scripts/go-test-nonempty.sh`. I executed the printed Bash commands with only the built binary on PATH, comparing source files, nodes, edges and JSON across both languages and all four adapters plus no storage. I separately tried overlapping module paths and a broken line continuation. `make ci-fast` passed with 90.1% coverage, including the documentation checks. `make test-generated test-example`, `make test-portal`, `faber docs check` and `git diff --check` passed. The generated portal rendered nine nodes and thirteen arrows at natural width.

### EVAL-002

**Fresh Go projects pass the printed command and conflicting module paths stop before writes**

- **Verdict** approved
- **Reviewed** 2026-12-31 on fc16fc3
- **Limit** Local Linux checks on fresh projects. Browser inspection covered the Portuguese page with all options and PostgreSQL at 1366 by 768.

<!-- faber:reviewed content sha256:c9fda70d3c96e9e6e444e7b3f26c493f913ac482f45061422f174bf4d75b2333 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I reproduced the two conflicts from [EVAL-001](#eval-001) after [EV-003](execution.md#ev-003). Both languages now return 64 for `--module net --api` and `--module github.com/jackc --storage=postgres` in preview and creation. No new target appeared, and forced requests preserved the existing file. Using the suggested module path gave clean reviews with seven and eight checks respectively.
- **Resolved** [REV-002](#rev-002): I removed the first continuation backslash from the command passed to the selection test in a temporary test overlay. The old test accepted it. The check in [EV-003](execution.md#ev-003) rejected it for an unescaped newline in all 128 cases.

#### Criteria

- **Passed** AC-01: For each of 320 projects, arrows matched the distinct production import pairs, with no duplicates and the standalone asset node wherever selected. I counted 2,558 arrows in total.
- **Passed** AC-02: All 320 Bash commands ran with only the built binary on PATH before dependency installation. The 2,176 selectors matched the production directories. Each JSON count included all arrows and all selectors. Across seven profiles, 76 conflicting choices returned 64 twice and 126 valid controls passed their copied commands.
- **Passed** AC-03: The bilingual adapter mutation left four ordinary arrows, produced one exact finding for the missing dependency and restored the original JSON.
- **Passed** AC-04: The published reports matched the CLI and the lesson verified eleven arrows and its negative controls. Both corrected Go projects passed `make tidy ci-fast` offline without either generator tool on PATH.

#### Checks

I reviewed `4d30dee..fc16fc3`, the linked generation decision and the order of validation and writes. I reran nine focused tests through `scripts/go-test-nonempty.sh` and compared module choices against the external imports listed by Go offline. `make ci-fast` passed with 90.2% coverage and no lint issues. `make test-generated test-example`, `make test-portal`, `faber check`, `faber docs check`, `faber adr check 0007` and `git diff --check` passed. The generated portal showed nine nodes, thirteen arrows at natural width and a command that checked all 22 claims.
