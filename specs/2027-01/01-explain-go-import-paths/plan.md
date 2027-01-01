<!-- faber:plan v8 en -->

# Plan — explain Go import paths

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:ed062a7fc65f437f20cb8144fee90af74added877334eb9c9ecfe78532022a7e
     scope sha256:d8b39fe86eabf74db270463413abae940802e4368f5a151ec318dee6b2047d9e
     bound sha256:b49790fd731d11a6a4a7a0c5854e9e1483247263b2dafbad46dc02f27aefbfb4 -->

## 1. Summary and Goal

Let a reviewer follow one shortest chain of Go imports or trace the packages that lead to a selected target.

## 2. Decisions and Parts

### Parts

- **Inventory** — Reuse `scanModule` and its location for each pair. A path step is the same import a reviewer sees in the comparison.
- **Queries** — Traverse forward for an explanation or backward for impact. Only owned packages participate.
- **Presentation** — Keep usage, output encoding and exit status in the CLI.

### Decisions

#### DEC-01

**Keep a single witness for each reached package**

- **Affects** FR-01, FR-02, NFR-01
- **Decided by** Agent

Use breadth-first traversal in lexical neighbor order. Mark packages when queued. A reverse walk yields the next original import for each importer. Keep results ordered by distance and package. Follow the chain to read every hop.

**Alternative** Listing every route can make one diamond repeat the same packages and a series of diamonds exhaust memory. A single path answers the existence question.

#### DEC-02

**Distinguish absence from a complete negative answer**

- **Affects** FR-01, NFR-01, RISK-01
- **Decided by** Agent

Report `no_path` only with both endpoints in the inventory. In a comparison, one side may say `absent` and name the missing endpoints. Require one side to answer the complete question. Always describe declared source imports.

**Alternative** A blank result could hide a typo or a deleted package and suggest a route was intentionally removed.

## 3. Strategy and Order

- **Branch** `feat/review-go-architecture` at `96b5850`

Exercise paths and importer distances over local modules, then expose the same evidence through both CLI commands and document a reproducible query.

### Open risks

- A shortest path across build tags may combine mutually exclusive files. The help and guide must explain this.

## 4. Milestones

### M01: Explain directed imports and trace importers

#### M01 Tasks

- M01.TASK01 (IMP-01): Implement the two queries and verify them in `internal/check/paths.go` and `paths_test.go`
- M01.TASK02 (IMP-02): Add both commands in `internal/cli/{cli,paths,paths_test}.go`
- M01.TASK03 (IMP-03): Update the README, `docs/README.md`, Day-2 guide, CLI reference and architecture test citations

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `TestWhy` and `TestImpact` through the nonempty test runner
  - Change the winning path, introduce ties, include cycles and follow importer evidence back to the target. Check minimum distances, order, physical lines and empty results.
- M01.VAL02 (AC-03): Run `TestPathBoundaries` with the nonempty runner
  - Refuse invalid and unavailable packages, bad modules and canceled or partial queries. Exercise the root, build variants and excluded test edges.
- M01.VAL03 (AC-03, AC-04): Run `TestPathCommands` through the nonempty runner and execute the guide examples with an empty PATH
  - Verify both human and JSON modes, repeated flags, absent endpoints, help and exits. Run `make docs-check` and `faber docs check`.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Compare paths and distances for all pairs in two modules with an independent calculation
- FINAL02: Run `make test-portal` and read the rendered explanation, guide and CLI reference
