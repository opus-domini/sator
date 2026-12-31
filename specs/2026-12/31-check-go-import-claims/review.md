<!-- faber:review v8 en -->

# Review — check go import claims

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Ambiguous diagrams now fail and oversized directories consume the shared budget**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on 0489578
- **Limit** I tested stable Linux checkouts. I did not test other operating systems or concurrent changes to the input files.
- **Limit** I repeated the historical pilot on copies of six prepared snapshots from one project. I did not reconstruct its Git history.

### Findings

- [x] [REV-001](#rev-001) (blocker): Conflicting package legends can earn a clean result · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): Overflowing directories do not consume the module's entry budget · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (blocker): Literal examples can create coverage or hide a second diagram · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-05

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Ambiguous diagrams now fail and oversized directories consume the shared budget | 2026-12-31 on 0489578 | approved | — |
| [EVAL-001](#eval-001) Contradictory mappings can pass and oversized directories reuse the read budget | 2026-12-31 on 580f732 | blocked | 3 |

## 2. Evaluations

### EVAL-001

**Contradictory mappings can pass and oversized directories reuse the read budget**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on 580f732
- **Limit** I exercised stable Linux checkouts. Other operating systems and concurrent edits were outside this run.
- **Limit** The historical pilot used copies of six prepared snapshots from one project. I did not independently reconstruct its Git history.

<!-- faber:reviewed content sha256:3832fb2aabff694e8799392d5cbbc978ade175a31d0db57b521e441f9bd340df after EV-002 -->

#### Findings

##### REV-001

**Conflicting package legends can earn a clean result**

- **Severity** blocker
- **Where** `internal/check/diagram.go:134–143`

I gave `CMD --> PKG` a source importing `pkg/demo` and two adjacent starter legends mapping `pkg` to `pkg/demo` and `pkg/other`. The portal showed both mappings in one paragraph. The command exited 0 with one checked claim, whether the legends shared a line or occupied consecutive lines. The second legend alone produced a finding. The reader accepts the first prefix and ignores the contradiction.

- **Fix** Require an unambiguous mapping in the legend paragraph. Test conflicting declarations on one and two lines, in both orders, preserving the starter's explanatory prose.

##### REV-002

**Overflowing directories do not consume the module's entry budget**

- **Severity** blocker
- **Where** `internal/check/imports.go:176–190`

With 9,999, 2 and 1 entries in three referenced directories, the first package gave a finding, the second exhausted the allowance and the third was still read and reported. A first package with 10,001 entries likewise left the entire budget available. Each overflow returns before debiting the entries already listed, so the inspector can repeat a full listing for each oversized directory.

- **Fix** Charge entries returned by a listing even on overflow or error. Stop listing new packages once the allowance is spent, retain prior findings and test cumulative limits across several directories.

##### REV-003

**Literal examples can create coverage or hide a second diagram**

- **Severity** blocker
- **Where** `internal/check/diagram.go:44–58`

I placed the entire sample diagram and legend inside a literal `<pre>` block. Docsify showed one code example and zero Mermaid diagrams. The check still exited 0 with one checked claim. In a second page, two titled diagrams surrounded an indented code example containing only `<!--` with four leading spaces and blank lines around it. Docsify drew both diagrams. The checker treated that code as a comment opener and passed only the first diagram.

- **Fix** Respect literal block boundaries when selecting a diagram. Keep indented code out of comment detection, ignore raw preformatted examples or flag uncertain scope, and add both negative controls.

#### Criteria

- **Failed** AC-03 ([REV-001](#rev-001), [REV-003](#rev-003)): Contradictory mappings and literal Markdown examples produced false success. An independently broken source did correctly retain the other finding and report an invalid Go file.
- **Failed** AC-05 ([REV-002](#rev-002)): An exact split of 9,998, 1 and 1 entries checked all three sources. Overflow in an earlier directory allowed further listings past the documented cumulative limit. Symlink, FIFO, cancellation and byte-limit tests passed.
- **Passed** AC-01: The 128 bilingual generation cases checked the rendered arrow counts. Five fresh Go starters checked 2, 3, 3, 7 and 11 claims with an empty PATH before dependency setup. Native checks passed.
- **Passed** AC-02: A synthetic module with forward references, dashed wiring, a test-only import, an extra import and a Windows alias identified just lines 7 and 9. Fixing the two imports restored a clean result. Four later pilot snapshots reproduced the same two contradictions among 45 claims.
- **Passed** AC-04: Named and current directory calls with an empty PATH returned identical JSON bytes and no stderr. Text showed the same finding lines, messages and hints. Exit codes were 0 for clean, 1 for non-clean reports and missing roots, and 64 for bad flags or arity.

#### Checks

I inspected the entire diff from `6d8ad4f` in a clean detached worktree. `make test-short`, `make ci-fast` (88.3% coverage, zero lint issues), `make test-generated`, `make test-portal`, `faber adr check 0005` and `git diff --check 6d8ad4f` passed. The existing tests miss contradictory legends and reuse of a budget after overflow. I compared `bin/sator check` with the rendered guide, CLI reference and ADR using `agent-browser`. The synthetic Markdown controls counted rendered diagrams and compared those counts with reported coverage. Five runs per historical snapshot matched byte for byte with unchanged file contents and modification times.

### EVAL-002

**Ambiguous diagrams now fail and oversized directories consume the shared budget**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 0489578
- **Limit** I tested stable Linux checkouts. I did not test other operating systems or concurrent changes to the input files.
- **Limit** I repeated the historical pilot on copies of six prepared snapshots from one project. I did not reconstruct its Git history.

<!-- faber:reviewed content sha256:b804e41719c95652636f10b763d50a493f3aab25736558ec8c491e5266ac628a after EV-004 -->

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-004](execution.md#ev-004) now rejects all 24 combinations of English and Portuguese mappings, order and paragraph spacing that I tried. Each returned `unknown_mapping` with zero claims checked. Both single-language controls passed.
- **Resolved** [REV-002](#rev-002): I repeated [EV-004](execution.md#ev-004) with real directories. The 9,998 + 1 + 1 case checked all three packages. With 9,999 + 2 + 1, only the first finding remained. A first directory of 10,001 entries left three limit gaps and no findings. Claims about an already checked package still retained their evidence.
- **Resolved** [REV-003](#rev-003): I compared [EV-004](execution.md#ev-004) with the rendered Docsify examples. A literal `<pre>` sample drew no diagram and returned `no_coverage`. Two charts separated by an indented comment opener both rendered and returned `ambiguous_diagram`. A live chart after a literal example still reported its exact line.

#### Criteria

- **Passed** AC-01: All 128 bilingual generation cases checked their arrow counts. Five fresh Go starters verified 2, 3, 3, 7 and 11 claims before dependency setup and passed native tests.
- **Passed** AC-02: The mixed diagram reported exactly lines 7 and 9 with the resolved packages and correction hints. Only the production alias counted. Adding the missing imports restored a clean result. Five runs per historical snapshot reproduced the two clean and four stale reports with unchanged inputs.
- **Passed** AC-03: Ambiguous diagrams, missing evidence, nested modules and broken files all returned nonzero. Breaking the second source left the first finding visible with an `invalid_go` gap.
- **Passed** AC-04: With an empty PATH, named and current directory runs produced identical JSON, empty stderr and matching text evidence. Clean, unsuccessful and invalid calls exited 0, 1 and 64 respectively.
- **Passed** AC-05: I tested exact and excessive sizes for 2 MiB files, 32 MiB total source, 10,000 entries, 256 nodes and 512 claims. Symlinks and a FIFO returned gaps. Interrupting an active source read with either SIGINT or SIGTERM returned one cancellation envelope, exit 1 and unchanged files.

#### Checks

I reviewed the changes since [EVAL-001](#eval-001) in a clean detached worktree and ran seven focused tests with `scripts/go-test-nonempty.sh`. `make test-short`, `make test-portal`, `make fuzz` (five targets, 15 seconds each), `faber adr check 0005` and `git diff --check 6d8ad4f` passed. The first `make ci-full` stopped on the default scanner version. Rerunning with the pinned `govulncheck` passed with 88.3% coverage, zero lint issues and no reported vulnerabilities. I also compared CLI output with the rendered reference and exercised the original failures against the binary.
