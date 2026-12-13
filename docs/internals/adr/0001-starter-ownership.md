# ADR 0001 — Hand off every generated file to the project

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

Teams want a repeatable first build. Once they own an application, they change dependencies, package boundaries and CI at their own pace. A Go project and a TypeScript service also need different ways to enforce the same rule.

## 2. Decision

Sator generates a starter once. Native tests, lint rules and build commands live in the generated repository. They must run independently of Sator and Faber.

`--with-faber` explicitly delegates the engineering workflow to the installed Faber CLI after generation. Sator checks for a compatible executable before writing. If adoption fails later, the team can retry it inside the new directory.

## 3. Alternatives considered

- Keeping an update manifest in every application would force Sator to reconcile future templates with local edits. A template change would then need a migration policy across both stacks.
- Bundling workflow files into every starter would couple engineering practices to template releases and leave two tools responsible for the same files.

## 4. Consequences

An application can build, test and ship after the generator has been removed. Improvements to a starter reach new projects. Existing teams review and apply relevant fixes themselves. A second generation with `--force` can replace local work.

[Compare the starters](../../application/stacks.md) · [ADR Index](./)
