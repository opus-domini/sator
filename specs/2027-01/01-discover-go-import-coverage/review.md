<!-- faber:review v8 en -->

# Review — discover go import coverage

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**An oversized source now points to a working one-arrow example**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2027-01-01 on 2261646
- **Limit** I checked the aggregate results of the eleven-module run in [EV-003](execution.md#ev-003). Independent reruns used this project and disposable modules on Linux.

### Findings

- [x] [REV-001](#rev-001) (minor): A module with no suitable example ends with an empty heading · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) An oversized source now points to a working one-arrow example | 2027-01-01 on 2261646 | approved | — |
| [EVAL-001](#eval-001) Inspection separates declared imports from checked claims and preserves uncertainty | 2027-01-01 on 1ad5b10 | approved | 1 |

## 2. Evaluations

### EVAL-001

**Inspection separates declared imports from checked claims and preserves uncertainty**

- **Verdict** approved
- **Reviewed** 2027-01-01 on 1ad5b10
- **Limit** I read the aggregate results and validation procedure for the eleven-module trial in [EV-001](execution.md#ev-001). I reran the checks on Linux using this project and disposable modules only.

<!-- faber:reviewed content sha256:36f8e0549cc0603754949cac2a06a96d3c8f2aa94d611f6dfda3f74adff99e46 after EV-001 -->

#### Findings

##### REV-001

**A module with no suitable example ends with an empty heading**

- **Severity** minor
- **Where** `internal/cli/inspect.go:95–104`

A root package importing 256 distinct targets without scanned source, with no overview, produces a correct inventory followed by an empty “From the module root” heading. The map would exceed the node limit, no scanned package has importers and no claims are available.

- **Fix** In this case, omit the heading or include a useful pointer to `sator check --help`. Exercise the text output for this combination.

#### Criteria

- **Passed** AC-01: With an empty PATH, both formats agreed on four packages, three pairs and one absent target. Repeated variants, excluded files and a nested module left the totals unchanged. Files and modification times stayed intact.
- **Passed** AC-02: Two true claims for the same pair and one stale arrow gave one shown pair, three checked claims and the physical line of the contradiction. Inspection exited 0 and the focused check exited 1.
- **Passed** AC-03: Missing, duplicated, mislabelled and linked pages preserved the inventory with unknown overlap. Invalid selectors failed before an unavailable module was opened. Broken and linked Go source, cancellation and a 2,049th package produced no inventory.
- **Passed** AC-04: I followed the named-page hint, ran the map and impact examples and verified the saved preview with an exact check. With 2,048 packages the preview fit 255 destinations and was withheld at 256, 513 and 2,047. [REV-001](#rev-001) affects the heading when no example fits.

#### Checks

I read the full `c96b09f..1ad5b10` diff and confirmed a clean checkout. The nonempty runner passed `TestInspect`, `TestInspectBoundaries` and `TestInspectCommand` separately. `make ci-fast` passed with 91.9% coverage and 19 checked claims. `git diff --check` and `make test-portal` passed. I read the rendered guide and CLI reference with `agent-browser`. I ran the built binary with an empty PATH. Across 32 additional generated graphs, repeated JSON reports matched independently calculated rows, missing targets, intersections and stale pairs.

### EVAL-002

**An oversized source now points to a working one-arrow example**

- **Verdict** approved
- **Reviewed** 2027-01-01 on 2261646
- **Limit** I checked the aggregate results of the eleven-module run in [EV-003](execution.md#ev-003). Independent reruns used this project and disposable modules on Linux.

<!-- faber:reviewed content sha256:0d177793c4f056bc071c4a42376b7bae36641f44389b55261440685a53212a04 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I reproduced the original case after [EV-003](execution.md#ev-003). With 256 unscanned destinations and no overview, the only suggested command was `sator check --help`. I ran it and verified that its one-arrow diagram passed the focused check in a matching module.

#### Criteria

- **Passed** AC-01: Text and JSON still agreed on four packages, three distinct pairs, direct importers and the unscanned target. Repeated declarations and excluded sources left those counts unchanged. Labels matched zero, one and multiple imports.
- **Passed** AC-02: A repeated true arrow and a stale arrow yielded one shown pair and three checks. Inspection exited 0 and the focused check exited 1. Adding a second stale claim changed the label from one finding to two findings.
- **Passed** AC-03: Missing, ambiguous and linked pages retained the inventory with unknown overlap. Invalid selectors exited 64 before opening a missing module. Broken and linked sources, cancellation and an excess package returned no inventory.
- **Passed** AC-04: The named-page example passed an exact check, and the impact command found its importer. A map fit 255 destinations. At 256 and 257 the CLI directed the reviewer to the small example. The 2,048-package case kept its valid impact command.

#### Checks

I read `1ad5b10..2261646` and ran the built binary with an empty PATH. The nonempty runner passed `TestInspect`, `TestInspectBoundaries`, `TestInspectCommand`, `TestCheckOnly` and `TestCheckToolchainCoverage`. `make ci-fast` passed with 91.9% coverage and 19 checked claims. `git diff --check` and `make test-portal` passed. I verified the rendered guide and CLI reference with `agent-browser`.
