<!-- faber:requirements v8 en -->

# Requirements — explain changed Go imports

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:abf5e4bbd40dce10d04294335a0c2e7110e73af5629623de9cbc30fa79f59e2c
     bound sha256:9e8feba4711948776008884cfa8b905ef50df517d4432571eb0f5dec98638dc9 -->

## 1. Problem and Scope (Including Out of Scope)

A removal can leave a dependency in place through another package. A direct addition can shorten an existing path. The current comparison requires another invocation per change to tell.

- G-01: Explain the other copy beside every changed direct import.
- G-02: Keep reviews bounded, deterministic and usable by existing consumers.

- NG-01: Leave full paths to `why`, changed file impact to separate work and diagram policy to the existing comparison. See [REC-02](research.md) and [REC-03](research.md).

## 2. Requirements (FR / NFR)

- FR-01 (G-01): In `sator review`, describe the base for each added pair and the head for each removal. For an indirect path include the shortest distance and the first package after the source, with the same tie rule as `why`. See [REC-01](research.md).
- FR-02 (G-01): Distinguish disconnected scanned endpoints from absent endpoints. Name missing packages once in source then target order. A self-import with a scanned endpoint in the other tree has separate status and makes no path claim. Report unresolved targets in the declaring tree as before.
- FR-03 (G-01, G-02): Label the opposite side in text and attach an `other` object to each added and removed JSON item. Retain the direction, order, physical location and diagram results, including when a diagram is incomplete. Existing exit codes and the advisory summary remain valid.
- NFR-01 (G-02): Use the two bounded offline inventories. Share traversal across changes from one source. Keep working storage proportional to one graph and its deltas, observe cancellation and attach no unbounded path to an item.

## 3. Acceptance Criteria

- AC-01 (FR-01, FR-03): Review a direct shortcut
  - Given alternative equal-length paths in one copy and a new direct import in the other
  - When a reviewer compares in both directions
  - Then the direct location stays with the declaring copy and the opposite tree agrees with `why` on distance and first hop

- AC-02 (FR-02, FR-03): Keep distinct negative answers
  - Given isolated packages, missing source or destination packages, unscanned targets and a self-import
  - When the reviewer compares the two copies
  - Then both formats distinguish absence, no path and self, with no invented route or missing source delta

- AC-03 (FR-01, FR-02, FR-03, NFR-01): Keep the comparison dependable
  - Given repeated sources, cycles, incomplete diagrams and large deltas
  - When comparing with the built CLI and the project summary
  - Then the results remain bounded, paths never mix trees, cancellation yields no report and the diagram verdicts, exits and summary retain their meaning

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **Graph** — Share deterministic traversal in `internal/check`.
- IMP-02 (FR-03): **CLI** — Print a short explanation beside each affected pair.
- IMP-03 (FR-01, FR-02, FR-03): **Docs** — Show how to follow a changed import and document each JSON outcome.

- RISK-01: Large reviews repeat path work or hide declarations when a route is unknowable.
  - Mitigation (FR-02, NFR-01): Group traversal by source and keep absence explicit.
- RISK-02: A user reads an indirect path as runtime behavior or policy.
  - Mitigation (FR-03): Describe declared dependencies in each tree and leave verdicts unchanged.
