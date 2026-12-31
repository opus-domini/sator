<!-- faber:plan v8 en -->

# Plan — review after handoff

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:328674905d4d55e8b7367155b82c47be2879744fc5f3e344ac793532279578bc
     scope sha256:5022f4214932736e3fa227295cd31c5fa654d0eade13c07935ab1fd00e367cf9
     bound sha256:5ff914940060b6f53617d3b446f75165e8b202a3cae06d6fd0c2165966c8cdc9 -->

## 1. Summary and Goal

Demonstrate how a feature changes an import map and how a team can begin with one trustworthy arrow.

## 2. Decisions and Parts

### Parts

- **Worked service** — `examples/flag-service/run.sh` overlays the feature and the import declarations from the guide on a disposable service. Its native checks are separate from the lesson harness.
- **Adoption** — The public guide exercises a hand-written module. Generated review instructions follow the chosen language and remain optional.

### Decisions

#### DEC-01

**Validate the published snippets and the reason for each failure**

- **Affects** FR-01, FR-02, FR-03, RISK-01
- **Decided by** Agent

Extract the exact lines shown in the guide. Count the selected review's claims and reverse one new edge. Exercise missing coverage separately and restore the page. Use a hand-written Go module to prove the smaller adoption recipe works without a generation record.

**Alternative** A second copy of the example or a check for any nonzero status would allow a broken snippet or unrelated error to pass.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` at `c4dff39`

First verify the extended lesson. Then use the minimal map to document adoption and teach new Go projects how to maintain their own claims.

### Open risks

- Each diagram chooses its scope. A correct partial diagram does not prove complete coverage.
- A local example can demonstrate an action. Its use by a team still needs observation.

## 4. Milestones

### M01: Verify the feature diagram and teach adoption

#### M01 Tasks

- M01.TASK01 (IMP-01): Extend the Go example, its README and the first feature guide together
- M01.TASK02 (IMP-02): Update Day 2, internals and Go starter guides with executable proof
- M01.TASK03: Exercise existing-module adoption in `internal/cli` and languages in `internal/templates`

#### M01 Validations

- M01.VAL01 (AC-01): Run `make example` and compare the three new arrows with `go list`
- M01.VAL02 (AC-02): Run `make test-example` with reversed, missing and restored map controls
- M01.VAL03 (AC-03): Run `make ci-fast` and check both languages in fresh generated services
- M01.VAL04 (AC-04): Run native CI without either CLI and verify all existing example mutations

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-portal`, shell lint and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full` after the final change and verify that incomplete examples fail
- FINAL02: Inspect the rendered guides, read both starter languages and verify limits against the CLI
