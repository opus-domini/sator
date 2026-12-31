<!-- faber:research v8 en -->

# Research — distinguish import diagrams

- **Examined** 2026-12-31 on 1cca84a

## 1. Answer

**Can the overview and a second Go import map share one documentation portal?**

Some portals register diagrams by accessible title. Two English maps then collide even on separate pages. Use the selected module-relative path in the title of a named preview. The path already distinguishes pages in a module, even when they share a filename or describe the same packages. Leave the ordinary overview title short.

- **Limit** The failing build is a local integration example. A different reader may allow repeated titles, combine several modules, or use a shorter key.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Fix** — Distinguish named previews with the full selected path
  - A title such as `Go imports — docs/architecture/api.md` distinguishes the map from the overview. A basename alone can collide across components.
  - Against: A long path takes space. It is already bounded, printable and safe for the emitted command. A language change would support only two diagrams and mix languages in one guide.

- REC-02 (REF-01, REF-03): **Adopt** — Recognize the suffix as a checkable statement about this page
  - Compare it with the page already selected for inspection. Keep unqualified titles valid for hand-authored diagrams. Keep the suffix out of all file access decisions.
  - Against: A move now requires updating the printed command and a qualified title. Report the stale title at its line.

- REC-03 (REF-02, REF-03): **Defer** — A free-form title flag, title discovery or a site-wide registry
  - A command that previews a map without reading its destination cannot guarantee uniqueness across an arbitrary site. A team can still build its portal to check that wider constraint.

## 3. Sources

- REF-01: `internal/check/map.go`, `internal/check/diagram.go` and `internal/check/imports.go` at `1cca84a`. Preview uses one constant per language. Inspection recognizes only those constants.
- REF-02: Local experiment on a disposable copy of an existing Go service with an offline documentation compiler. Its catalog rejects duplicate Mermaid titles across navigable pages.
- REF-03: [Review separate import pages](../31-review-separate-import-pages/requirements.md) and [ADR 0008](../../../docs/internals/adr/0008-named-import-pages.md).

## 4. Evidence

Create a second Markdown page from `sator map --from internal/cli --from internal/daemon --page docs/architecture/entrypoints.md`. Link it from navigation. With an English overview, both Sator reviews and the native Markdown checks passed, but the documentation build reported `Duplicate diagram: Go imports`.

Changing only the second `accTitle` to `Go imports — docs/architecture/entrypoints.md` made the compiler produce 153 files and pass all eight portal tests. Sator at the examined revision then reported no supported diagram. Both the reader and preview need to change together.
