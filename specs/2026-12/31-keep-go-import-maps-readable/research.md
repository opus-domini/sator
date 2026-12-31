<!-- faber:research v8 en -->

# Research — keep Go import maps readable

- **Examined** 2026-12-31 on 54424f6

## 1. Answer

**When does a Go import preview need a different layout to stay legible?**

A wide row of destinations can shrink entire paths to a few pixels. With six or more distinct destinations outside the source selection, arranging the targets vertically reduced width in every trial. Keep small maps in their current orientation.

- **Limit** These are browser measurements for one theme and a local set of graph shapes. Smaller screens, very long names and dense graphs can still require zoom or a narrower selection.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Use `flowchart LR` when six or more distinct targets are outside the selection
  - Count the extra nodes already needed for the diagram. Shared targets and arrows between selected sources should not inflate the count.
  - Against: The browser may need vertical scrolling. A threshold based on names or fonts would be harder to predict and would not transfer reliably between renderers.

- REC-02 (REF-01, REF-03): **Adopt** — Recognize both layout headers on inspection
  - The arrows have the same meaning in both directions. A team can edit the layout without changing the supported grammar for titles, legends, nodes or claims.
  - Against: The old checker rejects LR. Document the accepted headers and test both in ordinary and exact reviews.

- REC-03 (REF-02): **Defer** — A manual direction flag or a second rendering engine
  - Teams own their Markdown. They can change the first line by hand. There is no demonstrated need for more CLI surface or browser dependencies in Sator.

## 3. Sources

- REF-01: `internal/check/map.go`, `internal/check/diagram.go` and the Docsify renderer used by `make test-portal`.
- REF-02: Measured local diagrams in that renderer at 1366 × 768 and 390 × 768. Compared the two header choices on the same text and shape.
- REF-03: [Preview contract](../31-preview-go-import-maps/requirements.md) and [explicit package review](../31-guard-exact-go-imports/requirements.md).

## 4. Evidence

In a disposable module, map `internal/shipping` with blank imports of `internal/exampleNN`. For 12 and 67 destinations the desktop label boxes measured 8 and 2 pixels high in TB. Both measured 17 pixels in LR. For one destination on mobile the original TB label was 17 pixels high and LR reduced that to 12. At 67 destinations the LR graph reached 4079 pixels high on desktop and its mobile labels still measured just 6 pixels.

Use a local import inventory from eleven modules. Preserve path lengths, separators, sharing and source membership with substitute labels. Measure each Mermaid SVG's natural width and height. The samples include 184 individual sources with at least two targets and 277 disjoint groups within each batch size of 2, 3, 6 or 12 sorted sources with at least three outside targets. Groups can overlap across batch sizes.

For six or more outside targets, all 62 single and 177 grouped samples were narrower in LR. At the desktop article width of 968 pixels, 6 fit at natural width under TB and 200 under LR. In LR, 100 exceeded the screen height. Four smaller groups with four or five outside targets became wider in LR. These observations support a simple cutoff and a recommendation to scope crowded diagrams.
