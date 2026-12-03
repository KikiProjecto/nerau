# Current Nerau changes and readiness — December 3, 2026

## Executive status

This is the current index for the bounded December 3 work in this checkout.
It supplements, rather than rewrites, the November 29 gate/ledger decisions and
hash-indexed specialist plans. The Windows checkout is
`C:\Users\libra\Downloads\nerau`; older `/home/kiki/Developments/nerau`
references name the same intended project in the earlier handoff, not this
checkout's current path.

**Readiness: not verified ready to test; not ready for live use or trading.**
Several reliability and malformed-input changes and deterministic test cases
were added, but none of the changed Go files has been formatted, compiled, or
tested here. A local source review also found and corrected a missing standard
library import in `internal/source/http.go`; that correction is still
uncompiled. The current Jupiter V1 signer refuses assembled transactions before
signing. Missing safety evidence and the existing open project gates remain
blocking; no live route is authorized.

The historical G01 acceptance remains bounded to its accepted five-phase
offline packet. Its cumulative nine-command allowance is exhausted. This
December 3 work did not replay it, change G01–G14, or alter any of the 205
ledger rows. See [ROADMAP.md](../ROADMAP.md) for the gate table and ordered
dependencies.

## Source changes and test coverage added

| Area | Current change | Evidence status |
| --- | --- | --- |
| Application startup — `cmd/nerau/main.go`, new `cmd/nerau/app.go` and `app_test.go` | Top-level Telegram and pipeline tasks now share a cancellation-and-join runner; tests cover cancellation, task errors, unexpected returns and invalid task declarations. | Source changed; tests added; formatting/build/tests **NOT RUN**. Join is intentionally unbounded. |
| AI response parsing — `internal/ai/xingchi.go`, `xingchi_test.go` | Reject ambiguous duplicate/case-aliased recognized envelope fields and non-exact advice fields; preserve unrelated provider metadata; reject multiple `output_text` items, including an empty first item. | Source changed; regression tests added; **NOT RUN**; no live AI request. |
| Shared HTTP JSON decoding — `internal/source/http.go`, `http_test.go` | Recursively reject duplicate, escaped-equivalent and case-fold-equivalent object keys before typed decoding. Corrected the newly introduced `strings` import found in static review. | Source changed; regression tests added; **NOT RUN**; no provider runtime call. |
| Telegram updater lifecycle — `internal/telegram/bot.go`, new `lifecycle_test.go` | Stop polling synchronously after cancellation instead of racing `Updater.Stop` against `Idle`. | Source changed; callback-only tests added; **NOT RUN**; Telegram not contacted. Dispatcher consumer-loop completion is still not proven. |
| Execution documentation — `README.md` | Correctly describes the Jupiter V1 pre-sign refusal; removes the prior implication that assembled transactions proceed to signing/bundle submission. | Documentation correction; not execution-path validation. |

These changes do not add an external data field, lower a gate, change sizing or
exit policy, enable trading, or close a roadmap gate. Tests are source artifacts,
not test results.

## Documentation and coordination artifacts

| File | December 3 update |
| --- | --- |
| [`ROADMAP.md`](../ROADMAP.md) | Current date/index refreshed; November 29 gate table explicitly retained as the unchanged acceptance baseline; signing-doc discrepancy and paused-work chronology reconciled. |
| [`PROGRESS.md`](../PROGRESS.md) | November 22 build/test/vet results relabeled historical; current unvalidated Go changes and Jupiter pre-sign refusal stated; stale “signed as returned”/mainnet-shakeout gap text corrected. |
| [`README.md`](../README.md) | Current unvalidated source slices linked; Jupiter refusal and no-live-route status stated. |
| [`application-lifecycle-slice-20261203.md`](application-lifecycle-slice-20261203.md) | Unsupported clean-`origin/main` baseline assertion withdrawn; scope of later research and Telegram residual join boundary clarified. |
| [`advanced-development-slice-20261203.md`](advanced-development-slice-20261203.md) | AI, HTTP decoder, Telegram, static import correction, research effects and unrun validation reconciled. |
| [`test-readiness-bootstrap-plan-20261203.md`](test-readiness-bootstrap-plan-20261203.md) | Later static import correction recorded; proposed nine-file validation inventory remains a proposal. |
| [`cavecrew-dispatch-plan-20261203.md`](cavecrew-dispatch-plan-20261203.md) | Ten bounded read-only review cards and scope/stop conditions. |
| [`teamwork-caveman-cavecrew-plan-20261203.md`](teamwork-caveman-cavecrew-plan-20261203.md) | Follow-up review attempts reconciled; no qualifying independent review or Teamwork connection claimed. |
| [`cavecrew-dispatch-receipt-20261203.md`](cavecrew-dispatch-receipt-20261203.md) | Historical dispatch/retry/review outcomes retained; see its timeline and limits. |
| [`detection-causality-review-20261203.md`](detection-causality-review-20261203.md) | Read-only WP02 event-identity/time/Redis review; no implementation or Redis runtime proof. |
| `docs/status-and-changes-20261203.md` | This consolidated current index. |

The existing `.agents/skills/cavecrew/` contains coordination guidance only; it
does not affect Nerau runtime behavior. `.gitignore` excludes local `.codex/`
configuration. Neither is a review result or a readiness signal.

## Current validation record

- `git diff --check`: **PASS** after the current December 3 source and
  documentation updates; this checks whitespace only, not Go syntax/build/tests.
- Local Markdown-link check: **PASS** across README, ROADMAP, PROGRESS and all
  eight December 3 supporting docs.
- Python fixture-JSON syntax sanity checks were recorded for the AI test
  fixtures; they do not exercise Go code.
- `gofmt`, focused Go tests, `go build ./...`, `go test ./...`, race checks and
  vet: **NOT RUN** for the current changes. `go` and `gofmt` were unavailable,
  and the conventional module cache was absent.
- The Go 1.27.4 temporary-toolchain/checksum and offline validation sequence in
  [the bootstrap plan](test-readiness-bootstrap-plan-20261203.md) is a proposal,
  not permission, installation, or validation evidence. Dependency fetching
  would require its own exact scope. Do not rerun, wrap, subdivide, or reuse the
  exhausted G01 command allowance.
- No Nerau runtime provider/API request, Telegram call, database access or
  mutation, credential inspection, service/container start, signing, trade,
  deployment or production action occurred during these changes. Public
  upstream source/documentation was inspected for bounded implementation
  research; that is not provider runtime evidence.

## Coordination and review

- Ten read-only Cavecrew cards requested `gpt-6.1-sol`/`max`; none completed a
  qualifying review. Follow-up tasks likewise did not provide verifiable
  model/effort identity or source-grounded review. Findings were checked
  locally where used; no independent Cavecrew sign-off is claimed. Details:
  [dispatch plan](cavecrew-dispatch-plan-20261203.md) and
  [dispatch receipt](cavecrew-dispatch-receipt-20261203.md).
- Teamwork.com remains **UNCONFIGURED**; there is no authenticated workspace
  linkage or external task action. See the
  [coordination plan](teamwork-caveman-cavecrew-plan-20261203.md).
- The required whole-tree Kenny, Napoleon, TroyHunt and Buffey review and G14
  evidence join remain outstanding. The external CLI handoff has no returned
  diff/evidence in this record. An unavailable or incomplete agent attempt is
  not a review.

## Preserved gate and evidence state

- G01: accepted only for the historical bounded offline packet; its validation
  allowance remains exhausted.
- G02–G14: retain the statuses and owner inputs in the November 29 roadmap and
  unchanged 205-row ledger; this work advances none.
- G06 remains open: actual target/principal/ACL/dispatch evidence is still
  missing. G08 remains open: positive persisted application-path and recovery
  proof is still absent. See the gate-specific roadmap descriptions for other
  blockers.
- The three specialist plans and the CLI handoff were not edited. Their
  line-ending-normalized content matches the historically indexed SHA-256 for
  the three specialist plans. Keep them immutable unless their designated
  owner approves an explicit new version; this status page is an addendum.
- No “100/100” progress score is assigned. Readiness is determined from the
  explicit evidence and open gates, not a subjective percentage.

## Corrected documentation records and next steps

- The earlier lifecycle note's statement that the checkout was clean at
  `origin/main` is unsupported by a preserved pre-slice status receipt and is
  withdrawn. The current working tree contains pre-existing modified and
  untracked material; preserve it. Do not infer ownership or cleanliness from
  branch name alone.
- The December 3 bootstrap plan's nine-file Go list remains the full current
  changed-Go-file list. This page adds the static import correction to that
  source history; it does not upgrade the code to compiled or tested.
- Before validation, obtain a distinct exact toolchain/dependency and command
  scope, compare the proposed commands with the frozen G01 receipt, and capture
  source/status hashes. First run formatting and focused tests under that scope;
  repair failures before broader package/full-project checks. If authorization,
  receipt comparison, toolchain or dependencies are missing, record the blocker
  rather than downloading or broadening scope.
- Resolve the owner-frozen WP02 identity/time/commitment/gap semantics before
  modifying the listener/model/Redis detection contract. Continue the existing
  G02–G14 dependency order in `ROADMAP.md`; do not use this status addendum as
  authority to access external systems or change trading policy.

