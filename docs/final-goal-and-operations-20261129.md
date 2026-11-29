# Nerau final goal and operations handoff

November 29, 2026, Asia/Jakarta. Author and integration owner: Buffey. This is an operations and domain-completion handoff for the next CLI agent, alongside Kenny's roadmap/integrated handoff, Napoleon's technical completion document and TroyHunt's security completion document. It does not replace those owners' decisions or the preserved acceptance ledger.

## 1. Current authority and the final outcome

**Implementation and validation are paused at the user's request.** The work delivered here is documentation and evidence indexing only. Reading this document, receiving the project, or seeing an earlier approval is not permission to start services, run another validation cycle, migrate data, contact a provider, retrieve credentials, sign, send, or trade. The CLI agent must use the separately agreed next scope and current user authorization. Do not replay an old controller or turn an example below into an automatic script.

The final goal is a maintainable, operator-controlled Solana system that can discover and observe exact assets and wallets, preserve evidence quality, reject unknown required safety facts, explain deterministic decisions, perform causal paper evaluation, and eventually manage separately authorized orders with exact-message validation, confirmation, durable accounting, recovery and independent exits. It must expose what it knows, what is missing, what actually ran and what it may do. A high score, LLM explanation, valid JSON record, positive backtest or process uptime is not execution authority.

There is no guarantee of complete onchain coverage, error-free operation, successful exits, accuracy of third-party labels, or profit. Capacity, latency, fees, slippage, account rent, outages, adversarial tokens and incomplete history remain constraints. Unknown or conflicting required evidence means HOLD/reject, not a default pass. Availability targets and economic acceptance bars require predeclared owner decisions; this handoff does not invent them.

### Supported breadth and explicit exclusions

| Requirement | Current boundary | Owner, dependency and next evidence/action |
| --- | --- | --- |
| Solana memecoin research, exact-mint inspection and KOL-triggered spot workflow | Implemented components and bounded offline evidence; incomplete required live safety data and no accepted production signing route. | Buffey implementation; Kenny freezes scope; Napoleon/Troy review. Complete G02–G11 in dependency order below and join actual evidence before activation. [S01–S09] |
| Discovery beyond tracked-wallet buys, creator/holder history, timing and narrative | Desired breadth; a method in the project skill is not an implemented adapter/gate. No blanket claim for trending, OHLCV, creator reputation, linked insiders or independent social demand. | Buffey plus data/contract owner: define each field's exact free source, coverage, units, freshness and consumer; integrate model/mock/adapter/gate-or-score/tests in a scoped change. G03/G04/G09/G11. [S04,S05,S16] |
| Solana perps | **Unsupported final-goal feature at this checkpoint.** Current executors implement SOL/token spot buy/sell, not margin accounts, leverage, funding, liquidation, reduce-only or venue reconciliation. Spot tests and wallet balances do not qualify perps. | Original user/Kenny must decide whether to commission a separate Solana-only venue scope. Before any implementation: freeze venue/program/version, collateral and position identity, mark/index/oracle semantics, funding/borrow/fees, margin/liquidation model, order lifecycle, reduce-only/close behavior, risk controls, exact accounting/recovery and independent test/operational evidence. No venue or strategy is selected here. [S09,S22] |
| Other chains | No EVM adapter or expansion in this handoff. No Solana key/address sent to an EVM wallet path. | Any later chain is a separate user scope; it cannot inherit Solana acceptance. Project constraints remain in force. [S22] |

## 2. Absolute locations and how to enter the project

| Location | Purpose and current limitation |
| --- | --- |
| `/home/kiki/Developments/nerau` | Project root; read current `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, `ROADMAP.md` and the specialist handoffs before editing. Kenny owns roadmap/AGENTS integration during this handoff. |
| `/home/kiki/Developments/nerau/cmd/nerau` | Normal application plus `inspect`, `research`, `wallet-study` parsers. No arguments starts the full runtime, not an inspection. [S01,S02] |
| `/home/kiki/Developments/nerau/cmd/nerau-paper` | Linux file-journal paper/observation CLI; separate from the normal application's PostgreSQL journal. [S13] |
| `/home/kiki/Developments/nerau/internal/{source,model,engine,ai,exec,pipeline,store,telegram,render,paperjournal,walletstudy}` | Source packages; see source register for the actual boundaries. |
| `/home/kiki/Developments/nerau/internal/config/config.go` | Authoritative configuration loader/validation. Normal startup can load the project's `.env`; inspection/research use `LoadWithoutDotEnv`. Do not open `.env` or print environment values to prepare a handoff. [S02,S03] |
| `/home/kiki/Developments/nerau/internal/store/migrations/0001_order_journal.sql` and `0002_buy_admission.sql` | Explicit journal/admission schema inputs; normal `NewPostgres` applies a different base schema. File presence is not migration deployment. [S10,S11] |
| `/home/kiki/Developments/nerau/docs` | Existing semantic route, trust-root, execution-time, admission, journal, research and wallet-study contracts. Their historical status text must be read with later additive evidence. [S16,S17,S21] |
| `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts` | Buffey's retained evidence and freezes. This absolute directory is referenced below as **B**; B is a reading abbreviation, not a shell variable or portable archive. |
| `/home/kiki/OpenBot/Shared` | Shared coordination and historical specialist inputs. Read `/home/kiki/OpenBot/Shared/AGENT_COLLABORATION.md`; do not treat every historical proposal as adopted. |
| `/home/kiki/.local/lib/nerau/buffey` and `/home/kiki/.config/nerau/buffey-telegram-binding.json` | Historically documented research-only binary/launcher and private binding. Current service/binary/recipient state was **not queried** for this document. Do not copy the binding/credential material into a CLI bundle. [S17] |

The project-relative files Kenny and the specialists create during this paused handoff are the CLI entry set. Their final filenames/hashes are integrated by Kenny; do not guess missing filenames or substitute this document for either specialist report. Evidence outside the repository must be supplied as a hash-verified bundle before an agent on another machine can rely on it. A path on this host is not proof it was transferred.

## 3. What has actually been accepted

### G01: bounded offline execution and independent acceptance are complete

The additive ledger event at **B**`/fixed-provider-auth-integration-r2-20261128/acceptance-ledger-r2-g01-joined-20261129.json` has SHA-256 `28b1f43e54756e33431ac01c1a2a4991a2c30b72d5a90ed0f543ee0621c85b02`. It records the exact five-file cycle-3 packet, both independent dispositions and Kenny's joined acceptance. It does **not** accept the whole project or all F2/DB/runtime requirements.

| Phase | Actual cycle-3 result | Scope of evidence |
| --- | --- | --- |
| Format-write | PASS, exit 0 | Approved five source paths only. |
| Format-check | PASS, exit 0 | Same scoped candidate. |
| Ordinary tests | PASS, exit 0 | Exact 2,885 named run/pass events and one package PASS; no missing/extra/duplicate/fail/skip event. Not the whole repository test suite. |
| Race tests | PASS, exit 0 | Same exact event oracle; actual child elapsed about 271.5 seconds under the amended 600-second parent timeout. No blanket race-freedom claim. |
| Vet | PASS, exit 0 | Frozen scoped package command; not a production deployment test. |

Accepted candidates: `internal/store/journal_decode.go`, `journal_decode_test.go`, `orders.go`, `orders_test.go`, `orders_recovery_test.go`. Snapshot/projection read policy was adopted as `F2A_ORDER_JSON_READ_V1`, contract SHA-256 `b41793a81e4ed25816ec2f0b7f925c840cbc0813f94c56a490b4194710097256`: 32,768/4,096 **raw operating caps**, closed grammar and validated legacy-read preservation. Sample projection measurements or compact serializer envelopes are not universal raw bounds. Do not silently extend this grammar to every JSONB column. [S10,S11,E01–E04]

Engineering acceptance: Napoleon `review.md` SHA-256 `0e35008debcd0f3a8aa4c88ce0ae76a7f4b8922e881233b7a87618fc763ec2e4`, 70-file manifest `046a6b526f4e4c368cab8900d04051ff15b2b446353b5dc52f90e24869e0c5f5`. Security acceptance: Troy's `security-disposition.md` SHA-256 `c4d697dd74cf00d47d08ef249262d8b1cd4afcca3f9fc12b26e034f131aed6ca`. Kenny's join is recorded in that additive event; this handoff does not redo either audit. [E01–E04]

**Validation authority is exhausted:** cycle 1 stopped before native commands; cycle 2 consumed four commands including its retained race timeout, with vet unrun; cycle 3 consumed five. Cumulative 9/9 commands, all three cycle slots consumed, zero remaining. Historical failure receipts remain failures. There is no retry, fourth cycle, cache reuse, extra timeout or old R2 measurement permission left. The CLI agent needs a new explicit bounded validation scope; ordinary project build instructions do not reset this budget.

### Keep these proof levels separate

1. **Implemented:** source exists; comments and signatures do not establish operational correctness.
2. **Accepted offline:** source-bound finite commands and reviews passed within their exact inputs. Earlier harness/F1-A/account-state evidence retains its narrow limits; mocks, nil preconditions, one-worker joins and in-memory stores do not become socket/persistence proof.
3. **Synthetic database proof:** historical disposable PostgreSQL migration, lock, rollback, client/process interruption and server-restart receipts exist in the journal integration history. They are not proof of today's target, candidate, schema, users, backup restore or application cutover. Do not recreate the removed rehearsal target. [S21]
4. **Actual read-only observation:** historical provider requests may establish the returned subset at their timestamp. They do not establish all fields, current entitlement, executable liquidity or trading readiness. G11 requires its own current scoped proof.
5. **Real operation:** current target/binary/config/role identity, coherent recovery, sustained operation and operator response must be proved separately. They were not inspected or activated here.

## 4. Preserve the complete readiness inventory

The original **205 rows** remain at **B**`/fixed-provider-auth-integration-r2-20261128/acceptance-ledger-r2.json`, SHA-256 `5cdebcd6a43f4b29d102d9beabc2f35b36f88bc65049b27fb42e86deb2a2017a`. Ordered `row_key` values are authoritative: 23 inherited stage rows, 29 named-record rows, 78 whole-profile cases, 54 local controls and 21 dependency/limit rows. These are different inventories, not a completion denominator. Do not report a completion percentage or count definitions as accepted behavior.

The additive cross-reference **B**`/final-goal-operations-handoff-20261129/ledger205-cross-reference.json` lists every ordinal/key, full original-row digest, original owner/effect fields and inheritance pointer. It is an index, **not 205 new verdicts**. Preserve nested `historical_parent_row` and effect names (`expected`, `required_effect`, `expected_result`, `expected_effect`) as well as the row keys. Use the original row in full when implementing its acceptance; do not replace it with this gate summary. The base ledger and prior overlays were not rewritten.

| Gate | Current disposition, owner | Exact prerequisite and next action; acceptance evidence |
| --- | --- | --- |
| G01 | Accepted bounded five-phase offline packet. Buffey implementation; Napoleon engineering; Troy security; Kenny join. | Retain E01–E04, candidate and all failures. No more execution under its consumed grant. |
| G02 / F1-B | OPEN historical lineage/dataset. Kenny/data owner; Buffey integration; Troy interpretation. | Identify immutable export paths/hashes, target/identity, cutoff, coverage, missing history, fees/rent and basis provenance. Validate a scoped dataset only after its admission decision. Passing a test called `HistoricalBasisRemainsOpen` does not close this gate. |
| G03 | OPEN typed-record contracts. Kenny contract/scope; Buffey implementation; Napoleon/Troy acceptance. | `SimulationCoverageV2` empty/multiplicity semantics and exact source slice remain unresolved. `SimulationV2.CoverageDigest` and a valid state-delta leaf do not resolve that missing record or trust graph. Do not invent the decision or reopen accepted account-state work. [S12] |
| G04 | OPEN trust closure/exact simulation. Kenny/source owner; Buffey/Troy. | Freeze source/program/runtime/ABI/policy/closure and independent exact-message simulation inputs, resolution/lookup accounts, reference graph and freshness. Reject unknown routes; source descriptors/digests alone grant nothing. [S09,S12,S16] |
| G05 | OPEN finalized accounting components. Kenny contract scope; Buffey; Troy. | Freeze finalized success/failure, gross token/native flows, base/priority fee/tip/rent/reserve evidence and integer arithmetic. Preserve accepted F1-A overlay guards; no synthetic caller can self-attest facts. Unknown components stay held. [S10,S12,S16] |
| G06 | OPEN pre-JSONB writer provenance. Buffey inventory/integration; Kenny/target owner; Troy. | Choose admitted typed-only or explicitly needed raw/import boundary; supply actual producer/dispatcher/principal/exclusion proof and coherent writer/read/recovery cutover. Apply section 7's three documentation corrections without altering the frozen inventory. [E05–E06] |
| G07 | OPEN isolated DB/restart/restore. Kenny/target owner; Buffey authorized execution; Napoleon/Troy acceptance. | Freeze exact isolated DB/schema/roles/sessions/faults, historical fixture and cleanup; separately approve fresh-process, external server restart and restore. Preserve all old evidence; no application DB inference or destructive cleanup by default. [S10,S11,S21] |
| G08 | OPEN positive persisted application path. Buffey after frozen scope; Napoleon/Troy; Kenny. | Prove listener→gates→settings/admission→journal/fence→single dispatch→finalized evidence→atomic accounting→restart recovery, plus cancellation/owner loss and independent exits. Existing refusal-only socketless harness is insufficient. [S01,S06–S11] |
| G09 | OPEN causal replay/paper evidence. Kenny contract/data owner; Buffey; Napoleon/Troy. | Freeze event vs arrival time, ordering, gaps, costs, completeness, retention, chronological holdouts and admission criteria before evaluating. Local synthetic paper journal is not a live-market paper track. [S13,S15,S16] |
| G10 | OPEN load/observability. Kenny workload owner; Buffey. | Freeze representative workload, CPU/RAM/disk/network budgets, queue/backpressure, provider/notifier limits and acceptance bars; collect distributions and effect counts, not one fast sample. No new benchmark in this handoff. [S04,S06,S18] |
| G11 | OPEN actual provider observation. Kenny/account owner and secure provision owner; Buffey after a new grant. | Current lawful free/quota/no-spend attestation, exact binary/profile/input/mint/attempt budget and separately provisioned capture credential. A historical 403 or syntactic source descriptor is not eligible access. Do not retry old attempts or rotate identities. [S14,E01] |
| G12 | OPEN platform/physical applicability. Kenny/original scope owner. | Decide target platform/filesystem and applicability of foreign-UID, Darwin and real power-loss cases. Document exclusions with rationale; skipped/unsupported cases are not PASS. [S13,S21] |
| G13 | Existing automation retained; no new blanket acceptance. Kenny; Buffey integration. | Preserve existing observer/local scripts; bind actual workflow revision, trigger, cancellation, bounded effects and receipts if separately scoped. No duplicate poller, scheduler or autonomous model loop. |
| G14 | OPEN final joined receipts. Buffey handback; Napoleon engineering; Troy security; Kenny join. | Fresh source/binary/config/input/operator identities and every applicable original oracle, unresolved findings and operational gates. Only the four-owner handback in section 15 can recommend the next user-approved stage. |

## 5. End-to-end workflow: existing path versus completion path

Each row is an operational requirement. The next CLI agent must preserve deterministic refusal and replace a component only in a frozen scope; it must not wire these rows opportunistically into a live route.

| Stage | Source/current implementation | Required completion, owner/dependency and measurable evidence |
| --- | --- | --- |
| Asset and wallet identity | Exact Solana mint required by inspection; wallet list and WS subscriptions drive KOL discovery. [S02,S04] | Buffey/data owner, G02/G03/G11: bind chain/genesis/network, mint/token program, wallet/account ownership, source identity and time. Reject names/tickers as identity; verify candidate wallets before confluence. No wallet promotion from a reported win rate. |
| Observation and reconnect | WS logs + RPC transaction resolution; Redis signature/window state. Listener's token/quote balance co-movement remains a heuristic. [S04,S19] | Buffey, G08/G09/G11: retain semantic swap attribution, instruction/signature identity, source slot/block time and arrival time, finality/reorg/version rules, persistent catch-up/dedupe and explicit gap behavior. Demonstrate restart/reconnect without duplicate economic events or hidden gaps. |
| Public market/security/holder/attention data | Parallel market, security, bubble and virality interfaces; exact mint/pair checks and missing-field rejection. [S04,S05] | Buffey/data owner, G03/G11: qualify each field through complete model→mock→adapter→consumer→test path. Bind observation/retrieval/expiry and coverage; adversarial metadata stays inert. No FDV as circulating cap, largest accounts as holder coverage, paid boost as independent demand, or authority parsing as extension safety/sellability. |
| Deterministic decisions | Confluence and cooldown, hard gates before four-weight score (30/20/30/20); rejected candidates return before advisory. [S05] | Buffey/Kenny, G03/G08/G09: version config/settings, units, freshness and evidence; prove every missing/malformed/stale/conflicting case refuses, and score cannot override a gate. A score is not a calibrated probability. |
| Optional advisory | Tool-free, restricted numeric explanation after deterministic approval. [S20] | Operator/secure provision owner and Buffey: leave disabled unless existing free access is verified and separately authorized. Prove no gate, score weight, size, stop, exit, signing or settings mutation; failure leaves verdict unchanged. No CLI/tool/runtime agent as trading advisor. |
| Final admission/approval | Pipeline rechecks settings/freshness/risk; private admission adapter and durable setting/admission types exist. Normal runtime still uses the legacy executor path. [S06,S07,S11] | Buffey, G03–G08: bind exact operator/settings revision, intent/message/policy/expiry, risk reservations, ownership and cancellation before effects; make final pause/settings/recovery check effective at the actual dispatch boundary. Human policy approval is distinct from a signal's `Approved` flag. |
| Quote, semantics and simulation | Legacy Jupiter V1 builder obtains quote/swap but refuses assembled transactions before signing. Private staged executor has injected fake dependencies, no production caller. [S09] | Buffey plus contract/source owner, G03/G04: trusted versioned allowlist and exact-message independent simulation; check program/instruction/lookup closure, recipient/payer/mints, quantity/min-out/debit/fee/tip bounds, network/blockhash/height/slot and authority changes. Preserve refusal until all dependencies join. Endpoint change alone is not completion. |
| Preparation, fence, single send | Journal has typed states and revisions; private stage sequences intent→validation/sign→PREPARED→committed fence→send. PREPARED includes the public signature, so cannot be asserted persisted before signing under this model. [S09,S10] | Buffey, G04/G06–G08: exclusive owner, durable intent and public preparation, newly committed fence before one dispatch, retained local signature/message on lost response, no persisted private signed payload without a new explicit policy. Lost fence/commit, cancellation or ambiguous send means reconcile, never blind resend. |
| Confirmation and outcome | Legacy fill verifier and identity guards are components; confirmed response/bundle acknowledgement is not final component-level accounting. [S09,S10] | Buffey/Troy, G05/G08: authenticated exact signature/message/intent/network, finalized status, token/account coverage and integer balance flows. Chain failure creates the measured fee effect, not a fabricated fill. Missing/contradictory evidence stays unknown and blocks dependent actions. |
| Durable accounting | Journal `ApplyOutcome` code supports atomic ledger effects; normal buy/manual sell/autonomous exit still reach separate legacy writes. [S06,S08,S10,S11] | Buffey/target owner, G02/G05–G08: cut buy, sell, position reads, risk totals and recovery over together. Prove exactly one event, fee and position effect on replay/uncertain commit; exact generations/quantities, reservations and history compatibility. Never combine float UI values with canonical integer accounting as if equivalent. |
| Startup/recovery | Normal main constructs the key-bearing builder before pipeline reconciliation. Legacy reconciliation scans saved positions, not the complete journal recovery inventory. [S01,S08] | Buffey, G06–G08: verify network/wallet/schema, acquire owner and complete all paused recovery pages/holds before key construction, ingestion or new buys. Revalidate the inventory at cutover; a cursor is not a stable multi-page snapshot under active writers. No restart-based uncertainty clearing. |
| Risk and exits | Monitor runs separately from engine pause; stop/take-profit/trailing/max-hold/security review and process-local suppression exist. W7's autonomous writer is `exitPosition`. [S08] | Buffey, G05–G10: preserve active monitoring during buy pause, nullable USD with native accounting, unknown-basis alerts, held-token isolation, bounded provider/notifier delays, exact sell generation/quantity and durable no-second-sell protection. Test price outage including the supplied simulator's behavior, not just fake executors. Monitor activity does not prove an executable exit while signing is refused. |
| Operator feedback and lifecycle | Private Telegram controls, JSON logging and a joined pipeline run loop exist; top-level failure and durable alerts remain separate acceptance. [S01,S06,S18] | Buffey/operator, G08/G10/G14: authenticated pause, pending-order/hold visibility, no secrets, bounded alert delivery/retry policy and process join under failure. Persist action/revision/audit outcome. A Telegram message or counter is not a durable trade receipt. |

## 6. Data and provider prerequisites

This is a source-bound inventory, not a fresh provider recommendation or entitlement check. No internet request was made for this handoff. Free access must be reverified for the exact method, target, quota and account before a future authorized capture. Never create paid accounts, keys, trials or activation charges by implication; a free website is not a free programmatic API.

| Data/surface | Existing source evidence | Required owner input, missing facts and next action |
| --- | --- | --- |
| RPC/WS identity, account state, supply and transactions | `internal/source/listener.go`, `rpc.go`, `security.go`, `holders.go`; `SOLANA_RPC_URL`/`SOLANA_WS_URL`. [S04] | Kenny/provider owner: admitted endpoint/network/genesis, legal free methods, quotas/archive history/WS limits. Buffey must measure coverage, min-context/finality, timestamp/slot and body limits. A blocked/oversized scan remains unavailable. |
| Market and SOL/USD | Keyless DexScreener exact Solana base mint/pair; selected-pool data and local acquisition time. [S04,S17] | Data owner: actual field presence, cap vs FDV definitions, pool selection/completeness, historical conversions and executable depth. Pool creation is a token-age lower-bound proxy; local retrieval time is not upstream update time. Buys require current native conversion; missing sell conversion can remain null. |
| Contract safety/sellability/tax | Public RugCheck + direct mint/freeze authority reads. [S04,S05] | Buffey/data owner: independently justified sellability/tax/extension behavior. Required unknown fields remain rejecting; do not call a missing warning “safe.” |
| Holders/insiders/clusters | RPC owner aggregation can reconcile exact raw balances to supply; linked cluster/insider provenance remains incomplete. [S04] | Data owner: verified exclusions, token account/owner coverage and time, account extensions, linked-actor methodology. Owner count is not unique humans; no largest-account substitution. |
| Attention/creator/timing | Paid boosts can be attributed advertising; no complete independent mentions/creator/OHLCV contract from these interfaces. [S04,S16] | Kenny/Buffey: decide required fields and versioned evidence; distinguish optional unavailable scoring from required safety failure. No method in a playbook creates data that the source does not return. |
| Dedicated paper observation capture | Observation V2 path uses its own Helius RPC boundary and normalized-only retained projections, distinct from generic `source.New`. `HELIUS_API_KEY` is capture-only. [S13,S14] | Account/secure provision owner: free entitlement/quota, exact credential provision and new attempt scope. Preserve approved NORMALIZED_ONLY retention; do not add raw provider-body capture to solve G06. Old capture permission is consumed. |
| Jupiter/Jito/RPC fill path | Existing legacy quote/swap/tip/status/verification code; all assembled V1 signing remains refused. [S09] | Contract/provider owner: current version/route/fee/terms evidence and independent semantic acceptance before any endpoint/code change or activation. No key, fee payment or transaction now. |
| Wallet study | File-only manifest/evaluator and versioned protocol. [S02,S15] | Data owner: complete admitted local captures/window/cutoff, account scope, opening inventory, all costs and classifications; Buffey reconstructs with unknown reasons. Candidate count, provider-reported win rate and address shape do not qualify a copier. |
| AI/Telegram | Optional Xingchi explanation; private operator Telegram. [S18,S20] | Operator: secure provision and free-access decision, private recipient pairing, data retention/privacy and alert consent. Neither is a mandatory market data provider. |

### Evidence quality required for each admitted field

Owner: Buffey with the data/contract owner; dependencies G02/G03/G04/G09/G11. For each field bind exact asset/network, source/method/profile, raw-versus-normalized retention level, units/decimals, returned scope/completeness, source slot/time if available, retrieval/arrival/evaluation clocks, expiration/age calculation, cache semantics and unavailable/conflict reasons. Keep original immutable capture references only when authorized, with hash/byte count and access/retention controls. No hash authenticates the source by itself. Test zero versus absent, duplicate/malformed values, nonfinite/overflow, future/stale clocks, substitutions, truncated responses and partial pagination. The expected effect is refusal or explicitly unavailable output, with no signing/accounting effect.

## 7. G06 corrections carried forward without changing its frozen packet

Troy's finished review **E06**, SHA-256 `62ac02d5c6a5e1bea9f295bb20ea36d723e775637831ea95ece58080c9c0e9d2`, requests three documentation corrections. The original four inventory files remain frozen; this section is the new corrected operational interpretation. It is not G06 closure or a new raw-capture policy.

### 7.1 Controlled typed-only remains a valid option

An original-byte or duplicate-origin claim without the necessary pre-normalization bytes remains UNKNOWN. **Missing upstream raw capture alone does not disqualify a selected controlled-typed producer boundary.** G06 still needs actual producer/dispatcher/principal and bypass-exclusion evidence plus its existing history-preservation, recovery and coherent-cutover acceptance. Unknown historical origin retains UNKNOWN/hold/F1-B handling; do not reconstruct original JSON from JSONB.

Raw-evidence items E2/E3 and negative cases N1/N2 in the old inventory are conditional on the claimed raw origin or an actually selected raw/import ingress. They do not require retention of every SQL argument/provider response. Neither typed-only nor raw/import has been selected here. Kenny and the authorized target/data owners must freeze that decision; Buffey maps it and Troy accepts its stated boundary.

### 7.2 Complete source-known writer and dispatcher map

| Writer | Typed payload → actual SQL sink | Dispatchers and remaining qualification |
| --- | --- | --- |
| W1 | `OrderIntent`/attempt and `OrderProjection` → journal INSERT, `orders.go:341–343`. | `CreateIntent→createIntentTx`; admission's `AdmitBuy` also reaches it. Private stage callsites do not prove normal runtime integration. |
| W2 | Validated attempt → snapshot UPDATE, `orders.go:246–269`. | `mutate/saveJournal` transition paths; projection not silently rewritten. |
| W3 | Conflicting `OrderEvidence` → conflicts claim JSONB, `orders.go:521–525`. | Quarantine/evidence conflict path; adjacent grammar, not a new F2 snapshot allowance. |
| W4 | Normalized `admissionBinding` → admission JSONB, `admission.go:58–75,197–204`. | `AdmitBuy`, private admission adapter; actual production dispatcher unknown. |
| W5 | Typed nullable quote → journal outcome trade, `orders.go:724–725`. | `ApplyOutcome`; exact selected driver/session representation not observed. |
| W6 | Typed nullable quote → journal outcome position, `orders.go:731–732`. | Same atomic outcome path, different column/effect. |
| W7 | Trade quote → legacy `SaveTrade`, `store.go:281–289`. | Pipeline buy/manual-sell callers at `pipeline.go:375,455` **and autonomous `positions.go:308–348` `exitPosition`, calling `SaveTrade` at348**. Same SQL sink/eight-site count; actual PG configuration/execution not proved. |
| W8 | Position quote → legacy `OpenPosition`, `store.go:329–339`. | Pipeline position creation; must cut over coherently with W7 and journal consumers. |

These are eight source-known mutation sites, not a universal list of deployed actors. Source-read proof cannot exclude a migration/import/maintenance client or a role able to disable a trigger. Test-only direct INSERT/`jsonb_set` fixtures are not deployed writer authorization. [S06,S08,S10,S11,E05–E06]

### 7.3 Consistent byte domains

| Domain | Meaning; evidence limits |
| --- | --- |
| D0 | Original external/request/import bytes **before the first parse/normalization**. Only these can support a claimed upstream raw duplicate spelling/origin. |
| D1 | Typed Go values after parsing/normalization. Lost duplicate spellings cannot be recovered here. |
| D2 | JSON payload bytes: local `json.Marshal` output or driver-produced JSON payload. Name which producer and exact hash/byte-count domain. |
| D3 | Selected encoded JSONB parameter representation. For non-null payload, text carries JSON bytes; pinned pgx binary encoding adds its version prefix. This is **not an entire PostgreSQL packet**. SQL NULL/no payload is separate. |
| D4 | Server JSONB value, already normalized. Triggers operate here, not on original raw spelling. |
| D5 | Readback/decoded application value; reserialization is not D0/D2/D3 evidence. |

The pinned pgx source distinguishes payload append from binary prefix; it does not attest the actual selected codec/format/protocol/session. A future claim must bind the domain/format/count, source/binary/profile and request/transaction/column/session linkage. Do not label different bytes with one hash. Preserve NORMALIZED_ONLY capture restrictions and do not collect new payloads now. [E05–E06]

### 7.4 Exact outstanding target-owner inputs

Kenny/authorized target owner supplies, with access-authorized redacted attestations: target host/database/schema/search_path and timestamp; admitted process/job/client→producer→dispatcher→authenticated DB principal→relation/column/operation matrix; deployed binary/source/profile/codec identities; schema/migration checksums; relation/function/trigger owners and enabled state; memberships, ACLs, create/alter/drop/disable/replace and maintenance privileges; external/import/backup/restore actors or justified exclusions; historical population/cutoff/lineage and retained unknowns. **`nerau.order_writer` is a business order ID, not a DB user.** An advisory lock/private field does not prove ACL enforcement. Do not request DSN/password/key values in a handoff.

Buffey then prepares a small approved source/DB evidence scope, including bypass negatives and coherent read/write/owner/admission/accounting/recovery effects. Napoleon reviews engineering; Troy reviews security/coverage; Kenny joins before closure. Real target checks and fault/restore tests remain separate G07 authorization. No JSONB conversion or schema change follows from the documentation correction.

## 8. Configuration, credentials and runtime resources

All names below come from source/config or deployment scaffolding; **no current values were read**. A key name is not proof a key exists or permission to retrieve it. Provision only what the chosen stage needs through approved secure tooling; never paste credentials into CLI prompts, source, argv, logs, handoff bundles or model context.

| Group | Names only | Owner/dependency and required action/evidence |
| --- | --- | --- |
| Process | `NERAU_ENV`, `NERAU_LOG_LEVEL` | Operator/Buffey, G10/G14: pin mode, binary hash, config fingerprint and secret-safe logs. |
| Redis | `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` | Target owner, G07/G08: isolated namespace/role, one admitted writer, retention/eviction/restart and window/dedupe behavior. Full no-argument runtime requires Redis even with mocks. |
| PostgreSQL | `POSTGRES_ENABLED`, `POSTGRES_DSN`; Compose inputs `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | Target owner, G06/G07: identity/schema/role/ACL/TLS/backup scope first. Constructor can change base schema; normal startup is not a read-only health check. |
| Source selection | `SOLANA_WS_URL`, `SOLANA_RPC_URL`, `SOLANA_RECONNECT_MIN_MS`, `SOLANA_RECONNECT_MAX_MS`, `DEXSCREENER_BASE_URL`, `RUGCHECK_BASE_URL`, `USE_MOCK_SOURCES`, `HTTP_TIMEOUT`, `SEED_KOL_WALLETS` | Provider/data owner/Buffey, G03/G08/G11: freeze source boundary, freshness/quotas and distinct research/live wallets; unknown required facts keep rejecting. |
| Trigger and gates | `TRIGGER_WINDOW_SECONDS`, `TRIGGER_MIN_KOLS`, `LIMIT_MAX_TOKEN_AGE_MIN`, `LIMIT_MIN_LIQUIDITY_USD`, `LIMIT_MIN_VOLUME_5M_USD`, `LIMIT_VOLUME_SURGE_PCT`, `LIMIT_MIN_LP_LOCKED_PCT`, `LIMIT_MAX_TAX_PCT`, `LIMIT_MAX_DEV_HOLD_PCT`, `LIMIT_MAX_TOP10_PCT`, `LIMIT_MAX_INSIDER_PCT`, `LIMIT_MAX_CLUSTER_PCT`, `LIMIT_MIN_MENTIONS_15M`, `LIMIT_MIN_SCORE`, `ANALYSIS_WORKERS` | Contract/operator owner/Buffey, G03/G09/G10: version and validate, preserve deterministic hard gates/units. Do not loosen values to produce passes. |
| Exposure/exits | `RISK_MAX_OPEN_POSITIONS`, `RISK_MAX_EXPOSURE_SOL`, `RISK_MAX_DAILY_LOSS_SOL`, `RISK_MAX_POSITION_SOL`, `RISK_STOP_LOSS_PCT`, `RISK_TAKE_PROFIT_PCT`, `RISK_TRAILING_STOP_PCT`, `RISK_MAX_HOLD_MINUTES`, `RISK_MONITOR_SECONDS`, `RISK_STALE_DATA_MINUTES` | Operator/Buffey, G05/G08/G09: choose explicitly and prove current/persisted totals and exit behavior. This document selects no trading values. |
| Execution | `TRADE_ENABLED`, `TRADE_DRY_RUN`, `TRADE_WALLET`, `TRADE_PRIVATE_KEY`, `TRADE_AMOUNT_SOL`, `TRADE_SLIPPAGE_PCT`, `TRADE_JITO_TIP_SOL`, `JITO_BLOCK_ENGINE_URL`, `JITO_TIP_FLOOR_URL`, `JUPITER_BASE_URL`, `JUPITER_API_KEY`, `JUPITER_MAX_PRICE_IMPACT_PCT` | User/operator/secure provision owner, G04–G08/G14: remain disarmed for this handoff. Config validation even requires wallet/key when `TRADE_ENABLED=true` in dry-run; do not use that route as a key-free paper run. |
| Advisory | `XINGCHI_AI_ENABLED`, `XINGCHI_UPSTREAM`, `XINGCHI_API_KEY`, `XINGCHI_MODEL`, `XINGCHI_TIMEOUT` | Operator, G10/G14: disabled unless separate free-access/privacy authorization. No paid fallback or CLI agent execution. |
| Telegram | `TELEGRAM_BOT_TOKEN`, `TELEGRAM_ADMIN_CHAT_ID` | Operator/secure provision owner, G08/G10: verify positive private-chat identity, non-bot sender, pairing and one authorized recipient. No unsolicited test messages. |
| Capture/test-only | `HELIUS_API_KEY`; `NERAU_TEST_POSTGRES_DSN` | Capture secure owner versus isolated-test target owner: distinct grants. Never point test DSN at the application ledger or substitute it for live config. Capture credential is not a general market/execution entitlement. |

Config validation in [S03] is the source of truth, including finite/range checks; defaults in old docs are not a second policy. Current inert defaults are mock sources, trading disabled, dry-run enabled, AI disabled. An `.env` is not a safe universal launcher: normal startup loads it, research/inspect do not. Source selection and persisted operator settings both need version/fingerprint binding. Private-chat pause/resume must have an actual settings store; absent persistence is not a durable control.

Future isolated PostgreSQL fixture plans must also account for the **test-only names** `NERAU_ADMISSION_POSTGRES_TEST_APPROVED`, `NERAU_SETTINGS_POSTGRES_TEST_APPROVED`, `NERAU_ADMISSION_RESTART_PHASE`, `NERAU_ADMISSION_RESTART_SCHEMA`, `NERAU_JOURNAL_RESTART_PHASE`, `NERAU_JOURNAL_RESTART_SCHEMA`, `NERAU_JOURNAL_FAULT_HELPER` and `NERAU_JOURNAL_FAULT_SCHEMA`. Their existence or an environment flag is not user approval. The restart fixtures accept explicit prepare/recover/cleanup phases; cleanup is destructive to the named owned schema, and the fixture itself does not restart the server. A new offline plan must exclude unintended inherited DB/fixture variables; a future DB plan must bind their exact target and actions. Do not execute a helper directly or set an approval flag to remove a skip. [S24]

### Toolchain and host decisions

| Requirement | Current evidence | Owner/dependency and next action |
| --- | --- | --- |
| Reproducible Go build/test | Module declares Go 1.27; accepted offline commands bind `/usr/lib/go`, `/usr/bin` toolchain, module cache, CGO/compiler closure and exact read-only mounts. [S23,E01] | CLI/Buffey with Napoleon: rebind source, dependency sums and toolchain before a newly approved check; do not execute/download/install now or assume Docker matches accepted CGO/race conditions. |
| Container target | Dockerfile builds Linux normal CLI only with CGO disabled; Compose defines Redis7, PostgreSQL16, volumes and restart policy. [S23] | Kenny/deployment owner: choose target, immutable image/binary identity, non-root UID, network/TLS/secrets, resource limits and journal/paper packaging. Scaffolding is not a built or deployed image. `docker compose up` starts DB/app effects and requires separate approval. |
| Filesystem/durability | Linux paper journal uses private owned regular files, locking, replay and durability reports. [S13] | Target owner, G07/G12: freeze filesystem/mount/ownership/fsync semantics, free space and failure/restore scope. Process-local sync proof is not physical power-loss proof. |
| CPU/RAM/disk/network | Worker/channel/body/time/cache bounds exist; representative resource envelope not accepted. [S04,S06] | Kenny/workload owner, G10: specify per-stage throughput, latency percentiles, capacity, disk/evidence/cache retention, quota and alarm bars before tests. Cold-build timeout history is not runtime performance evidence. |
| Time | Decisions use local timestamps plus source context where present. [S03–S05,S12–S14] | Operator/target owner: time source, UTC logging/clock-skew policy and source-vs-arrival-vs-evaluation lineage; test expired/future/unknown clocks. Do not infer trusted chain observation from wall clock. |
| Backups/rollback | Named Compose volumes are persistence, not backups. Historical journal doc requires restore/reconciliation. [S21,S23] | Target/data owner, G07: isolated encrypted backup destination, retention/access, RPO/RTO, restore target, migration compatibility and cleanup approval. Rehearse restoration with intervening chain activity held, not just binary rollback. |
| Monitoring/alerts | JSON logs, counters and Telegram notifier exist; source/capture status has explicit unknowns. [S01,S13,S18] | Operator/Buffey, G10/G14: health vs readiness, stale/gap/429/failure/disk/hold/owner-loss/uncertain-commit alarms, severity/recipient/ack/escalation, bounded notifier delay, and alert-outage behavior. A send attempt is not an acknowledged alert. |

## 9. Measurable stage gates

These are proposed completion criteria for the existing goal, not a new approval or a claim that rows passed. Kenny must bind their exact workloads, targets and thresholds to the original row oracles before the CLI agent executes anything. A later stage cannot inherit missing evidence from an earlier one.

| Stage | Prerequisites and owner | Required evidence; stop condition |
| --- | --- | --- |
| Ready for a new offline implementation/test slice | Kenny freezes G03 decisions/exact files/contracts/commands; Buffey receives new scope; Napoleon/Troy review plan as assigned. | Hash-matched baseline/oracles/dependencies; finite commands/cycles/timeouts; isolation/no-network/no-secret boundary; expected negative effects and test event sets. Missing decision, drift or exhausted budget means no execution. |
| Ready for read-only live observation | Provider/account/target owner supplies G11 free entitlement, exact mint/profile/binary/credential/attempt/retention grant; Buffey executes only that slice. | No signer/funded wallet/DB writer; actual status and missing fields; bounded requests/latency/body/quota; source/network/time binding and secret-safe receipt. 403/429/auth/TLS/partial data yields explicit unavailable/HOLD without workaround. |
| Ready for causal replay and synthetic paper | G02/G09 immutable data, cutoff, event/arrival order, cost and evaluation protocol; Buffey/contract owner. | Deterministic replay/state/receipt digests, chronological train/validation/holdout separation, no lookahead/survivorship leakage, explicit gaps and residuals; exact fees/tips/rent/slippage/latency/liquidity assumptions. Report rejects/unknowns, fills vs no-fills and capacity. Fixed-price synthetic journal pass only qualifies that model. |
| Ready for paper using actual market observations | Qualified source coverage plus G08-like lifecycle/holds in paper mode, G09 policy and G10 workload/alerts; separate permission for continued observation. | Time-linked observations, simulated executable depth and costs with conservative missing treatment, equity/drawdown/net expectancy and sample uncertainty, exposure/turnover/failed-order and audit metrics, no wallet signing/broadcast. Predeclared economic criteria and out-of-sample sample size must be supplied, not invented after seeing results. |
| Ready for isolated persisted application rehearsal | G03–G06 contracts and coherent candidate; exact G07 target/roles/schema/fault/cleanup/restart/restore grant; G08 plan. | Real isolated public API→DB effects, old/populated fixtures, all recovery pages, concurrency/ownership/cancel/lost-response/uncertain-commit/process-death/server-restart/restore cases and zero forbidden side effects. Test skips, empty-only fakes and manual unlocks cannot substitute. |
| Ready to request funded activation | All applicable 205-row oracles and G02–G12/G14 accepted; operator has target/resource/backup/alert/incident runbooks, qualified exact route and finalized accounting; four-owner review complete. | Current byte-bound joined PASS evidence, explicitly reviewed residual limits, secure wallet/operator identity and exact independent user authorization for network/asset/size/loss/attempt/time/stop scope. This document supplies none of those trading bounds or activation permission. |

For wallet selection and paper evaluation, report net expectancy, realized/unrealized native accounting, drawdown, liquidity/capacity, latency, failure/unknown/rejection rates, maximum exposure and audit quality alongside win rate. Preserve open/unresolved episodes and fees; no zero-cost unknown basis. A study screen is not permission to copy a wallet or promote rules to live use. [S15,S16]

## 10. Future conditional start and observation runbook

**Owner: CLI/Buffey, supervised by Kenny and the operator. These steps are not executed now.** Every launch needs its own granted stage, accepted binary/config/input identities and output locations; do not silently reuse a past invocation, output directory or test authority. Start with the lowest-effect mode that answers the scoped question.

1. Read the frozen handoff/ledger and compare local source/dependency/evidence hashes. Record missing external artifact paths rather than assuming they exist. Identify the exact stage and allowed effects, finite workload and refusal behavior. Never use normal startup to discover configuration.
2. Verify the target and build artifact **under a new authorized validation plan**. Preserve stdout/stderr/exit/launch/timeout/join evidence and before/after identities. Do not run the consumed G01 controller. Retain current signing refusal and disarmed settings.
3. For a key-free offline inspection, the existing parser accepts the following source invocation; a future approved plan must decide whether to use this or a hash-bound prebuilt binary and set its no-network toolchain boundary:

   ```sh
   cd /home/kiki/Developments/nerau
   go run ./cmd/nerau inspect --mock So11111111111111111111111111111111111111112
   ```

   The exact mint is an identity example, not a recommendation. Inspection supplies zero KOLs and cannot authorize a trade. Do not assume a normal `go run` is offline: missing dependencies/toolchain may download without the separately frozen environment. [S02]
4. A separately authorized actual inspection has the same syntax without `--mock`; it performs provider I/O. Capture source/network/time, unavailable fields and output, not a fabricated trading approval. `research [--mock]` starts a Telegram polling process and needs token/recipient/network permission even when its **data** is mocked. It is not a Redis/Postgres/trading/position-monitor process. [S02,S17]
5. The full no-argument runtime needs its own isolated Redis target; enabling Postgres invokes a constructor that connects and executes base schema. Do not start it against a funded wallet or real application DB. A future G08 launch must establish correct recovery-before-key/ingestion ordering and production journal integration first. The current constructor sequence does not meet that goal. [S01,S06,S10]
6. The historically documented research service has these actual command names. Use them only after the operator grants the selected service action and verifies unit/launcher/binary/recipient identities; current service state was not checked here:

   ```sh
   systemctl --user status nerau-buffey-research.service
   systemctl --user start nerau-buffey-research.service
   systemctl --user stop nerau-buffey-research.service
   journalctl --user -u nerau-buffey-research.service --since today
   ```

   A previously running research bot proves neither today's source deployment nor pipeline/provider health. Logs can contain private operational data; review locally and export only the approved redacted scope. Do not start a second poller or drop Telegram updates to force control. [S17]
7. Require stage-specific readiness: no unexpected DB/provider/sign/send effects; child processes actually joined; explicit coverage/missing reasons; alerts go only to the authorized recipient. Record a stopped/partial process honestly. Uptime, a health ping or a success exit alone cannot promote the stage.

## 11. Future conditional stop, incident and recovery runbook

**Owner: operator/Kenny for target and action authorization; Buffey implementation; Napoleon/Troy acceptance.** No actual service stop/restart, wallet lookup or recovery was performed for this document.

### Controlled stop

1. Stop **new admissions** using the existing authorized private-chat `/pause` only when the actual settings store/control path is verified. Confirm the persisted revision/effect; a failed command or missing store is not a pause. Keep independent risk/exit monitoring alive while holdings or ambiguous orders remain. `/resume` is new buy admission, not recovery clearance. [S18]
2. Inventory admitted in-flight work, local signatures, fences, unknown outcomes, reservations, held tokens, positions and pending accounting; preserve their exact identities. Do not resend or cancel an already dispatched transaction by assuming a local cancellation undoes it.
3. Under the chosen target's shutdown plan, request SIGINT/SIGTERM or the exact approved service stop. The pipeline loop cancels and joins listener/workers/monitor; top-level errors and external dependencies still require measured proof for the final runtime. Capture exit/join/timeout and pending-state evidence. Do not claim process death makes orders resolved. [S01,S06]
4. If a process cannot join or a provider/DB result is ambiguous, keep admission held and alert. Escalation, force-kill or session termination requires its approved incident scope; do not silently delete locks, directories, journals or evidence to make restart pass.

### Unknown execution or persistence result

1. Preserve signature/message/intent/network and last durable state, source/candidate/policy identities, observed times/slots and exact failure receipt. No blind buy/sell retry. Current process-local `unresolved`, `soldPositions`, unsaved-PnL and buy-accounting flags are not crash-safe replacements for the journal. [S06,S08]
2. Under a separately approved read scope, establish authenticated finalized chain outcome and complete component/account coverage; bundle acknowledgement, a quote or balance-only adjustment is insufficient. A failed transaction may still incur a fee. Unknown evidence retains the hold.
3. Recover by wallet/genesis/operator scope and exclusive owner: enumerate every bounded recovery page, outstanding attempt/reservation/sticky hold and legacy ambiguity before any signer/listener/admission construction. INTENT/unfenced PREPARED may be authoritatively aborted/quarantined, never automatically sent; fenced unknowns are reconciled without resubmission; VERIFIED_OUTCOME applies once; ACCOUNTED never repeats effects. [S09,S10,S21]
4. Revalidate at cutover with writers paused; reconcile chain activity and exact quantities/generations/basis. Do not let existing legacy `Reconcile` quantity replacement/zero-balance close become proof of an attributed finalized trade or history repair. [S08]
5. A hold is cleared only through the separately reviewed auditable resolution path and evidence, never by restarting, toggling a config flag, editing JSON/SQL, dropping a row or replacing unknown basis with zero/current price. Final G08 tests must cover the actual public entry/recovery path, not only private fake dependencies.

### Database or host recovery/restore

1. Kenny/target owner freezes the exact isolated target, roles, schema/backup identities, restart/fault actions, observers, data boundaries and cleanup. Preserve original source/migration bytes, before-state and history. Do not recreate the removed rehearsal DB or inspect production credentials.
2. Restore only to the approved isolated destination using its accepted target-specific commands; **there is no authorized universal restore command in this handoff**. Verify backup integrity, schema versions, roles/ACLs/functions/triggers, ownership/fences and all ledger effects. Volume availability is not recovery proof.
3. Prove fresh-process reopen, actual server restart and backup restore as distinct cases; record which exact process/server/storage event occurred. Graceful close is not client death; server restart is not power-loss durability. Keep unsupported platform cases explicit.
4. Reconcile all chain events after the restored cutoff before any admission. Old binary plus new guarded schema is not a rollback plan; preserve history and require explicit compatible forward/rollback migration decisions. Only joined G06/G07/G08 evidence can permit the next scoped stage. [S21]

## 12. Future file-journal paper and evidence runbook

Owner: Buffey/CLI with Kenny/data owner; depends on G09/G12 and a new finite local execution grant. This CLI is **not** the production PostgreSQL trading journal and is not a backdoor live executor. Never attach a funded key. [S13]

Existing parser forms, shown as syntax with owner-supplied `FILE` and `DIR` arguments (these tokens are not existing local paths):

```text
nerau-paper run --input FILE --journal-dir DIR --new
nerau-paper run --input FILE --journal-dir DIR --resume
nerau-paper reconcile --input FILE --journal-dir DIR
nerau-paper capture-hold --input FILE --journal-dir DIR --new
nerau wallet-study --manifest FILE
```

1. Freeze immutable input/profile/policy hashes, exact owned input directory, new or existing run ID and journal path, filesystem/UID, retention and allowed output files. Linux input safety checks and journal ownership/mode/link rules apply; do not chmod/chown or delete existing outputs as an implicit repair.
2. New `run` requires PAPER_ONLY; `run` requires exactly one of new/resume. New capture requires OBSERVATION_ONLY V2, new path, separate current free credential/attempt grant and source profile. Legacy capture remains disabled. Resume is not a second external capture permission. Reconcile reads an existing journal under its mode/contract. [S13,S14]
3. Retain complete original input and permitted journal/report bytes plus sha256/byte counts, source/binary/toolchain/policy/config binding, command/working directory, redacted environment **names**, actual exit, elapsed clocks and process join. `PASS=0`, `HOLD=20`, `FAIL=30` apply to the report/CLI contract, not funded readiness. Output serialization failure can leave absent/partial output despite prior durable journal effects; do not rerun blindly. [S13]
4. Explicitly label SYNTHETIC, recorded capture or ACTUAL_CAPTURE. Read-only reconcile/model validation is not a new durable receipt, and sync confirmed in one process is not physical persistence proof. Observation-only output remains no-action/HOLD with financial state unavailable; never turn normalized observations into an order.
5. For the wallet-study CLI, use only admitted local manifest/policy/capture/candidate files with exact hashes and fixed cutoff. It has no provider/config/store/executor constructor. Report qualified/unqualified/unknown under the versioned study policy, incomplete episodes and costs; do not promote a reported 70% rate or a target list size into proven performance. [S02,S15]

## 13. Outstanding external decisions and stop conditions

Every item below is an **input to request through Kenny**, not permission for the CLI agent to choose silently. Missing input blocks only its dependent claim/action; independent documentation can continue while implementation is paused.

| Decision/input | Owner | Dependencies, required evidence and next action |
| --- | --- | --- |
| Final stage/product breadth and Solana perps commission | Original user/Kenny | Keep spot baseline explicit; decide unsupported feature scope separately before venue design or source changes. No EVM expansion here. |
| G03 SimulationCoverageV2 emptiness/multiplicity/source slice | Kenny/contract owner | Freeze exact canonical semantics/negative fixtures and source/test scope; Buffey implements after pause lifted and scope granted. |
| Route/program/ABI/lookup/runtime/provider trust policy | Contract/source owner via Kenny; Troy review | G04 source-bound complete allowed semantics and independent simulation, no empty allowlist promotion or endpoint-only substitution. |
| Finalized component/reserve/rent and historical dataset policy | Contract/data owner/Kenny; Troy | G02/G05 immutable evidence/cutoff and supported states; retain unprofiled validated legacy reads and unchanged new-accounting guards. Unknown history stays unknown. |
| G06 admitted producers and actual target principals | Authorized target/data owner/Kenny | Typed-only versus needed raw ingress, explicit bypass exclusions and actual identities/privileges; section 7. No DSN values in reports. |
| DB/migration/ownership/process-death/server-restart/restore/cleanup target | Target owner/user via Kenny | G07 exact nonproduction DB/schema/role/session/actions and preservation boundaries; production migrations require another rollout decision. |
| Event order, data completeness, replay costs and holdouts | Data/evaluation owner/Kenny | G09 predeclared protocol, historical coverage and denominators; no tuning on holdout or post-result acceptance bars. |
| Workload, acceptance latency/error/capacity/resource/alert bars | Workload/operator owner/Kenny | G10 realistic source/notification/storage constraints; no invented universal speed or throughput target. |
| Free programmatic entitlement/quota and secure provision | Account/provider/secure owner | G11 specific method/profile and exact attempt/retention grant; missing access is unavailable, no paid fallback/account rotation/bypass. |
| Operator pairing, signing custody and funded limits | Original user/operator/secure owner | Later G14 exact recipient/wallet/network/asset/capital/loss/attempt/time/stop envelope; keep keys out of model and CLI handback. |
| Host/deployment/backup/restore/platform applicability | Target/deployment owner/Kenny | G07/G10/G12 exact host/UID/filesystem/service/image, RPO/RTO/retention, endpoint isolation and rollback compatibility. Current deploy state unverified. |
| New source/validation authority | Original user via Kenny's frozen scope | Old approvals are historical and bounded; all nine G01 commands consumed. No CLI autonomy overrides the present pause or external action gates. |

Stop and return exact evidence on source/oracle/contract mismatch, sixth-path expansion of an old five-file scope, missing target/principal decision, unauthorized raw retention, credential collision, isolation/permission failure, time/command-budget exhaustion, unjoined child, changed dependencies/mounts/env or a required unknown. Never “fix” acceptance by widening caps, lowering gates, editing expected vectors, accepting skipped tests, adding host fallback or replaying a consumed action. Preserve reached outputs before proposing the smallest new scope.

## 14. Implementation and evidence dependency order for the CLI agent

This order is a handoff plan, not active execution authorization. Cross-reference each task to its original ledger rows and Kenny's final roadmap; this document creates no replacement acceptance ledger.

1. **Reconcile the returned snapshot.** CLI agent reads the four handoff documents and all bound inputs. Kenny resolves inconsistencies/absent bundles and confirms the pause/next authorized unit. Verify G01 is retained; do not rerun it for reassurance.
2. **Freeze unresolved semantic inputs before coding.** Kenny completes the G03 decision and exact slice; Buffey/CLI maps downstream G04/G05 references. Independent source/target owners supply G02/G06/G11 inputs in parallel; missing data is not fabricated. Troy's three G06 documentation corrections are already carried here and still need scoped acceptance of any later corrected inventory.
3. **Implement one dependency-complete offline unit at a time after grant.** Assign exact files, one owner, immutable baselines and finite test/oracle/isolation budget. Preserve current guards and source compatibility. Freeze candidate/patch/inventory before running newly authorized checks; keep failures, post-child/final bindings and event sets. Submit actual bytes to Napoleon/Troy for the assigned acceptance, not a self-certified summary.
4. **Join trusted semantics and exact finalized accounting.** G03 record definitions alone are insufficient. Resolve/validate the whole message/program/account/trust/time/simulation graph and component evidence; leave signing refused if any prerequisite is missing. Do not build a production signer from a syntactic fake dependency.
5. **Cut over coherent persistence and startup under separate target grants.** G06 admitted writer/principal policy plus G07 isolated role/schema/fault/restore proof must precede G08 positive persisted application acceptance. Transition buy, manual sell, autonomous exit, reads, risk reservations, ownership/cancellation and recovery as one coherent integration. Retain legacy history and process guards until durable replacements are proved.
6. **Qualify data, causal paper, observability and deployment.** G09–G13 use fresh stage-specific scopes, held-out data, free provider restrictions, capacity/cost and operator runbooks. No actual-provider result makes the unrelated funded path ready. No existing automation gets duplicated as a poller.
7. **Hand back for four-owner review and a new decision.** Section 15 defines the packet. No deployment, network expansion or funded activation follows automatically from CLI completion.

## 15. CLI handback and four-owner acceptance

The CLI agent returns a concrete reviewable project, not only “tests pass.” It must supply:

- Exact base/candidate source inventory, changed file list, patch, dependency/toolchain/binary/image identities and explanation tied to original row keys. Preserve every original row/effect, frozen oracle and historical receipt; list any proposed scope amendment before applying it.
- A task/result map distinguishing implementation, static review, selected offline commands, synthetic DB execution, actual target operation and unrun/skipped/unknown work. Include all failure/timeout/launch/termination histories, exact tests/run/pass/skip/fail multisets, raw stdout/stderr, exits, elapsed/join evidence, pre/post/final bindings and any forbidden-effect counters. A successful wrapper is not the child result.
- Contract/policy/fixture/data/source/target/principal/config versions and adoption/authorization provenance, secure data/credential **names only**, evidence-domain and retention labels, export cutoffs/completeness, all held orders/unknowns and residual operational risks. Do not package secrets, real DSNs, signed transactions or private chat bindings.
- G01–G14 disposition **proposals** with original owners, actual byte-bound evidence and next input for every open row. Missing/unsupported platform or external proof stays open; no invented readiness percentage.
- Mode-specific startup/pause/stop/recovery/incident/backup/restore/rollback instructions verified only on the explicitly authorized target; list side effects that already occurred and outputs retained. Include reproducible commands as data, not an autorun hook. No destructive cleanup without its grant.

| Acceptance owner | Required review and next action |
| --- | --- |
| Buffey | Reconcile actual implementation against the complete domain/operations workflow, source/effect boundaries, data coverage, accounting/exits and all inherited row keys. Own corrections/integration and handback inventory. |
| Napoleon | Independently review actual code/dependency/command receipts, exact positive/negative oracles, concurrency/lifecycle/durability assertions and what ran versus skipped. Request concrete corrections; acceptance is limited to reviewed bytes/scope. |
| TroyHunt | Independently review actual security/policy/provenance/principal/secret/side-effect boundaries and compatibility, including G06 conditional typed-only/raw distinction, startup/signing/unknown-state and target evidence. Do not equate no finding with full readiness. |
| Kenny | Join the three byte-matched dispositions with original-user scope, all 205 rows and outstanding owner inputs; resolve disagreement and present the exact next plan/approval. Only the original user can authorize the next external/funded stage. |

A returned patch or successful test run is not joined acceptance. The four owners deeply review the **returned project**, not just this document. When new source or policy differs from a reviewed freeze, bind the delta and obtain the affected acceptance. Preserve the completed offline stage; keep full readiness, DB/restart/application/provider/live-market/live-trading gates open until their own evidence exists.

## 16. Checked source and evidence register

Source citations below refer to the November 29 snapshot. The accompanying `source-baseline.json` binds all project Go/SQL inputs under cmd/internal plus go.mod/go.sum/Dockerfile/Compose. Source references establish location/behavior, not fresh runtime proof. Contemporary specialist handoffs/ROADMAP are being written by their exclusive owners and are intentionally not modified here.

| Ref | Absolute source location and checked range |
| --- | --- |
| S01 | `/home/kiki/Developments/nerau/cmd/nerau/main.go:30–149` — dispatch, constructors, signals and top-level run. |
| S02 | `/home/kiki/Developments/nerau/cmd/nerau/inspect.go:17–55`; `/home/kiki/Developments/nerau/cmd/nerau/research.go:18–59`; `/home/kiki/Developments/nerau/cmd/nerau/wallet_study.go:61–110` — mode/CLI boundaries. |
| S03 | `/home/kiki/Developments/nerau/internal/config/config.go:144–388` — loader, keys, defaults and validation. |
| S04 | `/home/kiki/Developments/nerau/internal/source/source.go:14–81`; `/home/kiki/Developments/nerau/internal/source/listener.go:58–138`; `/home/kiki/Developments/nerau/internal/source/security.go:45–78`; `/home/kiki/Developments/nerau/internal/source/holders.go:30–141`; `/home/kiki/Developments/nerau/internal/source/virality.go:9–20` — adapters, observation and incomplete safety fields. |
| S05 | `/home/kiki/Developments/nerau/internal/engine/engine.go:71–229`; `/home/kiki/Developments/nerau/internal/engine/engine.go:232–320`; `/home/kiki/Developments/nerau/internal/model/validation.go:42–83` — deterministic gates/score and missing data. |
| S06 | `/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:67–242`; `/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:270–405`; `/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:415–463` — runtime, guards, current buy/manual-sell writes. |
| S07 | `/home/kiki/Developments/nerau/internal/pipeline/admission.go:18–78` — settings/signal/freshness admission. |
| S08 | `/home/kiki/Developments/nerau/internal/pipeline/positions.go:136–218`; `/home/kiki/Developments/nerau/internal/pipeline/positions.go:228–364`; `/home/kiki/Developments/nerau/internal/pipeline/reconcile.go:32–82` — risk, exits, W7 caller, legacy reconciliation. |
| S09 | `/home/kiki/Developments/nerau/internal/exec/solana.go:26–125`; `/home/kiki/Developments/nerau/internal/exec/solana.go:264–287`; `/home/kiki/Developments/nerau/internal/exec/journal_stage.go:51–147`; `/home/kiki/Developments/nerau/internal/exec/journal_stage.go:237–284`; `/home/kiki/Developments/nerau/internal/exec/journal_stage.go:333–392` — refused live route and private stage. |
| S10 | `/home/kiki/Developments/nerau/internal/store/orders.go:116–269`; `/home/kiki/Developments/nerau/internal/store/orders.go:285–343`; `/home/kiki/Developments/nerau/internal/store/orders.go:521–525`; `/home/kiki/Developments/nerau/internal/store/orders.go:717–754`; `/home/kiki/Developments/nerau/internal/store/journal_decode.go:1–210` — journal ownership/read/write/outcome/decoder. |
| S11 | `/home/kiki/Developments/nerau/internal/store/store.go:130–172`; `/home/kiki/Developments/nerau/internal/store/store.go:244–257`; `/home/kiki/Developments/nerau/internal/store/store.go:281–339`; `/home/kiki/Developments/nerau/internal/store/admission.go:58–75`; `/home/kiki/Developments/nerau/internal/store/admission.go:197–204`; `/home/kiki/Developments/nerau/internal/store/admission.go:305–350`; `/home/kiki/Developments/nerau/internal/store/migrations/0001_order_journal.sql:35–37`; `/home/kiki/Developments/nerau/internal/store/migrations/0001_order_journal.sql:128–216`; `/home/kiki/Developments/nerau/internal/store/migrations/0002_buy_admission.sql:34–85` — schemas and adjacent writer surfaces. |
| S12 | `/home/kiki/Developments/nerau/internal/model/simulation.go:5–48`; `/home/kiki/Developments/nerau/internal/model/simulation_state_delta.go:3–18`; `/home/kiki/Developments/nerau/internal/model/prerequisite_facts.go:23–78` — syntactic leaves/reference limits; missing coverage contract is G03. |
| S13 | `/home/kiki/Developments/nerau/cmd/nerau-paper/main_linux.go:26–201`; `/home/kiki/Developments/nerau/cmd/nerau-paper/main_linux.go:202–259`; `/home/kiki/Developments/nerau/internal/paperjournal/journal_linux.go:58–106`; `/home/kiki/Developments/nerau/internal/paperjournal/journal_linux.go:636–757`; `/home/kiki/Developments/nerau/internal/paperjournal/journal_linux.go:1604–1720` — CLI/credential preflight, reports and file ownership. |
| S14 | `/home/kiki/Developments/nerau/internal/source/observation.go:41–74`; `/home/kiki/Developments/nerau/internal/source/observation.go:111–125` — dedicated V2 capture and NORMALIZED_ONLY domain. |
| S15 | `/home/kiki/Developments/nerau/docs/wallet-study-protocol-20261127.md:1–95`; `/home/kiki/Developments/nerau/docs/wallet-study-v1-profile-20261127.md:1–45` — evaluation contract. |
| S16 | `/home/kiki/Developments/nerau/docs/semantic-route-contract-20261127.md:1–80`; `/home/kiki/Developments/nerau/.agents/skills/nerau/SKILL.md:1–90` — semantic and domain requirements, not implemented-coverage claims. |
| S17 | `/home/kiki/Developments/nerau/docs/buffey-workflow-20261126.md:1–156`; `/home/kiki/Developments/nerau/docs/resources.md:1–51` — historically checked research operation/provider limits. |
| S18 | `/home/kiki/Developments/nerau/internal/telegram/bot.go:113–207`; `/home/kiki/Developments/nerau/internal/telegram/bot.go:505–535`; `/home/kiki/Developments/nerau/internal/telegram/bot.go:683–733` — polling, settings and authorization. |
| S19 | `/home/kiki/Developments/nerau/internal/store/store.go:35–128`; `/home/kiki/Developments/nerau/internal/source/listener.go:242–372` — Redis observation window and heuristic transaction attribution. |
| S20 | `/home/kiki/Developments/nerau/internal/ai/xingchi.go:1–145`; `/home/kiki/Developments/nerau/internal/ai/advisor.go:1–40` — optional restricted explanation. |
| S21 | `/home/kiki/Developments/nerau/docs/journal-integration-20261127.md:1–170`; `/home/kiki/Developments/nerau/docs/journal-integration-20261127.md:180–360`; `/home/kiki/Developments/nerau/docs/admission-integration-contract-20261128.md:1–80` — historical synthetic proof and open integration boundaries. |
| S22 | `/home/kiki/Developments/nerau/AGENTS.md:1–90` — project safety rules; current execution/source types are SOL/token spot. |
| S23 | `/home/kiki/Developments/nerau/go.mod:1–45`; `/home/kiki/Developments/nerau/Dockerfile:1–23`; `/home/kiki/Developments/nerau/docker-compose.yml:1–45` — declared build/deploy inputs. |
| S24 | `/home/kiki/Developments/nerau/internal/store/admission_postgres_test.go:21–39`; `/home/kiki/Developments/nerau/internal/store/settings_postgres_test.go:20–35`; `/home/kiki/Developments/nerau/internal/store/admission_restart_test.go:45–66`; `/home/kiki/Developments/nerau/internal/store/orders_restart_test.go:31–78`; `/home/kiki/Developments/nerau/internal/store/orders_fault_test.go:257–278` — separately gated test targets, helpers and external restart phases. |

Evidence files are external to the project. Full byte identities and the 205-key cross-reference are retained in **B**`/final-goal-operations-handoff-20261129/`. The table identifies historical proof to reuse, not commands to rerun.

| Ref | Absolute evidence location |
| --- | --- |
| E01 | `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/fixed-provider-auth-integration-r2-20261128/acceptance-ledger-r2-g01-joined-20261129.json` — joined G01 event, hash above; includes candidate, raw receipts, exact event multisets and budget. |
| E02 | `/home/kiki/OpenBot/Agents/agent-5f37c922-c6f0-456d-8e5a-692da12db1ff/artifacts/f2bc-cycle3-final-engineering-acceptance-20261129/review.md` and adjacent `artifact-manifest.json` — engineering acceptance. |
| E03 | `/home/kiki/OpenBot/Agents/agent-47f4a69e-3264-4d0e-92b2-95062ef947b9/artifacts/f2bc-cycle3-actual-security-acceptance-20261129/security-disposition.md` — security acceptance. |
| E04 | `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/f2bc-final-conditional-approval-20261129/future-run/cycle-3` — actual result/status/index, raw outputs, assessments and receipts. Parent approval/fixture/offline-command plan and every earlier cycle remain immutable. |
| E05 | `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/g06-pre-jsonb-writer-inventory-20261129/inventory.md` — `7044fa88f683e1ca3f80370e84775d040aa9d30a6ab59ca6e22ac14d6173ed04`; adjacent JSON `1434714d838637cef1878cabea9dc36b60898095c34e678d0fe32a786da3cb66`, source bindings `b014c561ca5377835ef283cfb532a04fdba762634b7ae3c661464b2310cc67dd`. Read with section 7 corrections. |
| E06 | `/home/kiki/OpenBot/Agents/agent-47f4a69e-3264-4d0e-92b2-95062ef947b9/artifacts/g06-inventory-security-review-20261129/review.md` — `62ac02d5c6a5e1bea9f295bb20ea36d723e775637831ea95ece58080c9c0e9d2`, three required documentation corrections and actual target inputs. |
| E07 | `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/f2bc-stopped-continuation-20261129/continuation.md` — historical full-gate ownership map, hash `199ba63fefff247ce469873ea4690fb972b8ba92bef57dc93d16647a9b2b2afb`; read with the later G01 joined event, not its stopped-run status as current. |

### This document's verification boundary

Two real reused native Cavecrew investigator lanes supplied disjoint source locators: B1 startup/operator/workflow; B2 config/deployment/persistence/paper/resources. Main read the substantive source passages and G01/G06 reports, hashes and ledger; the final readback binds this document, source citations and unchanged inputs. These locator results are not Napoleon/Troy acceptance and do not duplicate their specialist completion docs. No source, validation/runtime, database, provider/network, credential, authority, scratch or trading action was performed. Only this new project document, owned handoff evidence/index/readback files and Buffey continuity notes were written.
