<!-- faber:requirements v8 en -->

# Requirements — adopt a Go import map

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:25ad5ef742e36602388d8839058b2fe4414575ff976fe6c73b7e6cb46faa2f41
     bound sha256:b9c6fbbbde512c43b463841a1d7c2e29e9a064dc9b21934b42beb02e7c7e3bce -->

## 1. Problem and Scope (Including Out of Scope)

A maintainer can receive a clean combined headline after only the toolchain pin was checked. The CLI tells them their import map is absent or unsupported without showing how to start. The existing example also requires a public package path even for a project with only a command and internal packages.

- G-01: Let a maintainer start with a truthful import claim in an existing module.
- G-02: Make the limits of a combined success visible without changing a script's verdict.
- NG-01: No additional diagram dialect, inferred directories, automatic edits, new flags, JSON keys or changes to generated maps. Keep unrelated diagrams outside inspection as in [REC-04](research.md).

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Accept the existing English and Portuguese command, internal directory and solid-arrow legend without the public sentence only when no node declares the `pkg` label. Reject ambiguity across the adjacent legend paragraphs and keep the exact titles and other syntax restrictions as in [REC-01](research.md).
- FR-02 (G-01): Give a maintainer the same copyable command-to-CLI recipe in offline help and the Day-2 guide. Direct a reader with a missing or unsupported map to that help from the human no-coverage output, as in [REC-02](research.md).
- FR-03 (G-02): In the first line of a clean combined human report, identify the sole covered check when the other one had no coverage. Keep the first line of focused, fully covered and unsuccessful reviews unchanged as in [REC-03](research.md).
- NFR-01 (G-01, G-02): Keep module access confined, offline and read-only. Preserve JSON and exit semantics, including failures on a missing required mapping.

## 3. Acceptance Criteria

- AC-01 (FR-01): Read only explicit claims
  - Given a titled import map with no public node in either language
  - When it includes the command and the meaning of the solid arrows
  - Then a real command import is checked and a reversal is reported with its location
  - And an unmapped public node or contradictory adjacent legend yields an incomplete check with no claims

- AC-02 (FR-02, NFR-01): Start from a module without the generator
  - Given a hand-written module with one command, one internal package and no public tree, Faber files or toolchain config
  - When the maintainer copies the map from the help or the guide
  - Then the offline review checks one arrow and demonstrates a reversal and restoration
  - And the missing and unsupported diagram cases point to the recipe in human output only

- AC-03 (FR-03): Distinguish partial success
  - Given a combined review with only one check covered
  - When that check passes
  - Then the first line names it
  - And fully covered, focused, incomplete, findings and zero-coverage headlines remain unqualified

- AC-04 (NFR-01, FR-01): Preserve the established workflow
  - Given the generated bilingual matrix and previously exercised supported and absent inputs
  - When reviewing them again
  - Then generated claims remain valid and unchanged inputs with the same interpretation keep their JSON and exit codes
  - And no inspection requires an external tool or writes to the module

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, NFR-01): **Code** — Adjust `internal/check` legend validation and its negative controls.
- IMP-02 (FR-02, FR-03): **Code and docs** — Update CLI help and human output, tested guide blocks and the reference.

- RISK-01: A shortened legend might conceal a conflicting mapping or silently infer a package.
  - Check (AC-01, AC-04): Exercise mixed languages and paragraph boundaries, unused and forward-declared nodes and existing full maps.
- RISK-02: A compact success summary could obscure a failed check.
  - Check (AC-03): Exercise every summary outcome and both selectors.
