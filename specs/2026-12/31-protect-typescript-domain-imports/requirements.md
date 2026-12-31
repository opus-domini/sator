<!-- faber:requirements v8 en -->

# Requirements — protect TypeScript domain imports

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:15b0c9ac39f43be0f3f81774f90dacf7c3eeae7a489f67e80b9cd7cbe46cce60
     bound sha256:775348fcde0f333726b654298990ca206fed40d4bc5c695e2173d5248d7d54ba -->

## 1. Problem and Scope (Including Out of Scope)

A generated TypeScript service can compile a Node HTTP import inside its protected health domain and pass every native check. Its architecture guide promises an import boundary. The project needs precise feedback when it crosses that boundary and a way to confirm it still works after an upgrade.

- G-01: Detect dependency leaks in a selected TypeScript domain without blocking legitimate local imports.
- G-02: Let the team extend and verify its own policy using its existing tooling.
- NG-01: Exclude module resolution, filesystem isolation, purity analysis, new dependencies and edits to users' existing services.
- NG-02: Keep Node execution and inspection out of `sator check` as in [REC-04](research.md). Leave embedded web and Go templates unchanged.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): In each configured TypeScript domain, lint static imports, re-exports, dynamic imports and type queries. Require literal relative sources starting with `./`. Permit templates with no substitutions. Refuse computed sources, parent segments, percent escapes, backslashes, control whitespace and direct require calls as in [REC-01](research.md).
- FR-02 (G-01, G-02): Keep the domain list in one editable lint override. The feature lesson extends it without replacing the generated policy, keeps health protected and leaves the HTTP layer free to import Node, following [REC-03](research.md).
- FR-03 (G-02): Document syntax limits, upgrade risk and a working positive and negative upgrade check in English and Portuguese as in [REC-02](research.md). Keep the public guides and executable lesson aligned.
- NFR-01 (G-02): Keep the locked dependencies and native lint entry point. Run service CI in isolation without Sator or Faber.

## 3. Acceptance Criteria

- AC-01 (FR-01): Catch disallowed module sources
  - Given the generated service with locked dependencies
  - When a protected file imports a Node module, re-exports a dependency, uses a nonlocal type query, calls require or constructs a dynamic path
  - Then lint identifies the file and rule for each violation
  - And it rejects parent segments, including encoded and disguised variants

- AC-02 (FR-01, FR-02): Protect only the declared scope
  - Given valid local type imports, queries, re-exports, literal and template dynamic imports and declarations with no source
  - When the service and its extended feature run lint
  - Then local cases and HTTP imports outside the domain pass
  - And a leak in either the original or new domain fails at the expected file

- AC-03 (FR-03, NFR-01): Let owners verify an upgrade
  - Given fresh services with English and Portuguese guides
  - When a maintainer follows the upgrade example
  - Then the legal type query passes and the external query fails with the expected rule
  - And the restored service passes native CI without either generator or dependency changes

- AC-04 (FR-02, FR-03): Teach the same policy that ships
  - Given the published feature instructions and the extended service
  - When the lesson applies the policy and mutates the deadline and the imports
  - Then the original and new domain patterns match the guide and every mutation fails for its intended reason

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, NFR-01): **Code** — Render the lint rule, wire it into the existing override and test real generated projects.
- IMP-02 (FR-02, FR-03): **Code and docs** — Update the service lesson, ownership instructions, stack references and both language variants.

- RISK-01: The JavaScript plugin API is alpha. A future visitor change may silently skip a syntax form or reject a valid local dependency.
  - Check (AC-01, AC-02, AC-03): Run positive and negative controls against the locked linter, including a real compiled-service case.
- RISK-02: The reference example could accidentally test a separate policy.
  - Check (AC-04): Extend the generated list and verify the published examples in the same service.
