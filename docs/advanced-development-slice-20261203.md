# Advanced development slice — December 3, 2026

This document records the parser-focused slice and follow-ups. For the
consolidated current source/test/doc inventory and validation status, see
[`status-and-changes-20261203.md`](status-and-changes-20261203.md).

## Goal and baseline

Continue bounded local progress toward a testable Nerau without treating a
requested 100/100 score as evidence. The project is **not yet build/test-ready**:
Go and `gofmt` are unavailable in this Windows environment, the changed Go code
has not been compiled, and the existing roadmap still has open acceptance gates.
The user requested continued local development; this does not override the
separate database, provider, secret, signing, funded-trading, deployment, and
toolchain/dependency-download boundaries recorded in the project plan.

## Changes in this slice

1. `internal/ai/xingchi.go`: response-envelope, output-item, and content-item
   parsing rejects duplicated or case-aliased recognized keys; unrelated
   provider metadata remains allowed. Inner advice JSON accepts only the exact
   `summary` and `risk_notes` names and rejects unknown keys, case aliases,
   decoded duplicate names (including escaped equivalents), missing/null
   values, malformed objects, and trailing JSON. Multiple `output_text` items
   are rejected even if the first item's text is empty.
2. `internal/ai/xingchi_test.go`: added regression cases for duplicate and
   escaped-equivalent advice keys, wrong-case aliases, duplicate/case-aliased
   response keys, ambiguous repeated `output_text` content, and allowed
   provider metadata. These deterministic local tests have **not been run**.
3. `README.md`: replaced the inaccurate implication that Jupiter V1 assembled
   transactions currently proceed to signing/bundling with the verified source
   behavior: the current signer deliberately refuses the transaction while
   deterministic intent validation is unavailable. The described post-verifier
   flow is explicitly an intended contract, not an active live route.
4. `docs/teamwork-caveman-cavecrew-plan-20261203.md`: reconciled its earlier
   pause statement with the user's later explicit request for bounded local
   development and recorded the attempted dispatch outcome.

Later December 3 follow-ups added duplicate/case-equivalent JSON-key checks to
`internal/source/http.go` and synchronous Telegram updater shutdown to
`internal/telegram/bot.go`, with local regression tests. A static review found
and corrected the HTTP decoder's missing `strings` import. These follow-ups and
the earlier `cmd/nerau` lifecycle runner have not been formatted, compiled, or
tested. No trading gates, thresholds, order sizing, stops, signing policy,
schemas, migrations, external fields, or live paths were changed.

## Validation record

| Check | Result |
| --- | --- |
| `git diff --check` | PASS — whitespace check only |
| Python JSON syntax sanity check for response test fixtures | PASS — checks fixture JSON syntax only; not Go parser behavior or package tests |
| Go parser/unit tests (`go test ./internal/ai`) | NOT RUN — `go` unavailable |
| `gofmt` | NOT RUN — `gofmt` unavailable |
| `go build ./...` / `go test ./...` | NOT RUN — no Go toolchain |
| Cavecrew independent review | NOT RUN — all requested `gpt-6.1-sol/max` dispatches reported unavailable |
| Nerau runtime provider/API, DB, credential, signing, trading, deployment effects | NONE |
| Research | Public upstream documentation/source inspection occurred during the subsequent December 3 follow-up; it is not runtime provider evidence. |

The official project verification definition is not met. Do not call this a
successful test, a release, or readiness acceptance. Go 1.27 is the module's
declared language/toolchain floor. Obtaining a pinned compatible toolchain and
missing modules is a distinct provisioning/network scope; this slice did not
fetch or install either. A future exact validation scope must avoid replaying
the exhausted G01 command set and retain raw command results.

## Remaining readiness blockers and next sequence

- The missing pinned Go 1.27 toolchain prevents formatting, compilation, unit
  tests, race checks and vet. First define and authorize a separate toolchain
  and dependency provisioning/validation scope; verify hashes and use local
  dependencies only during the actual test phase.
- Run exact focused parser tests and package build under that new scope; fix any
  failures before attempting whole-project build/test. Then conduct the
  required source/diff review and capture immutable receipts. No result from
  this unrun test plan is a pass.
- Keep G02–G14 and the 205-row ledger unchanged. In particular, G03 semantics,
  G06 actual target/principal evidence, G07 database restart/restore, G08
  positive persisted assembly/recovery, G09 causal replay, G10 workload targets,
  G11 actual source eligibility, G12 platform applicability, and G14 complete
  joined review are not closed by local parser hardening.
- The checksum-bound toolchain/provisioning proposal and exact offline
  validation dependencies are in
  `docs/test-readiness-bootstrap-plan-20261203.md`. It was prepared, not
  executed; Go, modules and other tooling were not downloaded.
- Continue next in dependency order from `ROADMAP.md` and the specialized plans.
  Contract decisions and identity-bound evidence must precede mechanisms that
  depend on them. Live signing/trading stays separately gated regardless of
  unit-test results.

## Honest progress statement

This slice improves malformed AI-output rejection and corrects execution-path
documentation. It does **not** make Nerau ready to test until the changed code
is formatted, built and tested under a newly scoped compatible toolchain, and
it does not make the agent ready for live use. A numeric “100/100” is not
assigned: the roadmap uses evidence-backed gates rather than a subjective score.

## Follow-up correction — December 3, 2026

A static review found that the shared object parser still ignored unknown keys
when parsing model-generated advice, despite the existing rejection fixture and
the `additionalProperties: false` schema. `strictExactJSONFields` now rejects
unknown properties on the model-generated advice object, while the provider
response parser continues accepting unrelated metadata. The existing unknown
`approved` fixture now exercises that path. The successful provider fixture was
extended to cover unrelated metadata on nested output and content objects.

The focused tests remain **NOT RUN** because Go and `gofmt` are unavailable; no
test result is inferred from the static review. The subagent interface did not
provide verifiable model/effort identity, so its findings are treated only as
untrusted review input and were checked against the local source before being
applied. No shutdown policy or runtime trading behavior was changed by this
parser correction.

## Provider JSON adapter follow-up — December 3, 2026

The bounded shared HTTP response decoder now scans every JSON object before
decoding and rejects repeated decoded member names, including escaped-name
aliases and case aliases that Go's struct-field matching could resolve to the
same field. This applies to nested objects and objects within arrays, across the
existing HTTP source adapters; duplicate rejection does not apply across
separate objects. Regression fixtures cover top-level, nested, array, escaped,
and case-aliased keys plus valid repeated names in separate objects. This
prevents conflicting provider values from being silently accepted through
last-value-wins decoding.

These tests are **NOT RUN**. The change adds no provider field, request, network
fixture, dependency or trading authority. It only makes malformed/conflicting
JSON unavailable; it does not establish the correctness or completeness of a
provider's otherwise valid response.

Research basis: the official Go `encoding/json` decoder documentation and
`src/encoding/json/decode.go` state that struct matching ignores case and that
later duplicate object members replace or merge with prior values.

The same follow-up found and fixed a Telegram `Updater.Stop`/`Idle` lost-wakeup
race in `internal/telegram/bot.go`. The replacement waits for startup to return,
then stops the updater synchronously after cancellation. The pinned dispatcher
waits for registered handlers but exposes no join for its consumer loop; the
receive/WaitGroup-Add interleaving remains an open WP01 boundary. Deterministic
callback tests were added in `internal/telegram/lifecycle_test.go`; they do not
contact Telegram and are **NOT RUN**. A graceful stop can still wait for the
configured long-poll request timeout; no goroutine-abandoning deadline was
introduced.
