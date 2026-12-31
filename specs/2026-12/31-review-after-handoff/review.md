<!-- faber:review v8 en -->

# Review — review after handoff

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The Go lesson distinguishes a reversed import from missing coverage**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on bc8c696
- **Limit** Local Linux runs with disposable services and a hand-written module. Adoption by a team remains unobserved.

### Findings

No findings.

### Criteria

- **Passed** AC-01–AC-04

## 2. Evaluations

### EVAL-001

**The Go lesson distinguishes a reversed import from missing coverage**

- **Verdict** approved
- **Reviewed** 2026-12-31 on bc8c696
- **Limit** Local Linux runs with disposable services and a hand-written module. Adoption by a team remains unobserved.

<!-- faber:reviewed content sha256:f47bc1574cc19cf9cde7856b190b0af6cf817db4222e92f2dff56440ae0a0cf6 after EV-001 -->

#### Criteria

- **Passed** AC-01: `make example` produced ten checked arrows with empty findings and gaps. `go list -json` confirmed that the CLI, HTTP and SQLite packages each import `internal/flags`. Removing the feature from the map left seven clean arrows.
- **Passed** AC-02: Reversing each new arrow separately returned exit 1 and one finding at the edited line. Line 29 named `internal/flags` and `internal/api`. A missing overview gave exit 1, zero checked arrows and `no_overview` while the pin passed. A symlink gave `incomplete`. Restoring the page reproduced the original JSON byte for byte.
- **Passed** AC-03: The Day-2 block verified one arrow in a hand-written module built offline. With an empty `PATH`, reversing it reported `pkg/orders` to `cmd/orders`. A test-only import failed to support the claim. Five fresh language combinations passed both checks and `faber docs check`. The English and Portuguese guides explain optional use and omitted imports.
- **Passed** AC-04: The extended service passed `make ci-fast` with 80.5% coverage under `env -i`, `GOPROXY=off` and a `PATH` without Sator or Faber. `make test-example` caught the inclusive deadline, renamed JSON key and forbidden HTTP import, including a repeat with Portuguese docs.

#### Checks

Reviewed `c4dff39..bc8c696` and [EV-001](execution.md#ev-001) in a detached worktree. `make ci-full` passed with 88.6% coverage, as did `make test-portal`, `shellcheck examples/flag-service/run.sh` and `git diff --check c4dff39..HEAD`. At 1366 × 768 the portal showed both copyable blocks. The generated diagrams rendered one edge in the minimal map and eleven in the full lesson, including one dashed edge. In a disposable copy, `make test-example` rejected each missing feature arrow and the missing node. Reversing the published adoption arrow failed `TestDocumentedWorkflow`. Removing the English scope paragraph failed `TestStarterWorkflowOwnership`.
