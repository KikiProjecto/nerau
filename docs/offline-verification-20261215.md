# Nerau offline verification — December 15, 2026

The [compiled self-test](offline-self-test-20261214.md) passed on Linux/amd64
on December 14. It exercises one process with synthetic inputs and an isolated
memory ledger. The [recorded JSON](evidence/offline-20261214/self-test.json)
shows one simulated buy, one take-profit exit, both expected refusals and no
open position. The wider package results below support local testing of this
source. Persistent recovery, provider coverage, funded execution and release
remain unverified. Jupiter V1 signing is still refused.

## Evidence and scope

- [Command index](evidence/offline-20261214/runs.json) — exact inner argument
  arrays, UTC start/end, exit codes, source manifest and stream hashes, and
  per-package counts for 22 commands. Use the run ID to find each receipt.
- [Raw receipts and Go diff](evidence/offline-20261214/receipts.tar.gz) —
  `receipts/<id>.{argv,start,end,exit,stdout,stderr}` includes the full
  sandbox invocation and unedited streams. Source manifests are stored once
  per digest under `manifests/<source_manifest_sha256>.sha256`. The archive
  also contains formatting records, tool hashes, baseline inventories,
  `review/candidate-go.patch` and its own `SHA256SUMS`. The archive contains
  no executables or build caches.
- [Final source manifest](evidence/offline-20261214/source.sha256) — the same
  157 Go files, two SQL files, `go.mod` and `go.sum` for all nine final
  commands. The manifest digest is
  `68844d43c9e8466cb812358ffdacbceb1eabc705ab7eb1e97dee5fac9e7af5cb`.
- [Packet checksums](evidence/offline-20261214/SHA256SUMS) — verified after
  writing the packet. On December 15 the archive was compared byte for byte
  with all 171 original receipt files, including repeated manifests. The
  candidate patch passed a reverse applicability check without changing the
  checkout. The files and paths in the final source manifest matched the
  checkout. No Go command was repeated for this documentation step.

To inspect the packet from the repository root without running Nerau or Go, use

```sh
packet=docs/evidence/offline-20261214
(cd "$packet" && sha256sum -c SHA256SUMS)
sha256sum -c --quiet "$packet/source.sha256"
tar -xOzf "$packet/receipts.tar.gz" receipts/final-self-test.stdout
```

The source check covers the listed files. Check new and untracked paths
separately before attributing these results to another checkout. Treat the
archived commands and patch as review material. Do not replay them or apply
the patch over the shared tree.

### Earlier scope error

An earlier December 14 baseline included `internal/store` despite the exhausted
G01 allowance. The comparison at 04:34 UTC recorded **2,885 overlapping test
names** with G01. That run exceeded the intended scope. Its results are
excluded, its cache was set aside, and the historical acceptance stays
unchanged. The original temporary baseline files are no longer available.
An early self-test attempt also lacked a recorded exit status and receives no
credit. The packet covers only the later, separately isolated checks beginning
at 10:40 UTC. Their launcher rejected broad package patterns and explicit
store selectors. Store code still compiled as a dependency. No additional
store validation or allowance is implied.

## Final results

The final commands ran between 14:36 and 14:40 UTC on December 14 with
`go1.27.5-X:nodwarf5`. Bubblewrap provided a separate network namespace,
read-only source at `/src` and cached modules at `/modules`. Each invocation
started with a clean environment. The commands shared a dedicated scratch
cache, used the local toolchain, and disabled module downloads, workspace
overrides and telemetry. The package tests include loopback HTTP fixtures.
The [socketless harness](../internal/pipeline/harness_test.go) separately
asserted zero requests through the default HTTP transport.

| Receipt | Selected work | Exit | Observed result |
| --- | --- | ---: | --- |
| `final-packages` | pipeline 233, Telegram 156, CLI 48, engine 41, config 27 | 0 | 505 passed |
| `final-parsers` | selected advisor 9 and HTTP decoder 8 | 0 | 17 passed |
| `final-pricing` | selected model unit, presence, freshness and accounting cases | 0 | 15 passed |
| `final-simulation` | simulated round trip with changing SOL/USD observations | 0 | 3 passed |
| `final-race` | pipeline, Telegram, CLI and engine with CGO enabled | 0 | 478 passed |
| `final-vet` | the nine ordinary packages, explicitly named | 0 | no diagnostics |
| `final-build` | `cmd/nerau` | 0 | compiled |
| `final-paper-build` | `cmd/nerau-paper` | 0 | compiled only |
| `final-self-test` | `/scratch/output/nerau self-test` | 0 | `passed`, simulated |

The ordinary total is **540 named tests and subtests**. Each `(package, test)`
RUN had one PASS. All nine packages passed with zero skips and failures.
The 478 race names match the ordinary names for those four packages exactly.
Package-level PASS events, race results and earlier focused runs are excluded
from the ordinary total. The final scope did not run the whole repository.

`gofmt` checked the 28 paths in `receipts/format.paths` and wrote only the
eight in `receipts/format.write`. The final `format.check` was empty. The
before/after hashes identify the eight changed files. The inherited Redis
cleanup edit in `internal/store/store.go` was outside that formatting list.
`git diff --check` passed.

| Binary | SHA-256 |
| --- | --- |
| `nerau` before and after the smoke test | `4f3762cb25f9911ffb240eb718713ab18cb1170eb6f53ef074efa3bb84c3b994` |
| `nerau-paper` | `802f6b2e3ceffbbdffd3759e0fe8915c869667838294a489ded4ab00680e94b7` |

### Failure and fix history

Each `-red` receipt exited 1. Every failing name passed in its corresponding
`-fixed` run and in `final-packages`. Each fixed run exited 0. Some fixed
selectors also cover adjacent cases. The index retains each selector and
source identity separately.

| Receipt pair | Before | After | Regression covered |
| --- | --- | --- | --- |
| `interleavings-red` / `interleavings-fixed` | 12 failed, 1 passed | 49 passed | risk changed during admission, stale marks and missed reconciliation alerts |
| `notification-red` / `notification-fixed` | 1 failed, 1 passed | 15 passed | ordinary unfilled warning mislabelled as a reconciliation emergency |
| `monitor-red` / `monitor-fixed` | 6 failed | 23 passed | one stalled read or delivery prevented another position's exit |
| `flatten-red` / `flatten-fixed` | 6 failed, 3 passed | 9 passed | canceled cleanup and duplicate emergency sells against the same buy receipt |

The other focused receipts passed with exit 0. `admission-first` covered 12
names, `exit-ownership` one, `lifecycle-trace` ten and `operator-ledger` 44.
`toolchain` recorded the Go version.

## Source and tests for review

The local CLI work uses `main` at `be4582d3589692989b5e17496e05db65007d41fb`
as the diff base. The working tree already had 22 tracked modifications and
seven untracked paths at `receipts/resume.status`. At `receipts/continue.status`
and `review/before-docs.status` there were 23 and eight respectively. The
archive includes both inventories and their stats. The patch covers the
entire Go delta from the base, including inherited work, with 22 modified and
seven new files. No module or schema changes are in that delta. Documentation
updates are in [README](../README.md), [PROGRESS](../PROGRESS.md), the
[self-test guide](offline-self-test-20261214.md), the G03 decision note linked
below, this report and its packet.

| Area | Behavior and evidence | Remaining limit |
| --- | --- | --- |
| [WP01](technical-completion-plan-20261129.md#wp01--application-ownership-cancellation-and-testable-assembly) | [Startup](../cmd/nerau/main.go) validates before acquiring resources. [Constructor tests](../cmd/nerau/startup_test.go), [task tests](../cmd/nerau/app_test.go) and [dispatcher tests](../internal/telegram/lifecycle_test.go) cover cancellation, failure, last-handler registration and cleanup order. | Controlled constructors and clients. No deployed service was restarted. |
| Analysis and admission | [Engine](../internal/engine/engine.go) rejects mismatched market identity and unsupported scores. [Timing tests](../internal/engine/analysis_test.go) cover delayed advice without refreshing observations. [Admission](../internal/pipeline/admission.go) and [overlap tests](../internal/pipeline/admission_test.go) check settings, evidence, risk and intervening exits. | Rechecking retained observations cannot prove fresh provider acquisition or an atomic reservation. |
| [WP09](technical-completion-plan-20261129.md#wp09--coherent-buysell-application-cutover-and-exit-policy) | [Position monitor](../internal/pipeline/positions.go), [stall tests](../internal/pipeline/monitor_test.go) and [price outage tests](../internal/pipeline/escape_test.go) cover one active check per position, pause, fresh marks and pending reasons. [Emergency tests](../internal/pipeline/pipeline_test.go) and [accounting tests](../internal/pipeline/workflow_safety_test.go) cover cancellation, unknown outcomes and failed writes. | The pool is bounded. Sell execution and accounting are serialized. A single stalled dependency test gives no guarantee under saturation or blocked storage. Holds are process-local. |
| [WP10](technical-completion-plan-20261129.md#wp10--connected-positive-and-faulted-whole-application-proof) | The [synthetic scenario](../internal/pipeline/selftest.go) uses the real engine and worker loops. [CLI tests](../cmd/nerau/selftest_test.go) check the report, argument rejection and output errors. The refusal harness is retained. | No real stores, trusted signing route, persisted application or fresh-process recovery proof. |
| [WP11](technical-completion-plan-20261129.md#wp11--observation-access-durable-paper-and-causal-research) | The [Linux paper command](../cmd/nerau-paper/main_linux.go) compiled. | No observation, replay, economic study or paper run. |
| [WP12](technical-completion-plan-20261129.md#wp12--observability-load-and-operator-safety) | [Pipeline](../internal/pipeline/pipeline.go) counts admissions, receipts, recorded entries and exits separately. [Operator tests](../internal/telegram/render_test.go) cover isolated views, failed reads and visible holds. Notification deadlines leave the risk context active. | No delivery guarantee, workload target, production latency measurement or durable incident state. |

### Operator response

Keep new buys paused when a receipt, write or close is uncertain. Preserve
the process, ledger and available evidence for authorized reconciliation.
An ambiguous position write may already have committed. Never infer that a
second order is safe. An emergency sale is limited to a verified purchase
with unusable basis before any position write. Its guard uses the purchase
signature. Ordinary filled exits are guarded by position ID. Unknown outcomes
block further sales of the affected token while other exits remain active.
Neither `/resume` nor restarting reconciles a transaction. No rollback,
database repair, credential provision or live action is part of this check.

## Acceptance decisions still required

The [roadmap](../ROADMAP.md#gate-by-gate-closure-map) retains every gate
decision. The November 29 joined ledger SHA-256 was verified as
`28b1f43e54756e33431ac01c1a2a4991a2c30b72d5a90ed0f543ee0621c85b02`.
Its referenced parent hash, ordered key digest and complete 205-row digest
matched. [Appendix A](technical-completion-plan-20261129.md#appendix-a--original-205-row-identitystatus-crosswalk)
matches all 205 keys and statuses in order. [Appendix B](technical-completion-plan-20261129.md#appendix-b--exact-original-whole-profile-oracles-78-cases)
matches all 78 original case IDs, fixtures, expected codes, effects and source
references. These comparisons checked document integrity. **Zero rows were
reassessed or promoted.**

| Gate | Next input or retained boundary |
| --- | --- |
| G01 | Preserve the bounded five-phase acceptance and exhausted allowance. |
| G02 | The data owner must supply the immutable history export, cutoff, completeness and cost lineage. |
| G03 | Kenny must settle the [simulation coverage rules](g03-simulation-coverage-decisions-20261215.md) for required accounts, empty lists, repeats, ordering and evidence ownership. |
| G04 | Freeze the trusted program, ABI, runtime, policy and simulation inputs before any route activation. |
| G05 | Agree on finalized cost, reserve, fee and rent semantics and their evidence. |
| G06 | Choose the typed-only or raw/import boundary and identify actual target, actors, roles, ACLs and dispatch. Retain W7 and the distinction between D2 payload and D3 parameter bytes. |
| G07 | Separately authorize the exact isolated database, roles, fault cases, restart, restore and cleanup. |
| G08 | Prove the persisted workflow and unknown outcomes across fresh processes after the durable prerequisites. |
| G09 | Freeze causal replay, gaps, cost data, holdout and retention rules. |
| G10 | Agree on the workload and measurable acceptance targets before load tests. |
| G11 | Require eligible access and separate authorization for any real provider observation. |
| G12 | Resolve platform applicability, foreign-UID, Darwin and physical power-loss coverage. |
| G13 | Retain existing automation without claiming readiness from it. |
| G14 | Join the exact source, binary, input and operator evidence after independent review. |

The [handoff](cli-agent-roadmap-handoff-20261129.md#required-result-and-next-review)
calls for whole-project review by Kenny (integration), Napoleon (engineering),
TroyHunt (security) and Buffey (domain and operations). Their review remains
outstanding. The [security](security-completion-plan-20261129.md) and
[operations](final-goal-and-operations-20261129.md) plans retain their original
authority limits. Stop on source drift, missing target identity or unresolved
outcomes and keep the evidence intact.
