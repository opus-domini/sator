<!-- faber:requirements v8 en -->

# Requirements — verify fresh Go import maps

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:42dd92a37af268c7975817d752d5e9d01ecb1330616132e07bb7727249450415
     bound sha256:1568f8aaf550d197f1cf80ada014077f49fc276917d02decf621e84a8bcb578d -->

## 1. Problem and Scope (Including Out of Scope)

A maintainer should be able to check all the imports of a freshly generated Go project. An exact review of an untouched starter can report a storage edge as missing or fail to find a source that has no outgoing edges. A test that compares arrow endpoints alone missed both differences.

- G-01: Give every new Go starter a truthful, fully checkable initial map.
- G-02: Let the team repeat the review and choose a smaller scope as the project evolves.
- NG-01: No changes to application behavior, the meaning of dashed wiring, existing project files or generated build requirements. Keep [REC-03](research.md) deferred.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Include all non-test Go source packages in the starter import map. Show each distinct direct import within the module exactly once as a solid arrow. Retain accurate guidance about which packages open and close storage. See [REC-01](research.md).
- FR-02 (G-01, G-02): Provide a copyable optional exact review in the overview with one selector per source, including leaves. Show how to compare a package with the map and keep selected claims under team control. See [REC-02](research.md).
- FR-03 (G-02): Keep the public examples, counts, guide and documented JSON accurate. Explain the manual review of existing dashed wiring before a team opts into complete source coverage.
- NFR-01 (G-01, G-02): Maintain both languages and all starter combinations. Keep Sator and Faber outside application builds, tests and CI.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Match actual production dependencies
  - Given every starter capability combination
  - When independently parsing the generated Go imports
  - Then direct edges and solid arrows match in both directions and no edge is duplicated
  - And the embedding package appears when selected even without an outgoing edge

- AC-02 (FR-01, FR-02, NFR-01): Use the documented command
  - Given a fresh starter in either language
  - When comparing the printed selectors with every generated non-test source directory
  - Then the sets match and the copied command succeeds offline before dependency installation
  - And the report checks each arrow and each selected package

- AC-03 (FR-01, FR-03): Detect a missing adapter import claim
  - Given a working starter with storage
  - When an actual direct adapter import is shown only as dashed wiring
  - Then a selected exact review identifies the omitted source dependency, an ordinary review checks only the remaining solid arrows and restoration recovers the original report

- AC-04 (FR-02, FR-03, NFR-01): Preserve handoff
  - Given regenerated documentation and the full feature lesson
  - When verifying the documented reports, example and generated applications
  - Then counts match the compiled CLI and the native gates still work without either generator tool

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **Starter** — Adjust bilingual Go project guidance, diagram and its independent template checks.
- IMP-02 (FR-01, FR-02, FR-03): **Integration** — Exercise the command across the matrix, adapter mutation and CLI examples.
- IMP-03 (FR-03, NFR-01): **Guides** — Update the Day-2 guide, example expectations and reference.

- RISK-01: A generated command could silently omit the same source as the diagram.
  - Check (AC-01, AC-02): Compare it to the files independently.
- RISK-02: Correcting the diagram could change how existing teams interpret earlier wiring.
  - Check (AC-03, AC-04): Keep the old claim semantics and prove both review scopes on the same edit.
