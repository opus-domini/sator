<!-- faber:review v8 en -->

# Review — review go import changes

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**A missing review argument can consume --json and even select an unintended base**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on e26b8c4
- **Limit** I ran the Linux checks on stable local trees and replayed only the Sator history. I did not verify the second history or the pull request sample in [EV-001](execution.md#ev-001) and [EV-002](execution.md#ev-002).
- **Limit** I inspected the successful full gate log from [EV-002](execution.md#ev-002) and reran `make ci-fast` and `make test-portal`. I did not repeat the full gate.

### Findings

- [ ] [REV-001](#rev-001) (blocker): A missing value swallows the JSON flag on review

### Criteria

- **Failed** AC-05 ([REV-001](#rev-001)): Help, completion, repeated flags, the offline example and ordinary exit codes passed. A missing flag value immediately before `--json` broke the one-document guarantee and could yield a false success.
- **Passed** AC-01–AC-04

## 2. Evaluations

### EVAL-001

**A missing review argument can consume --json and even select an unintended base**

- **Verdict** blocked
- **Reviewed** 2027-01-01 on e26b8c4
- **Limit** I ran the Linux checks on stable local trees and replayed only the Sator history. I did not verify the second history or the pull request sample in [EV-001](execution.md#ev-001) and [EV-002](execution.md#ev-002).
- **Limit** I inspected the successful full gate log from [EV-002](execution.md#ev-002) and reran `make ci-fast` and `make test-portal`. I did not repeat the full gate.

<!-- faber:reviewed content sha256:b862cd2bfaff518cf60ba8f1460a599071b6b41cc4252fb9aa946682159d1567 after EV-002 -->

#### Findings

##### REV-001

**A missing value swallows the JSON flag on review**

- **Severity** blocker
- **Where** `internal/cli/cli.go:146` in `outputFlagsFirst`

`sator review --base --json` opened a directory named `--json`. Without that directory it exited 1 with empty stdout. With a valid matching module there it exited 0 in text mode. `sator review --base=. --page --json` and the equivalent `--exact` call exited 64 with only stderr. The inspection command guard covers `check` and `map` alone.

- **Fix** Include `review` in the missing-value handling for inspection commands. Test all three flags before `--json`, asserting exit 64, one usage envelope and empty stderr before opening any directory. Preserve explicit values such as `--base=./--json`.

#### Criteria

- **Failed** AC-05 ([REV-001](#rev-001)): Help, completion, repeated flags, the offline example and ordinary exit codes passed. A missing flag value immediately before `--json` broke the one-document guarantee and could yield a false success.
- **Passed** AC-01: The swap retained equal counts and located the changed pairs on the correct physical lines. Moving an unchanged occurrence, adding test files and hiding broken input under excluded directories or a nested module left the delta intact.
- **Passed** AC-02: All 256 combinations of two possible imports and two possible promises on each side matched independent sets of new, inherited, resolved and withdrawn evidence. Moving lines and repeating arrows kept the same finding identities.
- **Passed** AC-03: Removing the page, duplicating its diagram, removing an exact node and changing its title path kept the code delta but prevented claim classification. Adopting the first valid diagram succeeded.
- **Passed** AC-04: Identical roots, different modules, invalid Go, cancellation, links and resource limits rejected the comparison. Independent FIFO, malformed file and 10,001 extra entry probes yielded operational errors without partial changes.

#### Checks

I reviewed `9604154..e26b8c4` and ran `TestReviewSources`, `TestReviewClaims`, `TestReviewBoundaries` and `TestReviewCommand` via `scripts/go-test-nonempty.sh` with race detection. All four passed. `make ci-fast` passed with 91.1% coverage, as did `faber adr check 0009`, `faber docs check`, `git diff --check` and `make test-portal`. With empty `PATH`, the guide produced the added dependency on line 2 without changing either input. All 27 Sator history pairs through `9604154` matched a separate source scan for additions, removals and line locations. Independent flag probes exposed [REV-001](#rev-001).
