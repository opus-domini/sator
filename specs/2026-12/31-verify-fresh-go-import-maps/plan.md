<!-- faber:plan v8 en -->

# Plan — verify fresh Go import maps

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:d386a7cde9e7348c17456a403b0655236c27444fd90ccdbbce85812fdb844dff
     scope sha256:d7bdd6ed63dfac88e946db0a05e7aa09203f52213f47249fb695787c9d846bbe
     bound sha256:fe3f17517b1225c7a57c52817a238cedf6aa8c65e2bdb2e92755a517e7ca2618 -->

## 1. Summary and Goal

Make the complete imports of a new Go project verifiable before dependency installation, with an optional command the team can read and keep.

## 2. Decisions and Parts

### Parts

- **Go overview** — Use the existing node vocabulary and one solid edge per direct import. Document ownership in prose. Include the optional exact command for the selected capabilities.
- **Checks** — Compare source declarations, node and arrow coverage, command arguments and the reviewed result independently of each other.
- **Guides** — Update the starter walkthrough and the first-feature lesson to use the actual counts.

### Decisions

#### DEC-01

**Fix generation at the point where each dependency is known**

- **Affects** FR-01, FR-03, RISK-02
- **Decided by** Agent

Apply [REC-01](research.md) and [REC-03](research.md). Replace dashed imports at their source in the bilingual template and require plain solid arrows in the generator's equality test. A separate diagram can still describe plugin installation.

**Alternative** Promoting every existing dashed relationship would silently assign new meaning to team-owned diagrams. Drawing two lines for the same pair adds visual duplication.

#### DEC-02

**Verify the printed command against actual files**

- **Affects** FR-02, NFR-01, RISK-01
- **Decided by** Agent

Apply [REC-02](research.md). Show the complete optional selection once, beside the generated map. Extract its arguments as data in the tests and compare them to the non-test source directories. Include the Omarchy package as a standalone node.

**Alternative** Deriving the scope at review time from diagram nodes would miss a source deleted from that diagram.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture` at `477e0d7`

Add failing controls first. Correct the template and update expectations where the number of solid arrows changes. Exercise the generated applications and the lesson.

### Open risks

- Older projects may show dashed storage wiring. Explain how to inspect the corresponding import before editing a team-owned map.

## 4. Milestones

### M01: Verify fresh Go projects before the first edit

- **Delivers** Accurate starter diagrams, team-owned selection and reproducible documentation.

#### M01 Tasks

- M01.TASK01 (IMP-01): Align the generated map, command and template checks in both languages
  - Keep native application checks independent and preserve the explanation of connection ownership.

- M01.TASK02 (IMP-02): Check actual source directories against the printed selection and test a dashed mutation
  - Keep a control for ordinary review and prove the restored exact report.

- M01.TASK03 (IMP-03): Update the guide, published reports and example harness
  - Verify the increased count only where an adapter is directly imported.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Exercise the template and CLI matrices and the extended storage trial
  - Run `TestRenderProjectArchitectureOverviewAllCombinations` and `TestCheckGeneratedProjects` with the nonempty runner. Across the separate 320-project trial require zero exact gaps or findings.

- M01.VAL02 (AC-03, AC-04): Run `TestStarterAdapterArrow` through the nonempty runner and `make docs-check`
  - Require a source finding after the dashed edit, exact restoration and a match between published and actual output.

- M01.VAL03 (AC-02, AC-04): Run `make test-generated test-example`
  - Fail on dependency on either CLI in the generated gates or a missed mutation in the lesson.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and inspect the import diagram of a generated project with all capabilities
