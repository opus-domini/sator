<!-- faber:requirements v8 en -->

# Requirements — distinguish import diagrams

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:9f2751ab031ad5ef66b099569a6e9be2e9c22cdc3455c54b6770f8171caff73d
     bound sha256:53aff69381a285c03fe59a03406072f806fad1ccd286d99a19fe137889ad0507 -->

## 1. Problem and Scope (Including Out of Scope)

An overview and a [second import page](../31-review-separate-import-pages/requirements.md) can pass inspection separately but fail to publish together. A portal that looks up diagrams by accessible title cannot tell the two maps apart.

- G-01: Produce a distinct, predictable title for every explicitly named page in a module.
- G-02: Keep a named diagram checkable and flag a stale title after a move.
- NG-01: No site scan, portal integration, arbitrary title option or automatic file edits. Defer [REC-03](research.md).

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Apply [REC-01](research.md). With `--page` append ` — ` and the complete module-relative page path to the localized Mermaid `accTitle`. Keep the plain title when the option is absent. Use the same Markdown in human and JSON previews.
- FR-02 (G-02): Check plain titles and titles qualified with the selected page path under the same language, legend and ambiguity rules. Apply [REC-02](research.md) in both ordinary and exact reviews.
- FR-03 (G-02): Report a mismatched qualifier as an incomplete review at the physical title line in the selected file. Preserve independent findings in an otherwise interpretable diagram. Do not echo or dereference the untrusted suffix.
- FR-04 (G-01, G-02): Explain the title convention, how to move a page and the limits of title uniqueness.
- NFR-01 (G-01, G-02): Keep inputs bounded, read-only and offline. The preview must never open the destination. Keep the existing paths, review command, evidence locations and report shape.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Distinguish same-language maps
  - Given a module with an overview and two page paths ending in the same filename
  - When previewing identical imports for all three in English or Portuguese
  - Then their accessible titles are distinct, include only the requested qualification and agree across text and JSON without touching the destination

- AC-02 (FR-02, FR-03, NFR-01): Review and relocate a map
  - Given a plain map or a qualified preview with a matching legend
  - When reviewing, moving, mutating and correcting the page
  - Then either review mode checks the correct arrows, a mismatched title fails at its line without reading another path, and conflicting legends or multiple candidate maps still fail

- AC-03 (FR-01, FR-02, FR-04): Publish both pages
  - Given an English overview and a separate detail page in a portal that rejects duplicate titles
  - When linking the new preview from navigation and building the site
  - Then both maps pass inspection, the portal can display each one and the guide documents how to preserve the distinction

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01): **Preview** — Derive the title from the existing page option.
- IMP-02 (FR-02, FR-03): **Reader** — Compare the optional suffix to the effective path. Keep plain titles valid for a hand-authored map anywhere.
- IMP-03 (FR-04): **Help and guide** — Cover a renamed file and the portal build.

- RISK-01: Shortening the title to a basename could collide across directories.
  - Check (AC-01): Include a pair with the same basename and the maximum path length.
- RISK-02: Loose prefix matching could turn an unrelated diagram into a claim or allow a stale title to hide a bad arrow.
  - Check (AC-02): Exercise near matches, malformed suffixes, ambiguity and simultaneous drift.
- RISK-03: An editor may keep the previous title after copying a diagram to a new page.
  - Check (AC-03): Explain which text to change on a move and exercise navigation in a real build.
