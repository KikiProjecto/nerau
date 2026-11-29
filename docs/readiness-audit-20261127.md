# Whole-agent readiness audit

Assessed November 27, 2026, Asia/Jakarta. Buffey owns integration. This is an
offline engineering and research assessment, not a release or trading approval.

## Decision

**The full trading agent is not ready for funded testing.** It is ready for
isolated offline component tests and labelled mock inspection. Complete
application replay, realistic paper trading, durable runtime recovery and
production latency are not accepted. There is no defensible strategy win-rate
estimate; neither software test totals nor a heuristic score estimates one.
No method can substantiate the requested guaranteed winning trades.

Every assembled Jupiter V1 route remains refused before signing
(`internal/exec/solana.go:sign`). There is no accepted positive live route.
Missing required safety evidence still rejects a candidate. No gate was lowered,
route enabled, deployment made or funded operation performed for this audit.

## Checked changes and evidence

The interrupted work was recovered before new edits. The saved acceptance of
`ExecutionTimeFactsV2` remains valid for its offline value/encoding/parsing scope;
it does not authenticate a source, signature, finality or clock. Its two released
hashes and three frozen semantic specifications remain unchanged.

Two distinct builders completed four source-file changes. A separate reviewer
examined the current files, patches and failing-before-fix evidence and reported
no issues for that bounded scope. Buffey independently read the changes, matched
hashes and ran the full verification below.

| Fixed defect | Implemented behavior | Remaining boundary |
| --- | --- | --- |
| Split token accounts could manufacture an apparent token increase or quote spend. | Listener aggregates exact before/after raw quantities by owner and mint; malformed amounts, overflow and inconsistent decimals reject; ties have deterministic ordering. Closed quote accounts are included. | Co-occurring balance changes remain a heuristic, not authenticated semantic swap attribution. Account aggregation does not solve forks, gaps or historical event timing. |
| Already queued requests could ignore a newly published HTTP 429 cooldown. Concurrent shorter responses could shorten an existing cooldown. | Admission rechecks cooldown and cancellation after the reserved wait; cooldown updates retain the later deadline. New tests use a fake transport and synchronized admission. | Already admitted/in-flight requests are not recalled. Existing generic pacing and capped cooldown policy are not provider-specific production quota acceptance. |

Current verification uses an explicit environment containing only local build
settings, with `GOENV=off`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` and
telemetry off. No application environment or DSN is imported. Existing tests
use local fixtures, including unchanged synthetic signing fixtures; no funded
key, real RPC, provider capability probe or transaction dispatch was used.
This is not a packet-level egress audit.

| Fresh check | Result |
| --- | --- |
| Entire source package | 108 test/subtest pass events; no skips |
| Source package with race detector, three repetitions | 324 pass events; no skips |
| Full offline suite | 980 pass events across 11 packages; 21 database/helper skips |
| Full race suite | 980 pass events across 11 packages; 21 database/helper skips |
| Coverage run | 980 pass events; the same 21 skips; 61.2% statement coverage overall |
| Static analysis, build, formatting and whitespace | Passed |
| Actual `inspect --mock` CLI | Read-only mode, synthetic label, zero invented KOL evidence and rejected approval verified |
| Source boundary | All 86 source/module/SQL hashes stable during checks; only the four assigned source files differ from the preceding accepted snapshot |

Pass events include parent tests and subtests, not independent reliability
trials. Coverage measures executed statements, not branch completeness or
profitability. The low offline store coverage reflects, in part, deliberately
skipped database paths. The earlier accepted synthetic PostgreSQL rehearsal is
retained separately; no database was recreated or contacted in this audit.

Evidence is retained under Buffey's
`artifacts/buffey-whole-agent-readiness-20261127/`, with the resumed verification
in `recovery/verification.json`, raw logs, source manifests and coverage summary.
Original builder evidence remains in the two `nerau-listener-aggregation-*` and
`nerau-http-cooldown-*` temporary directories recorded by the acceptance manifest.

## Readiness by test stage

| Stage | Current decision | Required evidence to advance |
| --- | --- | --- |
| Offline components and mock inspection | Accepted within checked scope | Preserve exact fixtures, missing-data refusal and side-effect exclusion. |
| Read-only research service | Separate previously deployed capability | Current provider health, sustained coverage and running-binary equivalence were not checked here. Uptime alone would not establish those facts. |
| Entire application without funds | Not accepted | Injectable state/clock/transports and a socketless listener-to-decision/accounting harness; demonstrate no wallet/key/client constructor or outbound effect. |
| Historical replay | Not accepted | Point-in-time corpus, deterministic event clock/order, gap and duplicate policy, causal observations and complete opportunity denominator. |
| Realistic paper/shadow evaluation | Not accepted | Keyless isolated ledger, explicit unknown/unfilled states, attainable delayed fills and all costs; supplied simulator price-outage regression. Shadow observation cannot claim fills. |
| Database/runtime recovery | Storage component proof retained; application proof missing | Versioned durable approvals, repository-backed process/crash scenarios, ownership cancellation and coherent accounting cutover. Future database work needs its own authorized target. |
| Funded/live test | Closed | All applicable semantic, source, recovery, accounting, exit, operational and independent release gates, followed by separate explicit authorization. |

## Confirmed open findings and implementation order

These are source-confirmed risks and integration gaps, not claims of newly
reproduced live failures. They remain open after the two bounded source fixes.

1. **Make application testing reproducible.** Engine/pipeline state is coupled
   to concrete Redis dependencies. Introduce a narrow consumer state port while
   preserving the real adapter; inject clocks and deterministic input streams.
   Tests must cover detection through admission and isolated position/accounting
   effects with a signer that refuses invocation and a deny-by-default outbound
   transport. Fakes do not prove Redis or PostgreSQL semantics.

2. **Correct event/replay semantics before estimating an edge.**
   `store.Redis.KOLCount` uses `+inf` instead of the requested as-of endpoint;
   `RecordBuy` updates confluence state even when `SetNX` identifies a duplicate.
   The listener records arrival time and has no persistent catch-up cursor;
   `MockListener.Run` uses wall-clock randomness. Freeze canonical event-time,
   duplicate, out-of-order, fork and reconnect-gap policies; test that duplicate
   delivery does not mutate the decision history and future observations cannot
   influence an earlier decision. A rolling live cache is not a replay database.

3. **Check admission at the final boundary and join owned work.**
   `pipeline.executeBuy` retains settings and signal evidence acquired before
   waiting on `tradeMu`; it lacks a final pause/limit/cancellation/freshness check
   before `executor.Buy`. Test queued pause, stricter settings, cancellation and
   expired evidence. `Pipeline.Run` cancels the listener/position monitor but
   does not join them with the consumers. Join all owned goroutines and test a
   blocked exit dependency before resource closure. Existing route refusal must
   remain in place while this is addressed.

4. **Separate an exit decision from an executable or simulated fill.**
   `managePosition` deliberately supplies zero price when a mark is unavailable,
   but both supplied simulation executors reject that price. Current fake-executor
   tests therefore do not prove max-hold/security exits with the supplied paper
   simulator during a price outage. Define and test pending/unfilled/unknown
   handling and later recovery without inventing a price. Position monitoring is
   serial and waits on market/security/holder reads and notifications before
   later positions proceed. Test bounded stalls and another position's progress;
   evaluate price-independent exits before optional delays where safe.

5. **Finish the semantic trust and durability dependency graph.** The private
   `journalStage` has no production caller. Remaining typed v2 records, immutable
   permission/manifest registry, supported instruction/account/CPI closure,
   independently bound exact-message simulation and authenticated finalized
   success/failure evidence are unfinished. A syntactically valid root or digest
   grants no trust. Persist approval/context before signing, preserve the committed
   may-have-sent fence and never blindly resend an uncertain attempt. Keep v1
   compatibility and frozen migration one; future schema changes are versioned.

6. **Cut over runtime recovery and accounting coherently.** Bootstrap currently
   constructs the key-bearing builder before journal recovery. Buy/sell paths
   still perform separate legacy trade/position writes. Accounting failure,
   uncertain dispatch, already-sold suppression and unsaved PnL have process-local
   guards. Recover owned journal state before construction/admission, then move
   buy, sell, loading and reconciliation together onto atomic accounting. Bind
   sells to the exact position generation/quantity. Test every crash boundary,
   lost commit response, conflicting evidence and replay in a fresh process;
   separately rehearse backup restore and incompatible-writer exclusion.

7. **Qualify required sources and measure the real bottlenecks.** Verified
   sellability/honeypot=false, measured tax, linked clusters and independent
   mentions are not fully available. Real 1m/15m OHLCV and evidence provenance/
   freshness remain incomplete. Do not substitute a paid boost, pool age,
   selected-pool liquidity, FDV or partial top accounts for the required metric.
   Source meaning, eligible free access, quota and capture-time coverage must
   travel through model, mock, adapter, gate and tests.

Implementation should proceed in bounded, independently reviewed slices:
state/clock test seams and observation semantics in parallel with pure typed v2
records; then registry/decoder/simulation/evidence and versioned storage; then
repository-backed stage, runtime recovery/accounting, exits and operational
acceptance. A positive route must not be fabricated to unblock that sequence.
Napoleon's recovered engineering report provides the more detailed dependency
and proposed ownership table; proposed owners are not source-edit assignments.

## Speed, reliability and strategy acceptance

No production latency or throughput benchmark exists in this evidence. The
four analysis pillars already run concurrently; this does not remove shared
provider pacing, queue waits, serialized admission or serial exit-monitor work.

Instrument event receipt, queue wait, each pillar, gate completion, final
decision, risk reservation, approval/simulation, preparation/fence, dispatch,
finalized evidence and accounting commit. Use local monotonic durations and
separate source/event timestamps. Record p50/p95/p99, sample count, cold/warm
state, queue depth, missingness, timeout and censored attempts. Include failure
paths in denominators. `DecidedAt` currently precedes scoring/advisor completion;
approved/trade counters advance before final admission/receipt validation.
Correct those semantics before presenting them as end-to-end measurements.
Set numerical objectives only after the baseline and workload are agreed.

Before any strategy performance claim, freeze the eligible opportunity universe,
decision/exit rules, all tried variants and an untouched chronological holdout.
Retain rejected, unavailable, failed, rugged and delisted opportunities and
collection gaps where coverage allows. Features must have been observable at
the simulated decision time. Use walk-forward development with appropriate
separation for overlapping trades/labels; never tune on the final holdout.

Model executable size/depth after decision delay, failed/unfilled/expired orders,
fees, priority charges, tips, taxes and rent/refunds. Unknown costs remain stated
scenario ranges. Reconcile cash/inventory/native-unit accounting independently.
Report net expectancy, loss size, drawdown/tails, exposure, unknown outcome rate,
coverage and uncertainty as well as win rate. No fixed sample count or high
historical win percentage proves future profit. The supplied spot simulator
explicitly omits fees, slippage and rent and cannot validate those requirements.

The peer-reviewed backtest-overfitting and deflated-Sharpe research by Bailey and
coauthors supports recording selection attempts, multiple-testing effects and
uncertainty rather than treating an optimized historical result as a forecast.
It does not establish an edge for Nerau. No causal historical corpus or held-out
trading result was produced in this audit.

## Current public-source research and limits

Official public documentation was read on November 27, 2026. Three successful
direct body captures and SHA-256 records are in `recovery/research/sources.json`.
A direct request to Solana's clusters documentation returned HTTP 429 and was
not retried. Its public-RPC production/limit warnings were available through the
separately read official web result; no direct body hash is claimed for it.

- Jupiter's current V1 overview states that Metis is superseded by Swap API V2
  and distinguishes managed `/order` execution from custom `/build` transactions.
  This is a compatibility review gate, not approval to change endpoints or
  reuse an older decoder for a new route.
- Jito documents that receiving a bundle identifier does not establish landing,
  that `sendTransaction` skips preflight, and that rebroadcast from uncled blocks
  can evade bundle atomicity. Its documented default request limit is one per
  second per IP per region. These are documentation facts, not a measured quota,
  accepted execution route or actual service-health result for this machine.
- DEX Screener documents endpoint-specific limits and nullable liquidity,
  market-cap and FDV fields. A website/API reference is not proof of complete
  historical data, executable depth, current provider entitlement or an SLA.
- Solana warns that shared public RPC is not intended for production workloads;
  limits may change. Free-access constraints cannot be converted into a promised
  high-throughput service or funded-trading reliability percentage.

Sources:

- [Jupiter V1 overview](https://developers.jup.ag/docs/swap/v1)
- [Jito transaction and bundle documentation](https://docs.jito.wtf/lowlatencytxnsend/)
- [DEX Screener API reference](https://docs.dexscreener.com/api/reference)
- [Solana clusters and public RPC](https://solana.com/docs/references/clusters)
- [The Probability of Backtest Overfitting](https://www.risk.net/journal-of-computational-finance/2471206/the-probability-of-backtest-overfitting)
- [The Deflated Sharpe Ratio](https://www.pm-research.com/content/iijpormgmt/40/5/94)

## Write and operational boundary

This continuation changed the four named source files and status/audit
documentation; it wrote verification/research evidence, continuity notes and
normal build caches. The previous failed ambient Go toolchain-resolution event
is retained in Napoleon's scoped sanitized trace; a failed download attempt does
not prove no egress. It was not reproduced.

No application credentials, provider keys or funded wallet were read. No account
was created, paid resource used, application/database service started or
restarted, migration applied, transaction sent, deployment made or commit made.
Existing service/binary equivalence, real provider coverage, production latency,
full application recovery, realistic paper results and profitability remain
unchecked or unimplemented as stated above.
