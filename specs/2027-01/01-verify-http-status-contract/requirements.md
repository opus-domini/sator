<!-- faber:requirements v8 en -->

# Requirements — verify the HTTP status contract

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:39b2d112f9bbb1d4a6c2cb0166bec91f5ad4a93e8217ad178f5347f6a41c72fd
     bound sha256:ceb15822172160c7d48b4458dba9e52df24327d95a7b81e742e7e0ca3ae5bf93 -->

## 1. Problem and Scope (Including Out of Scope)

The generated API test accepts a renamed `version` or `timestamp` key. The embedded web app trusts a type assertion and can display `ok (undefined)`. A diagnostic error or failed request leaves the page waiting. Package imports stay unchanged through all these failures.

- G-01: Catch breaking response changes in native Go tests after handoff.
- G-02: Let a reader of the generated web app distinguish a valid status from a failed request or malformed response.
- NG-01: Leave existing projects, HTTP routes and response fields unchanged. Exclude a general Go-to-TypeScript analyzer, schema generator and the standalone TypeScript service.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Test `GET /api/v1/status` at the HTTP boundary with consumer-owned field names, service and build version, a parseable RFC 3339 timestamp and storage behavior for each generated variant. Retain the independent health probes and error redaction.
- FR-02 (G-02): Read HTTP responses as untrusted data in the generated SPA. Show a valid healthy or degraded status with its version. Render a stable unavailable state for invalid core fields, inconsistent HTTP status, invalid JSON and failed requests. Never show raw diagnostic errors.
- NFR-01 (G-01, G-02): Use the existing Go and Vitest toolchains without new dependencies or generator requirements. Prove drift with mutations of generated code and explain the workflow in both starter languages.

## 3. Acceptance Criteria

- AC-01 (FR-01): Detect field drift in the HTTP handler
  - Given projects with and without storage
  - When the status endpoint is exercised through its actual handler
  - Then a healthy response and a storage failure satisfy the shared wire fields
  - And renaming either version or timestamp independently fails the focused test for that field
  - And restoration recovers the passing result

- AC-02 (FR-02): Render the consumer response
  - Given the mounted app and a controlled request to the actual endpoint path
  - When the response is healthy or degraded and its core fields are valid
  - Then the page renders the status and version
  - When a field is missing or malformed, the status disagrees with HTTP, the body is invalid or the request fails
  - Then a visible unavailable state replaces loading without leaking the payload or an error

- AC-03 (FR-01, FR-02, NFR-01): Verify a real handoff
  - Constraint: Test fresh generated variants, type checking, builds, existing generation controls, native checks without the generators and both localized instructions. Verify a live generated Go response in the embedded app and document what import inspection cannot establish.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01): **Tests** — Strengthen the generated Go API tests without importing the producer response type.
- IMP-02 (FR-02): **Code** — Validate the health response and mount the generated React component in Vitest.
- IMP-03 (NFR-01): **Workflow** — Add reproducible negative controls to the generation harness and document them.

- RISK-01: Tests using the same struct tags as the handler can silently accept drift.
  - Mitigation (FR-01): Inspect real JSON with independent literal keys.
  - Check (AC-01): Mutate tags without changing field names or types.
