<!-- faber:requirements v8 en -->

# Requirements — preview Go import maps

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:631f017f5f49bec415070f0a49292a981b3eec6131b18475640017e8b7705c55
     bound sha256:7c61ec84058e1253f4fbd1de92c728ca07e85a89d5c92ae0c0d412a122cb6b6d -->

## 1. Problem and Scope (Including Out of Scope)

A maintainer of an existing Go module has to transcribe import declarations, select a mapping and write Mermaid before checking a single package. The one-arrow example leaves that work to the team and does not cover a root library or a leaf. A review can therefore succeed on the pin alone.

- G-01: Offer a reviewable starting map for one or more real source packages.
- G-02: Make the proposed scope verifiable from its evidence, including a package with no outgoing imports.
- NG-01: No background inventory, project edits, initialization, dependency resolution or verdict on whether the proposed architecture is desirable. Keep [REC-04](research.md) deferred.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): `sator map [dir]` requires at least one repeatable `--from <package>`. Apply the same directory rules as `check --exact`, including `.`. Accept `--lang en` by default and Portuguese via `pt` or `pt-BR`. Invalid selectors, languages or arguments must give usage before opening a project. See [REC-01](research.md).
- FR-02 (G-01, G-02): Print copyable Markdown with one supported Mermaid diagram, accurate literal labels, the matching legend and the exact review command for use from the module root. Include every selected source and its distinct direct module targets, including isolated sources. The same selection and language must give the same bytes regardless of flag order. See [REC-02](research.md).
- FR-03 (G-02): With `--json` return a single object containing `module`, sorted `from`, `imports` ordered by source then target, and identical `markdown`. Each pair names `from`, `to`, `path` and `line` at the first physical occurrence. Use an empty array for zero imports. See [REC-03](research.md).
- NFR-01 (G-01, G-02): Stay offline, confined, read-only and cancellation aware. Inspect only the root module, source boundaries and the selected packages within the existing shared budgets. A failed read, unsupported target or diagram beyond 256 nodes or 512 arrows gives an operational error with no partial preview. Preserve the CLI error envelopes and unrelated commands.

## 3. Acceptance Criteria

- AC-01 (FR-01, FR-02): Check a copied preview
  - Given a root package, multiple source directories, duplicate basenames and a leaf
  - When a maintainer requests either language and pastes the Markdown into an overview
  - Then the printed command passes and covers all selected sources and distinct arrows
  - And a new import triggers a finding, including the first dependency of a leaf

- AC-02 (FR-02, FR-03): Verify the evidence behind the drawing
  - Given repeated imports, test files, different build variants, nested targets and similar module prefixes
  - When comparing text, JSON and permuted selections
  - Then the Markdown is deterministic and the pair list identifies each first physical import line
  - And an isolated leaf has no fabricated arrow

- AC-03 (FR-01, FR-03, NFR-01): Refuse untrustworthy previews
  - Given invalid flags, unreadable or unsafe selected files, nested sources, cancellation or excess inputs
  - When requesting either format
  - Then no partial map escapes and usage and operational failures stay distinct
  - And malformed or unavailable unrelated inputs cannot disturb a valid preview

- AC-04 (FR-02, NFR-01): Keep the proposal bounded and portable
  - Given diagrams at the node and arrow limits and the same module with one extra target or edge
  - When previewing offline
  - Then the supported cases fit the local renderer's text budget and pass exact review
  - And excess cases fail without rewriting documentation or starting project tools

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-02, FR-03, NFR-01): **Evidence and map** — Share module inspection and diagram terminology in `internal/check`.
- IMP-02 (FR-01, FR-03, NFR-01): **CLI** — Introduce the map command, help and JSON handling.
- IMP-03 (FR-01, FR-02, FR-03): **Documentation** — Teach adoption, verification and selective maintenance in the guide, reference and entry points.

- RISK-01: Copying an observed graph could become a mechanical approval of a new dependency.
  - Check (AC-01, AC-02): Show how to review the evidence, restore a mutation and keep a curated map.
- RISK-02: Long labels or unchecked sources could lead to a misleading partial result.
  - Check (AC-03, AC-04): Test maximum labels, limits, errors after valid sources and an actual portal render.
