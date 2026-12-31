<!-- faber:requirements v8 en -->

# Requirements — select one Go check

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:0737ed50be5701d82772676305c5215036e1ac32991696406e040cc4f257f1a9
     bound sha256:df452162d0e25ff763b687f29b34e0432dec84ac7d7ffe526b8015541088b6bb -->

## 1. Problem and Scope (Including Out of Scope)

A script that wants architecture coverage cannot rely on the overall exit code of a general review. In a generated API with storage, deleting or retitling the diagram took the import count from four to zero. The valid toolchain pin still let the general review exit 0. Sator itself has a conceptual architecture chart outside the supported overview and currently verifies only its pin.

- G-01: Let a reviewer require evidence from one named check with a single command.
- G-02: Use this command to keep Sator's own documented package imports current.
- NG-01: No manifest, global strict mode, list of selections, new diagram syntax or mandatory Sator dependency in generated projects. Omissions remain outside the review.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Accept one optional `--only` with the exact ID `go.direct-import` or `go.toolchain`. Run and report only that check. Validate the selection before opening the module.
- FR-02 (G-01): Retain default combined behavior, text and JSON parity and exit codes. A selected check requires nonempty clean evidence to succeed.
- FR-03 (G-02): Replace Sator's schematic import chart with a single verified map of production dependencies. Exercise that map in this repository's own checks with the freshly built binary.
- NFR-01 (G-01, G-02): Keep selected checks offline and independent. Do not open unselected inputs or change generated build requirements.

## 3. Acceptance Criteria

- AC-01 (FR-01, FR-02): Require a specific check
  - Given a healthy Go pin and a supported overview
  - When a reviewer selects either check
  - Then only its stable ID and evidence appear and the review exits 0
  - When the diagram disappears, loses its supported title, breaks or contains a stale arrow
  - Then a selected import review reports the precise outcome and exits 1
  - And restoring the original chart restores the clean report

- AC-02 (FR-01, FR-02): Validate the selector and preserve default coverage
  - Given an empty, unknown, missing or repeated selection
  - When a script requests JSON
  - Then a single usage error explains the problem with exit 64
  - When the flag is absent
  - Then the combined behavior still allows a pin-only review and preserves both check results

- AC-03 (NFR-01, FR-02): Skip unrelated inputs
  - Given a broken toolchain configuration or an unreadable overview
  - When only the other check is selected with no tools on PATH
  - Then the command reads just the module and selected inputs and reports that result

- AC-04 (FR-03, NFR-01): Practice the review in Sator itself
  - Given a clean checkout with no prebuilt Sator
  - When the maintainer runs the repository self-check
  - Then the current binary verifies Sator's published Go import map
  - When an import claim is reversed or the diagram loses coverage
  - Then the selected check fails while the toolchain remains valid
  - And the generated applications still build and test with native tools

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02): **Docs** — Show focused checks, syntax and outcomes in the help and guides.
- IMP-02 (FR-03, NFR-01): **Code** — Wire the repository self-check and generated smoke harness.
- IMP-03 (FR-03): **Docs** — Publish the package map under the supported overview with portal links.

- RISK-01: A selector applied after reading all inputs would mask errors and still perform the work.
  - Check (AC-03): Observe file opens with independent local controls.
- RISK-02: A clean selected result can be mistaken for proof that no import is missing from the map.
  - Check (AC-04): Compare the initial map with Go's own package list and document the boundary.
