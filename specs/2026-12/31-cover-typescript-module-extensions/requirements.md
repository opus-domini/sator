<!-- faber:requirements v8 en -->

# Requirements — cover TypeScript module extensions

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated new Sator specs and the full cycle in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:1765f4c04878789b9111e0b8fd9c1386ae413248c77995587d421e1072bb143b
     bound sha256:2f728a33660c5c5468c43f393e112584af71fe31476cfb9a1416fce2e58a2b1e -->

## 1. Problem and Scope (Including Out of Scope)

A generated TypeScript service can import HTTP from an explicit CommonJS or ES module inside its health domain. Type checking, lint, build and a live loopback test all pass. The same source form already fails in a regular `.ts` file.

- G-01: Enforce the chosen domain's existing source rules across the TypeScript module suffixes used by the service.
- G-02: Show how to extend the rule to an additional domain and verify an existing project's configuration.
- NG-01: No extra dependencies, new compiler inputs, JSX or JavaScript support, Node parser in Sator or automatic rewrites of team-owned files. Keep [REC-03](research.md) deferred.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Apply both native Oxlint domain rules to `.ts`, `.mts` and `.cts` in the health directory, including nested paths and corresponding declarations. Use [REC-01](research.md).
- FR-02 (G-01): Prove a compiled dependency can be rejected at its own source line while literal local paths and external imports in HTTP code remain allowed. See [REC-02](research.md).
- FR-03 (G-02): Give matching guidance in English and Portuguese. Exercise the guide's actual override extension in a two-domain service and include a manual adoption step for earlier projects with the same plugin.
- NFR-01 (G-01, G-02): Keep native checks independent of Sator and Faber, preserve the lockfile and leave CLI, compiler, runtime and plugin semantics unchanged.

## 3. Acceptance Criteria

- AC-01 (FR-01, FR-02): Reject dependencies reached from emitted code
  - Given a fresh service with a nested health module using each explicit suffix
  - When TypeScript emits the imported module and its caller
  - Then lint rejects the HTTP import at the module path with the intended rule
  - And type queries in declaration files and direct require calls are also protected

- AC-02 (FR-01, FR-02, NFR-01): Allow legitimate code
  - Given literal sibling imports and Node imports in the transport
  - When checking and starting the compiled service under an isolated PATH
  - Then the native gate including the loopback test passes and previous denial controls still hold

- AC-03 (FR-03, NFR-01): Apply the lesson
  - Given generated guidance in both languages and the feature guide's two-directory configuration
  - When protecting the flags domain and changing one source at a time
  - Then lint catches external imports independently in both domains for all three suffixes
  - And the restored service and the localized upgrade probes work

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01): **Starter** — Adjust the existing directory override.
- IMP-02 (FR-02, FR-03): **Verification** — Add emitted-module and declaration checks to the starter and feature trials.
- IMP-03 (FR-03): **Docs** — Align both localized overviews, the adoption guidance, the feature lesson and the example.

- RISK-01: A glob may match a root file while skipping deeper imports or a declaration.
  - Check (AC-01, AC-03): Exercise nested paths, declaration files and top-level modules one at a time.
- RISK-02: An unrelated compiler error could be mistaken for a boundary check.
  - Check (AC-01, AC-02): Require the emitted references, a specific diagnostic at the edited source and positive controls.
