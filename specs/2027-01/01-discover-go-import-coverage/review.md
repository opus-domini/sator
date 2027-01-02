<!-- faber:review v8 en -->

# Review — discover go import coverage

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Inspection separates declared imports from checked claims and preserves uncertainty**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on 1ad5b10
- **Limit** I read the aggregate results and validation procedure for the eleven-module trial in [EV-001](execution.md#ev-001). I reran the checks on Linux using this project and disposable modules only.

### Findings

- [ ] [REV-001](#rev-001) (minor): A module with no suitable example ends with an empty heading

### Criteria

- **Passed** AC-01–AC-04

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
