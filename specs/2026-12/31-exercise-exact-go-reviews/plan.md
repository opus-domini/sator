<!-- faber:plan v8 en -->

# Plan — exercise exact Go reviews

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:ee5e480637b3a0f3f9a8cad2989e007f286761b87f6d94fa626e860064d78cde
     scope sha256:b960141feaeafff06ae15be5a60d640ecc7c4a0af01285f56510537817cbf25d
     bound sha256:01b7f7f9347f00c7938b65c4e67371feedf664a84ad2a2c1e528125695010d6e -->

## 1. Summary and Goal

Use the same offline review in Sator's own CI and the example a maintainer can repeat when adding a real feature.

## 2. Decisions and Parts

### Parts

- **Repository** — Name the production directories directly in `make self-check`, including both leaves.
- **Example** — Inspect the original command's scope, insert the guide's arrows and extend the selection with the flags package. Test a legal dependency separately.
- **Documentation** — Explain how to update both the selection and the map. Show why the linter still has its own job.

### Decisions

#### DEC-01

**Keep the selection with its owner**

- **Affects** FR-01, FR-02, FR-03, NFR-01
- **Decided by** Agent

Follow [REC-01](research.md) and [REC-02](research.md). The repository keeps a fixed scope independent of its map. The example reads only package arguments from the printed selection. Use [REC-03](research.md) to keep the application build independent.

**Alternative** Inferring the selection from the diagram makes a removed node disappear from the review that should detect it. Adding Sator to the generated build would impose one team's process on others.

## 3. Strategy and Order

- **Branch** `feat/day-two-architecture`, from `main`

Test the real Makefile in a disposable checkout. Then prove both review modes before the guide changes the example and after the new package gains an import.

### Open risks

- A source edit may move an import. Compare each finding with the current source file when the lesson runs.

## 4. Milestones

### M01: Exercise the complete review in two working projects

- **Delivers** The repository gate and an optional lesson with specific failures and clean restoration.

#### M01 Tasks

- M01.TASK01 (IMP-01): Select eight production sources in the self-check and explain the policy
  - Preserve Faber, documentation checks and independent boundary enforcement.
- M01.TASK02 (IMP-02): Exercise the three additions, extend the printed command and test a legal import
  - Reject mismatched findings and keep the existing negative controls.
- M01.TASK03 (IMP-03): Align the feature guide and example instructions with both reviews
  - Explain where the code and documentation fixes differ.

#### M01 Validations

- M01.VAL01 (AC-01): Run `make self-check` before, during and after independent mutations
  - Require a clean nineteen-claim baseline and thirteen targeted failures in a detached checkout.
- M01.VAL02 (AC-02, AC-03): Run `make test-example` and `make example`
  - Check the retained example's seven source selections, the three callers and the allowed client change. Verify the command in its overview with only Sator on PATH.
- M01.VAL03 (AC-02, AC-03): Run `make docs-check` and verify the native application in isolation
  - Run `make test-generated`. Check the kept Go example without Sator or Faber on PATH.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `faber docs check` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-portal` and check that the retained overview renders the new package
