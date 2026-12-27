# Nerau test readiness · December 15, 2026

**Nerau can exercise the synthetic pipeline, paper journal replay and a synthetic wallet study offline.** The [compiled application](../evidence/application-20261215/README.md) returned to zero positions after one simulated trade. [Paper replay](../evidence/paper-cli-20261215/README.md) preserved an incomplete entry and refused torn or contradictory journals. The [wallet study](../evidence/wallet-study-20261215/README.md) classified seven synthetic candidates and withheld its report on a digest mismatch.

**The next integration milestone is an isolated application restart.** Dry run keeps positions in memory even when PostgreSQL supplies settings. The paper command owns a separate journal. Neither can recover the application's active ledger, and switching on live execution would invalidate the experiment. Start with [G03 coverage decisions](../g03-simulation-coverage-decisions-20261215.md#decisions-before-implementation) for the record branch and [the independent tasks](#where-to-start) for operator history, detection and accounting.

## How to use this assessment

| Question | Evidence or plan |
| --- | --- |
| What ran on December 15? | [First 46 results](../evidence/verification-20261215/run-index.tsv), [model, wallet study and rendering](../evidence/contracts-20261215/README.md), [account evidence and preflight](../evidence/boundaries-20261215/README.md), [paper capture, redirects and advisor requests](../evidence/offline-boundaries-20261215/README.md), [raw amounts and missing race results](../evidence/units-20261215/README.md) |
| What ran on December 16? | The [offline builder redirect packet](../evidence/redirects-20261216/README.md) records 47 named test results in each mode across two declarations. |
| What is the December 23 follow-up? | The independent [advisor request-budget slice](../evidence/advisor-budget-20261223/README.md): 23 named RUN/PASS pairs and one package PASS in each of ordinary and race modes, plus a successful saved-evidence audit. Its two-Go-invocation allowance is consumed. It does not refresh historical report counts or complete task 15. |
| Which tests still lack evidence? | [190 gaps at the December 15 report cutoff](../evidence/units-20261215/gaps.tsv), the [December 16 builder supplement](../evidence/redirects-20261216/README.md), [601 declarations](../evidence/contracts-20261215/declarations.tsv) and [remaining work by package](research.md#remaining-december-evidence) |
| Which December gaps have earlier results? | [November comparison](history/README.md) with [package, source and event references](history/overlap.tsv) |
| Can the wallet balance establish the sale quantity? | [39 full-sale examples](inventory/README.md) and [the differences between the six application paths](inventory/README.md#where-the-go-paths-diverge) |
| Can a full simulation response omit a required account? | [37 cases and two candidate policies](simulation/README.md) with [the outstanding G03 decisions](../g03-simulation-coverage-decisions-20261215.md#what-to-decide-from-the-examples) |
| What changed since intake? | [28 source changes](../evidence/verification-20261215/source-delta.tsv), [package evidence and research](research.md) and [historical inventory of 573 declarations](test-evidence.csv) |
| Who owns each step and what must arrive first? | [Engineering assignments](tasks/plan.md) and [ordered checklist](tasks/todo.md) using the same IDs |
| What should a test expose across packages? | [Scenarios with expected state, refusals and recovery](scenarios.md) |
| When can a reconnect advance the history cursor? | [Received and resolved prefixes](detection/README.md#receiving-history-and-resolving-it) and [ten decisions at fixed cutoffs](detection/trace.txt) |
| Which observation and paper checks have evidence? | [21 observation requirements](wp11/observation.md#original-observation-rows), [54 paper and observation controls](wp11/controls.md) and [offline checks](wp11/README.md) |
| Could a decision use the historical study result? | [Seven timing cases and a fee correction](wp11/replay.md#seven-timing-examples) with independent checks for arrival, review and expiry |
| Which parts of the application must move to persistent accounting together? | [Eight writers](portfolio/README.md#eight-writer-sites), [readers and local guards](portfolio/README.md#application-paths) and [31 original cases](portfolio/README.md#original-cases-and-distinguishing-checks) |
| What happens when a process dies during a write or a sell? | [Disposable assembly and process A/B matrix](recovery.md) and [synthetic examples for the observer](restart/README.md) |
| What are the original requirements? | [Roadmap](../../ROADMAP.md#gate-by-gate-closure-map), [WP00–WP14](../next-phases-20261215/README.md#phase-map) and [205 unchanged row identities](../next-phases-20261215/acceptance.json) |

The scenarios link smaller experiments to the remaining work. Every full recovery schedule remains unrun. The plan grants no operational approval, renewed G01 allowance, ledger change or four-owner disposition. The supported scope remains Solana spot with deterministic gates, optional enrichment and no authority for an advisor to trade or change risk.

## December 15 results

The [first seven selections](../evidence/verification-20261215/README.md#source-and-selection-history) recorded 576 distinct package/test names in both modes across several snapshots. The [three-package supplement](../evidence/contracts-20261215/README.md) added 1,100 structured names per mode, [account and preflight checks](../evidence/boundaries-20261215/README.md) added 71 and the [three request and capture tests](../evidence/offline-boundaries-20261215/README.md) added three. The [fourth supplement](../evidence/units-20261215/README.md) added 16 ordinary names and 51 race names. December 15 totals **1,766 ordinary and 1,801 race names**. One [child recorded as text](../evidence/contracts-20261215/README.md#one-oversized-subtest) remains outside those counts.

December 15 covers **296 of 601 top-level declarations in both modes**. Of these, 293 match current test-file bytes, including all 28 additions. Three older listener tests used earlier bytes. The [two-day comparison](research.md#remaining-december-evidence) finds 411 pairs. Fourteen rely on December 14 ordinary results and December 15 race results, so they are coverage joins across dates and do not establish same-snapshot paired evidence. At the December 15 report cutoff, 190 declarations lacked either mode. The later [December 16 builder packet](../evidence/redirects-20261216/README.md) supplies both-mode evidence for two of them: 45 redirect subtests, their parent and a direct-response control produced 47 named test results per mode against the same frozen source snapshot. Across the reviewed December 14–16 packets, 413 declarations now have ordinary and race receipts and 188 still have neither result; the 14 cross-date pairs remain separately qualified. The original timeout and six failing selections remain in the evidence. Full-project validation remains open. The G01 allowance stays exhausted.

| Work | Measured result | What still needs proof |
| --- | --- | --- |
| WP01 · [Settings](../evidence/operator-settings-20261215/README.md) | The display uses the selected settings source and reports unavailable reads. Invalid config-backed values stop before Redis acquisition. | A pause and resume that restore identical values, durable operator replies, replay and startup recovery. |
| WP02 · [Subscriptions](../evidence/listener-20261215/README.md) and [balances](../evidence/resolution-20261215/README.md) | Local sockets require acknowledgment for every wallet. Eleven incomplete transaction variants no longer produce candidates. | Reconnect coverage, confirmation gaps, historical attribution, retained membership and duplicate effects. |
| WP02 · [Independent history replay](detection/README.md) | Twenty checks passed. At 120,000 ms the known subset was A, with the count held for a gap and a pending occurrence. At 130,000 both cleared and the count was two. | Freeze attribution, membership and finality policy. Demonstrate durable cursor movement and inert duplicates at the application and storage boundaries. |
| WP03 · [Market requests](../evidence/market-20261215/README.md) | Canceling one waiter preserves the other's request. The last departing waiter cancels and joins it. | Actual field availability, independent observation time, quota and exit latency at saturation. |
| WP03 · [Redirect and advisor fixtures](../evidence/offline-boundaries-20261215/README.md#what-the-fixtures-establish) | The source redirect destination received zero requests. The advisor made one request with tools disabled and rejected the immediate second call. The separate [builder packet](../evidence/redirects-20261216/README.md) passed 45 redirect variants plus a direct-response control in both modes. | Count the source origin request, verify the exact refusal, control the advisor clock and recheck admission when advice is delayed. |
| WP03 and WP09 · [Parsing, valuation and amounts](../evidence/units-20261215/README.md#how-to-trace-a-result) | The fixtures reject ambiguous input and stale prices. The simulated sale uses its own conversion. Rounding 0.49 at zero decimals fails and 0.5 yields one unit. | Preserve observations and exact raw quantities through the application. A rounded value cannot establish which lot owns a unit. |
| WP03 and WP09 · [Account evidence and preflight](../evidence/boundaries-20261215/README.md#what-passed) | Twelve synthetic accounts resolve to eleven owners. Missing authority facts, contradictory balance rows and unusable conversion prevent the corresponding checks from succeeding. | Complete holder and cluster observations, wallet-wide quantity, generation and one exact full-sale contract. |
| WP00 · [Simulation examples](simulation/README.md) | Ten checks passed. Nine of sixteen two-key requests used only message accounts. One followed the complete role plan. | Select G03 policy, freeze literals, implement the record and authenticate the simulation and account associations. |
| WP10 · [Observer design](restart/README.md) | Six checks on synthetic records show why R05 and R06 require the same hold despite different call counts. | All 17 recovery schedules need independent evidence from an authorized assembly. |
| WP01, WP04 and WP05 · [Model checks](../evidence/contracts-20261215/README.md#what-changes-for-the-roadmap) | A pause and resume invalidate a captured admission in the model. The simulation parent binds its coverage digest. | Connect the epoch to actual application admission. Define the missing G03 record and prove the resolved accounts satisfy the route. |
| WP06 and WP09 · [Portfolio review](portfolio/README.md) | The source check matched eight JSONB writers and 65 selected calls. Ten inventory regressions and seven independent arithmetic examples passed. | Historical population and basis, actual principal and dispatch evidence, one persistent backend for all readers and writers, and process recovery. |
| WP09 · [Position writes](../evidence/position-20261215/README.md) | A transient peak-write failure retains the 1.40 high and a 1.04 mark triggers one simulated exit. Conflicting rows block the affected sale. | Durable holds, loss of process, writer generation, actual rows and exact wallet-wide quantities. |
| WP06 and WP09 · [Full-sale calculation](inventory/README.md) | Nine independent checks passed. Two of 39 cases matched. The other 37 preserved the claim and withheld credit, including a ten-unit replacement with no proof of origin. | Establish account coverage and lot ownership in the application. Bind every raw unit to the same generation before construction and through recovery. |
| WP11 · [Recovery children](../evidence/paper-recovery-20261215/README.md) and [compiled paper](../evidence/paper-cli-20261215/README.md) | Observed HOLD after lost output with no repeat collection. All nine V1 schedules matched. | Physical persistence, real observation and independent cost evidence. |
| WP11 · [Earlier observation evidence](wp11/observation.md) | The three implementation files and two test files still match the November V2 review. The CLI test file changed. The original V1 request ended in 403. | Fresh G11 authority, permitted actual facts and separate recovery of an actual V2 journal. |
| WP11 · [Capture with an error](../evidence/offline-boundaries-20261215/README.md) | The in-process CLI returned 30, withheld state and acknowledgment and left one newline in the journal. | Check the complete frame bytes and call count. Keep [recovery after lost output](research.md#paper-process-evidence) separate. |
| WP11 · [November test comparison](history/README.md) | All 54 older pairs remain among the 190 unmatched tests. Eighteen have identical test files and 36 have changed files. | Preserve the historical comparison. The V2 child helper lacks a direct result and the earlier foreign-UID check was skipped. |
| WP11 · [Initial screen](../evidence/wallet-study-20261215/README.md) and [timing, FIFO and fees](../evidence/study-edges-20261215/README.md) | Four commands matched. A late sale qualified one synthetic candidate in the historical report. Only 29 of its 30 sales were visible at the cutoff. | Historical population, eligibility, cost provenance and replay using only information available at decision time. |

**Risk decision for review.** An unconfirmed peak write blocks new buys until reconciliation. If the targeted row is missing or conflicting, the process also blocks sales of that token. Independent holdings retain their exits. Repairing a peak does not clear the hold. Neither the high nor the hold has restart proof.

**Decision-time finding.** All seven synthetic dataset review times fell after the cutoff. The fee correction changed a missing result to a loss of one lamport, but both versions carry identical clocks. Keep them separate until a revision record establishes when the correction became usable. The [13 checks](wp11/README.md) use saved evidence and an illustrative timeline. They add no application runs to the 46 recorded results.

## Verify the saved evidence

From the repository root, use Python 3.11 or newer with assertions enabled. The [report](report.py) reads saved files and prints the remaining test names with `--gaps`. Omit that option for a summary. The [11 regression tests](test_report.py) check dates, source identity, missing children, duplicate credit, line references, the ordered gap list and totals. Neither command starts Go, Nerau or a service.

```sh
python3 -B docs/test-readiness-20261215/report.py --gaps
python3 -B docs/test-readiness-20261215/test_report.py -v
```

The checker compares the current source with the saved manifest and verifies seven study manifests. It checks the C11, C16 and restart receipts without repeating those experiments. A source change requires a new snapshot for a current claim.

| Arguments after the optional `--gaps` | Ledger check | November comparison |
| --- | --- | --- |
| None | Local index of 205 rows | Recompute the comparison using pinned references in the repository. |
| `ORIGINAL_LEDGER JOINED_LEDGER` | Match both original files and every row using the [ledger procedure](../evidence/verification-20261215/README.md#verify-the-saved-records). | Use the same portable references. |
| `--history ARTIFACT_ROOT` | Locate both ledgers under the authorized [artifact root](history/README.md#verify-saved-records). | Check the original packet manifests, source files, receipts and event lines against the local comparison. |

Choose one row. Place `--gaps` first. Read the exit code before using the output. A missing or changed archive stops the historical check. Every mode reports gaps using December evidence alone.

All [three gap modes and the summary](report-checks/receipt.json) exited 0 under the [saved scope](report-checks/scope.json). Each gap mode returned the same [190 rows](../evidence/units-20261215/gaps.tsv). Both modes with original ledgers matched all 205 decisions. The [11 controls](report-checks/results.txt) passed. Run `sha256sum -c SHA256SUMS` inside [report-checks](report-checks/SHA256SUMS) to check these saved outputs separately.

The [baseline checker](check_readiness.py) still produces [209 rows](checks/gaps.tsv). The [next checker](check_current.py) verifies [three new matches](../evidence/offline-boundaries-20261215/added.tsv) and preserves its [206-row result](../evidence/offline-boundaries-20261215/gaps.tsv). The current report reproduces the prior output for the selected mode, checks the [51 event pairs](../evidence/units-20261215/added.tsv) and removes only the 16 corresponding declarations. The November comparison still uses the original baseline. The independent [December 16 verifier](../evidence/redirects-20261216/verify.py) reads its saved streams and receipt records; it does not run Go or alter the December 15 report.

## Starting evidence

The assessment started on `main` at `be4582d3589692989b5e17496e05db65007d41fb` plus **24 modified tracked and 21 untracked files**. Earlier counts describe earlier intake points. The inventory covered 283 ordinary project files and 21 symlinks. The 105 Markdown files comprised five root documents, 30 files under `docs` and 70 under `.agents`. Skill references supply methods only. The project rules, source, dated decisions and bounded receipts control the findings. Git internals, ignored private configuration and credentials are outside this inventory.

The [user's matching synthetic result](../evidence/offline-20261214/self-test.json) reports 10 events, 3 signals, 1 approval, one simulated buy and take-profit sell, 0 open positions and both missing-tax and paused-entry refusals. The reported 0.1 SOL is fixture arithmetic. The December 15 terminal transcript does not independently identify a second sealed binary or process exit.

| December 14 Linux/amd64 result | Evidence boundary |
| --- | --- |
| Four final ordinary commands across nine packages | 178 distinct top-level tests. Including subtests, 540 names passed. The other 395 declarations have no ordinary match in this packet. |
| One final race command across four packages | 159 top-level tests and 478 names with subtests, all included in the ordinary results. |
| Scoped vet, two builds, compiled self-test | The paper CLI was **compiled only**. No paper CLI behavior was exercised by this packet. |
| 22 archived commands, including intermediate failures | The final nine commands share the [161-file manifest](../evidence/offline-20261214/source.sha256). The [archive](../evidence/offline-20261214/receipts.tar.gz) has 166 members including its checksum file, which lists the other 165. |
| November G01 and the earlier December overlap | The five-phase historical acceptance remains bounded. All nine permitted cycle-3 commands were consumed. The [2,885-name overlap](../offline-verification-20261215.md#earlier-scope-error) stays excluded. |

The historical comparison used saved bytes. Later development used isolated source snapshots, local Go commands, compiled CLIs and synthetic fixtures. The [verification method](research.md#packet-verification) keeps the results separate. No real market, chain or Telegram request, credential access, provider observation, service startup, database mutation, migration, signing, submission or deployment was part of this work.

## Readiness by test mode

Each row names a claim. Dependencies follow the [engineering graph](tasks/plan.md#dependencies), so a missing provider grant does not prevent designing an offline recovery test. A test can be ready to attempt before its outcome is known. Recording a pass requires a receipt from the intended boundary.

| Mode | Present disposition | Before the first or next attempt | Evidence needed for a passing claim |
| --- | --- | --- | --- |
| Offline synthetic pipeline | **Bounded pass** | Preserve the exact source and fixture identities. Scope any future validation independently. | The [compiled report](../evidence/application-20261215/scenario.stdout) covers the selected memory route. Changes need their own evidence. |
| Paper journal and wallet fixtures | **Bounded pass** | Preserve the input hashes, policy, binaries and separate namespaces. | [C18 and C19](scenarios.md#evaluation-and-delivery) distinguish the tested fixtures from remaining evaluation work. |
| Deterministic contracts and assembled app | Partial | WP00 decision per change, independent fixtures and allowed selectors. WP01–WP05 cover separate paths. | Exact records and reasons, arrival clocks, operator status, no effects on refusals, and cancellation before close. |
| Disposable stores | Held | WP04 and WP06, target and principal approval, explicit schema action, independent expected effects. | WP07 proves migration compatibility, competing writers, affected rows, ownership and cashflows. |
| Persistent application restart | Held | WP01, WP03 and WP08 converge at WP09. Isolate active stores and synthetic dependencies under G07/G08. | WP10 proves both a clean round trip and interruptions across fresh processes, without a repeat order. |
| Read-only observation | Held | WP02, WP03 and WP07 feed WP11. Require the [access and retention decisions](wp11/observation.md#before-any-real-observation) for real observation. | Separate normalized observation and keyless recovery receipts. A successful observation still ends on hold. |
| Causal research and paper evaluation | Held | Freeze population, clocks, classifications, costs, holdout and unresolved cases. | WP11 produces separate wallet, replay and paper reports with denominators. Synthetic evaluation cannot establish market performance. |
| Load and delivery | Held | WP10 and WP11 results, workload owner thresholds, platform and restore scope. | WP12 measures all offered work and exit delays. WP13 binds the build, shutdown and restored obligations to the target. |
| Whole-project test decision | Outstanding | WP13, applicable gate evidence and external CLI handback. | WP14 joins four reviews of the same changed tree with explicit per-mode exclusions and remaining actions. |
| Live or funded use | Outside this plan | Jupiter V1 signing remains refused. The active swap allowlist remains empty. | No project test in this package grants signing, funding, trading, paid access or production authority. |

## Where to start

1. **WP00.** Register the exact change and validation boundaries. Kenny records G03. In parallel, record G05 cashflow and loss-window policy, G06 writer scope and G02 historical population. Mark each unfamiliar target or unsupported fact open. Only decisions applicable to a particular assignment block that assignment.
2. **WP04 → WP05.** Review the [six cases where the proposed rules differ](simulation/README.md#what-the-examples-measure). For `SimulationCoverageV2`, derive required roles before viewing the response. Specify empty, repeated, reordered, missing and closed accounts, limits and source responsibility. Freeze independent expected bytes and digests. The first proposed files are `internal/model/simulation_coverage_test.go` and `internal/model/simulation_coverage.go`. Resolve the other [12 missing descriptors](../next-phases-20261215/foundation.md#remaining-record-sequence) individually. Only the consumer can check whether a syntactically valid record covers the whole route.
3. **WP01, WP02 → WP03, and WP06.** Use the [operator scenarios](scenarios.md#operator-controls) to place a lost reply on both sides of a pause commit. For [detection](scenarios.md#detection-and-history), distinguish an intentionally empty wallet set from a fresh store and retain unresolved confirmations across reconnects. Compare the [independent replay](detection/README.md) with the application. Demonstrate that a duplicate cannot move an earlier event or its expiry. Bind the [source writer inventory](portfolio/inventory.json) to actual principals, sessions, selected encoding and dispatch evidence before making a storage claim.
4. **WP07 → WP08 → WP09 → WP10.** Combine the record and historical contracts in versioned storage. Join verified semantics with durable storage. Connect one accounting path to the application, then interrupt it at every boundary in the [recovery matrix](recovery.md#interruption-matrix). Stop when a previous owner can still act or a counter cannot be reconciled.
5. **WP11 → WP12 → WP13 → WP14.** Begin the observation and paper branch from its own inputs. Join both branches before measuring load. Rehearse delivery and restore only for an assigned target. Hand back the changed tree, test results, excluded attempts and open decisions to the four reviewers.

## Findings that change the test design

| Priority | Static observation | First distinguishing experiment |
| --- | --- | --- |
| 1 | [Pipeline construction](../../internal/pipeline/pipeline.go) selects memory positions in dry run. The [private stage](../../internal/exec/journal_stage.go) and the active buy and sell paths have different persistence mechanisms. | Interrupt after a durable fence with zero sender calls. A fresh process must preserve uncertainty even when the test observer knows delivery never happened. |
| 2 | The [operator display](../../internal/telegram/bot.go) now withholds unknown settings. [Admission](../../internal/pipeline/admission.go) still compares values, which can hide a pause followed by resume. | [Interleave a pause and resume with a quote](scenarios.md#operator-controls), then compare effective status, epoch and actual admission. |
| 3 | [Socket acknowledgment](../../internal/source/listener_subscription.go) establishes session membership. The [listener](../../internal/source/listener.go) still skips unresolved lookups. [Redis projections](../../internal/store/store.go) can move or expire history after a duplicate. | Replay delayed confirmation, future arrivals, duplicate delivery and last-wallet removal with [one frozen cutoff](scenarios.md#detection-and-history). |
| 4 | Real reports cannot currently supply every [required safety field](../../internal/model/validation.go). Several clocks and source identities are missing. | Remove one fact from an otherwise perfect candidate. Arithmetic, advice or a newer unrelated mark must never restore approval. |
| 5 | [Reconciliation](../../internal/pipeline/reconcile.go) can remove a position after one zero balance. The legacy sell builder and receipt consumer use different quantity rules. | Compare the [C16 examples](inventory/README.md) against the application, including an empty associated account with ten units elsewhere. Require a visible obligation and zero repeat sales. |
| 6 | Shutdown waits, monitor saturation, restored records and delivery are unmeasured on a target. | Hold every monitor slot, then block accounting separately. Record the oldest unattended position, the real process exit and remaining work. |

## Stop and hand back

A missing field in a planned negative fixture should produce the stated refusal. An unexpected pass, wrong refusal boundary, missing required evidence, unknown target, unapproved effect, stale owner or ambiguous commit stops the affected claim. Preserve the original failure, prior ledger and unresolved obligations. Keep safe monitoring available for other verified positions under current authority. Never infer a fill from submission or trigger a resend from an empty response.

The [final decision record](tasks/plan.md#decision-record) names the authorized test mode, target, duration, zero or approved resource limits, wallet state, exclusions and stop conditions. The project-wide review remains outstanding. No calendar completion date or profitability follows from this assessment.

## Source-origin continuation — December 23

The separate [source HTTP reached-origin slice](../evidence/source-origin-20261223/README.md) adds two test declarations without production changes. Its ordinary command exited 124 at the 600-second deadline with zero captured JSON events and no named RUN/PASS; race and the independent receipt auditor were not run. Formatting/static review are not execution evidence, so the source redirect assertion gap remains open. The spent advisor budget and historical report counts are unchanged. [Parallel research](../research-expansion-20261223/coverage-index.md) inventories and routes documents without asserting that all were read or that readiness advanced.
