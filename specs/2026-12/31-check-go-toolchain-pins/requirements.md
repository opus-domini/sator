<!-- faber:requirements v8 en -->

# Requirements — check Go toolchain pins

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:4d96c04fe1402e6b9be4ab0d5209a6c5126108bce8f702360438396aa7e34e28
     bound sha256:aff92d396c95a224613cc6d8a0fd534586b1a4af8f51530b1a5f8a8ae8022e6f -->

## 1. Problem and Scope (Including Out of Scope)

A Go update can leave a repository pin older than the version the module requires. A contributor using automatic toolchain selection may never notice. The optional local check should identify the two declarations so the maintainer can make a deliberate correction.

- G-01: Detect an exact repository pin below the root Go module's minimum even without an overview.
- NG-01: Do not demand equality, compare against a Sator default, infer runtime behavior or run project tools. Follow [REC-02](research.md) and [REC-03](research.md).

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Add `go.toolchain` to compare an exact string release in root `mise.toml` at `tools.go` with a stable `go` directive from Go 1.21 onward as in [REC-01](research.md). Report the lower pin, minimum, directive location and action.
- FR-02 (G-01): Show separate counts and gaps for both checks in text and JSON. Preserve independent findings. Incomplete evidence takes priority, then contradictions. Require at least one checked claim to succeed.
- NFR-01 (G-01): Read bounded regular files offline. Never evaluate configuration or print unrelated data, including on parser failures.

## 3. Acceptance Criteria

- AC-01 (FR-01): Compare releases in Go order
  - Given a module with an exact local Go pin and a stable minimum
  - When the pin is below the minimum
  - Then the report identifies both releases, the module line and how to align the pin
  - When the pin is equal or newer
  - Then the comparison passes even if a different toolchain is suggested

- AC-02 (FR-02): Keep the coverage of each check visible
  - Given a module where only one check has evidence
  - When the check runs
  - Then the report explains the missing coverage and judges the available evidence
  - When neither check applies
  - Then the report gives no coverage and exits 1
  - When a contradiction coexists with an incomplete check
  - Then both appear in one incomplete report with exit 1

- AC-03 (NFR-01, FR-01): Treat configuration as data
  - Given a selector, a different key, or a missing or out-of-scope minimum
  - When the toolchain check runs
  - Then it gives no coverage without a finding
  - When a relevant file is unsafe, malformed or too large
  - Then the toolchain check is incomplete without exposing other values or running tools

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, NFR-01): **Code** — Extend local inspection and its dependency boundary.
- IMP-02 (FR-02): **Docs** — Show both results and the meaning of partial coverage in the CLI and guides.

- RISK-01: A passing version check may hide a skipped architecture review.
  - Check (AC-02): Verify per-check statuses in human and JSON output with one and both checks absent.
