<!-- faber:research v8 en -->

# Research — trace affected Go packages

- **Examined** 2027-01-01 on ecd2e77

## 1. Answer

**How should a reviewer find consumers when a change leaves every Go import in place?**

Compare production file names and contents in the two selected copies. List changed packages and the other packages that reach them by declared imports. In 230 of 278 local comparisons with production Go edits, the import pairs stayed unchanged. In 213 of those 230 comparisons at least one other package imported changed code directly or indirectly.

- **Limit** One workspace and up to 100 first-parent transitions per project. The agent replayed the changes. The data cannot establish that a downstream package needed a test or that any particular behavior changed.
- **Limit** The sample had deletions but no case where an unchanged importer was closer in one tree. Exercise this possibility with a synthetic removal and an unresolved target.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Find changed packages even without an import delta
  - The median production edit involved two packages. An existing single-target query requires finding and querying each one and reconciling the results.

- REC-02 (REF-01, REF-03): **Adopt** — Give impact its own two-tree command
  - The median number of unchanged importers was four and the maximum was 47. Answering the question separately avoids expanding a review of direct import changes.

- REC-03 (REF-02, REF-03): **Adopt** — Keep one nearest witness per unchanged importer
  - Compare distances from independent traversals of the two copies. A removed target can give the shorter explanation. Prefer head only on ties.

- REC-04 (REF-01): **Adopt** — Describe the limits even when there are no results
  - Among 603 comparisons with no production Go edit, 73 touched Go tests and 37 touched a root module, dependency checksum or workspace file. Groups can overlap.

## 3. Sources

- REF-01: The [first-parent sample](../01-explain-changed-go-imports/research.md) on 2027-01-01. Grouped paths and blob IDs for the production Go files in 881 comparable pairs. Compared path sets and contents and computed reverse distances independently on parsed imports. Among the 230 source edits with stable imports, 137 reached an indirect importer.
- REF-02: `internal/check/inventory.go`, `internal/check/imports.go` and `internal/check/paths.go` at ecd2e77. The scanner already reads each file and collects physical import locations. The impact command takes one named target.
- REF-03: Tier 1 Faber challenge on 2027-01-01. Two independent reviews of daily use and runtime trade-offs agreed on a separate query. After one exchange both recommended shortest distance before head preference. The agent chose `affected` to avoid reinterpreting a package argument as a directory. Reconsider the separate command if reviewers repeatedly miss a small set of actionable callers during direct import reviews.
