<!-- faber:research v8 en -->

# Research — discover Go import coverage

- **Examined** 2027-01-01 on c96b09f

## 1. Answer

**How can a reviewer find a useful Go package and see what an overview leaves out?**

Offer a separate inventory of declared imports and their overlap with one page. In nine of eleven local Go modules the default check had no arrows to verify. Eight of those checks passed on the Go pin alone. A clean overview in another project showed 49 of 131 distinct imports. A short summary can be entirely accurate.

- **Limit** One local workspace, one day and a retrospective review by the agent. The counts measure available evidence. They cannot establish an appropriate coverage target or a change in human decisions.
- **Limit** The projects stay private. The public examples use Sator and small reproducible modules.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Give discovery its own bounded read of one module
  - A whole-module diagram would exceed the 512-arrow limit in the largest case. A focused map first requires a source name. A focused check should remain usable with an unrelated broken file.

- REC-02 (REF-01, REF-03): **Adopt** — Count distinct declared pairs that appear on one supported page
  - One checked arrow can be stale or repeated. With no usable diagram, leave the overlap unknown and still list the packages. Preserve the page diagnostics.

- REC-03 (REF-01, REF-04): **Adopt** — Use actual package names in the next step
  - One source per module produced eleven previews that passed an exact check on separate trial pages. Users still choose which dependencies deserve documentation.

- REC-04 (REF-03, REF-04): **Keep** — Leave enforcement with the project
  - The inventory can answer its question even with a contradicted claim. A missing requested page or incomplete evidence prevents that answer. Only explicit checks enforce the claims.

## 3. Sources

- REF-01: Local survey on 2027-01-01 with the installed build at c96b09f. Read every repository root with a Go module in one workspace. Across 3,204 production files in 345 packages, a separate Go import parser agreed with all 1,396 pairs and their locations from one `map --from` per package. Compared local sources with the checked-out commits and verified the largest source of each in disposable copies.
- REF-02: `internal/check/inventory.go`, `internal/check/map.go` and `internal/cli/check.go` at c96b09f. The inventory already has limits. The map reads selected sources. The hint asks for a placeholder.
- REF-03: `internal/check/imports.go` and `internal/check/review.go` at c96b09f. The checked count includes contradictions. The comparison already records claims and evidence by pair.
- REF-04: Tier 1 Faber challenge on 2027-01-01. Three isolated reviews examined architecture, runtime failures and daily use. All favored a separate query over broader reads in `check` or `map`. One initially preferred success for any completed inventory. After one exchange all accepted reporting incomplete or requested missing coverage as an unsuccessful query. The agent chose this contract under delegated authority. Prefer guidance alone if users can choose a source and distinguish summaries from exact checks just as reliably without the query.
