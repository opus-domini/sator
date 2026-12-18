# ADR 0001 — Hand off every generated file to the project

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

Teams want a repeatable first build. Once they own an application, they change dependencies, package boundaries and CI at their own pace. A Go project and a TypeScript service also need different native checks to enforce the same architectural rules.

## 2. Decision

Sator generates a starter once and keeps no manifest in the generated project. Native tests, lint rules and build commands live in the generated repository and run independently of both Sator and Faber.

The initial release let the caller opt into Faber. [ADR 0002](0002-require-faber.md) replaces that choice and requires Faber during real generation. The ownership and native-build decisions here still apply.

## 3. Alternatives considered

- **Full lifecycle manifest (`.sator.json` with `sator update` or `sator diff`):** Sator embeds templates inside a single binary (`//go:embed`) with no prior-version template Git repository to render a 3-way merge baseline. A hash-managed manifest like Faber's `.faber.json` stays reliable only for byte-identical files in a strictly disjoint namespace (Faber's portal ownership rule in ADR 0009); in Sator, only the four standalone check scripts are raw verification plumbing, while almost every other asset interpolates project values and capability conditionals directly into team-edited code, build rules, CI and docs.
- **Additive capability manifest (`.sator.json` with `sator add`):** No optional Go capability is purely additive—each capability modifies 5 to 16 shared team-owned files across entrypoints, handlers, `Makefile`, `.golangci.yml`, `go.mod` and docs. Recording Day-0 flags in a manifest also rots silently once teams edit code or switch storage adapters manually.
- **Passive provenance dotfile (`.sator.json` without `update`):** Adds a second root control file beside `.faber.json` with no runtime owner while giving weaker Day-2 signal for diffing or fleet audits than reading live native files (`go.mod`, `package.json`, `mise.toml`, `.golangci.yml`, `.github/workflows/ci.yml` and `faber config show`).
- **Bundling workflow files into every starter:** Couples engineering practices to template releases and leaves two tools responsible for the same files.

## 4. Consequences

An application builds, tests and ships even after Sator is uninstalled. Improvements to a starter reach new projects; existing teams review and adopt relevant fixes at their own pace. Sator refuses a directory that already uses Faber, so a project is never generated a second time in place. In a directory that is not a project yet, `--force` can overwrite matching local paths.

Revisit the no-manifest rule only by explicitly superseding this ADR if Sator ever introduces a strictly disjoint, byte-identical managed file namespace paired with a Day-2 command whose inputs cannot be inferred from live native files and `faber config show`.

[Explore the Go stack](../../stacks/go.md) · [ADR Index](./)
