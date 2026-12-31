<!-- faber:requirements v8 en -->

# Requirements — exercise exact Go reviews

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:d1375f030b52a3f18c896308dfedfbc1d897ae36a3beba1d5d5f2673c0c02c66
     bound sha256:12994af9d4b81ef69c4a8860177a14d80bc14693c4a5800564faee0e02b1c8f0 -->

## 1. Problem and Scope (Including Out of Scope)

The repository checks the truth of every drawn arrow, but its own CI misses the deletion of any one of them. The feature lesson already adds three real imports. A reader needs to see what changed before accepting an updated diagram and how to review a new domain after that.

- G-01: Guard the complete direct import sets of Sator's eight production packages.
- G-02: Teach a repeatable review workflow with a real application change and an allowed dependency.
- NG-01: Keep [REC-03](research.md) deferred. Do not change CLI behavior, add auto-discovery, require every team to keep exhaustive maps or modify any other project.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): In `make self-check` use the built binary to require the full outgoing sets for the eight production packages, including both leaves. Keep Faber and navigation checks. Document how to update the list. See [REC-01](research.md).
- FR-02 (G-02): In the Go example, contrast ordinary review with exact review before adding the three guide arrows. Keep the new package in the example's optional selection and prove clean coverage after the edit. See [REC-02](research.md).
- FR-03 (G-02): Demonstrate a dependency accepted by native lint that the exact review detects as missing from the diagram. Report the physical line and restore the original result. Explain how to decide between a map edit and a code correction.
- NFR-01 (G-01, G-02): Preserve the existing lesson controls, generated application independence and the read-only offline review. Test the copied commands without evaluating arbitrary Markdown as shell input in the harness.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Protect the repository map
  - Given the unmodified repository and a clean build
  - When running the self-check
  - Then it verifies eleven arrows and eight selected packages
  - When removing each arrow separately or adding the first import to either leaf
  - Then each change fails for the missing relationship and restoring it restores the clean report

- AC-02 (FR-02, NFR-01): Show what the new feature changed
  - Given a fresh example with the feature code and original diagram
  - When reviewing the module before and after the guide edit
  - Then all eight original arrows pass before the change and exact review finds three omissions at the correct source lines
  - And the updated optional command checks eleven arrows plus all seven packages with no gaps or findings

- AC-03 (FR-03, NFR-01): Separate documentation coverage from native boundaries
  - Given the protected flags package and its documented selection
  - When adding the allowed sibling client import
  - Then lint and ordinary review pass while exact review names the new import at the right file and line
  - And restoration is clean and the native lint, expiry, response key, reversed arrow and missing map controls still work

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01): **Repository** — Update the Makefile, contributor guidance and Sator's architecture pages.
- IMP-02 (FR-02, FR-03): **Example** — Exercise the old and new claims in the harness and extend the example's review selection.
- IMP-03 (FR-02, FR-03): **Lesson** — Keep the guide and example instructions aligned with the actual results.

- RISK-01: An unrelated error could make a mutation look successful.
  - Check (AC-01, AC-02, AC-03): Require specific diagnostics, exit codes and successful restoration.
- RISK-02: The example could teach a mandatory Sator workflow by accident.
  - Check (AC-02, AC-03): Keep review in the example harness and run the native project independently.
