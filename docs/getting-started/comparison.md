# Compare approaches

**An LLM scaffolded your service in ten seconds. By PR three, `internal/health` imports `net/http`, a renamed test filter exits zero without running a single assertion, and `/api/v1/status` leaks a database error.**

Select a tool to compare its [documented defaults](#scope-and-sources) with Sator's and hide matching entries.

<div class="workflow-comparison">

<p class="comparison-key"><span><strong>✓</strong> Included</span><span><em>Optional</em> or available with a flag</span><span>— Unconfirmed by the sources below</span></p>

| Feature | Sator | go mod init / npm init | gonew | Cookiecutter / Copier | create-vite | Direct LLM prompt |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Zero-opinion blank slate | — | ✓ | Template | Template | Frontend | Prompt |
| Any language or custom template catalog | — | — | Go only | ✓ | Frontend | ✓ |
| Replay upstream template updates into existing repos | — | — | — | Copier | — | — |
| Broad frontend framework choices (Vue, Svelte, Solid) | — | — | — | Template | ✓ | ✓ |
| Deterministic output CI-tested across flag combinations | ✓ | ✓ | Depends | Depends | ✓ | — |
| Enforced package import boundaries (`depguard` / Oxlint) | ✓ | — | — | — | — | — |
| Non-empty test gates catching silent zero-match filters | ✓ | — | — | — | — | — |
| Separate `/livez`, `/readyz`, and redacted status probes | ✓ | — | — | — | — | — |
| Single Go binary embedding a React + Vite SPA | `--web` | — | — | — | — | — |
| Multi-DB Go adapters (`sqlite`, `postgres`, `mysql`, `mariadb`) | `--storage` | — | — | — | — | — |
| Pre-wired agent rules (`AGENTS.md`) + Faber harness | ✓ | — | — | — | — | — |
| Zero generator dependency in Day-2 builds and CI | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |

</div>

## What happens on Day 30?

<div class="comparison-progress">

| Approach | How the repository starts | How it evolves on Day 30 |
|---|---|---|
| Sator | Runnable Go or TypeScript baseline with enforced boundaries, probes, CI, and Faber initialized | Team owns every app file directly; cherry-pick newer starter patterns from a scratch copy without an update manifest |
| go mod init / npm init | Empty module or package manifest with zero layout opinions | Team writes and maintains every boundary rule, probe, Makefile, and CI workflow by hand |
| gonew | Clones a published Go module template and rewrites its module path | Team owns the copied files directly; structure and checks depend entirely on the chosen template |
| Cookiecutter / Copier | Renders Jinja templates from any community or internal catalog | Cookiecutter hands off once; Copier replays upstream template diffs via `.copier-answers.yml` |
| create-vite | Scaffolds a frontend workspace for React, Vue, Svelte, Solid, or vanilla JS/TS | Team wires backend APIs, deployment packaging, and backend CI separately |
| Direct LLM prompt | Generates an ad-hoc tree tailored to a single prompt | Structure varies run to run; teams add or repair boundary lints, probes, and CI checks after drift appears |

</div>

**Sator** fits teams that want deterministic, CI-verified guardrails on Day 0—before an engineer or coding agent writes the first feature—without accepting an update manifest or framework lock-in on Day 2+. Every generated Go or TypeScript project runs its own native checks independently of both Sator and [Faber](https://opus-domini.github.io/faber/), while your team keeps dated requirements, plans, execution evidence, and reviews under `specs/` using Faber's workflow harness.

<div class="comparison-notes">

- **go mod init / npm init** · Unbeatable for tiny libraries, scripts, or experiments where you want zero files you did not write yourself.
- **gonew** · Official Go command for instantiating any published Go module template without adopting Sator's directory layout or Faber workflow.
- **Cookiecutter / Copier** · Best when you maintain a multi-language template catalog across Python, Rust, Java, and Go—and Copier uniquely replays upstream template updates via `.copier-answers.yml`. Sator intentionally rejects template replay so teams never fight generator merge conflicts ([ADR 0001](../internals/adr/0001-starter-ownership.md)).
- **create-vite** · Best for standalone frontend apps or non-React frameworks (Vue, Svelte, Solid, Lit). Sator's `--web` flag targets one narrow pattern: shipping a React + TypeScript SPA inside a single compiled Go binary.
- **Direct LLM prompt** · Unmatched for exploratory spikes or arbitrary stacks. Prompts vary across runs and rarely produce mutation-tested health probes, `depguard`/Oxlint boundary rules, or non-empty test wrappers by default. Sator gives your agent a verified baseline before the first feature prompt.

</div>

## Scope and sources

Checked on 2026-12-18 against Sator's implementation and each tool's published documentation for default out-of-the-box behavior. An em dash (`—`) marks capabilities either intentionally outside a tool's scope or not confirmed as defaults in the sources below. Custom internal templates, hand-written linters, and third-party plugins are out of scope.

- **Sator** · [Go scaffolds](../stacks/go.md) · [TypeScript service](../stacks/typescript.md) · [Day-2 ownership](../guides/day-two.md) · [ADR 0001](../internals/adr/0001-starter-ownership.md)
- **go mod init / npm init** · [Go modules reference](https://go.dev/ref/mod#go-mod-init) · [npm init](https://docs.npmjs.com/cli/commands/npm-init)
- **gonew** · [Creating Go modules with `gonew`](https://go.dev/blog/gonew) · [`golang.org/x/tools/cmd/gonew`](https://pkg.go.dev/golang.org/x/tools/cmd/gonew)
- **Cookiecutter / Copier** · [Cookiecutter documentation](https://cookiecutter.readthedocs.io/en/stable/) · [Copier updating a project](https://copier.readthedocs.io/en/stable/updating/)
- **create-vite** · [Vite getting started](https://vite.dev/guide/#scaffolding-your-first-vite-project)
- **Direct LLM prompt** · Evaluates ad-hoc prompting without a pre-existing template repository or verification harness.

**Next:** [Why Sator?](why.md) · [Install Sator](installation.md) · [Your first project](quickstart.md)
