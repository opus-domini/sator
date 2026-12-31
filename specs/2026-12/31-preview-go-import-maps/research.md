<!-- faber:research v8 en -->

# Research — preview Go import maps

- **Examined** 2026-12-31 on fb899e1

## 1. Answer

**How can a team start reviewing Go imports without an existing map?**

Preview a diagram from named source packages using the same import reader as the check. Print the diagram, its legend and a command that tests the chosen scope. The team reviews the proposal and decides which claims to keep.

- **Limit** The inventory describes a convenience sample. It measures the work to encode a map, not adoption or the architectural value of a particular arrow.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Start with explicit sources
  - Nine modules lacked supported maps. A root library and packages outside the starter layout need literal labels. A single source had up to 67 targets while a complete module reached 702 pairs.
  - Against: Selecting paths by hand requires a starting point. Show an example using one package and give the root spelling in help.

- REC-02 (REF-02, REF-03): **Adopt** — Use short deterministic IDs with full labels
  - Several sources imported different packages sharing a basename. Number the nodes in a stable order so short IDs stay distinct and labels retain the full package path.
  - Against: Adding a package can renumber nodes. A preview is for initial adoption and manual comparison. Replacing a curated diagram automatically could erase intentional omissions.

- REC-03 (REF-01, REF-02): **Adopt** — Include exact review instructions and separate evidence
  - The sample had 94 sources with no outgoing module import. A selected leaf still makes a useful claim. In JSON, show one location for each distinct pair so a maintainer can inspect the source before adopting the drawing.

- REC-04 (REF-01, REF-02): **Defer** — Discover a project's architecture by walking the tree or editing the overview
  - Reading only selected sources keeps the scope explicit and avoids searching through nested modules, ignored files or unrelated applications.

## 3. Sources

- REF-01: Offline `sator check --json` on eleven local modules with the published build and the existing branch. Only aggregate results are recorded here.
- REF-02: Independent inventory from `go/parser` in imports-only mode, checked against frozen copies of production files in the same sample. No application code ran.
- REF-03: Render trials using the Sator portal's Mermaid renderer in a dedicated browser session.

## 4. Evidence

The existing review found two supported maps, one clean and one with two stale arrows. Ten modules had a supported toolchain comparison. A successful pin check provided no architecture evidence in eight of them.

The inventory covered 3,197 non-test Go files, 345 source directories and 1,396 distinct module pairs across build variants. The median package imported two module targets, 85 packages imported at least five and 31 imported at least ten. In 17 single-source maps two or more nodes would share a basename. A separate trial with independently assembled diagrams identified one added dependency in every source and restored the clean result after each reversal.

In the local portal, synthetic diagrams with 499, 500, 501 and 512 directed edges all rendered. A 48,028-character diagram rendered, while 50,028 and 52,028 characters exceeded the page's 50,000-character limit. Keep a boundary case with long labels in the test suite. Other renderers may impose different limits.
