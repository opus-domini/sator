<!-- faber:plan v8 en -->

# Plan — trace affected Go packages

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:8b293d6122766b2354c105c771f2a7f19ba39a8e19fea5bf884522a16bb470b2
     scope sha256:4419da01251a39dad3545ffcc227f5c82af92d85fbfd3082b50eef6bd928f00c
     bound sha256:dc55f27bd82cd1d4a86acb8432b47ceaa13a3d79f9080913d3d86836d6b40527 -->

## 1. Summary and Goal

Find production Go edits from file paths and contents in two local snapshots. Show each changed package and one nearest dependency that explains each additional importer.

## 2. Decisions and Parts

### Parts

- **Inventory** — Retain a small digest of each production file when reading the same bytes that the parser sees.
- **Comparison** — Compare file maps by name, then content. Build changed package rows with stable file lists.
- **Consumers** — Seed each reverse walk with the changed packages present in that tree. Compare two separate result sets and emit one witness per other package.
- **CLI** — Reuse the base selector and physical location format. Document the limits on every human result.

### Decisions

#### DEC-02

**Compare production files by path and digest**

- **Affects** FR-01, FR-02, NFR-01
- **Decided by** Agent

Store a SHA-256 digest by module-relative file path instead of a separate count. Retain only digests and paths. Take the count from the same collection. Derive added, modified and removed packages and files from the two inventories.

**Alternative** Reopening files would admit different inputs on each pass. File sizes and timestamps can agree despite edits or differ after a copy. Holding both complete sets of source bytes increases peak memory.

#### DEC-03

**Use a multi-source walk for each snapshot**

- **Affects** FR-03, FR-04, RISK-01, RISK-02
- **Decided by** Agent

Seed changed packages in lexical order. Traverse sorted incoming edges by breadth, recording the original import direction and the changed destination reached through it. Keep a shorter witness from either side, prefer head on ties and sort the selected importers by distance then package. Keep unscanned targets visible by tree.

**Alternative** Searching once per changed package repeats work on wide changes. Merging the two edge sets can fabricate a connection.

## 3. Strategy and Order

- **Branch** `feat/go-review-adoption` at `ecd2e77`

One increment spans scan, comparison and presentation. Exercise the current review, inspect and path commands against the same inventories.

### Open risks

- An import need not use an edited declaration. The team still owns test selection and the full suite.

## 4. Milestones

### M01: Identify changed Go packages and explain their unchanged consumers

#### M01 Tasks

- M01.TASK01 (IMP-01): Extend `internal/check/` with file comparisons and reverse searches
  - Update `imports.go`, `inventory.go`, `review.go`, `paths.go` and tests. Add `affected.go` and `affected_test.go`.
- M01.TASK02 (IMP-02): Expose `affected` in `internal/cli/{cli,affected,affected_test}.go`
- M01.TASK03 (IMP-03): Update the README, docs landing page, Day-2 guide, reference and architecture page

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestAffectedFiles` and `TestSourceBudget` with the nonempty runner
  - **Fails if** edits or renames escape, timestamps change a result or parsing limits change.
- M01.VAL02 (AC-02): Run `TestAffectedPaths`, `TestImpact` and `TestReviewRoutes` with the same runner
  - **Fails if** a changed package reappears, the wrong tree wins or the shortest evidence disagrees.
- M01.VAL03 (AC-03, AC-04): Run `TestAffectedCommand` and `TestAffectedBoundaries` with the nonempty runner
  - **Fails if** JSON, empty results, exclusions, errors, controls or file display diverge from the contract.
- M01.VAL04 (AC-02, AC-04): Exercise the built binary against a separate graph calculation
  - **Fails if** directed distances, tied selections, locations, cancellation or the scan cap produce a misleading answer.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-pr-review` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Replay all 881 comparable snapshots and check selected consumers and file evidence
  - Check paths and file contents independently. Recheck the other commands on local modules.
- FINAL02: Run `make test-portal`, verify the guide with the binary and inspect rendered pages
