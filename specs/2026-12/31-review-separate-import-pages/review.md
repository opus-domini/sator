<!-- faber:review v8 en -->

# Review — review separate import pages

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**A bad node hides an unrelated stale arrow in an ordinary page review**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on addfe5d
- **Limit** I tested on Linux with stable files in disposable modules. I did not repeat the full eleven-module inventory in [EV-001](execution.md#ev-001).

### Findings

- [ ] [REV-001](#rev-001) (blocker): An ordinary page check drops proven findings when another node is ambiguous
- [ ] [REV-002](#rev-002) (major): The exact review reference directs readers to the wrong page

### Criteria

- **Failed** AC-03 ([REV-001](#rev-001)): An unrelated duplicate or missing node erased the ordinary finding on line 10. The exact review kept the diagram and source locations alongside the gap. Unreadable source and ambiguous pages prevented success.
- **Passed** AC-01, AC-02, AC-04, AC-05

## 2. Evaluations

### EVAL-001

**A bad node hides an unrelated stale arrow in an ordinary page review**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on addfe5d
- **Limit** I tested on Linux with stable files in disposable modules. I did not repeat the full eleven-module inventory in [EV-001](execution.md#ev-001).

<!-- faber:reviewed content sha256:cc973882e2f1ebb0411ec0b671f7b9d1a0e43182b3b46edb1835077ac19aead3 after EV-001 -->

#### Findings

##### REV-001

**An ordinary page check drops proven findings when another node is ambiguous**

- **Severity** blocker
- **Where** `internal/check/diagram.go:213–221` and `internal/check/page_test.go:58–64`

On the guide's API page, I changed `P1 --> P2` to `P1 --> P1` on line 10. `sator check --page docs/architecture/api.md` evaluated two arrows and reported line 10. Adding `P2("other")` on line 12 made both outputs report `incomplete` with `ambiguous_node`, zero checks and zero findings. Adding `P2 --> UNKNOWN` instead did the same with `unknown_node`. The declarations and source for P1 were unchanged. The exact review retained line 10 in both cases. The ordinary parser discards the resolved graph on the first gap. The existing mixed-input page test only exercises exact review.

- **Fix** Keep resolved arrows and local node gaps together in ordinary and exact reviews. Continue rejecting an ambiguous page as a whole when the diagram itself cannot be selected. Test both node mutations beside an unrelated stale arrow in ordinary human and JSON output and update the parser assertions.

##### REV-002

**The exact review reference directs readers to the wrong page**

- **Severity** major
- **Where** `docs/reference/cli.md:178`

The exact review section says an arrow without an import points to the overview. With `--page docs/architecture/api.md --exact internal/api`, both reports instead identify `docs/architecture/api.md:10` for the stale arrow and `internal/api/dto.go:4` for the omission. The overview stays clean. Following the reference could lead a maintainer to edit the wrong drawing.

- **Fix** Name the selected import page as the location of stale arrows and explain that the overview is the default. Keep the separate source location for omissions.

#### Criteria

- **Failed** AC-03 ([REV-001](#rev-001)): An unrelated duplicate or missing node erased the ordinary finding on line 10. The exact review kept the diagram and source locations alongside the gap. Unreadable source and ambiguous pages prevented success.
- **Passed** AC-01: All 18 English and Portuguese previews from the parent directory retained the same two imports and printed the selected path in JSON and the review command. The watched inputs opened were `go.mod` and two source files. Both documents remained byte-identical. Four emitted commands passed in Bash with only Sator on `PATH`.
- **Passed** AC-02: A missing page or unrelated text failed with no coverage despite valid default inputs. A named review skipped both the overview and the pin even when each was malformed. The combined review failed on those inputs and never opened the detail page.
- **Passed** AC-04: Twenty-seven invalid invocations returned 64 without echoing rejected values or opening watched inputs. Links, a FIFO, an oversized file and nested modules yielded incomplete results without opening those pages. A regular page at exactly 2 MiB was read. A nested module also stopped the default overview.
- **Passed** AC-05: In a fresh service the summary checked five arrows and the detail checked three claims. Adding an allowed import passed native tests, lint and both ordinary reviews. Only the exact command flagged `internal/api/flags.go:3`. Removing the addition restored both checks. Navigation failed with the orphan page and passed after the sidebar edit. The local portal linked the two-arrow detail and five-arrow overview.

#### Checks

I read the approved scope, plan, [EV-001](execution.md#ev-001) and `e77bd5b..addfe5d`. In a detached checkout, `make ci-full` passed with 90.5% coverage, as did `make test-portal`, 18 individually filtered tests through `scripts/go-test-nonempty.sh`, `faber docs check`, `faber adr check 0008` and `git diff --check e77bd5b..addfe5d`. I used file-open watches for isolation, ran the generated guide, followed both sidebar links after `faber docs init` and checked the same stale arrow before and after introducing unrelated node errors.
