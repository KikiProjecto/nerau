# Nerau Technical Completion Implementation Plan

> **For agentic workers:** implement only a separately assigned and authorized work package, task by task. Use the installed subagent-driven-development or executing-plans guidance after reading its actual instructions. This document is a specification and handoff, not permission to start implementation or validation. The user has paused both.

**Goal:** complete the remaining Solana application as a traceable observation, decision, paper, durable execution/recovery, and operator system, with each supported boundary proved independently before any separately authorized live operation.

**Architecture:** preserve the Go implementation and accepted refusal boundaries. Complete pure contracts and a minimum explicitly supported semantic graph first; build durable repository-backed approval/accounting and recovery next; then connect application assembly, persistent lifecycle, paper evidence and operations. A descriptor, component test, synthetic fill or source listing is never proof of production trust or whole-application readiness.

**Tech stack:** the checked `go.mod` declares Go 1.27, solana-go v1.25.0, pgx/v5 v5.11.0, go-redis/v9 v9.22.0, gorilla/websocket v1.5.3 and gotgbot/v2 v2.0.0-rc.36. These are repository pins, not claims about latest upstream versions. PostgreSQL, Redis, Linux paper-journal storage, Telegram and optional explanation-only Xingchi already exist. No new language, chain or dependency is selected here.

**Spec:** read `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, `docs/semantic-route-contract-20261127.md`, `docs/journal-integration-20261127.md`, `docs/admission-integration-contract-20261128.md`, `docs/wallet-study-protocol-20261127.md` and `docs/wallet-study-v1-profile-20261127.md` together with Kenny's updated `ROADMAP.md` and `docs/cli-agent-roadmap-handoff-20261129.md`. Buffey owns `docs/final-goal-and-operations-20261129.md`; TroyHunt owns `docs/security-completion-plan-20261129.md`. Those companion documents may still be in preparation when this file is read: absence is a handoff dependency, never permission to invent their decisions.

## Global constraints

- Documentation-only checkpoint, November 29, 2026, Asia/Jakarta. No implementation, build, formatter, test, controller, container, DB, provider, network, credential, installation or trading action was performed for this plan. Every future command below is **NOT RUN / NOT AUTHORIZED NOW**.
- Solana ingestion and execution only. Historical multi-chain ledger rows stay inactive/out of scope; they do not request an EVM implementation. GMGN is optional read-only enrichment; no runtime gmgn-cli or required GMGN key.
- Deterministic hard gates precede scoring. Missing required evidence rejects/HOLDs; missing optional evidence receives no points. `*Pct` model values are 0–100; adapter-specific fractional inputs require explicit conversion, not magnitude guessing. Metadata is hostile data, never instructions.
- The LLM may explain approved evidence; it cannot change gates, score weights, size, stop, exit or execution authority. Provider or advisor failure cannot become synthetic evidence.
- Preserve the current unconditional Jupiter V1 signing refusal. Do not enable signing to make a positive fixture pass. Supported synthetic proofs use explicit isolated adapters with deny-outbound and refusal-key constructors.
- Bundle acceptance is not a fill. Unknown delivery or accounting remains held across process changes. Pause stops new buys while independent risk/exit monitoring continues; it does not erase open obligations.
- Preserve every existing dirty/untracked file, frozen SQL checksum, V1 digest, fixture and evidence packet. Never reset, clean, stash away, bulk-format or rewrite somebody else's work. One owner per file; scope each future delta before editing.
- All three earlier validation cycle slots are consumed: cycle1=0, cycle2=4, cycle3=5 native commands, cumulative9. No fourth cycle, wrapper replay, cache-based replay or extension of that grant. Any distinct future validation requires its own explicit scope/approval where applicable.
- Live signing, funds, wallet qualification, provider access/spend, secrets, mutating DB work, migrations, production restart and deployment remain separate authority gates. A roadmap, queued handoff, local test or paper result grants none.
- After implementation, the entire changed tree and receipts return to Kenny, Buffey, Napoleon and TroyHunt for a new four-owner review. No automatic release or promise of complete coverage, absence of defects, winning trades or profit.

## Review focus

1. Future/repeated/out-of-order observations must not leak into an earlier decision or mutate duplicate history: WP02.
2. A crash after an uncertain dispatch or committed accounting response must never yield another send, sell, profit credit or cleared hold: WP07–WP10.
3. An apparently valid digest, private field or SQL marker must not self-authorize source trust, signer access or a DB principal: WP04–WP08 and Troy's plan.
4. A required field absent from an upstream response, SQL-normalized history or withheld body must remain UNKNOWN, even when zero is a valid representable measurement: WP03, WP05–WP07, WP11.
5. Cancellation/price outages/slow notifications must not return the app while children still use stores, starve other exits or manufacture a paper fill: WP01, WP09–WP12.

## 1. Evidence baseline and meaning of status

Use four separate claims: **implemented** (source exists), **bounded accepted** (exact source and receipts independently checked), **runtime unproven** (real process/DB/provider/target boundary has not passed), and **unsupported/refused** (intentionally no positive route). Do not collapse these into a completion percentage.

The planning baseline at `/home/kiki/OpenBot/Agents/agent-5f37c922-c6f0-456d-8e5a-692da12db1ff/artifacts/technical-completion-planning-20261129/baseline.json` records 151 source/module/SQL identities matching the accepted final cycle3 capture. It separately records documents because Kenny, Buffey and Troy own concurrent documentation changes. The repository is already extensively dirty. This plan does not claim those changes were all authored or fully reviewed here.

### Bounded accepted evidence to retain, not replay

- Final offline cycle3 engineering report: `/home/kiki/OpenBot/Agents/agent-5f37c922-c6f0-456d-8e5a-692da12db1ff/artifacts/f2bc-cycle3-final-engineering-acceptance-20261129/review.md`, SHA-256 `0e35008debcd0f3a8aa4c88ce0ae76a7f4b8922e881233b7a87618fc763ec2e4`; manifest `046a6b526f4e4c368cab8900d04051ff15b2b446353b5dc52f90e24869e0c5f5`.
- Its format-write, format-check, ordinary, race and vet phases all passed. Ordinary and race **each** had2,885 named RUN/PASS pairs plus one package PASS, zero fail/skip/missing/extra/repeat. These are selected events including subtests, not independent reliability trials or a fresh full-project suite.
- Eleven binding captures and candidate/history preservation were accepted in that packet. The five direct children joined on the normal path. Termination/reap exception handling and descendant cleanup faults were **not exercised**. Race elapsed271.523 seconds under that packet's approved600-second parent ceiling is not a performance objective or completion guarantee.
- Current refusal harness is connected pipeline coverage, and F1-A corrected basis tests/decoder work have their own accepted packets. Neither closes historical F1-B, arbitrary raw ingress, SQL runtime, positive persisted application or actual provider coverage.
- Old full-suite counts/coverage/DB skips remain dated historical evidence, not the result of this plan. Do not replace them with the cycle3 selected count.

### Current implementation map

| Boundary | Implemented source anchor | What it proves / still missing |
| --- | --- | --- |
| Assembly | `cmd/nerau/main.go:30–145` | Config, Redis, optional PG, sources, advisor, executor, Telegram and pipeline are assembled. Key-bearing builder can be constructed before absent journal recovery. First child error returns before an application-level sibling join. |
| Source ports | `internal/source/source.go:14–80` | Market/native-price/security/holder/virality/listener interfaces and explicit mock/live selection exist. Actual required source completeness is unproven; no fallback to fake measurements is allowed. |
| Detection | `internal/source/listener.go:58–139`; `internal/store/store.go:59–88` | Solana WS parsing/resolution and Redis dedupe/confluence exist. Arrival-time heuristic, reconnect gaps, persistent cursor, fork/event-time rules and causal as-of queries remain incomplete. |
| Decision | `internal/engine/engine.go:71–103,131–227,232–325` | Four pillars run concurrently; required gate failures precede scoring and advisor. Engine now uses `hotState` at28–31; the old concrete-Redis coupling finding is superseded for this boundary. |
| Admission | `internal/pipeline/pipeline.go:282–361`; `admission.go:24–77` | Serialized rechecks include pause/settings/cancel/age/market/native quote. They are not fresh complete pillar reanalysis or durable atomic portfolio admission. |
| Synthetic pipeline | `internal/pipeline/harness_test.go:18–101` | Actual Run→consume→handle→engine refusal path, four detections including duplicate, one rejected cache, zero approved/trade/effect counts and joined pipeline children. It injects in-memory positions and nil PG/ledger/settings/balances; no positive durable app proof. |
| Live executor | `internal/exec/solana.go:268–288`; `exec.go:32–65` | Builder validates limited message structure then refuses Jupiter V1. UnimplementedBuilder is explicit refusal. Positive signing remains unsupported. |
| Staged execution | `internal/exec/journal_stage.go:39–74,117–130`; `admission_stage.go:19` | Private journal sequencing/owner/fence interfaces and unavailable validator exist, exercised with fakes. No production semantic validator or assembled production journalStage route is established. |
| Confirmation | `internal/exec/verify.go:35–100` | Legacy confirmed transaction/delta checks exist. They do not implement the full finalized V2 message/CPI/fee/rent/component contract. |
| Persistence | `internal/store/orders.go:187,434,671,1017`; `store.go:129–171`; `admission.go:327` | Journal ownership/generation, fence, transactional outcome/replay and paged recovery exist. Explicit migrations are not production cutover or actual principal proof. |
| Legacy accounting | `internal/pipeline/pipeline.go:374–403`; `positions.go:308–358` | Trade/position writes remain separate; unknown/accounting/already-sold guards are process-local. Production recovery does not reload those private latches. |
| Reconciliation | `internal/pipeline/reconcile.go:33–72` | Balance/position adjustment can close zero holdings without inventing sell/PnL. It is not journal unknown-outcome recovery or history adjudication. |
| Exits | `internal/pipeline/positions.go:228–360` | Independent monitor/risk/escape decisions exist. Real ticker/clock, serial stalls and price-unavailable simulation fills still need explicit handling. |
| Operator | `internal/telegram/bot.go:165–230,505–609` | Read-only research/auth checks and field-specific atomic settings callbacks exist. DB runtime schedules, app lifecycle and operator metric semantics remain separate. |
| Observation/paper | `internal/source/observation.go:24–56`; `cmd/nerau-paper/main_linux.go:105–180`; `internal/paperjournal/` | Bounded V2 capture/credential-refusal code and Linux isolated journal exist. Successful permitted actual facts and realistic causal paper outcome acceptance are not established by source presence. |
| Study | `internal/walletstudy/study.go:20–137,448–476,626`; `cmd/nerau/wallet_study.go` | Strict normalized evidence/FIFO/exact arithmetic screening exists. No complete qualified real wallet corpus or future profitability follows. |

The current keyless adapters leave explicit sellability/tax, linkage/insider and independent-mention inputs unavailable (`source/security.go:75–77`, `holders.go:127–130`, `virality.go:9–19`). A selected public-source candidate can correctly remain rejected/HOLD. That is safe behavior but insufficient positive prototype acceptance.

## 2. Full mechanism and stage contracts

### 2.1 Required end-to-end state trace

```mermaid
flowchart TD
  A[Permitted observations and canonical detection identity] --> B[Causal dedupe and independent wallet evidence]
  B --> C[Required availability and deterministic hard gates]
  C --> D[Deterministic score and optional explanation]
  D --> E[Fresh admission and durable risk reservation]
  E --> F[Accepted source and exact account/program resolution]
  F --> G[Exact-message simulation and immutable approval]
  G --> H[Durable preparation and committed may-have-sent fence]
  H --> I[At most one permitted dispatch attempt]
  I --> J[Bound finalized observation or explicit uncertainty]
  J --> K[Atomic cashflow position reserve accounting]
  K --> L[Independent monitored exit using same durable protocol]
  L --> J
  M[Startup recovery and version ownership barrier] --> E
  J --> N[Unknown or conflict HOLD]
  N --> M
  O[Separate observation-only and isolated paper ledgers] --> P[Causal costed replay and research reports]
```

Every arrow needs a source-backed positive trace, a refusal before the next effect, and a fault/cancellation oracle. Do not substitute a union of component pass totals for a connected trace. No live arrow is enabled by drawing this graph.

### 2.2 Observation and decision invariants

- Freeze a detection identity including chain/network, signature, event/instruction discriminator, wallet/mint and source provenance. A multi-swap transaction must not be incorrectly deduped solely by one signature; conversely alternate delivery of the same event must be inert. Exact identity is a contract-owner decision before WP02 code.
- Separate event slot/time, source observation time, arrival time and local monotonic duration. Timestamp unknown is not arrival-time substitution. Preserve reorg/gap/backfill flags and completeness denominator. Decide fork commitment and reconnect/catch-up boundaries before claiming causal history.
- `Redis.RecordBuy` currently performs ZAdd even when SetNX says duplicate; `KOLCount` ends at `+inf` rather than the supplied as-of endpoint (`store.go:62–88`). Fix under a frozen live-versus-replay model; a destructive rolling set cannot answer arbitrary earlier queries after future events overwrite it.
- Current hard gates: KOL minimum; valid/fresh positive-price market, age, liquidity and5m volume; mint/freeze revoked, not honeypot, measured taxes, LP lock and dev holdings; linked cluster/top10/insider caps; independent mention minimum. See `engine.go:249–325` and actual `config.Limits` at `config.go:102–119`; do not invent new defaults here.
- Current four score weights are KOL30, volume20, bubbles30, virality20 (`engine.go:232–246`). Missing previous-volume observation gives no volume points. Paid boost may affect an otherwise gated score; it cannot replace the actual independent-mentions hard gate. The playbook's “Mentions15m or DexPaid” wording needs owner reconciliation without weakening current behavior.
- Playbook-only requirements include creator/dev history/rug ratio, bundler/sniper/fresh-wallet and independent wallet qualification,15m/5m/1m timing, original narrative catalyst, risk-derived sizing and three-loss stop. The skill itself labels missing fields as targets at 93–97. WP03 must either implement the whole model→mock→adapter→gate→test chain under an accepted profile or mark that capability unsupported; it cannot silently claim those checks exist.
- Advisor input is a copy of approved numeric/boolean facts (`ai/advisor.go:27–39`). Requests are tool-free; action/tool/malformed output is rejected (`ai/xingchi.go:63–69,95–143`). Advisor unavailability retains the deterministic result; disablement makes zero advisor calls.

### 2.3 Durable execution, accounting and recovery invariants

- Accepted immutable registries, resolved references, runtime/ABI/source identities and a narrow supported instruction graph precede approval. Hash equality authenticates bytes, not permission or truth. Unknown policy/version/loader/token-extension/lookup/multihop/CPI behavior refuses explicitly.
- Resolution, simulation, approval, preparation, send and finalized evidence bind the **same exact message**, account set, network/genesis, wallet/operator/order, route/policy digests, slot/freshness and limits. An opaque digest must resolve to validated payload bytes. A fake `simulationSucceeded=true` flag is insufficient.
- Persist approval before a key-bearing stage, preparation before a committed may-have-sent fence, then permit only the exact newly fenced attempt. Loaded PREPARED/FENCED/UNKNOWN/replayed state is not new send authority. Cancellation or owner replacement revokes ongoing ownership before the replacement proceeds.
- Durable intent→preparation→fence→evidence→ACCOUNTED state already has V1 machinery. The V2 approval CAS, same-state sidecars and coherent schema dispatch remain planned (`semantic-route-contract:533–575,710–780`). Do not graft a new success flag onto V1.
- Finalized verification checks signature/message/network/slot/error, decoded instruction/CPI closure, pre/post account and token coverage, fees, tips, rent lock/release and all known flow components. Provider timeout, missing metadata, conflicting evidence or unproven absence stays UNKNOWN/review, never a fabricated failure or fill.
- Native base-unit integers/exact decimals remain canonical. V2 economic basis excludes recoverable rent capital; rent assets are separately owned generations. F1-A's bounded correction does not retrospectively establish historical basis (F1-B). Partial sells allocate basis and fees exactly; failed landed attempts retain measured fees; missing USD remains unknown.
- Unknown execution time is not retrieval/restart time. Follow `semantic-route-contract:700–708`: known-time PnL plus all negative time-unknown PnL and no positive time-unknown risk credit; separate reporting bucket and append-only validated attribution.
- Startup resolves owner/version, all recovery pages, signature/reservation/position/rent obligations and legacy holds before new admissions or key-bearing construction. `RecoveryInventory` is revalidated inventory, not a consistent snapshot or trading permission. No empty position result clears unresolved orders or rent inventory.
- Exit requests bind the exact position generation and remaining quantity. Unknown sell outcome suppresses repeat sell/new buy but keeps other supported exits monitored. A restarted instance must recover that suppression from persisted state; a fresh map initialized empty is not recovery.

### 2.4 Paper and operational invariants

Keep three products separate: observation-only HOLD; isolated synthetic math/lifecycle demonstration; realistic point-in-time paper execution. Successful observation never creates a paper fill. A realistic paper order can remain pending, unfilled, expired, rejected or unknown. Use delay and attainable size/depth, sellability, adverse selection, slippage, fees, priority fee/tip, tax and rent/refund accounting; unknown measurements cannot become free execution.

Pause/resume, stale evidence, daily loss/exposure/open-position limits and audit status must remain deterministic and authorized. Notifications are not accounting commits. Bound their duration or queue separately so one slow delivery does not starve later monitored positions. Instrument milestones without including secrets, raw credentials or replayable funded transaction payloads.

## 3. Gate ledger: current disposition, dependency and closure

The immutable original 205-row ledger is retained at `/home/kiki/OpenBot/Agents/agent-5f37c922-c6f0-456d-8e5a-692da12db1ff/artifacts/f2bc-cycle3-final-engineering-acceptance-20261129/controls/original 205-ledger.json`, SHA-256 `5cdebcd6a43f4b29d102d9beabc2f35b36f88bc65049b27fb42e86deb2a2017a`. The additive G-overlay `controls/cycle2-cycle3-ledger-update.json` has SHA-256 `1d4556531c9827a89d7940cf765a39043fe22947a97842867d8ee40d71152469`; its G01 text predates final cycle3, so retain it as history and use the checked final packet for the narrower current G01 disposition. Appendix A maps **all 205 original keys/statuses** without changing those historical verdicts. Current source presence and later narrow acceptances are separate overlays.

| Gate | Current evidence / unresolved boundary | Required next input and owner | Work packages |
| --- | --- | --- | --- |
| G01 | Five-phase selected offline packet accepted; no remaining cycle grant. No full-project/live inference. | Preserve exact source/log/index/review receipts; any later changed scope gets new verification. Buffey implements, Napoleon engineering, Troy security, Kenny joins. | WP00; regression obligations across packages |
| G02 | Historical lineage/basis dataset incomplete; F1-B remains open. | Authorized immutable export inventory/cutoff/population, identities and fee/rent lineage; Kenny/data owner, Troy interpretation, Buffey containment. Unknown records remain held. | WP06–WP08, WP11 |
| G03 |16 of29 named descriptors have source structs; no whole semantic graph accepted. SimulationCoverageV2 is the retained first semantic paper dependency. | Kenny freezes coverage empty/multiplicity semantics and exact scope; Buffey implements literal-first; Napoleon/Troy accept. | WP04 |
| G04 | Accepted-source/runtime/ABI/route resolution, simulation and graph closure incomplete. | Frozen supported profile, accepted identities/source pins, concrete closure/coverage inputs; Kenny/contract owner, Buffey/Troy. | WP04–WP05 |
| G05 | F1-A accepted narrowly; complete finalized fee/rent/reserve/time accounting absent. | Exact components/reserve/evidence contracts and allowed slice; Kenny, Buffey, Troy. | WP05–WP08 |
| G06 | Reviewed source inventory only; documentation corrections and actual writer/principal/provenance/exclusion proof open. | Corrected additive inventory plus exact admitted target/actors/codec/ACL/cutover evidence; Buffey maps, Kenny/target owner, Troy accepts security. | WP06–WP08 |
| G07 | Actual isolated DB/process/server restart and restore unaccepted. Existing fixtures stay separately gated/unrun. | Exact disposable target, roles/schema/checksums/session/fault/cleanup and restart/restore authorization; Kenny/target owner, Buffey execution, Napoleon fixture engineering/Troy. | WP07–WP10 |
| G08 | Refusal harness accepted; connected positive persisted application/cancellation/recovery unproved. | Source-owned application ports and accepted durable contract; Buffey implements, Napoleon/Troy review, Kenny joins. | WP01, WP09–WP10 |
| G09 | Causal corpus/costed replay and realistic paper evidence absent. | Event/arrival/gap/cost/retention/holdout contract and lawful dataset; Kenny/data owner, Buffey domain, Napoleon/Troy. | WP02–WP03, WP11 |
| G10 | Local synthetic measurements do not establish production capacity or economic feasibility. | Agreed workload and numerical latency/availability/staleness targets; Kenny/workload owner, Buffey. Do not choose targets from a passing run. | WP12 |
| G11 | Authenticated capture code exists; no successful eligible actual-source acceptance follows. Prior403/refusal and prior grants are consumed. | Eligible project/free allowance/no-spend/access attestation, secure provision and a NEW exact profile/binary/input/attempt grant; Kenny/account owner, Buffey capture. | WP03, WP11 |
| G12 | Foreign-UID, whole-Darwin and physical-power-loss limits remain explicit. | Target/platform applicability and separately approved proof or documented exclusion; Kenny/original scope owner. Linux software-fault proof is not hardware durability. | WP07, WP13 |
| G13 | Existing local observer/workflow evidence retained; no new loop requested. Repository CI delivery remains distinct. | Owner-approved actual workflow revision if required; Kenny/Buffey. No private automation API bypass. | WP12–WP13 |
| G14 | Full source/binary/input/operator/recovery/evidence join absent. | All applicable original oracles and final four-owner disposition; Buffey operations, Napoleon engineering, Troy security, Kenny integration. | WP14 |

### G06 corrections and engineering prerequisites

The latest security review is `/home/kiki/OpenBot/Agents/agent-47f4a69e-3264-4d0e-92b2-95062ef947b9/artifacts/g06-inventory-security-review-20261129/review.md:7–45`. It accepts bounded source-locator facts and requests **three documentation corrections**, not production G06 closure:

1. **G06-DOC-1:** distinguish a selected controlled typed-only producer boundary from a selected raw/import/original-byte claim. The former needs actual admitted producer/principal/ACL/bypass-exclusion provenance but does not inherently require retaining every upstream raw payload. The latter needs authorized bytes before first normalization. Historical missing originals remain UNKNOWN/F1-B/hold; never reconstruct duplicate spellings or original length from JSONB.
2. **G06-DOC-2:** W7 includes autonomous `positions.go:308–348`→`SaveTrade`, alongside pipeline callers. This adds a missing caller, not a ninth writer sink.
3. **G06-DOC-3:** D2 means JSON payload bytes; D3 means the actual selected encoded JSONB parameter representation. Non-null text carries JSON; the pinned binary codec adds version byte1. SQL NULL/no payload is separate. D3 is not a whole PostgreSQL packet. The selected runtime codec/protocol is unobserved.

Then freeze a process/job→dispatcher→principal→relation/column/operation matrix; target/database/schema/search_path; object/function/trigger/migration identities; owner/ACL/DDL/disable/replace privileges; external/import/maintenance actors or justified exclusions; source/binary/profile/codec/session/transaction/revision linkage. Advisory locks, private Go fields, `set_config('nerau.order_writer',...)` and SQL JSONB guards are not authenticated privilege enforcement or proof of original-byte provenance. Troy owns the security acceptance; this plan schedules its engineering dependencies without repeating that audit.

## 4. Dependency order and bounded implementation work

```mermaid
flowchart LR
  W00[WP00 baseline and contract decisions] --> W01[WP01 assembly lifecycle]
  W00 --> W02[WP02 causal events]
  W00 --> W04[WP04 pure V2 records]
  W02 --> W03[WP03 source and strategy fields]
  W04 --> W05[WP05 semantic resolution simulation evidence]
  W00 --> W06[WP06 history and writer provenance]
  W04 --> W07[WP07 versioned storage]
  W06 --> W07
  W05 --> W08[WP08 durable stage]
  W07 --> W08
  W01 --> W09[WP09 coherent app cutover]
  W03 --> W09
  W08 --> W09
  W09 --> W10[WP10 persistent app faults]
  W03 --> W11[WP11 actual observation and costed paper]
  W02 --> W11
  W07 --> W11
  W10 --> W12[WP12 workload and operator metrics]
  W11 --> W12
  W12 --> W13[WP13 CI packaging deployment]
  W13 --> W14[WP14 review and release]
```

Parallel preparation is allowed only with non-overlapping files/owners. Pure record decisions, causal event design, app lifecycle and authorized history/principal documentation can progress independently after the pause is lifted; production wiring cannot leapfrog their required evidence. Actual provider observation is not needed to build synthetic literal tests, and synthetic success does not qualify a provider.

For each package: (1) freeze scope/interfaces and independent expected literals, (2) add the named positive/negative/fault test, (3) under new authorization capture red evidence, (4) implement the minimum, (5) run the approved exact selectors with raw receipts and no skipped acceptance boundary, (6) freeze/read back diff/source/test/evidence, (7) obtain package-owner review before dependent work. Checkbox completion means actual evidence, never this document's presence. Proposed files and tests below are **not existing symbols** unless explicitly marked existing. Proposed API contracts needing G03 decisions are not final signatures.

### WP00 — Establish the external CLI execution contract

**Files:** read `AGENTS.md`, all four specialist/index documents and immutable ledgers; create only the next owner-approved evidence directory. Kenny owns any future ROADMAP/AGENTS changes.

**Consumes:** current dirty-tree manifest, source/test/SQL/document identities, original 205-row ledger, G01 receipts and exhausted grant record. **Produces:** exact path ownership, supported Solana profile, input/classification/expected-effect map and a fresh validation authority manifest; no runtime permission implied.

- [ ] Record tracked diff and all relevant untracked paths, source hashes, migration checksums, fixture and external-input digests. Read secrets only through separately authorized secure facilities; never inventory `.env` values.
- [ ] Reconcile preexisting owners and preserve their files. Obtain the decisions in section7 before a dependent implementation. Pin the reviewed parent/diff and record what is excluded.
- [ ] Select one coherent next slice, normally G03 coverage plus independently literal tests. Do not reopen completed Helius source research, refusal harness, F1-A or cycle3 tasks without a new concrete regression.
- [ ] Return source/doc status separately from target/runtime acceptance. Gate: no new effect on a missing input or scope.

### WP01 — Application ownership, cancellation and testable assembly

**Proposed scope:** modify `cmd/nerau/main.go`; create `cmd/nerau/app.go` and `cmd/nerau/app_test.go` only after reassignment. Keep existing CLI routes/read-only behavior. Additional adapter files need an explicit scope update.

**Consumes:** existing `Pipeline.Run`, Telegram controller and store close contracts. **Produces:** a small consumer-owned application runner accepting already constructed run/close dependencies; production assembly calls the same runner, avoiding a test-only parallel application. Exact interface names are chosen/frozen in this slice; no exported framework is required.

- [ ] Proposed `TestAppFirstFailureCancelsAndJoinsSiblings`: inject a first failure, hold a sibling behind a channel, assert application return and store close remain blocked until sibling release; retain the original failure.
- [ ] Proposed `TestAppCancellationJoinsControllerAndPipeline`: cancellation reaches both, joins exactly once, then resources close; normal controller exit also cancels sibling without a leak/deadlock.
- [ ] Make outbound transports, source/listener assembly and forbidden wallet/provider/notifier constructors observable in a socketless assembly fixture; no actual Redis/PG/client/key construction in refusal/synthetic paths. Actual production wiring must be covered separately from same-package field overrides.
- [ ] Preserve existing pipeline join tests and the current refusal harness. `p.now` is not a global virtual clock: `positions.go:229,251`, `pipeline.go:314`, `reconcile.go:55` and accounting quote validation have direct time uses. Use barrier-based finite tests now; add one scoped clock/tick port only if the later deterministic workload needs it. Never assert deterministic wall-clock control from `p.now` alone.

**Acceptance:** zero unexpected constructors/effects on rejected startup; exactly once cancellation/close; no app return while an owned child can still use a resource. Main's present early-return loop is not accepted merely because Pipeline.Run joins its own children.

### WP02 — Causal detection, dedupe and replayable confluence

**Proposed scope:** `internal/model/model.go` event contract, `internal/source/listener.go` plus its existing tests, `internal/store/store.go` plus a new `internal/store/detection_test.go`; split model, listener and store sub-slices so each has one owner and at most a few files. Preserve aggregation/closed-account/overflow fixes and cooldown tests.

**Consumes:** frozen event identity, commitment/fork/gap and timestamp policy. **Produces:** distinct measured event/arrival provenance and as-of confluence behavior shared by runtime/replay; Redis remains a hot-state implementation, not the authoritative historical corpus.

- [ ] Proposed `TestRecordBuyDuplicateIsStateNeutral` and `TestConfluenceAsOfExcludesFuture`: same event twice changes neither history nor KOL count; counts include only the closed accepted time window; out-of-order future events never affect earlier decisions.
- [ ] Proposed `TestListenerMultiSwapIdentityAndGapHold`: exact wallet/mint/event identities for a multi-event signature; malformed/overflow/decimals conflicts refuse; reconnect gap is persisted/visible and blocks completeness claims until authorized recovery.
- [ ] Implement atomic dedupe/update in the actual Redis adapter only after deciding event identity and duplicate conflict behavior. Memory fake equivalence is necessary but not Redis transaction proof; actual Redis tests have their own authorized target.
- [ ] Canonical replay must use a retained event sequence and event clock. Define ordering/tie-breaking, duplicates, late arrivals, missing slots and fork invalidation; deterministic mock randomness cannot be the expected oracle.

**Acceptance:** independent literal sequence yields an identical decision trace on replay; duplicate is inert, future and revised data cannot leak backward; a gap makes the affected denominator unknown, not zero opportunities.

### WP03 — Required data, strategy semantics and safe scoring

**Proposed scopes, separately reviewed:** source/model/mock/gate/test vertical slices in `internal/model/model.go`, `internal/source/{market,security,holders,virality,mock}.go`, `internal/engine/{engine,diagnostics}.go`, matching test files and `internal/config/config.go` only for an approved field/cap. New creator/wallet/timing/narrative source modules require an explicit path/contract freeze first.

**Consumes:** G11 legal/free-access/retention decision, G02 point-in-time dataset, WP02 event policy and the exact playbook capability selection. **Produces:** per-field source/unit/time/availability/provenance/coverage contract; current required unavailable fields still reject until actually measurable.

- [ ] For each missing field, document upstream meaning, units, population/sample, independent wallets/clusters, source observation time, raw-versus-derived semantics and explicit unavailable state. Prohibit substitutes such as selected-pool liquidity for global liquidity, FDV for market cap, paid boost for independent demand, or partial top accounts for linked clusters.
- [ ] Add a literal present-zero test and a missing/null/malformed/conflicting/stale/future test. Proposed `TestRequiredFieldMissingNeverPasses`, `TestFractionalAdapterUnitsAreExplicit`, `TestQualifiedWalletsRequireIndependentResolvedSample` cover full vertical paths, not adapter-only fields.
- [ ] Creator/dev formula, distribution/sniper/bundler/fresh-wallet caps, qualified wallet scoring, narrative and15m/5m/1m timing require the profile owner to freeze exact data/threshold/availability semantics. Existing skill thresholds/formulas are requirements to reconcile, not permission to invent upstream facts. Insufficient sample/confidence remains unsupported/HOLD.
- [ ] Preserve four base score weights and no-points optional behavior. Any bounded quality modifier or risk-equity sizing/three-loss pause must have explicit owner adoption, deterministic boundary tests and operator explanation; no silent strategy changes.
- [ ] Recheck fresh security/tax/holder/price evidence at the admission boundary under an accepted freshness policy; current market/settings rechecks alone are not complete reanalysis. A tightened setting/pause during wait or source outage blocks new buy without stopping existing exits.
- [ ] Keep explanation-only AI tests existing (`analysis_test.go:68,84,120,130`, `ai/xingchi_test.go`). Proposed `TestAdvisoryCannotAlterExecutionDecision` mutates/corrupts output and verifies equal gate/score/size/exit effects and no fallback/tool execution.

**Acceptance:** every claimed gate has model, synthetic fixture, actual adapter mapping, consumer and negative test; scoring never rescues missing safety data. Real field availability is a G11 acceptance, not an offline claim.

### WP04 — Complete pure V2 record graph, starting at SimulationCoverageV2

**Existing components:** table in section5. **Proposed first slice:** create `internal/model/simulation_coverage.go` and `_test.go`; add only a scoped contract clarification after Kenny's decision. Do not rewrite the accepted generic codec or account-state implementation merely to add a record.

**Consumes:** exact `semantic-route-contract:246–275` domains/field order and G03 freeze. **Produces:** a typed descriptor with the established `Validate`, `CanonicalJSON`, `Digest`, strict parser and atomic `UnmarshalJSON` pattern; independently literal payload/digest fixtures before production consumer use. These proposed method conventions follow current models, not a present implemented coverage API.

- [ ] Freeze requested/returned ordering, empty set, optional account versus required account, duplicates/multiplicity and complete-coverage truth. Require the exact fields `RequestedAccountKeys`, `ReturnedAccountKeys`, `AllRequiredAccountsPresent`, `InnerTracePresent`, `UnitsConsumedPresent`; false/missing required flags do not become success.
- [ ] Proposed `TestSimulationCoverageV2LiteralAndPresence` and `TestSimulationCoverageV2MalformedUnsupportedAtomic`: literals and digest expected independently; missing/null/duplicate/unknown/case-alias/trailing tokens/order/resource bounds fail without mutating receiver; valid zero and empty permitted cases follow the signed-off semantics, not test-author guesses.
- [ ] Then separate record pairs for ProgramManifest/RoutePolicy, SemanticIntent/Resolution, RuntimeIdentity/InterfaceManifest/QuoteEvidence, ProgramTrace/NativeFlowFacts, SemanticApproval/FinalizedEvidence/FinalizedRequestPolicy. Freeze dependent nested records and integer/enum/option lexical rules before each pair. Never force all 13 missing descriptors into one unreviewable change.
- [ ] Preserve every V1 golden/domain and existing descriptor literal. Check reference acyclicity, availability and digest binding in consumers; a record parser alone does not resolve/authenticate references.

**Acceptance:** no absent descriptor is listed implemented until its literal, malformed, presence and bound tests exist and pass under new scope. Complete-profile acceptance still requires all applicable78 effects, not 29 struct declarations.

### WP05 — Immutable trust, message resolution, simulation and finalized evidence

**Proposed staged files:** `internal/exec/semantic_policy.go`, `semantic_decode.go`, `semantic_simulation.go`, then `semantic_outcome.go` and matching tests, plus scoped immutable fixtures under `internal/exec/testdata/semantic_v2/`. Exact file ownership split before work. Existing `verify.go`, `solana.go` and journal-stage sources stay frozen until separately reassigned.

**Consumes:** WP04, explicit active source/manifest acceptance and a narrow supported one-hop synthetic profile. **Produces:** an unavailable-by-default validator/evidence adapter bound to exact message and all resolved records; no positive production constructor in the first slice.

- [ ] Policy: proposed `TestSemanticPolicyInactiveRootRefuses`; caller-created hash-matching records, revoked/stale/mismatched roots, conflicting revision/network/runtime pins and missing reference bodies cannot activate themselves.
- [ ] Decode: proposed `TestSemanticOneHopExactGraph`; include pinned loader/executable/runtime/ABI and authority/account signer/writable/owner/mint/decimal roles; reject unsupported version0 contents, ALT, multihop, extra instruction/CPI, ambiguous decode, hidden transfer, fee recipient, authority/delegate or Token-2022 extension outside the supported profile. No blanket claim that an entire external program is trusted.
- [ ] Simulation: proposed `TestSimulationBindsExactMessageAndCoverage`; changed message/blockhash/accounts/policy between simulation and preparation refuses; missing inner trace/units/returned account or conflicting context refuses. Set hard resource ceilings only from an approved profile and actual fixture corpus, not a sample's size rounded to a universal limit.
- [ ] Finalized outcome: proposed `TestFinalizedEvidenceRequiresMeasuredFlowClosure`; verify exact signature/message/slot/genesis/finality/error and complete decoded flows. Negative examples: co-occurring balance changes, omitted closed account, extra mint movement, wrong fee/rent recipient, conflicting source results or unavailable metadata. They must never be “verified” from net wallet direction alone.
- [ ] Prove the intended boundary is reached for each positive/negative fixture; upstream unconditional refusal is not coverage of downstream checks. Keep key/sender/provider constructors forbidden in all pure semantic tests.

**Acceptance:** exact applicable P/W/I/S/E cases from the original ledger preserve expected A/R/review effects; no approval/sign/fence/send on unsupported/unknown evidence. Default runtime remains refusal until WP07–WP10 and separate authority.

### WP06 — Historical basis and pre-JSONB producer boundary

**Proposed engineering scope:** additive corrected G06 inventory documentation first, owned by Buffey; later scoped `internal/store/journal_decode.go`, `orders.go` and associated recovery tests only if the admitted boundary requires a concrete correction. No blanket SQL rewrite or historical decode widening.

**Consumes:** G02 named immutable export/lineage decision, the three G06 documentation corrections and Troy's target/principal acceptance requirements. **Produces:** an exact supported legacy writer profile and claim-specific original/normalized domains, held historical ambiguity and bypass exclusions.

- [ ] Prove direct apply and recovery decode use the same supported shape/presence/resource contract; retain cycle3's bounded decoder behavior without claiming arbitrary SQL/provider raw ingestion.
- [ ] Proposed `TestPreJSONBSelectedBoundaryRejectsDuplicateOrigin` applies only to a selected raw ingress with pre-normalization originals; proposed `TestTypedWriterBoundaryExcludesAlternatePrincipal` needs separately authorized actual principal evidence. Neither can pass using only normalized JSONB or business-order marker strings.
- [ ] Prove historical missing fee/rent/entry identity/basis remains an explicit legacy exit/reconciliation blocker; do not infer rent-free history from a synthetic record. Preserve monitoring and known conservative loss exposure. Any historical repair is a separately approved adjudication, not defaulting fields.
- [ ] Retain immutable old inputs and evidence references for all rows. Failed/unavailable inventory is a real open gate; source-private APIs alone do not exclude maintenance/import writers.

**Acceptance:** selected claim is bounded, producer/dispatcher/target/ACL provenance is actually supplied and independently accepted; otherwise keep G06 open and dependent live cutover disabled.

### WP07 — Versioned persistent schema and transactional V2 accounting

**Proposed scopes:** new `internal/store/orders_semantics.go` and tests, an explicitly allocated new migration, targeted `store.go`, `orders.go` and `admission.go` changes, plus SQL fixtures. Separate migration/codec, transactional APIs and recovery sub-slices. **Do not create the stale proposed `0002_semantic_approval.sql`: `0002_buy_admission.sql` already exists.** Freeze the next available ordinal/component version and checksum with the owner first. Never modify0001 or0002 to retrofit semantics.

**Consumes:** WP04–WP06, exact lock/version/capability/cutover and target grant. **Produces:** the contract's V2 intent/approval/readback/preparation/fence/evidence/apply/recovery operations, with one existing signature/reservation/owner namespace and explicit V1/unknown-version handling. Exact Go signatures/sidecar schema require an owner-frozen API proposal before coding; the contract names are design targets, not current methods.

- [ ] Separate schema lifecycle from ordinary target access. Current `NewPostgres` runs base-schema SQL during construction (`internal/store/store.go:244–258`); it is not a read-only connection probe, while `MigrateOrderJournal` and `MigrateBuyAdmission` are explicit separate operations. Future least-privilege assembly must use the accepted installed schema/capability protocol without silently requiring DDL privileges or migration execution. Test unknown schema and insufficient-role startup refusal before external constructors.
- [ ] Implement `CreateIntentV2`, `RecordApprovalV2`, `LoadApprovedV2`, `PrepareV2`, `FenceBeforeSendV2`, `RecordEvidenceV2`, `ApplyOutcomeV2` as proposed contract operations, not permissive wrappers over V1. Persist same-state approval CAS and two-way sidecar references; a replay returns existing committed state and grants no new permission.
- [ ] Keep advisory owner namespace `nerau/order-owner/v1/`, wallet generations and cross-version signature uniqueness. Use the common owner→wallet→sorted mints→orders→reservation→position→reserve assets→signature lock order (`semantic-route-contract:712–754`). Every mutation rechecks ownership/schema capability inside its transaction.
- [ ] Atomically commit accounting components, trade, position generation/quantity, reservation and rent-asset inventory with exact CAS/replay checks. SQL constraints and APIs must agree on V2 economic basis; unknown USD/time remains explicit. One marker/session setting cannot replace restricted principal enforcement.
- [ ] Proposed `TestSemanticMigrationPopulatedV1V2UnknownRollback`, `TestSemanticAccountingCommitUnknownIsReplayOnly`, `TestReserveGenerationLockReleaseConservation`: corrupted checksum/sidecar/orphan/unknown version, cross-version signature collision, old writer, lock loss/deadlock/serialization/commit-response loss and replay never produce partial credit or another trade.
- [ ] Design rollback as fail-closed compatibility, not blindly installing an old writer over V2 history. Exclude old key-bearing processes before activation; a later DB write rejection cannot undo an already sent transaction.

**Actual DB fixture gate:** freeze host/server/database/schema/role/ownership/search_path/migration hashes, connection/session/cleanup boundaries and test-only namespace; distinguish actual from simulated/ordinary skips. Existing14  settings and12  admission schedules stay preserved and unrun until authorized. Server restart and backup/restore require distinct target/fault approval; no production DSN guessing, provisioning or connection now.

**Acceptance:** actual disposable DB roundtrip, concurrency, atomic rollback/replay, writer exclusion and version dispatch; never promote a skipped helper or fake repository to persistence proof.

### WP08 — Repository-backed staged execution and startup recovery barrier

**Proposed scope:** explicitly reassign `internal/exec/journal_stage.go`, `admission_stage.go` and tests after WP07; expose only the minimum application-owned adapter needed for a coherent cutover, not a public bypass API.

**Consumes:** accepted semantic validator/evidence APIs and V2 repository contract. **Produces:** recovery-first, durable approval→preparation→fence→single-attempt→evidence→apply lifecycle for both sides; unknown states are sticky and independently observable.

- [ ] Preserve existing fake-stage tests `TestJournalStageAccountsOnceWithoutPersistingPayload`, `TestJournalStageCancellationAndOwnerLoss`, `TestJournalStageCommitAcknowledgementLossNeverResends`, `TestJournalStageReplayCannotClearCommittedUncertainty`; distinguish fake proof from actual repository behavior.
- [ ] Proposed `TestRepositoryStageLostFenceResponseNeverSends`, `TestRepositoryStagePreparedReplayNeverSigns`, `TestRecoveryAllPagesBeforeAdmission`: crash/cancel/owner loss at every transaction and effect boundary; lost response after commit must not re-authorize sign/send/apply. Unsupported or conflicting durable states enter review/HOLD.
- [ ] Load all relevant order, reservation, signature, position and reserve generations under the accepted inventory protocol; revalidate each mutation. Preserve F1-B legacy blockers. Require successful current-process recovery before writable operation; a saved “recovered=true” flag cannot skip it.
- [ ] Never persist replayable signed transaction bodies or keys. Persist only the allowed signature/message digest/semantic facts/reference structure. Test copies/caller mutations cannot alter a recorded approval.

**Acceptance:** exactly one fresh claim reaches the fake sender in a connected repository test; fresh instance B restores uncertainty and cannot automatically sign/resend/sell/clear holds. Known finalized evidence may replay accounting exactly once without a new send.

### WP09 — Coherent buy/sell application cutover and exit policy

**Proposed scope:** `internal/pipeline/{pipeline,accounting,positions,reconcile,admission}.go`, matching focused tests and `cmd/nerau/main.go`, split into reviewed adapter/startup and buy/sell/accounting sub-slices with one integration owner. Preserve trading refusal until whole cutover/review/authority.

**Consumes:** WP01, WP03, WP07–WP08 and approved exit/freshness/risk policy. **Produces:** durable admission and one accounting path for entry/exit/recovery; no mixture of V2 state with legacy `SaveTrade`/`OpenPosition` or `ClosePosition` mutations.

- [ ] Open/recover/version-check/establish owner before key-bearing builder construction or new-buy admission. On partial inventory/owner loss, stop admission while retaining the supported observation/exit mode defined by the owner; never create keys just to inspect state.
- [ ] Persist the semantics currently protected only by `unresolved`, `soldPositions`, `buyAccountingFailed` and unsaved-PnL guards (`pipeline.go:84–98,296–301`, `positions.go:311–350`). Do not clear a filled-but-unaccounted holding by restarting. A test-only durable fake is not production startup wiring.
- [ ] Recheck settings revision, pause, risk reservation, duplicate position, all required freshness and cancellation at final durable admission. Settings tightening is idempotent; stale signals are reanalyzed or rejected. Limit/negative unknown-time PnL and exposure updates share the atomic contract.
- [ ] Price outage: the monitor can request security/max-hold exit with price0, but the supplied `MockExecutor` rejects nonpositive prices (`exec.go:400–418`). Proposed `TestPaperPriceOutageRetainsPendingExit` must show pending/unfilled state, no invented fill/PnL/closed position, and later measured recovery. A real price-independent sell route needs its own accepted exact-quantity evidence; do not teach the simulator to fabricate a mark.
- [ ] Proposed `TestPausedBuysKeepOtherExitsProgressing`, `TestExitSlowDependencyDoesNotStarveOtherPosition`, `TestUnknownSellRestartSuppressesRepeat`: bounded independent positions, slow market/security/notifier, stale alert dedupe, stop/take-profit/trailing/max-hold/escape and owner cancellation. Freeze any scheduling/time port only as needed; bounded parallelism must preserve per-position generation serialization.
- [ ] Implement separately approved risk-derived sizing and three-consecutive-loss control if retained in the complete profile; do not equate current fixed capped amount with playbook equity sizing. Unknown basis/price cannot silently provide loss headroom.

**Acceptance:** one durable protocol covers both sides; pause cannot disable exits, failed/unknown accounting survives restart, another position progresses under one stall, no repeated sell or false success notification.

### WP10 — Connected positive and faulted whole-application proof

**Proposed scope:** extend `internal/pipeline/harness_test.go` for a supported synthetic trace; create `cmd/nerau/app_integration_test.go` and a scoped repository fixture test after WP09. Do not replace the existing refusal harness or merge fake components into a misleading “whole app” total.

**Consumes:** production assembly ports from WP01, accepted repository/stage/startup from WP07–WP09 and separately granted fixture targets. **Produces:** one trace with actual assembled application wiring, plus a fresh-process restart trace; explicit synthetic, DB and actual-source scopes remain distinct.

- [ ] Proposed `TestSocketlessHarnessApprovedSyntheticLifecycle`: controlled listener interface→real engine/gates/admission→isolated simulated buy→position→independent exit. Duplicate event adds no buy; operator pause blocks another buy but allows exit; expected counts and all children joined. Simulation must not touch the live persistent trading ledger.
- [ ] Proposed `TestWholeAppPersistentBuyRestartExit`: use accepted synthetic semantic execution with real scoped repository; persist buy, fully terminate A, construct B through actual startup, prove exact position/basis/rent/reservation continuity, then exactly one supported exit/accounting. No funded key or provider constructor.
- [ ] Proposed `TestWholeAppUnknownOutcomeRestartHolds` and `TestWholeAppCommitUnknownNeverResubmits`: durable unknown/fenced/commit-unknown, malformed row/missing page, old owner, stale settings and conflicting evidence keep HOLD; zero repeated signer/sender/sell and no partial inventory publication. Show B actually reloads state, not a reused object/map.
- [ ] Install deny-outbound at the selected test boundary; count pillar calls, duplicate handling, native price, key/provider/notifier constructors, sender, ledger writes and notifications. Prove negative paths reach the intended gate; forbid HTTP/default transport escape. This does not independently prove OS isolation unless an explicit OS probe was separately authorized and recorded.
- [ ] Record exact event multisets, package result, no unexpected skip/extra/missing selector, raw exit and join barriers. Timeouts are failures, not pass from an outer shell0. Keep source/input before/after hashes and immutable previous packets.

**Acceptance:** connected real assembly/persistence and B-recovery oracles, no side effects beyond the declared disposable fixtures, and no latent owned process/child. Refusal-only, component union and memory reload cannot close G08.

### WP11 — Observation access, durable paper and causal research

**Proposed scopes:** `internal/source/observation.go`/tests, `internal/paperjournal/journal_linux.go`/tests and `cmd/nerau-paper/main_linux.go`/tests only for a new approved profile; `internal/walletstudy/study.go` and CLI pairs only for a named research gap. Preserve all existing envelopes, profiles, salts/domains/goldens and old refusal journals.

**Consumes:** G11 access/secure provision/new capture grant, WP02 event semantics, WP03 measurements, G02 immutable corpus and approved point-in-time cost policy. **Produces:** valid actual observation remains `OBSERVED_HOLD` with action disallowed; separate keyless costed paper evidence and an explicit coverage/holdout report.

- [ ] Authenticated V2 code is already present (`source/observation.go:41–56`, paper CLI credential preflight123–143). Reconcile historical auth_r2 rows against actual source and their own receipts before proposing any new auth implementation. Do not repeat already completed design/source work. Missing/invalid credential must refuse before HTTP; existing public branch403 yields no facts; no retry/rotation/fallback under an exhausted grant.
- [ ] Future actual read requires eligible lawful account/project/free allowance/no-spend attestation, approved redaction/withheld retention and exact source/binary/profile/mint/namespace/request/credit bounds. Secure keys never go in argv/chat/manifests. Troy's auth-boundary review governs residual trust; string-collision scanning is not universal leak proof.
- [ ] Preserve CLI exit meanings as part of the operator contract: synthetic roundtrip success0; observed/unknown HOLD20 with actions forbidden; malformed input/output failure30. Existing `cmd/nerau-paper/main_linux_test.go:110,347,655–657` covers roundtrip/fresh-process/V2 refusal and boundary isolation. Fresh reconcile must acquire no observations and must preserve the journal identity; it is isolated journal recovery, not production pipeline recovery.
- [ ] Preserve observation-only versus PAPER_ONLY profiles, current-process journal recovery barrier, append/Sync/Close failure reporting, lock/sequence/hash-chain/namespace/size rules. Existing tests include `TestPaperJournalV2LiteralGoldens`, `TestPaperJournalV2FreshRecoveryBarrier`, `TestPaperJournalV2ClosedSchema`, `TestPaperJournalV2LegacyOfflineOnly`; they are component controls, not new successful provider acceptance.
- [ ] Proposed `TestCausalPaperNoFutureLeakAndExplicitNonfill`: only information available by the modeled decision time, explicit latency/size/depth and conservative executable fill rule, no fill during missing mark/sellability/costs; include rejected, failed, rugged/delisted and gap opportunities in the stated denominator.
- [ ] Freeze policy variants before chronological train/development/untouched holdout; group overlapping trade labels and disclose selection/multiple-testing bias. Evaluate net expectancy, tails/drawdown, capacity, nonfill/failure/unknown rate and confidence/sample limitations, not just win rate. Untested unknown costs use stated scenarios; no fabricated zero.
- [ ] Keep wallet-study `live_chain_authenticated`, `activation_eligible` and `paper_review_eligible` false even for a locally qualified result (`cmd/nerau/wallet_study.go:129–149`). The historical activity window is not a prospective holdout; `docs/wallet-study-v1-profile-20261127.md:18–24` requires prospective evaluation at/after the actual policy freeze F. Qualification cannot enable following or authorize a paper/live order.
- [ ] Wallet-study output requires a complete named evidence population/cutoff, exact native amounts, transfers/rent/fees, partial-sale FIFO, zero evidence and missing population handling. Existing literal tests (`study_test.go:89–223,271–316,390–424,574–614`) support mathematical boundaries, not real wallet qualification or future returns. Connect approved study evidence to independent-wallet provenance only under a separate profile decision.

**Acceptance:** actual permitted facts and fresh offline recovery for the chosen observation profile; independently reconciled causal costed paper ledger with honest gaps/unknowns; no automatic live promotion, economic promise or fabricated observations.

### WP12 — Observability, load and operator safety

**Proposed scope:** add `internal/pipeline/metrics.go`/tests and narrowly modify existing milestone callers, `internal/telegram/bot.go` rendering and structured logging; freeze any exporter/dependency separately. Do not start a metrics service now.

**Consumes:** accepted WP09–WP11, owner-agreed workload and numerical objectives. **Produces:** traceable low-cardinality event/queue/pillar/gate/score/advisory/admission/reservation/simulation/fence/dispatch/finality/apply/exit durations, counts and explicit unresolved state.

- [ ] Correct interpretation before benchmarking: `engine.DecidedAt` currently precedes scoring/advisor completion; pipeline approval/trade counters are not automatically finalized accounting counts. Preserve separate detected, gated, admission-approved, attempted, acknowledged, finalized, accounted, held and failed milestones. Never label “bundle accepted” or observer uptime as financial success/provider coverage.
- [ ] Proposed `TestMetricsNeverReportUnaccountedAsFinalized`, `TestOperatorUnknownAndHoldRemainVisible`, `TestPauseResumeDoesNotClearRecoveryHolds`: exact monotonic timestamps, negative cases, censored attempts, error paths and counter consistency; no credentials/raw private payloads in labels/logs.
- [ ] Freeze offered event rate, wallet/mint/position count, response sizes, missingness, provider quotas/429/reconnect/fault mix, cold/warm caches and queue bounds. Report p50/p95/p99 with counts and queue/failure/timeout/drop denominators, not only fast successful requests.
- [ ] Bound backpressure and fanout, ensure expensive advisory/notifier paths cannot starve required risk monitoring, and account for serialized admission plus serial exit dependencies. Existing concurrent pillars do not prove end-to-end speed. No new throughput/latency target is invented by this plan.
- [ ] Operator displays supported profile/mode, freshness/gap/last finalized/accounted facts, DB/owner/recovery/hold state, open positions/rent, known-versus-unknown PnL, incident/stop instructions and last accepted evidence identity. Read-only inspect/research remains read-only and never supplies fake KOLs.

**Acceptance:** agreed workload and faults meet explicit targets with consistent counters and source-bound raw evidence; failure remains safe/visible. Local synthetic baseline is not production capacity or strategy acceptance.

### WP13 — CI, reproducible packaging and staged deployment

**Proposed scope:** new `.github/workflows/offline.yml` and later separately approved disposable-DB workflow; scoped Dockerfile/Compose/README changes only after assignment. No `.github` directory existed at the planning inspection. Confirm Kenny's final document state before using older task lists.

**Consumes:** WP00 authority/fixture classification, current pinned toolchain, accepted WP10–WP12 and target applicability G12. **Produces:** offline deterministic verification jobs, gated integration jobs and byte-bound package/runbook/rollback. A CI file is not a successful job or deploy.

- [ ] Pin toolchain/dependencies/base-image identities from the approved compatibility matrix. Dockerfile already uses Go1.27 and CGO_ENABLED=0; do not “fix” an invented version mismatch. Verify race requirements separately from static-binary runtime packaging when authorized. Preserve `go.sum`; dependency download/pull is a separate network action.
- [ ] Separate pure offline jobs (no app environment/secrets/DSN; network denied; `GOTOOLCHAIN=local`, `GOENV=off`, `GOPROXY=off`, `GOSUMDB=off`, telemetry off) from actual Redis/PG/service jobs. Ordinary skipped DB helpers are not acceptance; require explicit selected names/no-skip integration receipts under a disposable target grant. CI can't fetch a missing toolchain/dependency silently.
- [ ] Record exact executable/toolchain/platform/CGO, commands, input/output sizes+hashes, selector set, timeout/exit/fail/skip and source-before/after. Cache keys bind exact tools/modules/profile; a cache hit is not permission to replay consumed commands or claim a job ran.
- [ ] Freeze delivery artifact scope: `Dockerfile:10` currently builds only `cmd/nerau`, while `cmd/nerau-paper/main_linux.go` is a separate Linux CLI. Decide whether the paper binary is a separately packaged companion or included artifact; bind its own source/binary/image/platform/disarmed-startup receipts. Do not claim the existing image ships it.
- [ ] Build a non-root minimal image with CA roots, bounded files, read-only deployment filesystem where appropriate and scoped writable data paths. Current Compose uses mutable image tags, persistent Redis/PG volumes, restart-unless-stopped and shared `.env`; treat it as developer scaffolding until credential separation, writer identity, recovery-first startup, stop/health/readiness and rollback are qualified. Do not run `docker compose up` to inspect it.
- [ ] Rehearse deploy/rollback and backup/restore only against explicitly granted disposable targets. Distinguish process restart, DB server restart, filesystem replay, restore and physical power-loss; no one proves all. Inspect health/readiness conditions, signal grace, owner expiry, reservation holds and old-version exclusion before any live service deployment.
- [ ] First supported platform may be Linux if owner accepts that release scope. Foreign UID, whole-Darwin and hardware persistence remain documented exclusions until qualified. Cross-compilation alone is not native runtime proof; skip is not pass.

**Acceptance:** exact jobs and image artifacts independently reviewed, successful applicable checks with no hidden skips, no secrets/funded material and an exercised target-appropriate rollback/recovery protocol. Operator deployment needs separate permission.

### WP14 — Final evidence join and staged release decision

**Files:** Kenny's roadmap/handoff index and immutable per-package receipts; Buffey's operator artifact; Napoleon/Troy's new independent acceptance reports. No owner edits another owner's report.

**Consumes:** exact final tree/diff/binary/config/profile/data/target/evidence identities, original 205-row case effects, G01–G14 outcomes and unresolved exclusions. **Produces:** an explicit supported-mode disposition with a concrete next action for every open gate; no misleading overall “done” from partial phases.

- [ ] External CLI returns the protocol in section8; owners independently check actual bytes/commands/results and that each intended boundary was reached. Correct failed/missing results narrowly; no broad unapproved review/test loops.
- [ ] Review all changed paths, cross-boundary APIs, source→policy→message→DB→recovery→exit chains, settings/risk behavior, migrations/old writers, paper/replay claims, observability, CI and deployment. Review scope includes integration, not just a patch in isolation.
- [ ] Require four dispositions: Kenny integration/ownership/authority; Buffey Solana/domain/final goal/operations; Napoleon engineering/type/API/fault/receipt correctness; Troy security/trust/principals/secrets/external-action limits. A disagreement or unavailable gate is retained, not voted away by pass counts.
- [ ] Release labels are explicit: accepted offline synthetic; accepted actual observation-only HOLD; accepted isolated realistic paper; accepted target-specific runtime/recovery; separately authorized live trial. Each label names applicability/exclusions. No label advances automatically to the next.

**Acceptance:** every applicable gate and original expected effect has an immutable evidence pointer and named disposition; all remaining unknowns have owner/input/action. Live operation still requires its own explicit limits/consent even after software acceptance.

## 5. Typed V2 inventory and exact next record

The following is a current **source-presence inventory**, not 29 accepted semantic graph rows. A typed definition plus strict codec can be useful independently without proving referenced-source authenticity, runtime behavior or complete-profile cases. Nested AccountStateV2 is implemented supporting data but is not a thirtieth named-record row in the original ledger.

| Original named record | Source definition at inspection | Completion dependency |
| --- | --- | --- |
| `ProgramManifestV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `RoutePolicyV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `SemanticIntentV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `ResolutionV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `SimulationV2` | `internal/model/simulation.go:9` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `SemanticApprovalV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `OrderPreparationV2` | `internal/model/semantic_preparation.go:8` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `FinalizedEvidenceV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `SourceObservationV2` | `internal/model/source_observation.go:15` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `CoreIdentityV2` | `internal/model/semantic_codec.go:17` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `ProviderTrustPolicyV2` | `internal/model/provider_trust_policy.go:11` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `ProviderTrustRootV2` | `internal/model/semantic_trust.go:11` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `ProjectionV2` | `internal/model/projection.go:10` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `PrerequisiteFactsV2` | `internal/model/prerequisite_facts.go:26` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `NativePriceFactsV2` | `internal/model/native_price_facts.go:9` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `EntrySecurityFactsV2` | `internal/model/entry_security_facts.go:10` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `NetworkObservationV2` | `internal/model/network_observation.go:8` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `RuntimeIdentityV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `InterfaceManifestV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `QuoteEvidenceV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `SimulationCoverageV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `ProgramTraceV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `TokenDeltaFactsV2` | `internal/model/token_delta_facts.go:27` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `NativeFlowFactsV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `SimulationStateDeltaV2` | `internal/model/simulation_state_delta.go:6` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `FinalizedRequestPolicyV2` | **No struct definition in current internal/model** | WP04 literal/strict typed slice, then WP05/WP07 consumers as applicable. |
| `ExecutionTimeAnnotationV2` | `internal/model/execution_time_annotation.go:8` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `ExecutionTimeFactsV2` | `internal/model/semantic_time.go:8` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |
| `NativeReserveAssetV2` | `internal/model/order_semantics.go:11` | Descriptor exists; validate references/trust/consumer and original whole-profile effects. |

`SimulationCoverageV2` is the next retained engineering prerequisite from `named_record_rows:SimulationCoverageV2`, priority `FIRST_SEMANTIC_PAPER_PROFILE_DEPENDENCY`. Contract-owner input must decide the exact empty/order/multiplicity semantics and dependent payloads first. Do not generate a golden by calling the new encoder and use that same result as the expected oracle. Existing Model/Codec tests cannot supply a missing production registry, simulation or whole-profile caller.

## 6. Future verification catalogue — NOT RUN / NOT AUTHORIZED NOW

These commands are **templates for newly scoped future verification**, not a request to repeat G01 or execute now. Run only after the pause is lifted and the owner freezes the new source/input/selector/toolchain/timeout/target scope. Do not import `.env`, application credentials or DSNs for an offline check. Missing local dependencies/toolchain fail preflight; do not fetch or upgrade automatically. Every proposed test must exist before a selector is accepted; zero tests matched is failure. Exact expected named-event sets are derived and reviewed before execution, then compared to actual raw events, package exit and skipped/missing/extra counts.

| Scope | Proposed future command from repository root | Required interpretation |
| --- | --- | --- |
| Existing refusal regression after a relevant delta | `go test -json ./internal/pipeline -run '^TestSocketlessHarnessRefusalHasZeroSideEffects$' -count=1` | One connected refusal trace, no side effects, joined children; not positive/persisted proof. |
| Proposed G03 first slice | `go test -json ./internal/model -run '^(TestSimulationCoverageV2LiteralAndPresence\|TestSimulationCoverageV2MalformedUnsupportedAtomic)$' -count=1` | New tests first require contract approval/implementation; no skip/zero-match. |
| Proposed app lifecycle | `go test -json ./cmd/nerau -run '^(TestAppFirstFailureCancelsAndJoinsSiblings\|TestAppCancellationJoinsControllerAndPipeline)$' -count=1` | Barrier and resource-close oracles; no service constructors. |
| Existing fake-stage safety regression | `go test -json ./internal/exec -run '^(TestJournalStageAccountsOnceWithoutPersistingPayload\|TestJournalStageCancellationAndOwnerLoss\|TestJournalStageCommitAcknowledgementLossNeverResends\|TestJournalStageReplayCannotClearCommittedUncertainty)$' -count=1` | Fake sequencing only; doesn't qualify actual PG or production stage. |
| Proposed synthetic lifecycle | `go test -json ./internal/pipeline -run '^TestSocketlessHarnessApprovedSyntheticLifecycle$' -count=1` | Explicit simulation, no live ledger/key/provider. |
| Proposed connected persistent/fault suite | `go test -json ./cmd/nerau -run '^(TestWholeAppPersistentBuyRestartExit\|TestWholeAppUnknownOutcomeRestartHolds\|TestWholeAppCommitUnknownNeverResubmits)$' -count=1` | Proposed placement must match WP10's frozen fixture design; separately authorized DB/process namespace, no skip. |
| Existing isolated journal V2 component tests after relevant delta | `go test -json ./internal/paperjournal -run '^(TestPaperJournalV2LiteralGoldens\|TestPaperJournalV2FreshRecoveryBarrier\|TestPaperJournalV2ClosedSchema\|TestPaperJournalV2LegacyOfflineOnly)$' -count=1` | File/process fixtures remain scoped; no actual capture implied. |
| Existing paper CLI after a relevant delta | `go test -json ./cmd/nerau-paper -run '^(TestPaperCLISeparateRoundtripAndRecovery\|TestPaperCLIFreshProcessesAndLiteralExits\|TestPaperCLIV2FirstRefusalFreshProcess\|TestPaperCLIV2OrderedFixture\|TestPaperCLIV2BoundaryIsolation)$' -count=1` | Linux fixture/process scope; exact0/20/30 outcomes, no acquisition in reconcile; not production recovery. |
| Existing wallet-study CLI after a relevant delta | `go test -json ./cmd/nerau -run '^(TestWalletStudyCommandUnknownAndDeterministic\|TestWalletStudyCommandConsumesQualifiedAndUnqualifiedEconomics\|TestWalletStudyCommandInputAndOutputFailures\|TestWalletStudyDispatchProcessIsolation)$' -count=1` | Complete selector/subtest set and target applicability; three eligibility flags remain false. |
| Existing settings/admission DB schedules | `go test -json ./internal/store -run '^(TestSettingsPostgresIntegration\|TestAdmissionPostgresIntegration)$' -count=1` | Requires actual named target/approval/control contract; expected14/12 schedules must be inventoried from fixtures. A skip or refusal is not DB pass. |
| Existing external server-restart fixtures | `go test -json ./internal/store -run '^(TestJournalPostgresServerRestartFixture\|TestAdmissionPostgresServerRestartFixture)$' -count=1` | **Not a standalone operational protocol.** Exact existing phase/marker/session/operator controls must be frozen/read; server action is separately authorized; no blind execution of this template. |
| Later changed-scope race | `go test -race -json ./internal/model ./internal/exec ./internal/pipeline ./cmd/nerau -count=1` | Only after exact tests/resources/time limits are reauthorized; ordinary success does not prove race success. No reuse of cycle3 grant. |
| Eventual whole-tree release checks | `go test -json ./... -count=1`; `go test -race -json ./... -count=1`; `go vet ./...`; `go build ./...`; `git diff --check` | Only future separately scoped final verification; target-backed skips remain open and network/test subprocess effects must be classified first. No such command ran for this document. |

For formatting, freeze explicit changed `.go` paths and planned formatter executable; no whole-tree write or uncontrolled `gofmt -w` glob. Use anchored selectors, finite owner-approved parent/child timeouts, raw stdout/stderr and separate failure/final-status receipts. Never inflate a timeout as a completion prediction, drop failed attempts, infer success from outer0, or retry by renaming a packet. An unexercised cleanup fault branch remains unproven even when normal children join.

## 7. Decisions and external inputs the CLI cannot invent

| Decision/input | Owner | Safe behavior until supplied |
| --- | --- | --- |
| Minimum actually supported Solana observation/paper semantic profile, exact source/ABI/runtime/route policy and all required playbook capabilities | Kenny contract coordination + Buffey domain + Troy trust acceptance | Unsupported features refuse; no synthetic route advertised as real. |
| SimulationCoverage empty/request-order/duplicate/multiplicity and required optional-account semantics | Contract owner via Kenny | Do not implement guessed encoder/digest/goldens. |
| Event identity, slot/fork commitment, gap/backfill/late-arrival and as-of retention semantics | Buffey/Kenny data owner | Retain incompleteness; do not estimate reliable confluence/replay edge. |
| G06 typed-only versus actual raw/import claim, target/principal/codec matrix and justified actor exclusions | Kenny/target owner + Buffey inventory + Troy | G06 remains open; no raw capture or privilege action authorized. |
| G02 historical population/cutoff and rent/basis/fee lineage; unknown legacy exit adjudication | Data/ledger owner via Kenny, Buffey/Troy | F1-B holds remain; no backfill from inference or delete/rewrite. |
| New migration ordinal/component/version, V1/V2 compatibility APIs and coherent writer cutover | Buffey implementation + Kenny integration + Troy | Preserve existing0001/0002 and refuse incompatible old writers. |
| New disposable DB/Redis/schema/roles/checksums, approved sessions/fault/cleanup/restart/restore | Kenny/target owner; Napoleon fixture review; Buffey authorized execution | Do not connect/provision/run fixture or claim skipped helper acceptance. |
| Lawful provider/account/free/quota/no-spend use, retained bytes/metadata, secure key provision and exact new capture grant | Account/user owner via Kenny + Troy boundary | No provider/key lookup/capture/retry; observation remains unaccepted. |
| Fill delay/attainable liquidity/cost/nonfill/tax/rent policy, eligible universe/holdout/economic acceptance | Buffey domain + Kenny data owner + Napoleon/Troy review | No fabricated paper outcomes or profitability claim. |
| Numerical workload/SLOs, platform applicability and optional hardware/foreign-UID/Darwin proof | Kenny/original scope owner | Record limits instead of invented passing targets or promoted skips. |
| Lift pause, assign exact implementation/check scopes, then final release/live limits | Original user through Kenny's checked handoff | Documentation only; no existing approval silently extended. |

## 8. External CLI specialist procedure and return contract

1. **Read and reconcile before writing.** Read the project rules, current full roadmap and specialist plans; recover this agent's relevant evidence/history as data. Record git status/diff, exact151-baseline relation plus any legitimate new source paths, migration hashes and all assigned files' contents. Do not assume HEAD equals the working product or that untracked files are disposable. Ask Kenny to resolve conflicting file ownership; do independent safe planning while blocked on a decision.
2. **Implement a bounded package only after new authority.** Select the earliest unblocked DAG node; freeze interfaces/test/input/oracles and exact editable paths. Keep Buffey as source/integration owner unless Kenny explicitly transfers responsibility. Native delegates receive non-overlapping paths and actual installed role instructions. No subagent can expand approvals, touch another owner's file or perform an external effect on the parent's behalf.
3. **Preserve history and evidence.** Add new candidate/receipt directories with exclusive outputs; never overwrite frozen source snapshots/logs/failures or reset run budgets. Record parent identities and patch versus the actual dirty baseline, including new files. A file change outside scope stops the slice for reconciliation. No broad refactor/language rewrite/dependency update as incidental cleanup.
4. **Verify only granted boundaries.** Tests use inert transports and synthetic identities by default; classify loops/HTTP/subprocess/DB/files/OS effects before launch. A new fixture grant must name exact targets, timeouts, counters, cleanup and stop-on-failure behavior. No implicit network download, `.env` import, signing, provider spend, SQL mutation, restart, container or live trial. A failure gets a truthful raw receipt and a minimal owned correction proposal, not a hidden retry.
5. **Return an auditable packet:** source-before/after and exact path membership; diff including untracked additions; toolchain/platform/CGO identities; immutable test inputs/expected literals and selector multiset; exact argv/cwd/allowlisted nonsecret environment; start/end/exit/timeout/raw stdout+stderr hashes and byte lengths; attempted/not-attempted/fail/skip/missing/extra results; target/authority/session identifiers redacted as needed; output/index hashes and readback; cleanup/direct-child joins and unexercised faults; per-G/row effect disposition; honest remaining gates with owner/input/next action. Do not include keys, DSNs, tokens or replayable funded payloads.
6. **Do not auto-commit/deploy or adopt live state.** If later asked to commit, stage only owned paths and retain the configured OpenBot co-author trailer. Packaging/deployment/external publication require their own scope. Return for the four-owner review even if every local test passed; owners independently verify actual artifacts and the changed whole tree.

The CLI must distinguish “code added”, “offline test passed”, “actual isolated DB passed”, “fresh process recovered”, “actual permitted provider facts accepted”, “costed paper evaluated” and “separately authorized live trial”. A terse overall success without those boundaries is an incomplete return.

## 9. Conflicting historical documentation and integration advice

Kenny owns reconciliation; this task does **not** edit those files. Follow current `ROADMAP.md`/AGENTS' November 29 authority text and retain dated documents as history rather than deleting their evidence.

- `docs/readiness-audit-20261127.md:73–119` says no connected harness/concrete engine Redis coupling and missing admission/join rechecks. Current engine hotState, pipeline refusal harness, final settings/quote checks and pipeline child joins supersede those narrow findings. Positive persistent app, application-level join, event causality and runtime recovery remain genuinely open. Mark historical findings resolved-by-specific-packet instead of copying the old whole list into current work.
- Its price-outage simulator warning remains substantive: actual monitor requests can have price0 and supplied simulator rejects that mark. Distinguish exit decision from executable/known paper fill. Do not retain an unqualified “max-hold still closes during outage” claim from an older task list.
- `docs/semantic-route-contract-20261127.md:720,767–773` proposes new0002 and some “new” files now present. Allocate a new migration ordinal and extend current typed inventory; do not recreate existing `order_semantics.go` or reinterpret an already accepted component as complete graph closure.
- The Nerau skill's targets at 93–97 and creator/timing/risk sections must remain clearly distinguished from actual model/gates. Resolve paid-boost/mentions and score modifier/risk-sizing wording through explicit owner decisions while preserving current fail-closed behavior.
- `README.md:149–150` says the swap is signed as returned, contradicting its accurate refusal notice at 40–44 and current `SolanaBuilder.sign`. Kenny should label the execution sequence as legacy plumbing and correct that rationale, retaining TLS requirements without claiming a permitted signing route. `PROGRESS.md:3–20` is a November 22 snapshot, not current verification or a new execution grant.
- README/PROGRESS/continue*.md and old task counts describe different dates/scopes. Research-service deployment, mocks, full-suite historical totals and component “done” labels are not G02–G14 acceptance. Link each historical claim to exact source and receipt; don't erase or rerun it merely to make the new roadmap uniform.
- Dockerfile already matches Go1.27; packaging concerns are artifact pinning, credentials, capabilities, persistence, readiness/rollback and actual accepted target, not an assumed stale Go version. No repository CI directory was observed at inspection; external automation may exist and remains a separate G13 owner inventory.
- The immutable 205-row ledger intentionally retains older statuses, including F1-A proposal-unapplied and auth implementation-open wording. Appendix A preserves those historical values; newer exact source/accepted receipts are additive, not permission to rewrite ledger history or declare all associated effects complete.

## 10. Completion boundary of this planning deliverable

**Research/delegation scope:** three real existing native Cavecrew branches ran concurrently: `/root/source_callgraph` mapped current assembly/engine/pipeline/operators; `/root/ctree_original_generator` mapped model/exec/store/migrations; `/root/harness_acceptance_review` inspected paper/study/delivery and document conflicts. The main author checked their substantive anchors and integrated the gate/row map. The paper/delivery branch reports truncated middle sections of the large journal/evaluator and a static/Git-only scope; this is planning research, not a new complete security/semantic audit. No delegate edited project files or ran validation. Actual attribution and readback are retained in the planning evidence directory.

This document maps the current mechanisms, gates, all 205 inherited keys, dependency order, bounded file scopes, required decisions, future commands and release evidence. It does not implement those packages, exercise them, authorize execution, or assert Nerau is ready. The next technical implementation prerequisite remains the G03 SimulationCoverageV2 contract/scope freeze; app lifecycle/event semantics and G02/G06 documentation inputs can be planned independently under Kenny's coordination. After the user lifts the pause, source/test work still follows the earliest genuinely unblocked package and exact approval boundaries.

## Appendix A — Original 205-row identity/status crosswalk

**Historical values, not current promotion.** Counts:23 stage rows +29 named-record rows +78 complete-profile case rows +54 local-control rows +21 auth_r2 rows =205 unique keys. The ordered original-key digest is `c1b915b8b59a0271aac037ae729bfb26f1b57938a3bc80c3a4eb2844c6f818c2`. The table preserves original row order and status verbatim. “Route” names the package that owns future reconciliation or explicit non-applicability; it does not override the row's exact dependency, expected result or required effect in the immutable ledger.

For every 78 case rows, copy the ledger's exact `fixture`, `expected`, `required_effect`, original dependency IDs and source into the eventual test matrix; assert both result **and effect**, including forbidden next-stage effects. Existing component pass totals do not satisfy them. Original groups: P01–P08 policy/source; W01–W09 wire; I01–I09 instruction/account/CPI; S01–S10 simulation/freshness/approval; D01–D08 durability/ownership/fence; E01–E11 finalized evidence; A01–A09 accounting; C01–C14 compatibility/reference graph. Out-of-profile cases require explicit applicable refusal, not untested omission. Historical local controls stay bounded to their specific software fixtures, while foreign-UID/Darwin/physical limits stay explicit.

| Exact original row_key | Original status (verbatim) | Future technical route / retained boundary |
| --- | --- | --- |
| `stages:F1-A` | `REVIEWED_TESTED_PROPOSAL_UNAPPLIED` | WP00/WP06; preserve later bounded acceptance overlay |
| `stages:F1-B` | `OPEN_BLOCKING_FULL_F1_CLOSURE` | WP06–WP09; G02 historical hold |
| `stages:F2` | `OPEN_SEPARATE_SCOPE` | WP06–WP08; preserve G01 codec slice |
| `stages:S0_OBSERVE_HOLD` | `DONE_SCOPED_OFFLINE_FIXTURE_AND_ACTUAL_REFUSAL_ONLY` | WP11 |
| `stages:S1_CONTRACTS` | `OPEN` | WP04–WP05 |
| `stages:S2_ONE_SOURCE` | `OPEN_AUTHENTICATED_PROFILE_AND_ALLOWED_ACCESS` | WP03/WP11; G11 |
| `stages:S3_PAPER_ENTRY_EXIT` | `ISOLATED_SYNTHETIC_ROUNDTRIP_EXECUTED` | WP11 |
| `stages:S4_DURABLE_PAPER_JOURNAL` | `DONE_V1_LINUX_AUTH_SCHEMA_UNACCEPTED` | WP11 |
| `stages:S5_RECOVERY_OBSERVABILITY` | `DONE_SOFTWARE_RECOVERY_WITH_OPEN_LIMITS` | WP11–WP13 |
| `stages:S6_SEMANTIC_GRAPH` | `OPEN_16_OF_29_COMPONENTS_0_OF_78_ACCEPTED` | WP04–WP08 |
| `stages:S7_PERSISTENCE_DB_RUNTIME` | `OPEN_SEPARATELY_GATED` | WP07/WP10; G07 |
| `stages:S8_FIRST_PAPER_PROTOTYPE_ACCEPTANCE` | `OPEN_NO_SUCCESSFUL_ACTUAL_DATA_INTEGRATION` | WP10–WP11/WP14 |
| `stages:P_ALL25` | `DOC_INTEGRATION_ONLY_ALL_INACTIVE` | WP00/WP03; only minimum Solana profile |
| `stages:L_LEARNING` | `PLANNED_NO_DATA_OR_PERFORMANCE` | WP11; no automatic policy promotion |
| `stages:A_AUDIT_JOIN` | `OPEN` | WP05/WP14 |
| `stages:M_ethereum` | `RESEARCH_ONLY_UNQUALIFIED_FOR_OPERATION` | INACTIVE / excluded: Solana-only constraint; no EVM/other-chain work |
| `stages:M_base` | `RESEARCH_ONLY_UNQUALIFIED_FOR_OPERATION` | INACTIVE / excluded: Solana-only constraint; no EVM/other-chain work |
| `stages:M_arbitrum` | `RESEARCH_ONLY_UNQUALIFIED_FOR_OPERATION` | INACTIVE / excluded: Solana-only constraint; no EVM/other-chain work |
| `stages:M_bsc` | `RESEARCH_ONLY_UNQUALIFIED_FOR_OPERATION` | INACTIVE / excluded: Solana-only constraint; no EVM/other-chain work |
| `stages:M_robinhood` | `RESEARCH_ONLY_UNQUALIFIED_FOR_OPERATION` | INACTIVE / excluded: Solana-only constraint; no EVM/other-chain work |
| `stages:T_THROUGHPUT` | `OPEN_REALISTIC_THROUGHPUT_LOCAL_BASELINE_DONE` | WP12 |
| `stages:N_NATIVE` | `BLOCKED_NO_ATTEMPT` | WP13; separately scoped actual automation |
| `stages:X_LIVE` | `NOT_AUTHORIZED` | WP14; separate authority, currently closed |
| `named_record_rows:ProgramManifestV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:RoutePolicyV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:SemanticIntentV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:ResolutionV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:SimulationV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:SemanticApprovalV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:OrderPreparationV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:FinalizedEvidenceV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:SourceObservationV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:CoreIdentityV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:ProviderTrustPolicyV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:ProviderTrustRootV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:ProjectionV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:PrerequisiteFactsV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:NativePriceFactsV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:EntrySecurityFactsV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:NetworkObservationV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:RuntimeIdentityV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:InterfaceManifestV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:QuoteEvidenceV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:SimulationCoverageV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:ProgramTraceV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:TokenDeltaFactsV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:NativeFlowFactsV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:SimulationStateDeltaV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:FinalizedRequestPolicyV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; missing typed descriptor; freeze semantics first |
| `named_record_rows:ExecutionTimeAnnotationV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:ExecutionTimeFactsV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `named_record_rows:NativeReserveAssetV2` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04 then WP05/WP07; current descriptor presence is not full-profile acceptance |
| `mandatory_case_rows:P01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:P08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:W09` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:I09` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05; preserve exact fixture/result/effect |
| `mandatory_case_rows:S01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S09` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:S10` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04–WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:D01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:D08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:E01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E09` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E10` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:E11` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP05/WP08; preserve exact fixture/result/effect |
| `mandatory_case_rows:A01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:A09` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP07–WP09; preserve exact fixture/result/effect |
| `mandatory_case_rows:C01` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C02` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C03` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C04` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C05` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C06` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C07` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C08` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C09` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C10` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C11` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C12` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C13` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `mandatory_case_rows:C14` | `OPEN_UNACCEPTED_SEMANTIC_V2_ROW` | WP04/WP06–WP10; preserve exact fixture/result/effect |
| `local_control_rows:PJ01` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ02` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ03` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ04` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ05` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ06` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ07` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ08` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ09` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ10` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ11` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ12` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ13` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ14` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ15` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ16` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ17` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ18` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ19` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ20` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ21` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ22` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ23` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ24` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ25` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ26` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ27` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ28` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ29` | `PARTIAL_FOREIGN_UID_CHECK_SKIPPED` | WP13; foreign-UID skip stays open |
| `local_control_rows:PJ30` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ31` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ32` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ33` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ34` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ35` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ36` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ37` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ38` | `SCOPED_LINUX_AND_PORTABLE_EXCLUSION_PROVED_WHOLE_DARWIN_UNVERIFIED` | WP13; narrow Linux/exclusion proof, whole-Darwin unverified |
| `local_control_rows:PJ39` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ40` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ41` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:PJ42` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB01` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB02` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB03` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB04` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB05` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB06` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB07` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB08` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB09` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB10` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB11` | `EXECUTED_SCOPED_OFFLINE_CONTROLS` | WP11; retain scoped accepted controls, no unchanged rerun |
| `local_control_rows:OB12` | `PARTIAL_EXECUTED_PROVIDER_403_REFUSAL` | WP11; prior403/refusal, zero accepted actual facts |
| `auth_r2:SOURCE_DOCUMENTATION_HANDOFF` | `DONE_DOCUMENTATION_ONLY` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:KEYLESS_BRANCH_MISMATCH` | `DONE_SCOPE_MAPPING_ONLY` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:AUTH_IDENTITY_ECHO_CONTRACT` | `OPEN_REVIEW_OWNED_CONCURRENTLY` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:ACCESS_ELIGIBILITY_FREE_ALLOWANCE` | `OPEN_ORIGINAL_USER_DECISION` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:USER_AUTH_EDIT_TEST_GRANT` | `OPEN_NOT_GRANTED` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:V2_POLICY_TRANSCRIPT_FREEZE` | `OPEN_AFTER_DESIGN_AND_GRANT` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:SIX_EXISTING_FILE_DELTA` | `OPEN_NO_IMPLEMENTATION_GRANT` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:TARGETED_OFFLINE_AUTH_ACCEPTANCE` | `OPEN_UNRUN` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:FROZEN_CODE_SECURITY_ACCEPTANCE` | `OPEN_NOT_STARTED_FOR_CODE` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:PATCH_BINARY_INPUT_SEAL` | `OPEN_AFTER_DELTA_ACCEPTANCE` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:SECURE_CREDENTIAL_PROVISION` | `OPEN_NO_LOOKUP_OR_PROVISION_AUTHORIZED` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:NEW_WSOL_ONE_SHOT_GRANT` | `OPEN_OLD_GRANT_CONSUMED` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:ACTUAL_VALID_SOURCE_DATA` | `OPEN_NO_SUCCESSFUL_DATA_ACCEPTANCE` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:ACTUAL_AUTH_JOURNAL_FRESH_RECOVERY` | `OPEN_V2_UNRUN_V1_REFUSAL_RECOVERY_DONE` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:POINT_IN_TIME_QUALITY_COST_POLICY` | `OPEN_SEPARATE_CONTRACT` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:ECONOMIC_PAPER_EVALUATION` | `OPEN_UNIMPLEMENTED_UNMEASURED` | WP11; reconcile actual V2 code/receipts before new work; new grants only for missing effect |
| `auth_r2:FOREIGN_UID_LIMIT` | `OPEN_SKIPPED_UNACCEPTED` | WP13; G12 explicit unproved limit/applicability |
| `auth_r2:DARWIN_WHOLE_BUILD_LIMIT` | `OPEN_TIMEOUT_UNACCEPTED` | WP13; G12 explicit unproved limit/applicability |
| `auth_r2:PHYSICAL_POWER_LOSS_LIMIT` | `OPEN_UNPROVED` | WP13; G12 explicit unproved limit/applicability |
| `auth_r2:PRODUCTION_DB_RUNTIME_FIXTURES` | `OPEN_UNRUN_SEPARATELY_GATED` | WP07/WP10; exact target grant; preserve14/12 fixtures |
| `auth_r2:FIRST_AND_FULL_ACCEPTANCE` | `OPEN_NOT_READY` | WP14; all applicable gates, no automatic readiness |

## Appendix B — Exact original whole-profile oracles (78 cases)

These fixture/result/effect strings are reproduced from the bound original ledger as requirements, **not as executed/accepted cases**. Preserve the complete row dependency and scope metadata when implementing a test. `A`/`R` and other values retain the contract's original codes; read their meaning in the semantic route contract rather than interpreting an `A` as trading authorization. Each fixture must demonstrate reaching its intended consumer and observe the forbidden/required effects.

| Exact row key | Original fixture | Expected code | Required effect (verbatim) | Contract reference |
| --- | --- | --- | --- | --- |
| `mandatory_case_rows:P01` | Empty active route set, otherwise valid swap | `R` | No approval/sign/fence/send | `docs/semantic-route-contract-20261127.md:795` |
| `mandatory_case_rows:P02` | Complete, reviewed synthetic one-hop profile and exact message | `A` | Only the declared instruction/account graph validates | `docs/semantic-route-contract-20261127.md:796` |
| `mandatory_case_rows:P03` | Current Jupiter V1 assembled transaction | `R` | Existing refusal unchanged | `docs/semantic-route-contract-20261127.md:797` |
| `mandatory_case_rows:P04` | HTTP V2 response decoded with archived V1 IDL/percent | `R` | Version mismatch before approval | `docs/semantic-route-contract-20261127.md:798` |
| `mandatory_case_rows:P05` | Missing current swap ABI, venue CPI rule or deployed program pin | `U` | No signer; missing artifact named | `docs/semantic-route-contract-20261127.md:799` |
| `mandatory_case_rows:P06` | Policy/decoder/source digest changes after INTENT or approval | `R` | Immutable attempt preserved; mutable config cannot widen it | `docs/semantic-route-contract-20261127.md:800` |
| `mandatory_case_rows:P07` | Keyless advertised access but authentication/schema not established | `U` | No guessed credentials or automatic paid tier | `docs/semantic-route-contract-20261127.md:801` |
| `mandatory_case_rows:P08` | Same HTTP field rounded above 2^53, exponent or fractional raw unit | `R` | No float-derived amount enters intent | `docs/semantic-route-contract-20261127.md:802` |
| `mandatory_case_rows:W01` | Legacy canonical complete transaction within candidate bounds | `A` | Exact bytes/digest and one required signer | `docs/semantic-route-contract-20261127.md:803` |
| `mandatory_case_rows:W02` | v0 before resolver acceptance; wire-v1/unknown version | `R` | No implicit SDK/version upgrade | `docs/semantic-route-contract-20261127.md:804` |
| `mandatory_case_rows:W03` | Empty or nonempty ALT descriptor in current candidate | `R` | Descriptor count, not referenced-address count, checked | `docs/semantic-route-contract-20261127.md:805` |
| `mandatory_case_rows:W04` | Future v0 resolver: wrong owner/lifecycle/warmup/index/ordering | `R/U` | Missing state U; known invalid state R; no API-map trust | `docs/semantic-route-contract-20261127.md:806` |
| `mandatory_case_rows:W05` | Extra signer, foreign payer/recipient, writable program | `R` | No signer invocation | `docs/semantic-route-contract-20261127.md:807` |
| `mandatory_case_rows:W06` | Static/loaded alias, invalid index, trailing bytes/length overflow | `R` | Bounded parser; no partial decode | `docs/semantic-route-contract-20261127.md:808` |
| `mandatory_case_rows:W07` | ATA funding wallet repeated in its exact owner role | `A` | Legitimate instruction index reuse survives; privileges bounded | `docs/semantic-route-contract-20261127.md:809` |
| `mandatory_case_rows:W08` | Extra writable key/unrecognized remaining account | `R` | No permissive 'unused account' fallback | `docs/semantic-route-contract-20261127.md:810` |
| `mandatory_case_rows:W09` | System all-zero program ID used as program, valid role | `A` | Not rejected by the identity nonzero-key rule | `docs/semantic-route-contract-20261127.md:811` |
| `mandatory_case_rows:I01` | Compute tags/lengths/order and fixed zero price as specified | `A` | Requested fees, not consumed units, used for caps | `docs/semantic-route-contract-20261127.md:812` |
| `mandatory_case_rows:I02` | Duplicate CU limit/price; tags 0/1/4; price above policy | `R` | No hidden priority-fee increase | `docs/semantic-route-contract-20261127.md:813` |
| `mandatory_case_rows:I03` | Swap split/multihop/shared accounts/ExactOut or unknown callee | `R` | One-hop claim decoded, not trusted from HTTP label | `docs/semantic-route-contract-20261127.md:814` |
| `mandatory_case_rows:I04` | ATA wrong mint/owner/program/derived address, RecoverNested | `R` | Exact PDA and state rules | `docs/semantic-route-contract-20261127.md:815` |
| `mandatory_case_rows:I05` | Token-2022, extension/hook, delegate/authority/mint/burn | `R` | No unknown token semantics | `docs/semantic-route-contract-20261127.md:816` |
| `mandatory_case_rows:I06` | Whole-wallet sell exceeds frozen generation/quantity | `R/U` | Extra deposit U if attribution unresolved; never sell it automatically | `docs/semantic-route-contract-20261127.md:817` |
| `mandatory_case_rows:I07` | Unexpected token transfer, closure or preexisting wSOL | `R/U` | No foreign funds/basis/reserve adoption | `docs/semantic-route-contract-20261127.md:818` |
| `mandatory_case_rows:I08` | Tip wrong recipient, pipeline tip plus Jito tip, extra transfer | `R` | One fixed same-transaction tip only | `docs/semantic-route-contract-20261127.md:819` |
| `mandatory_case_rows:I09` | Rent lock/release or total gross debit above its cap | `R` | Proceeds/refunds do not mask debit obligations | `docs/semantic-route-contract-20261127.md:820` |
| `mandatory_case_rows:S01` | Independent exact-message unsigned simulation, full coverage | `A` | Explicit false signature/blockhash flags, accepted context/facts | `docs/semantic-route-contract-20261127.md:821` |
| `mandatory_case_rows:S02` | Provider simulation only; wrong digest/changed blockhash | `R/U` | Missing independent source U; known mismatch R | `docs/semantic-route-contract-20261127.md:822` |
| `mandatory_case_rows:S03` | Missing account/trace/fee/units/error field | `U` | Not interpreted as zero/success | `docs/semantic-route-contract-20261127.md:823` |
| `mandatory_case_rows:S04` | Returned context below requested floor, stale/spread observation | `R/U` | No approval from unsupported context | `docs/semantic-route-contract-20261127.md:824` |
| `mandatory_case_rows:S05` | Approval expires during readback, signing, fence or final dispatch check | `R` | No next sensitive side effect; post-fence no send and uncertainty retained | `docs/semantic-route-contract-20261127.md:825` |
| `mandatory_case_rows:S06` | Block height becomes expired during fence/readback though TTL fresh | `R` | Fresh height rechecked immediately before dispatch; zero send after expiry | `docs/semantic-route-contract-20261127.md:826` |
| `mandatory_case_rows:S07` | Message/CU/tip/recipient changed after successful simulation | `R` | No partial reapproval or reuse of old simulation | `docs/semantic-route-contract-20261127.md:827` |
| `mandatory_case_rows:S08` | Policy/route disabled after approval or fence | `R` | Recheck before signing and final dispatch; no send, hold persists after fence | `docs/semantic-route-contract-20261127.md:828` |
| `mandatory_case_rows:S09` | Final owner/height/policy freshness read unavailable or cancelled | `U` | No send; committed fence never becomes permission to rebuild or abort as not sent | `docs/semantic-route-contract-20261127.md:829` |
| `mandatory_case_rows:S10` | Required pre-sign native valuation/security evidence unavailable | `U` | Admission unavailable; never substitute an unknown projection with zero or a caller-supplied digest | `docs/semantic-route-contract-20261127.md:830` |
| `mandatory_case_rows:D01` | RecordApprovalV2 commit then lost response | `U` | No signing on that run/restart; exact approval still discoverable | `docs/semantic-route-contract-20261127.md:831` |
| `mandatory_case_rows:D02` | Orphan approval or missing/mismatched snapshot reference | `R` | Deferred transaction rollback; no half-approval | `docs/semantic-route-contract-20261127.md:832` |
| `mandatory_case_rows:D03` | Approval/signature/preparation replay with changed identity | `R` | Conflict quarantine; no second approval/sign/send | `docs/semantic-route-contract-20261127.md:833` |
| `mandatory_case_rows:D04` | Correct message signed by wrong key/nonzero tampering | `R` | Local Ed25519 rejection before PREPARED/fence | `docs/semantic-route-contract-20261127.md:834` |
| `mandatory_case_rows:D05` | Owner loss/cancel before any dependency, or after its commit | `U` | No detached mutation/sign/send after loss; fence survives | `docs/semantic-route-contract-20261127.md:835` |
| `mandatory_case_rows:D06` | Replayed/ambiguous fence, including crash before HTTP | `U` | Zero resend; never ABORTED_NOT_SENT after fence | `docs/semantic-route-contract-20261127.md:836` |
| `mandatory_case_rows:D07` | Send succeeds but acknowledgement lost or substituted | `U` | Locally known signature retained; one send invocation | `docs/semantic-route-contract-20261127.md:837` |
| `mandatory_case_rows:D08` | RequireReconciliation write fails or commits without response | `U` | Existing fence/hold survives same/fresh instance replay | `docs/semantic-route-contract-20261127.md:838` |
| `mandatory_case_rows:E01` | Exact finalized transaction, persisted floor and complete deltas | `A` | Store normalized stable evidence then atomic apply | `docs/semantic-route-contract-20261127.md:839` |
| `mandatory_case_rows:E02` | Finalized slot below floor; wrong signature/message/genesis | `R` | No accepted evidence/accounting; quarantine after fence | `docs/semantic-route-contract-20261127.md:840` |
| `mandatory_case_rows:E03` | Null/pruned transaction, timeout, confirmed-only or bundle Landed | `U` | Never infer failure, expiry clearance or successful fill | `docs/semantic-route-contract-20261127.md:841` |
| `mandatory_case_rows:E04` | Same final facts with different JSON order/retrieval time | `A` | Same evidence digest; first time retained; no duplicate effects | `docs/semantic-route-contract-20261127.md:842` |
| `mandatory_case_rows:E05` | Contradictory complete evidence, including stale revision | `R` | Conflict and wallet hold committed before refusal | `docs/semantic-route-contract-20261127.md:843` |
| `mandatory_case_rows:E06` | Finalized failure with measured F, no fill/tip/rent movement | `A` | Fee event once; zero position effect | `docs/semantic-route-contract-20261127.md:844` |
| `mandatory_case_rows:E07` | Error response guessed as chain failure; missing fee/debit | `U` | No fabricated fee-only evidence | `docs/semantic-route-contract-20261127.md:845` |
| `mandatory_case_rows:E08` | Actual finalized debit/fee over budget | `R` | Preserve audit claim and risk hold; do not rewrite budget or erase debit | `docs/semantic-route-contract-20261127.md:846` |
| `mandatory_case_rows:E09` | Finalized partial/extra input, below-floor output or wrong sell generation | `R` | Retain actual claim and wallet hold; no ordinary ApplyOutcome or fabricated complete fill | `docs/semantic-route-contract-20261127.md:847` |
| `mandatory_case_rows:E10` | Same valid evidence, execution time unknown then authentically enriched | `A` | Monetary digest/effects unchanged; append time annotation once and update attribution only | `docs/semantic-route-contract-20261127.md:848` |
| `mandatory_case_rows:E11` | Same evidence with contradictory known execution-time annotations | `R` | Reject ordinary attribution update, record time-review flag; do not alter accepted cashflows | `docs/semantic-route-contract-20261127.md:849` |
| `mandatory_case_rows:A01` | Buy with known target-ATA rent and transient wSOL L/R | `A` | Basis I+F+T; reserve asset separate; conservation equation exact | `docs/semantic-route-contract-20261127.md:850` |
| `mandatory_case_rows:A02` | Sell gross output positive but smaller than F+T | `A` | Positive gross price, negative net/PnL, real fill | `docs/semantic-route-contract-20261127.md:851` |
| `mandatory_case_rows:A03` | Rent refund incorrectly counted as sell proceeds | `R` | Separate principal ownership and flow required | `docs/semantic-route-contract-20261127.md:852` |
| `mandatory_case_rows:A04` | Priority fee charged both inside and after metadata F | `R` | No double-counting | `docs/semantic-route-contract-20261127.md:853` |
| `mandatory_case_rows:A05` | Wallet net offered without distinguishable gross/rent components | `U` | No guessed component values | `docs/semantic-route-contract-20261127.md:854` |
| `mandatory_case_rows:A06` | Full sell deletes token position but rent asset remains | `A` | Asset remains in inventory/recovery and is not silently expensed | `docs/semantic-route-contract-20261127.md:855` |
| `mandatory_case_rows:A07` | Complete valid native outcome; optional execution time/USD unknown | `A` | Native accounting once, explicit unknown time/USD, all negative time-unknown risk debits retained; projections/admission needing missing facts remain unavailable | `docs/semantic-route-contract-20261127.md:856` |
| `mandatory_case_rows:A08` | Exact price examples at 0/6/9 decimals and raw amounts above 2^53 | `A` | Rational SOL/token uses both scales; the three section 8 examples all equal 0.5; no floating-point reconstruction | `docs/semantic-route-contract-20261127.md:857` |
| `mandatory_case_rows:A09` | Wrap/swap/unwrap or rent principal counted twice | `R` | Economic I/O/L/R counted once; internal actions remain in trace facts, not duplicate PnL | `docs/semantic-route-contract-20261127.md:858` |
| `mandatory_case_rows:C01` | Existing v1 canonical data and digests after migration two | `A` | Bytes/values unchanged; no defaulted approval or basis rewrite | `docs/semantic-route-contract-20261127.md:859` |
| `mandatory_case_rows:C02` | v1 VERIFIED replay offered as v2-approved | `R` | Explicit legacy blocker, never invented simulation floor | `docs/semantic-route-contract-20261127.md:860` |
| `mandatory_case_rows:C03` | Unknown contract version or dropped-field decoder | `R/U` | Refuse writes; visible recovery blocker rather than omission | `docs/semantic-route-contract-20261127.md:861` |
| `mandatory_case_rows:C04` | Old unscoped live writer on an unrelated mint after cutover | `R` | DB-wide capability/role boundary, not only reservation collision | `docs/semantic-route-contract-20261127.md:862` |
| `mandatory_case_rows:C05` | V1/V2 owner attempt in different lock namespaces | `R` | Same advisory namespace/generation; simultaneous owner impossible | `docs/semantic-route-contract-20261127.md:863` |
| `mandatory_case_rows:C06` | Duplicate signature/origin or active mint across versions | `R` | Unified ownership/reservation uniqueness | `docs/semantic-route-contract-20261127.md:864` |
| `mandatory_case_rows:C07` | V1 ACCOUNTED buy still has an open generation | `U` | Legacy exit/review explicitly inventoried; no silent stranding/adoption | `docs/semantic-route-contract-20261127.md:865` |
| `mandatory_case_rows:C08` | Approval/evidence/apply transaction rollback, response loss/restart | `U/A` | Never resend; committed facts recover; trade/position/rent/PnL effects once | `docs/semantic-route-contract-20261127.md:866` |
| `mandatory_case_rows:C09` | Simulated request shares live order/mint identifiers | `R` | Separate simulation namespace; cannot fence/clear live claims | `docs/semantic-route-contract-20261127.md:867` |
| `mandatory_case_rows:C10` | Construct every supporting record in topological order, then alter a referenced payload or add an ancestor backlink | `A/R` | Valid DAG resolves; changed payload/hash or approval/evidence hash cycle rejected before approval | `docs/semantic-route-contract-20261127.md:868` |
| `mandatory_case_rows:C11` | Unknown/missing template tag, scalar type, optional encoding or unresolved prerequisite kind | `R` | Canonical encoding has one interpretation; unvalidated 64-hex strings never grant trust | `docs/semantic-route-contract-20261127.md:869` |
| `mandatory_case_rows:C12` | Metadata network fee uses invented destination/instruction index | `R` | Only typed RUNTIME_FEE/TRANSACTION_METADATA representation; amount equals metadata F | `docs/semantic-route-contract-20261127.md:870` |
| `mandatory_case_rows:C13` | Reserve creation/release, recreate same account or stale asset revision | `A/R` | Matching generation/evidence conserves principal; re-creation new generation; stale or duplicate release refuses without losing history | `docs/semantic-route-contract-20261127.md:871` |
| `mandatory_case_rows:C14` | Set-input permutations, duplicate members or noncanonical encoded order | `A/R` | Constructor permutations yield the same digest; duplicate members and unsorted canonical payloads refuse; semantic wire lists are never reordered | `docs/semantic-route-contract-20261127.md:872` |
