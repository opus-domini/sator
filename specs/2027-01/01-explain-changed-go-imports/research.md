<!-- faber:research v8 en -->

# Research — explain changed Go imports

- **Examined** 2027-01-01 on 1ac0f22

## 1. Answer

**Which changes in declared Go imports need more context in a two-tree review?**

A direct import can disappear while an indirect route remains. State what the opposite tree shows beside each changed pair. In 23 of 48 comparisons with import changes, at least one pair had an indirect path in the other copy. In 37 of the 41 indirect cases the first hop identified the only intermediate package on the selected path.

- **Limit** Retrospective local comparisons by the agent, with at most 100 first-parent transitions per repository. The sample includes ordinary commits and merges. It measures the available evidence, without observing changes to reviewer decisions.
- **Limit** One large comparison accounted for 120 of the 245 changes. All endpoints on the side declaring the changed import were available. Synthetic cases must cover exceptions.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Explain the opposite tree for each changed pair
  - Of 216 additions, 28 had an indirect route in the base, 21 had none and 167 lacked at least one scanned endpoint. For 29 removals those counts in the head were 13, eight and eight. These are distinct review decisions.

- REC-02 (REF-02, REF-03): **Keep** — Show the complete path on demand
  - A review may have 8,192 changes in each direction. Repeating whole paths or scanning the other module for every change would be costly. A distance and first hop identify the route to investigate with `why`.

- REC-03 (REF-01, REF-03): **Defer** — Evaluate the consumers of changed packages separately
  - Production files changed in 230 comparisons without any import delta. Adding consumer lists to every review would mix two questions and a dependency change alone would miss many cases.

## 3. Sources

- REF-01: First-parent replay across eleven local Go repositories on 2027-01-01, anchored at the [discovery survey](../01-discover-go-import-coverage/research.md). Compared production file paths and Git blobs, excluding test and nested modules. Of 884 transitions one introduced the module and two changed its name. On the other 881, an independent import parser and graph walk agreed with every reported delta, location and all 245 `why --base` results in the installed c96b09f binary.
- REF-02: `internal/check/{review,paths}.go`, `docs/guides/day-two.md` and `.github/scripts/review-imports.sh` at 1ac0f22. Both trees are already available to the comparison. The guide sends a reviewer to a second scan for reachability. The advisory summary consumes the flat endpoints.
- REF-03: Tier 1 Faber challenge on 2027-01-01. Two independent reviews of runtime costs and daily value favored compact context and separate consumer discovery. The agent chose a package name as the first hop and kept full locations in `why`. Reconsider if the worst allowed comparison becomes impractical or missing endpoint labels obscure the actual source changes.
