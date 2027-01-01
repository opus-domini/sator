<!-- faber:research v8 en -->

# Research — review Go import changes

- **Examined** 2027-01-01 on 9604154

## 1. Answer

**Can comparing two existing check reports identify new module imports?**

No. Two selective diagrams can give identical results while a new import joins two packages. A reviewer needs both the observed pairs and the claims each revision chose to make.

- **Limit** The experiment covers declarations in stable module trees. It cannot predict which files build together.

## 2. Recommendations and Open Points

- REC-01 (REF-01): **Adopt** — Compare two local inventories independently of diagram coverage
  - Both checks passed with one arrow. Only a preview that named the changed source showed its first new dependency.
  - Against: An exact check already guards packages selected in an exhaustive diagram. Discovering all sources adds directory reads.

- REC-02 (REF-01): **Adopt** — Identify each contradiction by its meaning and the two packages
  - `internal/check/imports.go` embeds a changing file count in the message. Deleting a claim also removes its diagnostic without proving the import returned.

- REC-03: **Keep** — Read local declarations under a budget
  - `internal/check/imports.go` and `internal/safefs/safefs.go` already bound reads and keep the evidence inside a selected root. Revision selection belongs to the caller.

## 3. Sources

- REF-01: Local reproduction on 2027-01-01 with the installed Sator built from 9604154.

## 4. Evidence

In two copies of `example.org/orders`, `cmd/orders` imported `internal/cli`. Both overviews were the output of `sator map --from cmd/orders`. In the second copy only, `internal/cli/pkg.go` imported `internal/ledger` at line 2. The JSON from `sator check --only go.direct-import --json` was byte-identical. The JSON from `sator map --from internal/cli --json` went from no imports to that one pair. A reviewer did not know in advance to name the CLI.
