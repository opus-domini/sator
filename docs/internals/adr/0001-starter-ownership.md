# ADR 0001 — Hand off every generated file to the project

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

Teams want a repeatable first build. Once they own an application, they change dependencies, package boundaries and CI at their own pace. A Go project and a TypeScript service also need different native checks to enforce the same architectural rules.

## 2. Decision

Sator generates a starter once and keeps no manifest in the generated project. Native tests, lint rules and build commands live in the generated repository and run independently of both Sator and Faber.

The initial release let the caller opt into Faber. [ADR 0002](0002-require-faber.md) replaces that choice and requires Faber during real generation. The ownership and native-build decisions here still apply.

## 3. Alternatives considered

- Keeping an update manifest in every application would force Sator to reconcile future templates with local edits across both stacks.
- Bundling workflow files into every starter would couple engineering practices to template releases and leave two tools responsible for the same files.

## 4. Consequences

An application builds, tests and ships even after Sator is uninstalled. Improvements to a starter reach new projects; existing teams review and adopt relevant fixes at their own pace. Sator refuses a directory that already uses Faber, so a project is never generated a second time in place. In a directory that is not a project yet, `--force` can overwrite matching local paths.

[Explore the Go stack](../../stacks/go.md) · [ADR Index](./)
