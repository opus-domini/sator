<!-- faber:requirements v8 en -->

# Requirements — explain Go import paths

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:a350bffba44fd646f5e686a278291301e3a4045ad6cf8705d1f6ef91e0391ced
     bound sha256:8952313126d757e616d2505a56cee232fc6d7af8e32e7c8ef9b985f82857d223 -->

## 1. Problem and Scope (Including Out of Scope)

[The comparison](../01-review-go-import-changes/requirements.md) can prove a direct import changed. It cannot tell whether the source already reached that target through an intermediary, or which packages lead back to it. In a historical example, two direct imports disappeared while both paths remained.

- G-01: Explain the shortest declared connection between two owned packages before and after a change.
- G-02: Identify the packages a maintainer should consider when changing a package.
- NG-01: Exclude call graphs, execution order, build selection, external dependencies, policy enforcement and changes to application files.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Provide `sator why <from> <to> [dir]` with an optional `--base <directory>`. Show a shortest path, its physical import locations and the distinction between direct, indirect and no path. Distinguish missing endpoints in a comparison.
- FR-02 (G-02): Provide `sator impact <package> [dir]` with direct and indirect counts and unique importers ordered by distance then package. Give one next import, its location and the shortest distance for each importer.
- NFR-01 (G-01, G-02): Reuse the bounded offline Go inventory. Produce deterministic text and JSON without diagrams. Preserve usage and operational error handling. Teach the declared scope and how to investigate a result.

## 3. Acceptance Criteria

- AC-01 (FR-01): Explain the change
  - Given the same module with an indirect path, a choice of equal paths and a direct shortcut
  - When the shortcut appears or disappears
  - Then the before and after witnesses follow the declarations in their respective trees
  - And unrelated packages produce an empty path with a distinct outcome

- AC-02 (FR-02): Trace importers once
  - Given a diamond, a cycle and a disconnected package
  - When a maintainer requests impact
  - Then each reachable importer appears once at its minimum distance with an evidence chain to the selected package
  - And the target and unrelated packages stay out of the result

- AC-03 (FR-01, FR-02, NFR-01): Respect evidence boundaries
  - Constraint: Include the module root and declarations across build variants. Exclude test-only imports. Refuse invalid selectors, repeated base flags, unsafe scans and unknown packages. Only a comparison with both endpoints in at least one tree may describe an absent endpoint.

- AC-04 (FR-01, FR-02, NFR-01): Use both queries after handoff
  - Constraint: Run without tools on PATH. Verify help, examples, JSON with no stray diagnostics and exits 0 for answered queries including no path, 1 for failed inspection and 64 for usage.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **Code** — Traverse the existing inventory in `internal/check`.
- IMP-02 (FR-01, FR-02, NFR-01): **CLI** — Expose the queries in `internal/cli`.
- IMP-03 (NFR-01): **Docs** — Update the overview, adoption guide, architecture and CLI reference.

- RISK-01: Treating a declared path as a runtime call could direct maintenance to the wrong code.
  - Mitigation (NFR-01): Label the scope clearly and show the import locations.
  - Check (AC-01, AC-04): Inspect actual source and command help for both directions.
