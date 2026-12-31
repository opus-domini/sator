<!-- faber:research v8 en -->

# Research — prevent ambiguous module paths

- **Examined** 2026-12-31 on ae91e1c

## 1. Answer

**Can every accepted starter pass an exact review without misleading arrows?**

A module path like `net` overlaps `net` and `net/http` in an API starter. A parent path of a third-party dependency can cause the same error. The generator knows which packages it emits. It can distinguish a local declaration from an external dependency before writing the project.

- **Limit** These tests exercise fresh output and the production imports of seven profiles. The finding concerns membership by path. It says nothing about Go's ability to compile the module or resolve dependencies later.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02, REF-03): **Adopt** — Reject actual production collisions at generation time
  - Compare a selected starter's non-test import declarations with the full import paths of its own production directories. Report the first conflicting external path and a different module choice in both modes.
  - Against: This can reject a project Go would build. Preserve all names that do not collide with this particular selection. Adding a dependency later can narrow the choice for future projects.

- REC-02 (REF-01, REF-02): **Defer** — Resolving module or package ownership in existing projects
  - A module graph would change the input, trust and offline guarantees. A warning alone leaves a brand-new exact command failing. Inventing arrows for external dependencies gives an inaccurate map.

## 3. Sources

- REF-01: [Fresh starter review, REV-001](../31-verify-fresh-go-import-maps/review.md#rev-001), `internal/check/imports.go` and ADR 0005.
- REF-02: `internal/scaffold/generator.go` and `internal/templates/render.go`. The selected files are available together before the Faber probe and all writes.
- REF-03: The CLI built from `54682a8` with the starter changes committed in `4d30dee`. Independent `go/parser` inventory and Bash invocations of the printed command with only Sator on PATH.

## 4. Evidence

Generate a minimal starter, an API starter, one with all non-storage switches, and one per storage engine. Collect distinct external imports of the production files in each selection. For each full path and each prefix ending at a slash boundary, generate again with that module name and inspect the copied command. Compare with names suffixed with `x` and ordinary, test-only and versioned paths. Exclude collisions from the controls.

Every one of the 76 overlapping choices returned findings before a source edit. Across 29 distinct module names the 122 reported pairs matched the predicted external imports. All 122 control projects passed. The same module name can be an overlap or a control depending on the selection.

Three isolated reviewers examined the architecture, runtime failure modes and cost to users in a Tier 1 challenge. All recommended REC-01. A fixed list would drift with the templates. They would reconsider if a complete truthful command passed on both collisions under the same offline contract. No disagreement remained on the proposed boundary.
