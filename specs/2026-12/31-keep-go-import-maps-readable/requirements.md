<!-- faber:requirements v8 en -->

# Requirements — keep Go import maps readable

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:dd767049247f37bf8d8802f724df2e844a87dc1400806fd1d36cff1926f5a5c5
     bound sha256:9a3b530ece95ed6299965586b524bdb08f13e91d0a83012700ff4b3f2d79532c -->

## 1. Problem and Scope (Including Out of Scope)

Teams copying a preview of a package with many dependencies can get a single row of labels that is too wide to read. Manually changing the Mermaid direction currently prevents Sator from checking that page.

- G-01: Reduce the width of large import previews while preserving compact previews.
- G-02: Keep the same evidence and meaning when a team chooses either supported orientation.
- NG-01: No new flags, renderer in the CLI, document edits or automatic graph partition. Keep [REC-03](research.md) deferred.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Render `flowchart LR` at six or more distinct destination packages outside the selected sources. Use `flowchart TB` otherwise, including leaves. Apply [REC-01](research.md) to human Markdown and the JSON preview in both languages.
- FR-02 (G-02): Accept either header for the same ordinary or exact import claims. Preserve the strict syntax checks for unrecognized headers and other diagram constructs as in [REC-02](research.md).
- FR-03 (G-01, G-02): Explain manual orientation, the selection rule and the cost in vertical space to teams choosing a review scope.
- NFR-01 (G-01, G-02): Preserve deterministic ordering, labels, size limits, file and line attribution and offline operation. Never hide a package or arrow to fit the page.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Count the right destinations
  - Given five and six outside targets, duplicate destinations, internal edges and a leaf
  - When requesting an English or Portuguese preview in different source orders
  - Then the header follows the count of distinct outside targets and every expected pair remains present with stable IDs and evidence

- AC-02 (FR-02, NFR-01): Retain the contract when the layout changes
  - Given pages that differ only in orientation
  - When checking them in ordinary and exact mode before and after a dependency change
  - Then both modes produce the same results for each orientation and unsupported headers still fail

- AC-03 (FR-01, FR-03): Verify readability and limits
  - Given a compact preview and a package with twelve destinations
  - When rendering the actual output on desktop and a narrow screen
  - Then compact layout stays unchanged, the desktop twelve-target labels are taller than before and the guide explains scrolling and scope choices

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01): **Renderer** — Use the existing node inventory for layout.
- IMP-02 (FR-02): **Checker** — Accept the second direction explicitly and test equivalent claims.
- IMP-03 (FR-03): **Documentation** — Publish the rule and how to adjust a crowded page.

- RISK-01: Counting all arrows may rotate a compact graph.
  - Check (AC-01): Exercise shared destinations and selected packages that import each other.
- RISK-02: A permissive parser could accept other Mermaid statements on the header.
  - Check (AC-02): Reject unsupported orientations and extra syntax on the header line.
- RISK-03: The alternative layout may make the page very tall.
  - Check (AC-03): Include a large sample and document the tradeoff.
