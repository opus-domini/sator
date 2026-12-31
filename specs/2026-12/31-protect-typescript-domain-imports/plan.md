<!-- faber:plan v8 en -->

# Plan — protect TypeScript domain imports

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:61bbbc1be301a9e9b2b0a7d5892e0d497015ba5d5eb851b22e6d307184c5ef91
     scope sha256:6753fc67eee58b3d745d7a02daa414f5d97ec06640bb037379000adaced0e4b6
     bound sha256:588d2f9828ebcdc0798c3ef5fa9b84cb6ef58c5a340fb48b6e31f24472cb2491 -->

## 1. Summary and Goal

Make the starter's domain import rule hold during ordinary lint, including in a second domain and after tool upgrades.

## 2. Decisions and Parts

### Parts

- **Native enforcement** — Add one raw script in `internal/templates/assets/checks/scripts` via the existing TypeScript check entries. Replace the regex in the starter's Oxlint override. Keep `package.json`, the lockfile and the Go review CLI unchanged.
- **Examples and evidence** — Exercise the actual generated service and the published recipes in `scripts/test-generated.sh` and `examples/pulse-service/run.sh`. Update the guides where the existing boundary is described.

### Decisions

#### DEC-01

**Keep enforcement inside the locked linter**

- **Affects** FR-01, NFR-01, RISK-01
- **Decided by** Agent

Follow [REC-01](research.md). Visit import declarations, both re-export forms, dynamic imports and TypeScript import types. Accept local string values and templates without substitutions. Distinguish a local export from a missing source. Check the decoded value conservatively for parent components and ambiguous spellings. Use the built-in require restriction. Report at the relevant source with a corrective action.

**Alternative** Adding three built-in rules still missed a direct dependency and rejected a legal type query. A second source parser in Go would duplicate the service's lint work.

#### DEC-02

**Use the project's own config in the example and test each published upgrade probe**

- **Affects** FR-02, FR-03, RISK-01, RISK-02
- **Decided by** Agent

Extend the health override with one glob. Compare its resulting list with the guide. Use the two type queries from [REC-02](research.md) as upgrade probes. Test valid neighbors and require a named rule at the expected file for failures.

**Alternative** Replacing the whole lint config in the lesson would allow the example and the actual starter to enforce different policies.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` at `52a2d63`

Reproduce the leak with the existing generated service. Add controls that catch the regression, then change the starter. Prove the allowed cases, both languages and the extension recipe on clean services.

### Open risks

- The plugin API can change between Oxlint releases. Keep the upgrade check near the architecture diagram.
- Source syntax alone cannot detect an indirect dependency supplied by another module or the runtime.

## 4. Milestones

### M01: Enforce and teach the domain boundary

#### M01 Tasks

- M01.TASK01 (IMP-01): Exercise generated rules and render a local plugin through `internal/templates`
- M01.TASK02 (IMP-02): Update the pulse-service lesson, README and public and generated guides
- M01.TASK03: Verify native isolation and both language recipes in the integration suite

#### M01 Validations

- M01.VAL01 (AC-01): Run `make test-generated` and verify the original leak and path controls
- M01.VAL02 (AC-02): Check permitted forms, an unprotected HTTP file and two protected domains
- M01.VAL03 (AC-03): Run the printed probes in both languages and isolated native `make ci-full`
- M01.VAL04 (AC-04): Run `make test-example` and prove a mismatched guide fails in a clean checkout

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-portal`, script checks and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full` after the last edit and verify no dependency or Go starter changes
- FINAL02: Inspect the rendered guides and compare their claims with the locked linter's results
