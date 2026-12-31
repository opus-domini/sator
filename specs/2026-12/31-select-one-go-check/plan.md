<!-- faber:plan v8 en -->

# Plan — select one Go check

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:36af5db80b4c588a0c02ad5be8264a97c40d3c46ee0510b4b7bd0d5a6337ab94
     scope sha256:844b0f9602dc7a8279e9de24f3252ea102c7939aac9951001fda45581b32107a
     bound sha256:b75fe44fd9528596d6563499b58f3a931ae4e914fb8e8c8d6273cf4bf87326b0 -->

## 1. Summary and Goal

Make an architecture-only review trustworthy in a script. Use Sator's own import map to exercise it.

## 2. Decisions and Parts

### Parts

- **Selection** — The CLI accepts a single ID. `internal/check` validates it before opening a module and selects work before reading any optional input.
- **Application** — A direct import map replaces the conceptual chart. Sator's repository checks use the current build. Generated applications retain native checks.

### Decisions

#### DEC-01

**Select a single check and reuse the existing evidence model**

- **Affects** FR-01, FR-02, NFR-01
- **Decided by** Agent

Two blind Tier 1 reviews independently selected `--only`. Both accepted the proposal in a single cross-examination. A missing diagram produced a successful combined exit with a healthy pin. Explicit selection makes this a no-coverage result without changing the default. Use the existing IDs, a single result and the same status rules.

**Alternative** A strict global mode would force optional conventions on unrelated projects. A JSON filter leaves selection to every caller. Reconsider a required subset if a workflow must preserve findings from every check in a single invocation while requiring one particular source of evidence.

#### DEC-02

**Use a concrete map for Sator's own packages**

- **Affects** FR-03, RISK-02
- **Decided by** Agent

The existing schematic groups packages and mixes connectors with package arrows. Use the starter format and compare the new map to `go list`. Keep responsibilities and the proof table on the internals page. Make the self-check depend on building the binary. The two reviewers also recommended a separate example of a new domain after handoff.

**Alternative** Broadening the parser to interpret subgraphs could turn a conceptual dependency into a false claim about a package.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` after the pin review at `0480476`

Prove the isolated CLI first. Then require the selected review in Sator's own Makefile and smoke harness.

### Open risks

- An overview can still omit an import. Independent native boundaries and review remain necessary.
- The initial map comparison uses the current platform. The inspector reads all source variants.

## 4. Milestones

### M01: Expose and verify a focused review

#### M01 Tasks

- M01.TASK01: Add selection in `internal/check` and `internal/cli` with independent mutation tests
- M01.TASK02 (IMP-01): Update command help, README, Day 2 guide, CLI reference and proof table

#### M01 Validations

- M01.VAL01 (AC-01): Run `make test-short` on a missing, retitled, broken, stale and restored map
- M01.VAL02 (AC-02): Run `make ci-fast` on JSON errors, flags, exact IDs and default coverage
- M01.VAL03 (AC-03): Observe opens for each selection and run with missing tools and broken inputs

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

### M02: Apply the review to Sator itself

#### M02 Tasks

- M02.TASK01 (IMP-03): Replace the chart with `docs/architecture/overview.md` and update navigation
- M02.TASK02 (IMP-02): Wire Makefile, `AGENTS.md` and `scripts/test-generated.sh` to the current binary

#### M02 Validations

- M02.VAL01 (AC-04): Compare the map to `go list` and mutate a disposable copy in `make self-check`
- M02.VAL02 (AC-03, AC-04): Run `make test-generated` and verify native builds remain independent

#### M02 Closure criteria

- M02.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full` and recheck isolated reads on the integrated binary
- FINAL02: Verify the rendered guide, import map and CLI reference against working commands
