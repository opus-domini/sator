# Create a project and review its Go architecture

Sator generates runnable Go projects and standalone TypeScript services with enforced import boundaries, non-empty test gates, and native CI, then hands every application file to your team. Every repository starts with [Faber](https://opus-domini.github.io/faber/) initialized for Day-2+ requirements, plans, execution evidence, and reviews (browsable locally via `faber ui`)—while your build and tests remain independent of both CLIs.

**New to a Go project?** Run `sator inspect` to [choose a package](guides/day-two.md#choose-a-package) and see how much the overview shows. You can start with one checkout and no diagram.

**Reviewing a change?** [Compare imports](guides/day-two.md#compare-two-revisions) with `sator review --base ../before`. Even when imports stay the same, `sator affected --base ../before` can [find consumers of changed code](guides/day-two.md#find-consumers-of-changed-code).

**Investigating one package?** [Trace a dependency](guides/day-two.md#trace-a-dependency) with `sator why` or list its importers with `sator impact`. These commands work offline on Go modules, even without a diagram.

To document the relationships you care about, [preview a map](guides/day-two.md#preview-your-first-map) with `sator map` and [check the current module](guides/day-two.md#review-a-go-module) with `sator check`.

<nav class="learning-paths" aria-label="Choose a starting point">

- [**Evaluate it** See why Sator exists in the LLM era and how it compares to other tools.](getting-started/why.md)
- [**Build in Go** Combine Cobra CLI, stdlib HTTP, SQL adapters, embedded React, or a daemon.](stacks/go.md)
- [**Try TypeScript (preview)** Run a zero-dependency Node.js HTTP service with Oxlint boundaries.](stacks/typescript.md)

</nav>

## Day 0 and Day 2 at a glance

```mermaid
flowchart LR
  accTitle: From one-shot scaffold to team-owned repository
  accDescr: On Day 0, sator new generates application code, tests, linter rules, and CI, then runs faber init to install workflow skills and specs. On Day 2 and beyond, the team owns the application and spec records independently, while Faber maintains the shared workflow harness.

  L1(["<b>1 · Day 0</b>"]):::data ~~~ S("<b>sator new</b><br/>Pick stack and flags"):::entry --> A("<b>Sator</b><br/>Code · Tests · Linters · CI"):::action --> F("<b>faber init</b><br/>Skills · specs/ · .faber.json"):::core
  L2(["<b>2 · Day 2+</b>"]):::data ~~~ T("<b>Your team</b><br/>Owns code and specs/"):::entry --> N("<b>Native tools</b><br/>make ci-fast · no CLI lock-in"):::core
  T --> W("<b>Faber</b><br/>Requirements · Plan<br/>Execution · Review"):::action
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

## What a generated service looks like

Running `sator new orders --api --storage` produces a self-contained Go HTTP service backed by pure-Go SQLite:

```text
orders/
├── cmd/orders/main.go                  # Wires store, clock, and graceful shutdown
├── internal/health/{health,storage}.go # Domain status report and narrow Pinger interface
├── internal/api/{server,dto}.go        # Stdlib net/http: /livez, /readyz, /api/v1/status
├── internal/storage/sqlite/store.go    # Isolated SQLite adapter + live-DB test hook
├── internal/contract/docs_test.go      # Catches broken sidebar links and orphan pages
├── scripts/go-test-nonempty.sh         # Rejects zero-match or skipped test filters
├── .golangci.yml                       # 23 linters + depguard boundary enforcement
├── .github/workflows/ci.yml            # SHA-pinned GitHub Actions for PR and main gates
├── docs/architecture/adr/              # Initial ADR matching faber adr check
└── mise.toml, Makefile, AGENTS.md      # Pinned tools, ci-fast/ci-full, agent rules
```

The first feature sets the pattern for the rest of a repository. If a contributor or coding agent imports `net/http` inside `internal/health`, `make lint` fails immediately:

```console
$ make lint
internal/health/leak.go:3:8: import 'net/http' is not allowed from list 'health-boundary': HTTP belongs in the transport package (depguard)
import "net/http"
       ^
1 issues:
* depguard: 1
```

## Who owns what?

| Participant | Responsibility |
|---|---|
| **Sator** | [Generate a starter](getting-started/quickstart.md) once. Optionally [check a Go module](reference/cli.md#sator-check) as it evolves. |
| **[Faber](https://opus-domini.github.io/faber/)** | [Manage the workflow harness](guides/day-two.md) (`.agents/skills/faber-*/`, `specs/README.md`, `.faber.json`, and optional `docs/assets/faber/`) across sessions and updates. |
| **Your team** | [Own every application file and spec record](guides/day-two.md)—edit code, swap adapters, keep dated records under `specs/`, and build with native Go or Node.js tools alone. |

Not sure whether a one-shot scaffold beats `go mod init`, Copier, or prompting an LLM directly? Read [Why Sator?](getting-started/why.md) and [Compare approaches](getting-started/comparison.md).

[Install Sator](getting-started/installation.md) · [Your first project](getting-started/quickstart.md) · [How Sator works](internals/architecture.md) · [Decisions (ADRs)](internals/adr/)
