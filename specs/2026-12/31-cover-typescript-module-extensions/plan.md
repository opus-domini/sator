<!-- faber:plan v8 en -->

# Plan — cover TypeScript module extensions

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:112c3f60931433146a5382ebefe7faf3f424f01c45f0482a7b8e21294c8c0bfb
     scope sha256:01afe0b66fed0e83e9e9023e087094f1b8518782cd7cfae48b5f106f0cc566e0
     bound sha256:4b81b4d561184857aa561ab5608cc91e5828584e92c9409e60b3d4c0212b4cae -->

## 1. Summary and Goal

Close the gap between TypeScript modules reached by the compiler and the source files checked by the service's native domain rules.

## 2. Decisions and Parts

### Parts

- **Starter** — Extend the one health override. Keep the plugin and compiler files unchanged.
- **Controls** — Prove the emitted references before introducing the lint gate. Verify the declaration, require and transport cases separately.
- **Lesson** — Exercise the same policy across both domains in the published example. Include localized guidance for maintainers.

### Decisions

#### DEC-01

**Select explicit module suffixes in the existing override**

- **Affects** FR-01, FR-02, FR-03, NFR-01
- **Decided by** Agent

Use [REC-01](research.md) for both domains and [REC-02](research.md) to separate lint failures from build failures. Keep [REC-03](research.md) deferred.

**Alternative** An override for every file under `src` would include transport code that is meant to import HTTP. A wider compiler input list changes the service build without fixing the current lint selection.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture`, from `main`

Demonstrate that the current compiled service can import HTTP in its domain. Exercise the new controls before and after the configuration change.

### Open risks

- Future versions of the linter may interpret the brace pattern differently. Keep a direct test for each extension in the generated-service and guide checks.

## 4. Milestones

### M01: Match the TypeScript modules used by the domain

- **Delivers** One rule scope per protected directory, verified in fresh applications and the two-domain example.

#### M01 Tasks

- M01.TASK01 (IMP-01): Extend the generated Oxlint override to all three suffixes
  - Preserve the two rule names, project inputs and dependencies.
- M01.TASK02 (IMP-02): Exercise compiled and declaration imports and independent controls
  - Keep the legal paths and demonstrate both domain rules.
- M01.TASK03 (IMP-03): Update the two localized overviews and working lesson
  - Give teams a manual way to update the directory patterns and verify their choice.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `make test-generated` with separate mutations
  - Check both emitted suffixes and caller references, each declaration and each rule. Require local and transport controls in a working service.
- M01.VAL02 (AC-02, AC-03): Run `make test-example` and a fresh isolated application trial
  - Use the published list, reject each independent edit and restore the service. Compare with a manual update to the old starter.
- M01.VAL03 (AC-03): Check both language outputs and their upgrade instructions
  - Run `TestStarterADRFormatAndTypeScriptHardening` and `TestStarterWorkflowOwnership` with the nonempty runner. Inspect both generated pages and run `make docs-check`.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check`, ShellCheck on edited scripts and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and confirm the updated pattern in the rendered TypeScript guidance
