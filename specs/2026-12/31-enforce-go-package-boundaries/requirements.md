<!-- faber:requirements v8 en -->

# Requirements — enforce Go package boundaries

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:4c5b9d3971b2dc174f7e4ad33c174e1250b8b9f2e7d144d2f7df8af6d1322436
     bound sha256:dc3004e8775ef14542ac63052f334a814f41e27136e60456d983d96ca3bbe46c -->

## 1. Problem and Scope (Including Out of Scope)

The [feature lesson](../31-review-after-handoff/requirements.md) depends on the generated linter for ongoing protection. Today it rejects an independent client package whose name starts with cli. A public metadata package can adopt Cobra while every native check passes. A maintainer needs boundaries that match the documented package trees and keep the public API small.

- G-01: Distinguish forbidden packages and their children from legal siblings in projects and lessons.
- G-02: Keep the production metadata package independent of application code, transport and storage while allowing ordinary standard library imports.
- NG-01: No policy engine in Sator, changes to existing user projects, new dependencies, TypeScript changes or new entry points. Keep native enforcement as in [REC-04](research.md).

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Match the exact named package and its descendants in the Go starter's import restrictions. Preserve the storage adapter and test scopes. Do not forbid a sibling solely for sharing a prefix, as in [REC-01](research.md).
- FR-02 (G-02): Restrict production imports of the generated public metadata package to the linter's standard library set, excluding HTTP and SQL trees and the module's cmd, internal and pkg trees. Keep private imports forbidden throughout the public subtree, including tests. See [REC-02](research.md).
- FR-03 (G-01): Teach and exercise the same distinction in the runnable flags example and its source guide as in [REC-03](research.md).
- NFR-01 (G-01, G-02): Keep lint independent of Sator and Faber. Explain the enforcement scope and the installed linter's limits in both generated languages and the Go guide.

## 3. Acceptance Criteria

- AC-01 (FR-01): Differentiate siblings from package trees
  - Given a generated module containing a client package and a child of the CLI package
  - When diagnostics import the client, then import the CLI and its child in compiling changes
  - Then the first dependency passes and both forbidden imports fail with the health rule
  - And the existing HTTP, Cobra, SQL and driver controls still identify their intended rules

- AC-02 (FR-02): Protect metadata without blocking ordinary Go code
  - Given a generated CLI with an external metadata test
  - When production metadata uses fmt and runtime/debug
  - Then the valid project passes even for a module called runtime
  - And separate imports of Cobra, HTTP, an HTTP child, SQL, a private package and a public sibling fail lint even for a dotless module called netbox
  - And importing a private package in a public test still fails

- AC-03 (FR-03, FR-01): Follow the published lesson
  - Given the exact flags rule from the guide
  - When the example accepts an independent client and rejects a CLI child and HTTP
  - Then the code compiles and the two rejections identify the file, import and flags rule
  - And existing expiry, JSON and map mutations keep working

- AC-04 (NFR-01, FR-02): Verify the handoff
  - Given freshly generated English and Portuguese projects
  - When a maintainer reads their boundary guidance and runs native checks without either generator
  - Then the documentation states the scope and limitation, the valid projects pass and a public Cobra dependency fails lint

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02): **Starter and tests** — Refine the generated Go lint policy and its real import probes.
- IMP-02 (FR-03): **Example** — Exercise the copied policy using the working feature lesson.
- IMP-03 (NFR-01): **Docs** — Align English and Portuguese starter instructions and Go guides with the actual scope.

- RISK-01: A blanket module exclusion may block a real standard library import, and an overly broad allowance can admit dotless local imports.
  - Check (AC-02, AC-04): Exercise overlapping names and document the remaining limits outside the starter layout.
- RISK-02: An import cycle, formatter error or unrelated diagnostic may disguise a missing boundary.
  - Check (AC-01, AC-02, AC-03): Compile mutations and require each intended lint diagnostic by location and rule.
