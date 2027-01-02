<!-- faber:plan v8 en -->

# Plan — explain changed Go imports

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:d2aeb145805a0185d9eead70ea185e88c7cf14295c189029d2cec68b6726cfcb
     scope sha256:5f956c3793f49f8b984aa72c83d20929682a431de3316ee46f45704a3ef1289a
     bound sha256:b7693bd5abc93bc38fecdea555d6661927c73a766e2d10f5b75eae9e10f8f1a5 -->

## 1. Summary and Goal

Enrich a comparison with evidence from the opposite tree. Preserve the existing direct declaration and its physical location. Explain which path, if any, connects those packages without that declaration.

## 2. Decisions and Parts

### Parts

- **Traversal** — Share ordered neighbors and a breadth-first walk between review, why and impact. Follow only scanned nodes.
- **Change** — Attach a compact answer to the direct import. Keep diagram findings and withdrawals as their own records.
- **CLI** — Label the other tree beside the location and keep the JSON fields easy to follow.

### Decisions

#### DEC-01

**Reuse one search per changed source**

- **Affects** FR-01, NFR-01, RISK-01
- **Decided by** Agent

Use the sorted import lists of the two inventories. Prepare adjacency once per opposite tree with eligible queries. Keep one search at a time and retain only distance and the first hop on each indirect result. Check cancellation while processing the delta.

**Alternative** Calling `why` for each pair would rescan both directories and reject comparisons whose endpoints are absent on both sides.

#### DEC-02

**Separate missing endpoints from disconnection**

- **Affects** FR-02, FR-03, RISK-02
- **Decided by** Agent

Use `other.status` of `indirect` with `via` and `distance`, `absent` with the ordered `absent` list, `self` for an identical scanned endpoint or `no_path` otherwise. Test absence before self. The surrounding group identifies the tree. A self-import still carries its declaration.

**Alternative** A boolean can turn a new package or an unavailable target into apparent proof of a new path. Full witnesses can grow with the product of paths and changes.

## 3. Strategy and Order

- **Branch** `feat/go-review-adoption` at `1ac0f22`

Test direction and absence first. Update the CLI and public examples in the same milestone. Include the existing summary consumer in validation.

### Open risks

- Neighbors can belong to mutually exclusive build variants. Identify the evidence as declarations.

## 4. Milestones

### M01: Explain each added or removed direct import

#### M01 Tasks

- M01.TASK01 (IMP-01): Share ordered traversal and test change evidence in `internal/check/`
  - Change `paths.go`, `review.go` and the corresponding tests.
- M01.TASK02 (IMP-02): Render and test the opposite tree in `internal/cli/{review,review_test}.go`
- M01.TASK03 (IMP-03): Update the README, Day-2 guide, CLI reference and internal architecture page

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `TestReviewRoutes` and `TestReviewSources` through the nonempty runner
  - **Fails if** the reverse comparison loses an endpoint, a physical location, a shortest hop or an absence.
- M01.VAL02 (AC-01, AC-02, AC-03): Run `TestReviewCommand`, `TestWhy` and `TestImpact` with the same runner
  - **Fails if** labels, JSON fields, tie rules or exits diverge.
- M01.VAL03 (AC-03): Run `make test-pr-review` and test maximum deltas in both directions
  - **Fails if** the summary breaks, a path combines evidence across trees, a canceled review leaks results or storage grows by a path per change.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Replay the eleven-project sample and compare changed pairs with independent paths
  - Verify earlier verdicts, counts and locations across all comparable revisions and use `why` for each change.
- FINAL02: Run `make test-portal` and check the guide example and rendered reference
