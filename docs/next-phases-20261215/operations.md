# Observation, paper evaluation, operations and delivery

[Phase map](README.md#phase-map) · [Durability](durability.md) · [Original cases](acceptance.json) · [Primary sources](research.md)

The following work is proposed. Observation-only capture, a synthetic paper journal, a wallet study and a realistic paper evaluation have different inputs and success criteria. Preserve each result under its own profile. Nothing in this plan authorizes a service call, account access, deployment or live order.

## WP11

### Establish observation quality before evaluating a strategy

**Inputs and owners.** WP02, WP03 and WP07, with G02 history, G09 causal research policy and G11 for any real provider observation. Buffey owns domain interpretation and isolated paper integration. The data and account owners establish lawful scope and retention. Napoleon reviews fixtures and estimates. TroyHunt reviews the credential boundary. Kenny confirms the supported claim.

#### A. Reconcile the observation branch

1. Match all 21 `auth_r2` entries in the [index](acceptance.json) to their original receipt or open input. Use the present [collector](../../internal/source/observation.go), [Linux command](../../cmd/nerau-paper/main_linux.go) and [CLI tests](../../cmd/nerau-paper/main_linux_test.go) to identify what has already been built. Retain historical statuses even where source now exists. The outstanding questions concern the exact reviewed revision, eligibility, permitted evidence and outcome.
2. Preserve the current branch separation. `capture-hold` requires a V2 observation input and credential preflight before journal open. `run` and `reconcile` do not require provider credentials. Use injected counters to prove no credential loading or collection during offline reconciliation. A malformed profile must not create a journal before its applicable checks.
3. Freeze a future capture manifest only under a new grant. Identify the sealed binary and input, policy version, exact WSOL mint, one owned empty namespace, capture mode, request order, maximum attempts, free entitlement, credit limits, no-spend controls, expiry and interruption rule. Confirm the account owner can provision credentials privately. Preserve the previous 403 as a refusal with no accepted actual facts.
4. Verify the current request envelope against this table. The code allows four slots, 20 seconds overall, four seconds per request and a 1 MiB response body per slot. It spaces RPC starts by at least 500 milliseconds under its clock. These are code settings. Eligibility and quota remain independent questions.

| Slot | Input and evidence | Refusal or limitation |
| --- | --- | --- |
| 1 | RPC `getGenesisHash` with matching request ID and expected genesis | Wrong network or unavailable identity prevents accepting later facts. |
| 2 | RPC `getAccountInfo` for the exact mint at confirmed commitment with parsed account data | Check account type, program, identity and required fields. A recognized program alone cannot qualify sellability. |
| 3 | RPC `getSlot` at confirmed commitment | Compare with accepted context and timing. This additional reading cannot prove that all earlier observations share one snapshot. |
| 4 | DEX Screener Solana market request for the selected mint | Require eligible base pair and measured fields. Retain pool-specific scope. Omitted liquidity or timestamp cannot become a positive fact. |

5. Freeze fixture branches for invalid request identity, missing account, inconsistent context, redirect, unsupported encoding, oversize by one byte, partial read, close failure, malformed JSON, duplicate keys, clock reversal, time exhaustion, 403 and 429. Verify the first failure's classification, attempted slots and all later slots marked unattempted. No automatic retry, endpoint substitution, key rotation or paid fallback.
6. Keep `NORMALIZED_ONLY` for V2. Preserve allowed reason codes, timing, validated normalized facts and slot statuses. Withhold raw responses and raw response digests. Prove log, crash, journal and report paths omit credentials, headers, sensitive URLs and disallowed bodies. A collision check alone cannot prove total confidentiality.
7. Interpret successful capture as `OBSERVED_HOLD`. The observation cannot authorize an order or create paper inventory. Hold exit 20 also covers unavailable observations, so classify the status and facts before counting successful coverage. Synthetic completion uses 0. Malformed input and command failures use 30. Record the actual process exit alongside the report.

#### B. Prove the journal preserves that result

1. Preserve the [journal](../../internal/paperjournal/journal_linux.go) and [existing controls](../../internal/paperjournal/journal_linux_test.go). Route PJ01–PJ42 and OB01–OB12 by their ledger inputs and exact expected effects. Retain V1 literal domains and V2 policies separately. Historical acceptance for a file journal cannot establish PostgreSQL recovery.
2. Confirm the namespace, ownership, lock, input digest, profile, sequence, length bounds and hash chain before replay. Require a recovery barrier in the current process. Never let a saved success indication alone authorize another append. Keep synthetic inventory isolated from observation-only files and the trading ledger.
3. For a newly assigned change, cover a truncated last frame, sequence gap, mismatched profile, failed append, sync error, failed close and output failure after committed data. Compare expected committed prefix with observed state. Refuse ambiguous or corrupt history. Allow only the repair behavior already defined for that journal version.
4. End the first process and use a separate keyless reconcile process with the same sealed input. Compare report, state, action prohibitions and logical frame identities. Require no new observation, no HTTP and no fake fill. Preserve the original journal for review on mismatch. Keep PJ29 foreign UID and PJ38 whole-Darwin limits open.

#### C. Build a reproducible cohort

1. Freeze the source population and coverage by wallet, mint, slot period and collection partition. Include rejected candidates, unknown risk, absent tokens, failed attempts, delistings and disconnected intervals. Distinguish the known number of unavailable observations from unmeasurable opportunities inside a gap. Do not infer the number missed from the number observed.
2. Separate chain event time, first available evidence, source update, finality, local reception, decision and simulated execution. At each decision select only the information actually available then under [WP02](foundation.md#wp02). Preserve exact tie and late-arrival policy. Backfill changes the reconstruction view without rewriting an earlier decision.
3. Apply the [wallet-study v1 profile](../wallet-study-v1-profile-20261127.md#scope-and-authority) to admitted local data only. The historical cutoff is `2026-11-27T00:33:55.773903Z`, with 30 days of history and a seven-day activity test. Preserve the 30 resolved episode minimum and 7/10 win-rate rule. The playbook's general ten-outcome lower bound cannot qualify a wallet under this stricter profile.
4. Validate [study](../../internal/walletstudy/study.go) inputs and [CLI output](../../cmd/nerau/wallet_study.go) against exact manifest, policy and capture identities. Reconstruct finalized native SOL or supported wSOL exchanges from zero opening inventory. Require explicit cost and rent classification, exact FIFO gross basis, supported ordering and flat-to-flat episodes. Unclassifiable transfers, carry-in, conflicting evidence and incomplete history prevent full qualification.
5. Use the following literal checks to distinguish a completed episode from a disposal. Three units cost 90 gross. Selling one for 40 realizes 10 gross with 60 gross basis still open. With 3 in known current expenses, the period metric is 7. There are zero resolved episodes. Selling the remaining two for 50 with another 2 of costs ends the episode at −5. A partial gain never became a separate win.
6. Verify 21 wins in 30 resolved episodes meets the rate threshold alone. Test 20 in 30, 21 in 29, breakevens, no resolved denominator, activity just outside the boundary and activity unavailable during a gap. Require positive period economics and every other criterion for qualification. Report unknowns alongside any known failure.
7. Keep `live_chain_authenticated`, `activation_eligible` and `paper_review_eligible` false in v1. Record wallet linkage evidence, performance deterioration, call timing and demotion separately. A review can propose a future independent-wallet cohort. The study output cannot activate it.

#### D. Model execution without hindsight

1. Before evaluating outcomes, freeze data and policy digests, universe, exclusions, candidate generation, baseline comparisons, delay model, horizon, position limits, cost sources, nonfill rules, exposure and economic criteria. Record which inputs are measured, bounded by evidence, or scenario assumptions. No currently active strategy or return objective is selected here.
2. Define chronological research, tuning and untouched prospective periods. Let `F` be the real freeze time after all inputs and reviews. Start prospective evaluation at or after `F`. Keep overlapping labels and linked wallets from crossing the split, exclude unresolved label horizons from training and log all variants considered. If results inform another variant, mark the prior holdout used and designate new future evidence.
3. Reconstruct signal availability at the decision time. Apply queue, analysis, quote, preparation and delivery delays before selecting the first eligible execution opportunity. Model price movement during each delay and possible quote expiry. Do not choose a favorable later price retroactively or use a bar's high or low before its close.
4. Evaluate the requested amount against executable depth, age, direction, taxes, transfer constraints, slippage, output floor, expiry and remaining portfolio capacity. Distinguish rejection, pending, proven nonfill, expiry, unknown, supported fill and landed failure. Insufficient evidence for an executable exit keeps the residual inventory visible. Neither zero nor the final quoted price is a measured liquidation value.
5. Charge measured network fee once, priority within that fee, separate tip, supported tax and price impact once, and any known failed-attempt expense. Track refundable rent separately. Reconcile cash and outstanding capital after every change using [WP07](durability.md#money-and-reserve-oracles). Keep v1 study gross FIFO plus period expenses distinct from V2 position economic basis so costs never appear twice.
6. Run the approved paper-only monitor policy against the same timeline. Preserve stale-price behavior, independent exits during pause, pending reasons and the effect of unknown positions on headroom. A future actual-market paper period needs separate permission and enough data to evaluate those assumptions.
7. Compare an independent literal replay with the implementation. Proposed `TestCausalPaperNoFutureLeakAndExplicitNonfill` includes a price known only after the cutoff, partial depth, missing sell tax, a route that expires before simulated arrival, a halted source and an unresolved holding. Alter future records only and require earlier decisions and state digests to remain identical.
8. Report all attempted variants and the eligible, refused, unavailable, attempted, filled, unfilled, failed and unresolved counts. Compute conditional results with explicit denominators. Show realized net results, supported mark-to-market separately, maximum drawdown for measured equity intervals, tails, turnover, capacity and concentration by wallet, mint and period. Show delayed and adverse cost scenarios independently. If equity has gaps, identify which drawdowns cannot be bounded.
9. Predeclare a dependence-aware uncertainty method, for example resampling contiguous time blocks with linked positions kept together. Report block choice, sample size, interval method, selection bias and sensitivity. A small or incomplete evaluation remains inconclusive. The [research notes](research.md#evaluation) explain why the number of tried variants matters.

**Literal replay for the first review.** Use an artificial clock in milliseconds. An occurrence at 100 is received at 150. The final required observation becomes usable at 180. Freeze the input at 180, allow 20 for queueing and 30 for analysis, then record the decision at 230. A quote takes 10 and preparation and delivery take another 40. The first possible arrival is 280. A favorable price at 240 cannot fill the order. Run each branch below from the same initial state under a frozen full-size policy.

| Single change | Expected accounting and reporting |
| --- | --- |
| The quote expires at 270 | One expired attempt, zero fills and no realized result. Charge no unobserved expense. |
| A valid quote survives to 300 but only 6 of 10 requested units are available at the floor | Record one nonfill if complete depth proves the shortfall. Do not book six units under this profile. |
| The same six units are visible but the depth feed is incomplete | Keep the outcome unknown. Count it separately from demonstrated nonfills. |
| All ten units are executable at 280, all other checks pass, then exit coverage disappears | Record the modeled acquisition and its costs. Carry the position and reserve forward, report the valuation gap and give no realized exit credit. |
| The decisive observation is corrected at 320 | The original input at 180, decision at 230 and outcome at 280 remain reproducible. A distinct corrected replay must carry its later knowledge cutoff. |

**Handoff.** Return separate reports for permitted actual facts, fresh keyless recovery, wallet reconstruction, causal replay and paper economics. Each needs its own inputs, missing data and disposition. A failed capture blocks the actual-data claim. A failed replay stops strategy interpretation. Keep synthetic fixtures and unaffected historical evidence intact.

## WP12

### Make holds, backpressure and exit service measurable

**Inputs and scope.** WP10, WP11 and G10. Kenny and the workload owner set the targets. Buffey owns milestone definitions and operator behavior. Napoleon checks measurements. TroyHunt checks privacy and authority. Coordinate the proposed `internal/pipeline/metrics.go` with [current counters](../../internal/pipeline/pipeline.go), [monitor](../../internal/pipeline/positions.go), [operator controls](../../internal/telegram/bot.go) and [render tests](../../internal/telegram/render_test.go). No metrics service or polling job is needed for this planning step.

1. Define a bounded run identity, mode, profile, source class, stage and reason vocabulary. Keep specific order, wallet and position identities in permitted audit records. Exclude private data, raw messages, URLs and unbounded mint or signature labels from metric dimensions.
2. Separate operational counts by unit. Count delivery attempts, unique occurrences, eligible candidates, completed decisions, admissions, reservations, approval and preparation, fences, sender calls, acknowledgments, finalized outcomes, verified receipts, accounting commits and positions. Separate failed landed attempts, unknown outcomes and review holds. Preserve the present distinction between `approved`, valid buy receipts, recorded entries and recorded exits.
3. Define a first-observation timestamp and monotonic start/end clocks at queue, source request, gate completion, advisory completion, admission, finality, accounting, exit trigger and notification. Preserve source measurement age separately. `DecidedAt` already includes advice time. Capture workload arrival independently of worker availability so blocked work remains visible.
4. Freeze the measurement contract before a run. Specify target identity, CPU and memory limits, wallets, mints, concurrent positions, observations per second, bursts, duplicate and gap share, body sizes, provider budgets, notification delays, dataset cardinality, cache state, duration and repetitions. State acceptable queue age, p95 and p99 stage delays, errors, staleness, missed exits, resources, recovery and escalation time. No target values are inferred from earlier synthetic timing.
5. Compare injected timelines to observed counters before measuring speed. Start with three distinct acknowledged synthetic submissions. Leave the first without chain evidence, finalize the second without accounting and apply the third to a new position. Expect three submission acknowledgments, two finalized outcomes, one accounting commit and one position. Replay the last outcome and require the same totals. Never render pending accounting as a completed portfolio update.
6. Exercise saturation at one fewer than, exactly and one more than the observation worker limit. Occupy every slot with a stalled dependency, then trigger an unrelated exit. The [existing monitor test](../../internal/pipeline/monitor_test.go) covers a single blocked path. The pool currently holds `max(2, Workers)` checks. Also delay the serialized sell and accounting region independently. Check the oldest unattended position and time from trigger to safe action or alert.
7. Measure candidate burst, duplicate storm, reconnect gap, partial source failure, throttling, advisory timeout, stale marks, slow settings store, owner loss, failed notification and blocked ledger commit under the approved fixture. The current event channel has capacity 4,096. Hold consumers at a barrier and test offers 4,095 through 4,097, then cancellation with a full queue. Account for every queued, blocked or abandoned delivery. If saturation prevents timely checks, review fair scheduling, reserved monitoring capacity, separated notification work and bounded repository calls before raising concurrency.
8. Record p50, p95, p99 and maximum with population size and units. Report offered, started, completed, dropped, rejected, timed out, canceled and still unresolved work separately. For one fixed cohort of 100 scheduled checks where 90 finish by the deadline, 6 time out and 4 remain queued, the timely fraction is 90/100. A latency percentile over the 90 completed checks cannot describe all 100. Keep timeout and queue denominators visible.
9. Implement or review the operator responses below using authorized identity fixtures. Require stale and unauthorized callbacks to make zero mutations. Bound delivery time independently of risk contexts. Define alert identity, suppression window, severity, repeated-incident count, recovery message, acknowledgment and escalation. Preserve evidence when delivery itself fails.

| Operator scenario | Required message and action |
| --- | --- |
| Process responsive but recovery incomplete | Show mode, owner and incomplete inventory. Keep admission unavailable. |
| Recent successful RPC but missing required fields | Report unavailable fields, age, last usable observation and affected window. Process uptime supplies no coverage. |
| Receipt present, entry write uncertain | Show receipt count and pending accounting separately. Alert and prohibit duplicate order. |
| Buy pause with pending exit | Show current pause state, remaining work and exit reason. Continue independent monitoring. |
| Resume while a hold exists | Show the setting change and the remaining admission block. Preserve the hold. |
| Failed settings or PnL read | Show unavailable, keep known risk visible, avoid success or zero-balance text. |
| Unknown dispatch after restart | Show the unresolved obligation and last verified boundary. Refer to the [incident procedure](../final-goal-and-operations-20261129.md#unknown-execution-or-persistence-result) within its approved scope. |

**Return.** Preserve workloads, declared limits, histograms and censored observations, stage reconciliation, resource traces, operator screenshots or text fixtures and every missed deadline. Stop on an altered workload, unintended external action, missing denominator, unowned worker or weakened safety behavior. A failure to meet the target goes back to the responsible stage with the reproducing input.

## WP13

### Qualify a build, delivery path and restore procedure

**Inputs and scope.** WP12, G07, G12 and G13. Kenny confirms existing automation and supported platforms. Napoleon owns build evidence. Buffey owns the operational transition. TroyHunt reviews isolation, provenance and authorized access. Inspect [module pins](../../go.mod), [Dockerfile](../../Dockerfile), [build context exclusions](../../.dockerignore) and [Compose](../../docker-compose.yml).

1. Record the existing workflow owner, revision, trigger source, job graph, delivery target and evidence storage. At this checkout there is no `.github/workflows` or `scripts` directory. Existing external observation and automation evidence remains in scope. Add a proposed repository job only after determining the missing delivery function. A second observer would duplicate work and risks conflicting ownership.
2. Bind the reviewed toolchain, module graph and checksums, target OS/architecture, CGO setting, race toolchain, compiler flags, build context and allowed inputs. The Docker builder and module already target Go 1.27. A static Linux artifact and a race-enabled test have different build requirements. Record both.
3. Freeze separate offline, isolated-service and packaging jobs. Offline jobs operate on a sealed source snapshot with approved local dependencies, network denied and telemetry and automatic downloads disabled. Keep credentials and actual databases outside that job. Before accepting the workflow, check expanded selectors and command budgets for the exhausted G01 scope. No previous grant permits replay through CI.
4. Require explicit expected test names and child exit statuses. A missing test, an unexpected skip, timeout, missing output or cache-only response remains unverified. Capture the exact permitted formatting check, ordinary, race, vet, build and smoke receipts per artifact. Integration jobs require their own isolated service versions, approved roles and no-skip evidence. Keep the full repository definition of done pending its own valid scope.
5. The runtime stage names Alpine 3.20. The [release table](research.md#delivery) lists April 1, 2026 as the end of regular support and shows on-request support. Choose a maintained compatible base with enough support runway, verify required packages and bind image digests for builder, runtime, Redis and PostgreSQL. Require a reviewed update process to replace those digests. Test trust roots, timezone, non-root UID, signal handling, filesystem permissions and application startup. Verify any claim about the installed shell from image contents.
6. The current image copies only `cmd/nerau`'s executable. Decide whether the Linux paper executable is distributed separately or included as an explicit companion. Record each binary and image digest, entry point, architecture and disarmed command behavior. Constrain the build context so that local evidence archives, development state and secrets cannot enter layers or exported caches. Verify the final image and intermediate build inputs separately.
7. Compose uses Redis 7 and PostgreSQL 16 family tags, persistent volumes, health dependencies, a shared environment file and restart policies. Document target-specific authentication, transport policy, separate application and migration identities, read-only areas, writable paths, retention and resource ceilings. Preserve one owner per ledger across restart. A database ping alone cannot establish schema readiness or completed recovery.
8. Define the controlled stop scenario. Suspend admissions, inventory in-flight work, keep independent monitoring available under the approved ownership plan, wait for bounded joins, verify session release and record unresolved effects. Simulate a failed drain and a stale previous process. Do not promote the replacement until ownership and prior obligations are unambiguous.
9. Rehearse backup and restore separately on an explicitly authorized isolated target. Freeze recovery point and time objectives, backup identity, required log range, retention, restoration destination and allowed cleanup. Reconcile the restored cutoff with subsequent orders, fences and external evidence. A restore predating a dispatch can erase its database fence. Require a hold until the missing interval is accounted for, even if the restored schema appears healthy.
10. Test compatible rollback with a populated previous version, mixed inventory, unsupported future record, unknown dispatch and active reserve. Preserve data and block writers that cannot interpret it. Keep production deployment, migration, restart and restore separately gated.

| Platform or fault domain | Proof needed before claiming support |
| --- | --- |
| Selected Linux target | Actual OS, UID, filesystem and journal behavior, reproducible package identity, signal and recovery results. |
| Foreign UID | PJ29 needs a separately authorized distinct-identity test or declared scope exclusion. A current-user test cannot establish it. |
| Darwin | PJ38 retains its limited evidence. Whole application build and runtime remain unresolved where applicable. |
| Database restart and restored copy | Distinct server lifecycle and restored-target evidence, owner regeneration and reconciled inventory. |
| Physical power loss | Specific hardware, cache and persistence assumptions and an independently authorized method, or a recorded limitation. Software fault cases alone cannot close this claim. |

**Return.** Collect the actual workflow revision and run receipts, artifact identities, platform matrix, restored inventory differences, recovery times, compatible rollback evidence and remaining exclusions. If the app cannot identify its prior generation or a restored gap remains open, preserve the new state read-only and keep admissions held.

## WP14

### Decide exactly which mode the evidence supports

**Inputs and owners.** WP13 and all applicable gates. Use the [required handback](../cli-agent-roadmap-handoff-20261129.md#required-result-and-next-review) and [operations acceptance procedure](../final-goal-and-operations-20261129.md#15-cli-handback-and-four-owner-acceptance). The four-owner review is a later explicit phase. This plan does not record any review as having occurred.

1. Freeze the final source and untracked file inventory, parent diff, dependencies, schemas, binary and image hashes, target and principal identities, configuration policy without secrets, input digests and allowed evidence. Include every failed, interrupted and excluded attempt alongside the supporting receipts.
2. Join each original key in [acceptance.json](acceptance.json) to a separate proposed disposition. Retain original owner, dependency, expected result, required effect and source. Record applicability, reviewer, achieved boundary, receipt, counterexample, exclusions, unresolved input and next action. Preserve inactive non-Solana rows and explicit live authorization status.
3. For every mandatory case, prove both the intended boundary and its allowed and forbidden effects. A case that stopped too early cannot establish a deeper refusal. Require both branches of mixed expectations and the complete recovery trace for U/A. Keep unsupported routes visibly refused. Match the actual selectors, outcomes, child exits and evidence hashes independently.
4. Sample end-to-end traces in both directions. Start from one decided candidate and follow its exact policy, account evidence, approval and ledger state through the exit. Start from an unresolved reserve, conflict or historical position and walk back to its origin. Reconcile all counts and outstanding obligations across stores, operator views, restarts and reports.
5. After whole-roadmap CLI return and the explicit review phase, obtain four separate dispositions over the same bytes. Buffey reviews Solana domain behavior, evidence and operator procedures. Napoleon reviews implementation, exact arithmetic, tests and concurrency. TroyHunt reviews trust, provenance, privileges, data handling and external effects. Kenny reconciles the complete project, user scope and disagreements. Keep dissent open with a named action.
6. For corrections bind only the actual delta and its affected dependencies. Preserve original failures and reviews. Rejoin affected evidence before changing a label. Unknown authority, mismatched source hashes, unsupported critical inputs, undeclared side effects and unexplained skips prevent promotion.
7. Record one disposition per mode using the following boundaries. Require distinct authority for any new operational period. The first planned operational stage is read-only observation. A later paper-only period needs its own evidence and limits.

| Mode | Smallest credible evidence | Present disposition |
| --- | --- | --- |
| Offline synthetic pipeline | Sealed synthetic report, isolated execution, controlled refusals and task joins | Bounded December evidence available. |
| Actual observation-only HOLD | Eligible exact capture, valid measured facts, no action and keyless fresh recovery | Open. Earlier refusal cannot establish success. |
| Persisted application rehearsal | Controlled process A/B, real isolated repository, crash and uncertainty evidence | Open. |
| Realistic paper evaluation | Causal coverage, costed execution, nonfills, unresolved inventory, untouched evaluation and workload evidence | Open. |
| Target-specific operations | Reviewed artifacts, permissions, supported platform, monitoring, backup and restore rehearsal | Open. |
| Funded or live trial | All applicable dispositions plus separate explicit user authority for target, custody, limits, duration and stop conditions | Unauthorized. Jupiter V1 remains refused. |

#### Ten cases with more than one expected result

These proposed branches unpack the [original matrix](../semantic-route-contract-20261127.md#10-adversarial-acceptance-matrix) for review. Keep one parent identity per case. Link each branch to its own stimulus, boundary trace, expected code and forbidden effects. Where an original row leaves the distinction open, obtain the contract owner's interpretation before writing an assertion.

| Case | First branch | Second branch or recovery stage |
| --- | --- | --- |
| W04 | R for a proven invalid lookup owner, lifecycle, warmup or index | U for missing state under the proposed future resolver. Preserve the initial profile's separate refusal of lookup descriptors. |
| I06 | R when the sell provably exceeds the locked generation | U when a deposit makes attribution unresolved. No automatic sale of the excess. |
| I07 | R for a known forbidden transfer, closure or preexisting wrapped balance | U when the movement or its ownership cannot be established. Keep foreign amounts out of basis and reserves. |
| S02 | R for a changed message digest or blockhash | U when only the builder's simulation exists. Signing stays unavailable in both branches. |
| S04 | R for an observed slot below the floor | U when freshness or cross-source spread cannot be established. Neither supplies approval. |
| C03 | R for an unsupported version or a decoder shown to discard a field | U for the resulting unresolved inventory when interpretation is unavailable. Block writes and surface the record. |
| C08 | U after response loss. Record whether the server committed or rolled back at approval, evidence and accounting separately. | A for a proven recovery trace. Reconcile committed facts once. Never resume signing from a recovered approval or assume rollback produced a commit. Check trade, position, reserve and PnL counts. |
| C10 | A for all required records resolving in dependency order | R for a changed child, mismatched hash or reference cycle. Stop before approval. |
| C13 | A for matched principal, release and a new generation on recreation | R for a stale revision or duplicate release. Retain the earlier generation and cash history. |
| C14 | A for identical canonical digests from permutations of a set | R for duplicate set members or unsorted encoded sets. Check ordered wire lists separately without sorting. |

**Completion record.** Return the exact mode, scope, source and evidence links, unresolved limitations, accountable owners and next permitted action. No completion percentage or profitability inference is justified by a passing fixture or a count of reviewed rows.
