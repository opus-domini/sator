<!-- faber:plan v8 en -->

# Plan — enforce Go package boundaries

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:260cbf3bd755e786f1062ae8c25aa63ccf683a59dbe0faee15d4017786ca08e7
     scope sha256:3b578f0b43ba2b07fac993a43eae454e3b50d3052c85a3df99836d5fb37d99c5
     bound sha256:88179ec696876ecd8f614f9f7190772680b1ad5d44d87c4f5c5fc9eda504c3c6 -->

## 1. Summary and Goal

Let a generated project evolve with a sibling package such as client without weakening protection of the CLI tree. Keep production metadata small and teach the actual rule in a runnable application.

## 2. Decisions and Parts

### Parts

- **Generated policy** — Update the native depguard lists in `internal/templates/assets/base/golangci.yml.tmpl` and exercise the installed linter in `internal/scaffold/golden_test.go`.
- **Handoff** — Align both languages of the starter's architecture and agent instructions, the Go guides and the executable flags lesson.

### Decisions

#### DEC-01

**Use an exact entry and a subtree prefix for each denied tree**

- **Affects** FR-01, FR-03, RISK-02
- **Decided by** Agent

Apply [REC-01](research.md) in ordinary YAML. Append a dollar sign for the exact import and a slash for its descendants. Use the same pair for local packages, HTTP, Cobra, SQL and the selected driver. Keep current rule IDs and the HTTP diagnostic. Exercise the actual copied example as in [REC-03](research.md).

**Alternative** An exact match alone would accept a dependency on a forbidden child. A bare prefix rejects unrelated packages. Compiling probes distinguish these cases.

#### DEC-02

**Separate production metadata from the private import rule for the public tree**

- **Affects** FR-02, NFR-01, RISK-01
- **Decided by** Agent

Preserve the private-package ban for the entire public subtree. Add a strict list for the metadata package's non-test files allowing the pinned linter's standard library set. Exclude HTTP, SQL and the module's cmd and pkg trees. This keeps ordinary helpers available and leaves the external test free to import the metadata package. Follow [REC-02](research.md) and [REC-04](research.md).

**Alternative** A list restricted to errors, testing and the public package would need manual adjustment in five of eight observed packages. Excluding all imports under the module prefix broke runtime/debug with an overlapping module name. No new lint tool or change to the offline report is required.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` at `b75b4bb`

Prove the wrong rejection and missed dependencies first. Then repair the native policy, update the example and its source guide together and verify generated guidance against actual behavior.

### Open risks

- The linter's standard library shorthand matches prefixes. Other dotless package layouts can still overlap them. Make the limit explicit and keep the starter's named trees guarded.
- A linter upgrade can affect matching or diagnostics. Keep real positive and negative runs in the suite.

## 4. Milestones

### M01: Verify both sides of native package boundaries

#### M01 Tasks

- M01.TASK01 (IMP-01): Correct generated lists and exercise compiling imports with the actual pinned linter
- M01.TASK02 (IMP-02): Extend the executable flags lesson and its source rule with sibling and descendant cases
- M01.TASK03 (IMP-03): Align the Go guides and both languages of generated instructions with the verified policy

#### M01 Validations

- M01.VAL01 (AC-01): Run TestGoldenImportBoundaries through the non-empty wrapper and check the storage variants
- M01.VAL02 (AC-02): Test legal imports and ten violations with default, netbox, runtime and errors modules
- M01.VAL03 (AC-03): Run make test-example and break the guide rule in an isolated checkout
- M01.VAL04 (AC-04): Check English and Portuguese starters and both lint outcomes without Sator or Faber on PATH

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full` with the pinned tools and inspect generated project and example results
- FINAL02: Run `make docs-check`, inspect the rendered Go guides and verify the documented scope and limits
