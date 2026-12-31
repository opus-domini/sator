<!-- faber:plan v8 en -->

# Plan — prevent ambiguous module paths

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:71dadaa0d0a4d8e9b461c4fb1631629e6f2bb07982347a1256a10cbe7776efa3
     scope sha256:92b3773377354abc4cb39f18eb2aeac18a8c2a982003692f2fbd4b709996e6a2
     bound sha256:a5d0a6ae8cadfb8181975b057d862ccb222815dee42b0e762e11be85dcad4b4d -->

## 1. Summary and Goal

Reject a module choice that would turn a selected external dependency into a false claim in a fresh Go project. Preserve the paths of unrelated modules and all team-owned files.

## 2. Decisions and Parts

### Parts

- **Renderer** — Index the production package directories and parse only the imports of those in-memory files.
- **Domain** — Match external imports to the chosen module by exact path or slash boundary. Report usage with a concrete override.
- **CLI and reference** — Prove the result in both generation modes, document how to recover and propose ADR 0007.

### Decisions

#### DEC-02

**Compare full package paths after rendering**

- **Affects** FR-01, FR-02, FR-03, NFR-01
- **Decided by** Agent

Follow [REC-01](research.md). The generator can decide which packages it creates without examining a checkout, invoking Go or adding an inventory. Use the existing spec dependency in the renderer.

**Alternative** Inferring ownership from directory prefixes alone would reserve whole subtrees and miss unanticipated external names. Changing inspection would also affect projects created without Sator.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture`, from `main`

Use the independent profile trial as a red control. Close this decision before rechecking [the starter command](../31-verify-fresh-go-import-maps/plan.md).

### Open risks

- A new production dependency can change which module names a future starter accepts. Keep the guidance and regression cases specific to the chosen options.

## 4. Milestones

### M01: Protect the generation boundary

- **Delivers** A pre-write usage error with precise recovery and unchanged review semantics.

#### M01 Tasks

- M01.TASK01 (IMP-01): Validate the rendered package set and external imports without I/O
  - Prove exact matches, ancestors, neighbors, actual local packages and dependencies used only by tests.
- M01.TASK02 (IMP-02): Exercise CLI failure and recovery
  - Cover an environment-derived path, a forced target and both preview and write requests.
- M01.TASK03 (IMP-03): Explain the rule and its cost
  - Update help and reference, propose ADR 0007 and verify its catalog entry.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `TestRenderProjectModuleCollisions` and `TestCheckGeneratedProjects` with the nonempty runner
  - Require an exact review for unrelated names. Retry the seven-profile inventory and compare every rejected prefix and accepted control with independent evidence.
- M01.VAL02 (AC-01, AC-03): Run `TestCLIModuleCollision` with the nonempty runner
  - Prove usage 64 before Faber and writes, JSON framing, preserved sentinel contents and successful correction.
- M01.VAL03 (AC-02, AC-03): Run `make docs-check` and `make test-generated`
  - Preserve all existing starter checks. Check the new ADR with `faber adr check 0007`.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and verify the documented recovery with the built CLI
