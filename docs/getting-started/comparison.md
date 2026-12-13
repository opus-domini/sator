# Compare approaches

Compare Sator against the tools engineers usually reach for when starting a Go or TypeScript repository. Every column reflects default out-of-the-box behavior without custom template authoring or hand-written linters.

**Key:** **✓** Included · *Named mode* Available with a flag or specific tool · **—** Outside scope

| Capability | Sator | `go mod init` / `npm init` | `gonew` | Cookiecutter / Copier | `create-vite` | Direct LLM prompt |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Zero-opinion blank slate | — | ✓ | Template | Template | Frontend | Prompt |
| Any language or custom template catalog | — | — | Go only | ✓ | Frontend | ✓ |
| Replay upstream template updates into existing repos | — | — | — | Copier ✓ | — | — |
| Broad frontend framework choices (Vue, Svelte, Solid) | — | — | — | Template | ✓ | ✓ |
| Deterministic output CI-tested across flag combinations | ✓ | ✓ | Depends | Depends | ✓ | — |
| Enforced package import boundaries (`depguard` / Oxlint) | ✓ | — | — | — | — | — |
| Non-empty test gates catching silent zero-match filters | ✓ | — | — | — | — | — |
| Separate `/livez`, `/readyz`, and redacted status probes | ✓ | — | — | — | — | — |
| Single Go binary embedding a React + Vite SPA | `--web` | — | — | — | — | — |
| Multi-DB Go adapters (`sqlite`, `postgres`, `mysql`, `mariadb`) | `--storage` | — | — | — | — | — |
| Pre-wired agent rules (`AGENTS.md`) + spec/plan/review harness | ✓ | — | — | — | — | — |
| Zero generator dependency in Day-2 builds and CI | ✓ | ✓ | ✓ | Cookiecutter ✓ | ✓ | ✓ |

## Where each tool wins

- **`go mod init` / `npm init`:** Unbeatable for tiny libraries, scripts, or experiments where you want zero files you did not write yourself.
- **`gonew`:** Lightweight official Go tool for cloning any published Go module template, without imposing Sator's specific directory layout or Faber workflow.
- **Cookiecutter and Copier:** Best when you own a multi-language template catalog across Python, Rust, Java, and Go—and Copier uniquely supports replaying template updates via `.copier-answers.yml`. Sator intentionally rejects template replay so teams never fight merge conflicts against a generator ([ADR 0001](../internals/adr/0001-starter-ownership.md)).
- **`create-vite`:** Best for standalone frontend apps or non-React frameworks (Vue, Svelte, Solid, Lit). Sator's `--web` flag targets one specific pattern: shipping a React + TypeScript SPA inside a single compiled Go binary.
- **Direct LLM prompting:** Unmatched for arbitrary one-off stacks or exploratory spikes. Where prompting struggles is structural repeatability: prompts vary across runs and rarely ship mutation-tested health probes, `depguard` boundary rules, or non-empty test wrappers out of the box. Sator gives your agent a deterministic, CI-verified foundation before the first feature prompt.

## Scope

Reviewed 2026-12-13 based on out-of-the-box capabilities. Sator focuses strictly on Go applications and standalone Node.js/TypeScript services (preview), and pairs with [Faber](https://opus-domini.github.io/faber/) for Day-2+ engineering workflow.

**Next:** [Why Sator?](why.md) · [Install Sator](installation.md) · [Your first project](quickstart.md)
