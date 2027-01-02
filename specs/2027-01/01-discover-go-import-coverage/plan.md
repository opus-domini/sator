<!-- faber:plan v8 en -->

# Plan — discover Go import coverage

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:2c1150daed1dc25664fd162833386089fcebc52b9991fd1ee87a625e3953853c
     scope sha256:b40b3bb508b2cb3d8611cadb020ba33cccc574259598122980bf9048d47126f0
     bound sha256:9390e3860a0fad44561840b173abdbeff3abe6488a71a382ef85d1a62e6fcf5b -->

## 1. Summary and Goal

Make one bounded pass over a Go module. Show each source, the direct imports it declares, its direct importers and how many of its imports appear on a selected page. Give the reviewer a small example to try.

## 2. Decisions and Parts

### Parts

- **Evidence** — Reuse the inventory, claims, issues and snapshot produced by `readEvidence`. Count incoming pairs and intersections in one pass.
- **Presentation** — Add a Cobra command and offer it from help and the check hint. Keep copyable commands relative to the module root.
- **Guide** — Start a first review without choosing a package or installing Faber.

### Decisions

#### DEC-01

**Separate discovery from enforcement**

- **Affects** FR-01, FR-02, FR-04, NFR-01, RISK-01, RISK-02
- **Decided by** Agent

A completed observation can contain stale claims. Return those with their page locations. Withhold the overlap if any evidence on the page is incomplete. Retain optional discovery without a diagram and fail a missing requested one.

**Alternative** Adding totals to `check` would read every file for a targeted check. It would turn unrelated broken source into a failure of that focused review.

#### DEC-02

**Offer examples without assigning priority**

- **Affects** FR-01, FR-03, RISK-01
- **Decided by** Agent

Sort packages lexically. Show a preview for a small positive set of imports that fits a map, using a leaf when there are only leaves. Use an actual target with importers for the impact example when possible. Never interpolate a checkout path.

**Alternative** Automatically drawing every dependency makes large diagrams difficult to read and can breach the diagram limits.

## 3. Strategy and Order

- **Branch** `feat/go-review-adoption` at `c96b09f`

Verify the domain result, then exercise the CLI and instructions against the same controls. Keep the local workspace evidence private.

### Open risks

- A fully depicted set of pairs can change later. The guide must distinguish this observation from a saved exact check.

## 4. Milestones

### M01: Discover module imports and their representation on one page

#### M01 Tasks

- M01.TASK01 (IMP-01): Implement and test inspection in `internal/check/{inspect,inspect_test}.go`
- M01.TASK02 (IMP-02): Register and test the command and guidance in `internal/cli/`
  - Change `cli.go`, `check.go`, `inspect.go` and the corresponding CLI, page and guide output tests.
- M01.TASK03 (IMP-03): Update the README, docs landing page, Day-2 guide, CLI reference and architecture pages

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `TestInspect` with the nonempty test runner
  - **Fails if** a leaf disappears, a repeated declaration changes counts or a stale arrow increases the overlap.
- M01.VAL02 (AC-03): Run `TestInspectBoundaries` and `TestInspectCommand` through the nonempty test runner
  - **Fails if** a bad source produces totals, page uncertainty becomes a zero or errors escape the CLI contract.
- M01.VAL03 (AC-01, AC-02, AC-04): Run `TestInspectCommand` and exercise the built binary with an empty PATH
  - **Fails if** text and JSON disagree, check stops enforcing claims or an example uses an absent package or exceeds a map limit.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Verify all eleven local modules with the built binary
  - Compare counts with the separate parser. Exercise the examples and test exact pages in copies.
- FINAL02: Run `make test-portal` and inspect the rendered guide and CLI reference
