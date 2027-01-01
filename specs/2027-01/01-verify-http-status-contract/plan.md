<!-- faber:plan v8 en -->

# Plan — verify the HTTP status contract

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:07fbfaa74af0b1234c72d391e014e4987099b540f23ca29bae2f5ebc35a587d0
     scope sha256:7d5b359a91a028cc2107a2848aae971bf82cd6c2a0429dc88dad58b01526544d
     bound sha256:03a77f6ee7c7bda01004068555183b1d1abfea7de857cf22786e0c97972f0ca0 -->

## 1. Summary and Goal

Make a real change to a response key fail native tests and ensure a generated web app leaves its loading state when the request settles.

## 2. Decisions and Parts

### Parts

- **Handler evidence** — Native `httptest` exercises the actual mux and parses independent response keys for success and storage failure.
- **Consumer** — React checks the data received from `fetch` and renders a visible status. Tests mount the same component using React DOM, Vitest and jsdom.
- **Handoff** — The generation test mutates a disposable server. Localized instructions explain how teams can protect their own fields.

### Decisions

#### DEC-01

**Test the wire format at both ends**

- **Affects** FR-01, FR-02, NFR-01, RISK-01
- **Decided by** Agent

Keep the real handler and the real component in their native tests. Read literal JSON keys on the Go side. Control the HTTP response at the browser boundary. Include a recognizable error marker that cannot appear in the UI.

**Alternative** A generic import rule or type comparison cannot see which keys a consumer actually reads. Generating a schema and a client would add a new toolchain to every application.

## 3. Strategy and Order

- **Branch** `feat/review-go-architecture` at `57f5ee0`

Confirm the drift against a generated baseline. Exercise the repaired contract for both storage modes. Verify documentation and a live embedded build before review.

### Open risks

- This protects the generated example only. Teams decide and test their other HTTP contracts.

## 4. Milestones

### M01: Verify the Go and React status exchange

#### M01 Tasks

- M01.TASK01 (IMP-01): Share wire assertions across success and storage failure in `assets/api/server_test.go.tmpl`
- M01.TASK02 (IMP-02): Check status responses and replace the export-only test in `assets/web/spa/src/App*.tsx.tmpl`
- M01.TASK03 (IMP-03): Add mutation controls, localized quickstarts and a guide to testing contracts
  - Update `scripts/test-generated.sh`, the Go quickstart template, `internal/templates/render_test.go` and `docs/stacks/go*.md`.

#### M01 Validations

- M01.VAL01 (AC-01): Run the generated `TestServerHealthEndpoints` before and after both tag mutations
  - Use `scripts/go-test-nonempty.sh` inside fresh services with and without storage. Require the exact field diagnostic and a passing restoration. Exercise `TestServerHealthDegradedOnStorageError` with storage.
- M01.VAL02 (AC-02): Run `make test-web` and `make build-web` on the generated app
  - Verify valid and degraded responses, malformed fields, inconsistent status, bad JSON and a failed fetch. Falsify the UI suite by restoring the old assertion in a scratch copy.
- M01.VAL03 (AC-03): Verify localized guidance and native independence
  - Run `TestStatusContractGuidance` through the nonempty runner, `make docs-check`, `faber docs check` and a clean generated build with neither CLI on PATH. Read the rendered Go pages.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make test-generated test-example` and `make test-portal`
- FINAL02: Compare a live loopback diagnostic response with the status rendered by its embedded SPA
