# Nerau data and provenance research

December 23, 2026 · Asia/Jakarta · **local, static research only**

Owned deliverable: `docs/research-expansion-20261223/data-provenance.md`.
Repository paths below are relative to `/home/kiki/Developments/nerau`; `:a–b`
means the inspected source lines, not a test result or immutable release identity.

## 1. Authority, evidence and preservation boundary

This report follows `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, `ROADMAP.md`
and this directory's `REQUEST.md`. It concerns data inputs and their decision
consumers, not execution/accounting, application lifecycle, advisor budgets or
formal security acceptance. No agents, builds, tests, formatters, validators,
auditors/runners, network/provider requests, DB/service actions, provisioning,
signing or trading were used. No credential or `.env` contents were read.
Context7 was not retried. Public documentation links already present in local
plans were read **as local historical research**, not fetched or reverified.

Initial `git status --short --untracked-files=all` recorded pre-existing tracked
changes to `docs/test-readiness-20261215/{README.md,research.md,tasks/plan.md,tasks/todo.md}`
and `internal/ai/xingchi.go`, plus untracked evidence/research files and test
sources. Those files and artifacts were preserved. The assigned output did not
exist before this work. Only this Markdown file was written. Current
source-origin tests/receipts and advisor-budget evidence were not re-reviewed;
no result or coverage total is inferred from them.

The existing missing-CLI-handback finding is retained, not searched again or
superseded. This is not that handback or the blocked named four-owner review.
G02/G09/G11 facts and all other original gate dispositions remain with their
owners. No test-count, readiness, provider eligibility, whole-tree coverage or
profitability claim is made. `markdown-inventory.json` / intake148 is an intake
inventory, **not** a certificate that its documents were read.

Evidence vocabulary:

- **Local mechanism:** visible behavior/representation in the inspected source.
- **Static consequence:** a deduction from that mechanism, not an executed case.
- **Historical planning input:** a statement in a dated local document, not new
  target evidence or an independently re-audited receipt.
- **UNKNOWN:** missing owner policy, actual source/target identity, measurement,
  chronology, coverage or permission. A proposed oracle does not fill it in.

## 2. Inspection coverage — full versus partial

“Full” means the file text was read, not that every property was proved. For
mixed-domain files, only the stated data boundary is interpreted here. Filename
and symbol searches are not full-file reading.

| Inspected paths | Coverage and purpose |
| --- | --- |
| `AGENTS.md`; `.agents/skills/nerau/SKILL.md`; `ROADMAP.md`; `docs/research-expansion-20261223/REQUEST.md` | Full required instruction/index reading. Roadmap historical evidence was not rerun or accepted anew. |
| `internal/source/source.go`, `http.go`, `market.go`, `rpc.go`, `security.go`, `holders.go`, `virality.go`, `mock.go`, `listener.go`, `listener_subscription.go`, `observation.go` | Full source text. Traced ports, normalized fields, current mock/live split, parsing, market selection/history, authority and owner aggregation, subscription attribution, heuristic detection, and separate capture projections. HTTP source-origin experiment is outside this report. |
| `internal/model/model.go`; `internal/model/validation.go`; `internal/model/source_observation.go` | Full text; interpretation limited to detection/pillar/signal data, presence/ranges and descriptive observation metadata. Trade/position/accounting declarations are not re-audited. |
| `internal/model/network_observation.go:1–70`; `internal/model/entry_security_facts.go:1–67` | Partial: declarations, validation and encoding boundary only. No trust activation or downstream execution acceptance assessment. |
| `internal/engine/engine.go:1–351`; `internal/engine/diagnostics.go` | Full text; data ports, event admission/count use, gates, base scoring and missing-field diagnostics. No advisor-budget re-review. |
| `internal/store/store.go:1–122`; `internal/pipeline/admission.go:27–78` | Partial data review: Redis hot state and retained-signal evidence checks. No ledger, migration, financial or lifecycle review. |
| `internal/walletstudy/study.go:1–805,1080–1214` | Partial: types, strict decoding, manifest/policy/candidate checks, admission/coverage/deduplication/time joins and report qualification. Arithmetic/state transitions at 806–1079 were not reviewed. |
| `cmd/nerau/wallet_study.go:1–160`; `cmd/nerau/inspect.go:20–55` | Full wallet-study CLI file and partial inspection caller: local file/hash joins, report labels, exact-mint manual input and zero supplied KOL evidence. Platform-specific file openers were not reviewed. |
| `cmd/nerau/research.go`, `cmd/nerau/main.go`; non-test files under `internal/{source,model,engine}` and `cmd/nerau` | Symbol/path searches only for discovery, source ports, playbook field names, history calls and provenance-record reference sites. No whole-command/lifecycle claim. |
| `internal/model/validation_test.go`; `internal/source/{market_test.go,market_enrichment_test.go,security_test.go,holders_test.go}` | Partial static search excerpts: existing field/assertion anchors only. No execution or receipt review. Other test filenames discovered below are proposed delivery locations, not inspected proof. |
| `docs/technical-completion-plan-20261129.md:1–34,48–106,211–238,338–354,458–473` | Partial specialist-plan reading: baseline, observation invariants, WP02/WP03/WP11 and missing factual inputs. Other sections only encountered in headings/context, not reviewed for their assigned domains. |
| `docs/detection-causality-review-20261203.md`; `docs/wallet-study-protocol-20261127.md`; `docs/wallet-study-v1-profile-20261127.md`; `docs/resources.md` | Full local text. Used as dated contracts/research; economic calculations, historical acceptance and external resource assertions not independently re-audited. |
| `docs/next-phases-20261215/foundation.md:45–119`; `operations.md:5–47,57–70`; `README.md:60–77`; `research.md` | Partial foundation/operations/decision sections; full research-register text, with only data/observation implications used. No operational acceptance. |
| `docs/test-readiness-20261215/detection/README.md:1–64`; `wp11/replay.md:1–41,59–67`; `wp11/observation.md:82–88`; `research.md:142–155,179–185` | Partial explanatory data/knowledge-time sections. No Python runner, current experiment audit, receipt verification or historical result recomputation. |
| `go.mod:1–47` | Full declaration reading; pins are not a claim about the binary selected by a future run or the latest upstream release. |

### Exact installed references used, without executing them

The following paths exist locally and match the versions declared in
`go.mod:7–11`. Their **excerpts**, not their complete packages, were inspected;
no cache integrity verification, dependency install or runtime probe was done.

| Installed source | Local fact and limit |
| --- | --- |
| `/home/kiki/go/pkg/mod/github.com/redis/go-redis/v9@v9.22.0/redis.go:2304–2318,1598–1675,1795–1858` | `TxPipeline` wraps queued commands in MULTI/EXEC. Its processing path has a retry loop and distinguishes writer failures permitting retry from reader-path failures returning without that permission. It does not make a later queued `ZADD` conditional on the value returned by `SETNX`. Actual server version, state, retry outcomes and socket failure position are UNKNOWN. |
| `/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/getTransaction.go:25–99` | The installed transaction result type exposes transaction slot and nullable block time; request options express commitment/version. Nerau's listener uses its **own** HTTP structs, so availability in this SDK is not proof those facts survive Nerau normalization, nor proof a target supports any requested version. |
| `/home/kiki/go/pkg/mod/github.com/gorilla/websocket@v1.5.3/conn.go:914–930,1107–1117` | Read limits apply to accumulated message length, including continuation frames. This supports interpreting the listener's message bound, not stream continuity or reconnect recovery. |

Moving documentation is a separate evidence class. The preserved registers
`docs/resources.md:3–13,37–51` and
`docs/next-phases-20261215/research.md:5–14,55–59` reference official Solana,
DEX Screener, RugCheck and other primary sources. Their dated descriptions
motivate contracts; none establishes current account eligibility, schema
completeness, actual deployment or this project's observations on December 23.
No new external research was performed.

## 3. Presence, units, identity and clocks

### 3.1 Absence is not false, zero, or complete emptiness

| Representation/path | Current meaning and constraint |
| --- | --- |
| `SecurityReport` pointer booleans and percentages, `internal/model/model.go:63–74`; `validation.go:42–58` | Nil means unavailable. `Honeypot=false`, `MintRevoked=false` and absent authority evidence have different meanings. A present false mint-revoked value is an adverse finding, not missing data. Required status/tax/LP/dev fields must all be present before that validator succeeds. |
| RPC authority JSON, `internal/source/rpc.go:140–155` | Explicit JSON `null` means revoked; an absent field or malformed address is an error; a valid address means authority present. Do not apply a generic “null means absent” conversion here. Composite failure clears both RPC authority outputs (`rpc.go:192–200`). |
| `model.Percent`, `internal/model/validation.go:18–27` | Requires finite 0–100 percent values and preserves unavailable status; does not infer fractional units. A measured numeric zero is representable. Tax zero still requires positive measurement provenance; it cannot be synthesized from no warning. |
| Holder values, `internal/model/validation.go:60–76` | Required Top10/insider/cluster percentages must be available; Top10 exactly zero and missing/nonpositive owner population are invalid. `ClusterCount=0` has no separate presence flag and is not proof of no linked ownership. |
| Mentions/boost, `internal/model/model.go:91–95`; `validation.go:78–83` | A measured zero mention count differs from nil. `DexPaid=false` differs from absent paid status. Neither known paid state supplies a missing mention count. A populated count alone has no encoded completeness/author proof. |
| Provider numeric pointers to market scalars, `internal/source/market.go:193–234` | The adapter requires timestamps, price, liquidity and m5 volume before constructing scalar output. Present zero liquidity/volume can be valid measurements below configured gates. Price must be strictly positive. Other implementations of `MarketSource` must preserve the same contract themselves. |
| `PrevVolumeUSD`, `internal/model/model.go:48,55–61`; `internal/engine/engine.go:238–251` | Nil or nonpositive baseline does not earn volume points. `VolumeSurgePct()` returns zero when the baseline is unusable, so that derived number alone cannot distinguish unavailable history from measured no growth. The pointer/diagnostic must accompany it. |
| `BuyEvent.AmountUSD`, `internal/model/model.go:14–23`; `internal/source/listener.go:129–136` | Scalar has no presence marker. Real listener leaves it at Go zero while mocks populate it (`mock.go:128–135`). That real zero is **not a measured zero-dollar purchase**. Current trigger consumes identity/time, not this amount. |
| Wallet-study inputs, `internal/walletstudy/study.go:193–306,476–579` | Required exact JSON fields, non-null arrays, canonical integer strings and explicit `unknown`/empty-string conventions preserve distinctions. Empty observed arrays are not a completeness certificate. Known cost `"0"` differs from unknown cost `""` (`study.go:546–555`). |

GMGN fractional-rate rules are playbook requirements, not an implemented GMGN
adapter. Current concrete conversions include creator balance / supply × 100
(`internal/source/security.go:61–63`) and reconciled owner raw balances / supply
× 100 (`holders.go:121–129`). LP lock is validated as an already-percent source
value (`security.go:66–73`), not rescaled by magnitude. Rug ratio, if later
introduced, remains its separately declared 0–1 risk scale.

**Unit-contract question:** `PriceChange5mPct` is a return, not a supply share.
`market.go:263–265` permits finite changes from −100 upward, including above 100;
`market_enrichment_test.go:38` explicitly expects −12.5. This differs from the
literal all-`*Pct`-fields 0–100 rule. Resolve naming/domain explicitly with the
contract owner; do not clamp returns, reinterpret units or weaken share/tax
validation. It currently supplies optional context, not base-score points.

### 3.2 Four clocks must not be collapsed

1. **Occurrence/chain time:** when the underlying fact happened; may be unknown.
2. **Source measurement/publication/revision time:** when that version existed.
3. **Local retrieval/first usable time:** when this process could use it.
4. **Decision cutoff and processing duration:** what knowledge the decision
   admitted, separately from how long processing took.

Current `MarketMetrics.ObservedAt` explicitly means local retrieval time
(`internal/model/model.go:33–34`), preserved through the short cache. The
listener's `BuyEvent.At` is assigned after resolution, not at occurrence or
first WS receipt. `Signal.DetectedAt` starts analysis, not detection at the
chain (`internal/engine/engine.go:146`). New completion time cannot date an old
provider fact. Model presence/range validation and a descriptive digest do not
supply these missing clocks.

## 4. Source → normalized facts → gate/score consumer map

Production-like wiring is explicit in `internal/source/source.go:54–80`:
market/native price use HTTPMarket, security combines report and direct RPC,
holders use RPCBubble, virality exposes boost only, listener uses Solana WS.
Mocks require explicit selection (`source.go:58–66`); provider error is not a
switch to mock measurements. The `ChainEVM` declaration in `model.go:11` does
not establish an admitted EVM data path: these real adapters reject non-Solana.

| Field/capability | Normalization, identity/time and provenance | Actual consumer and capability boundary |
| --- | --- | --- |
| Exact-mint market price, liquidity, m5 volume | `internal/source/market.go:176–239`: select only Solana **base** mint match with nonempty pair ID and complete valid fields; greatest returned liquidity, lexical pair tie-break. Liquidity/volume/price belong to that selected pool. `model.go:26–50` retains mint/chain, pair, source label and retrieval time. | `internal/engine/engine.go:282–302` checks validity, local freshness, exact mint/chain, age/liquidity/volume thresholds. Selected-pool dollars are neither total token liquidity nor executable depth. FDV and provider market cap remain separate optional pointers; neither earns base points. |
| Pool and purported token age | `market.go:209–239` uses oldest usable timestamp among matching returned identities for `CreatedAt`, while `PairCreatedAt` belongs to selected pool. `AgeBasis="oldest_returned_pool_lower_bound"`. A matching row may contribute the older timestamp without qualifying as the complete selected market. | `model.go:52–53` calls `now−CreatedAt` token age; `engine.go:293–295` uses it for **maximum token age**. Diagnostics disclose lower-bound limitation (`diagnostics.go:28–30`), but the gate has no mint-creation proof requirement. See F1. |
| Previous five-minute volume | `market.go:270–307`: token+pair history, local timestamps, nearest retained sample aged 5–6 minutes; sample insertion at most every 15 seconds. Five-second cache keeps original time (`market.go:125–129`). History is process-local and bounded/reset, not a persisted candle series. | `engine.go:238–251`: positive finite baseline and configured surge needed for 20 volume points. Missing baseline gets no points (`engine.go:218–220`). Pair switch cannot legitimately borrow another pool's baseline. Retrieval spacing does not prove exact non-overlapping upstream windows. |
| Mint/freeze authority | `rpc.go:91–137` validates mint input, confirmed parsed initialized SPL Token/Token-2022 account, owner and envelope; explicit null/address mapping at 140–155. `CompositeSecurity` overwrites report authority values with RPC values or nil on failure (`rpc.go:180–200`). | `model.SecurityReport` pointers → `validation.go:42–58` → `engine.go:305–325`. Report-source errors still fail analysis even if authority fields exist (`engine.go:160–213`). Authorities are integrated, but their returned context slot/source/retrieval time do not travel in SecurityReport. Recognition of Token-2022 is not extension/transfer support. |
| Honeypot and buy/sell tax | `security.go:48–53` may add an adverse honeypot=true from report text; no warning never creates false. `security.go:75–77` leaves both taxes and verified honeypot=false unavailable. | Same security validator/gate rejects. Public warning text is adverse-only enrichment, not a measured clean result. This source cannot supply a fully passing required security measurement set. No simulated/measured route-tax capability is established here. |
| Creator holding and LP lock | `security.go:61–73` derives creator share only for valid supply/balance and nonempty creator, and takes worst valid lock among **reported** markets; any reported malformed/missing LP makes lock unknown. No markets leaves nil. | `engine.go:316–323` consumes required shares. Source semantics of creator attribution, common units of the two raw provider fields, exhaustive market set, locked amount/release conditions and observation dates are not independently established by this code. Neither a low holding share nor LP lock is a dev-history score. |
| Top-ten owner share / owner count | `holders.go:27–129`: read supply/decimals/context; scan program accounts filtered to mint at confirmed/min-context floor; validate unique accounts, mint/program/decimals, exact uint64 raw amounts; aggregate by owner with big.Int; reconcile total exactly to supply before setting Top10/count. Supply and initial local time survive in `model.go:76–89`. | `validation.go:60–76` and `engine.go:328–340`. RPC scan does **not** populate required insider/linked-cluster percentages. No burn/pool/vault exclusion without proof. Owner count is not people count. Scan response context may be later than supply context and is not retained separately. |
| Independent mentions / paid status | `virality.go:14–23` maps only snapshot boost presence to DexPaid; `market.go:266–269` distinguishes absent boosts from active=0/positive. There is no independent mention collector in this source set. | `validation.go:78–83`, `engine.go:343–350,249–250` require measured mentions for the gate/20 points; boost cannot substitute or add a base-score bonus. Missing mentions rejects even if other pillars look excellent. |
| KOL trigger | Socket request-ID → subscription-ID → wallet mapping (`listener_subscription.go:23–28,53–68,113–167`) precedes custom transaction resolution. Event retains wallet/mint/signature, **notification** slot and local post-resolution `At` (`listener.go:124–136`). | `engine.go:73–111` → Redis `RecordBuy/KOLCount` → KOL gate and 30 base points. This counts tracked address membership, not a versioned independent, historically qualified wallet cohort. Event identity, gap and as-of limitations are material; see F3/F4. |
| Discovery, creator, early buyers, timing/narrative | `source.go:13–52` has no Discovery/Dev/Wallet/Narrative port. Bounded non-test source search found no `DiscoverySource`, `DevSource`, `HolderSource`, `WalletSource`, `NarrativeSource`, `RugRatio`, `DevScore` or `BundlerPct` definitions/usages in the searched source/model/engine/CLI paths. | These remain playbook targets (`SKILL.md:92–95,112–172,230–255,300–315`), not current gates. Manual inspection takes exact mint and supplies zero confluence (`cmd/nerau/inspect.go:30–44`); it is not a discovery/confluence replacement. Public heat/profile hints must contribute zero qualified-wallet evidence. |

For all four pillars, adapter error or failed gate makes analysis reject **before**
`Score` (`internal/engine/engine.go:160–217`). Base weights are 30/20/30/20, not
probabilities. `RecheckEvidence` reuses retained observations and recomputes the
supported-score ceiling (`engine.go:255–270`); it performs no provider refresh.
The inspected admission boundary checks signal clocks before reusing these
gates (`internal/pipeline/admission.go:67–77`). This is not a claim of fresh
security/linkage/mention remeasurement or complete end-to-end admission.

## 5. Consequence-ranked findings

Confidence rates the **static finding**, not whether a provider will respond or
an unexecuted fixture will pass. High means the cited branch/representation is
directly visible. None establishes an observed trading incident.

### F1 — High consequence / high confidence: lower-bound pool age cannot establish maximum mint age

A mint can predate every pool returned today. A fresh five-minute pool on a
much older mint satisfies the existing age branch if no older returned pool
reveals the age; a lower bound on age cannot prove an upper bound. This is a
semantic mismatch despite honest diagnostics, not evidence of a particular
provider failure. Anchors: `internal/source/market.go:209–239`,
`internal/model/model.go:45,52–53`, `internal/engine/engine.go:293–295`.
Other presently unavailable required fields still reject; do not portray this
as a demonstrated complete passing real candidate. Dependency: accepted
mint-history provenance/coverage contract, G02/G09 and separately authorized
actual acquisition if needed. Proposed first slice: S3.

### F2 — High consequence / high confidence: retained non-market safety evidence cannot prove its own identity/freshness

`SecurityReport` and `ViralityReport` contain no mint/chain/source or measurement
clock. `BubbleReport` has local time and supply context, but no mint/chain and
no freshness check in `Validate`/`gateBubble`. Only market explicitly checks
report identity and retrieval freshness. A fresh market or `DecidedAt` therefore
cannot certify freshness of all pillars. Anchors: `internal/model/model.go:63–95`,
`internal/model/validation.go:42–83`, `internal/engine/engine.go:282–350`.
No actual stale provider response is asserted. Policy ages, source admission,
conflict resolution and upstream measurement-clock guarantees are UNKNOWN.
Proposed first slice: one authority-observation envelope, S4, not an all-provider
rewrite.

### F3 — High consequence / high confidence: attributed notification is not an attributed economic swap or complete history

The acknowledged socket/wallet association is real local capability. Resolution
also refuses failed/null/mismatched-signature/unsupported-version responses,
requires complete balance evidence and uses exact checked integer aggregation
(`listener.go:283–353,412–435`). These protections do not decode an exchange.
The classifier chooses **one largest raw positive non-quote balance delta**
across tracked wallets (`listener.go:388–409`), then requires quote debit or a
native debit exceeding the recorded fee (`listener.go:355–385`). It can omit
other movements; raw sizes across different-decimal mints are not economic
sizes. A same-transaction transfer/airdrop plus unrelated spending is not,
by those facts alone, a proven purchase of the received mint. The event does
not retain the raw delta/decimals used to reach the heuristic.

`parsedTx` has neither transaction slot nor block time (`listener.go:180–189`),
so the emitted notification slot cannot be cross-checked against a retained
resolved slot. Resolution is confirmed after processed notification
(`listener_subscription.go:59–63`; `listener.go:198–203`). Failed/unresolved or
wallet-mismatched resolutions are skipped, not retained as pending obligations
(`listener.go:124–128`). Reconnect resubscribes; no persistent history cursor,
bounded catch-up or gap record appears in the inspected listener. Complete
stream coverage, finality revision and event-time replay are therefore absent
capabilities, not implicit consequences of reconnection. S1/S2 require owner
identity/time/commitment/coverage choices before code.

### F4 — High consequence / high confidence: duplicate and as-of semantics diverge between hot state and engine

`RecordBuy` queues signature-wide SETNX, wallet ZADD and TTL refresh regardless
of SETNX result (`internal/store/store.go:64–75`). The engine returns early only
**after** that write when `fresh=false` (`internal/engine/engine.go:80–85`). An
identical signature redelivery with a new local `At` can refresh score/expiry
without a new analysis. Signature identity and `(token,wallet)` membership are
not the same thing. A second proven occurrence under one signature has no
separate occurrence key here.

`KOLCount` trims history and counts from lower bound through `+inf`
(`store.go:80–90`). Even merely adding an upper bound is insufficient: for A at
100 then 200 and B at 180, an earlier event interval [90,120] should include A
once **if known/eligible by its decision cutoff**. Latest scores are A=200,
B=180; lower-bound-only yields two, upper-bound-only correction yields zero,
retained occurrence history yields one. These are literal reasoning outcomes,
not results of Redis commands. A received event first usable at 130 cannot
count in a decision at 120. Unknown coverage cannot be reported as zero.

Installed transaction wrapping is not conditional dedupe or proof of rollback,
server behavior, transport certainty or durable reconstruction. Keep Redis a
bounded projection; do not turn its destructive rolling set into historical
authority. S2 separates duplicate neutrality from a later occurrence-history
and as-of query change. Preserve the existing single-process cooldown.

### F5 — High consequence / high confidence: required unavailable paths safely block, but playbook coverage is unfinished

Live-source wiring cannot currently produce the complete required clean
security, linkage and independent-mention set. See `security.go:75–77`,
`holders.go:127–130`, `virality.go:19–23` and the validators/gates above. This is
an explicit refusal capability, **not** a reason to fabricate zeros or relax
caps. A successful HTTP call is not successful DD.

Distinct unfinished paths include creator history/dev score/rug listing,
bundler/sniper/fresh-wallet classification, independent qualified-wallet
confluence beyond a tracked KOL, closed 15m/5m/1m bars, original catalysts and
bounded quality modifiers. Documentation formulas are not actual measurements
or configured runtime checks. The playbook's “Mentions15m or DexPaid” wording
must not weaken the stricter existing mentions gate. Owner-selected profile
and actual evidence remain UNKNOWN; stage individual field contracts such as
S6 rather than claiming the whole playbook is integrated.

### F6 — High consequence / high confidence: reconciled owner concentration has narrower provenance than linked control or one snapshot

The holder adapter correctly aggregates multiple token accounts per owner,
refuses malformed/duplicate/supply-mismatched scans and uses exact raw units
before conversion. It does not infer insider or common control from that scan.
Returned scan slot need only be at/after supply slot (`holders.go:82`), while
only supply slot and a timestamp taken **before** the scan survive
(`holders.go:39`, `model.go:84–88`). Equal totals across two retrieval contexts
are an internal consistency check, not proof of atomic snapshot or independently
complete history. Source truth and actual scan availability remain unobserved.
Program-owned pool/vault addresses are included; no verifiable exclusion or
beneficial-owner inference is invented. Funding links, if later collected,
require defined relation/time/coverage semantics, not automatic common control.
First bounded provenance step: S5.

### F7 — High consequence / high confidence: historical study qualification is conditional, not a decision-time cohort or source authentication

The file-only CLI reads and checks referenced bytes before populating capture
presence (`cmd/nerau/wallet_study.go:74–107`). Evaluation recomputes candidate
digest and joins wallet + evidence digest + capture digest to policy admission
and review time (`internal/walletstudy/study.go:626–697`). That is stronger than
trusting `coverage=complete`, but capture-map presence proves neither the
capture's truth nor the classifier's completeness. Independent admission is
an input obligation, not something the evaluator can authenticate for itself.

Event occurrence must be in the half-open historical window; `available_at`
may follow its cutoff provided it is no later than capture/freeze
(`study.go:784–791`). This is intentional historical reconstruction, **not** a
point-in-time eligibility query. Distinct same-signature events/conflicting IDs
are unsupported in v1 (`study.go:713–752`); do not silently apply a future
multi-occurrence listener profile to this older dataset format.

Observed-only counts become complete-admitted-window counts only through the
full reconstruction conditions (`study.go:1130–1155`). Known failure may coexist
with unknown criteria (`study.go:1187–1211`). The report's three eligibility/
authentication booleans remain false (`study.go:137–149,626–627`;
`cmd/nerau/wallet_study.go:129–148`). No runtime WalletSource/cohort bridge is
present in the inspected source set. The dated profile's initial real screen
is 30 resolved episodes and 7/10, not the general playbook's ten-outcome floor
(`docs/wallet-study-v1-profile-20261127.md:18–37`); code accepts an explicit
versioned policy rather than hard-coding that historical cutoff. No real
wallet qualification or prospective holdout is established here. See S7.

### F8 — Medium consequence / high confidence: local rolling-volume comparisons and mock labels need their original scope

A baseline is a prior provider rolling-m5 **retrieval**, not measured adjacent
non-overlapping candles. Its retrieval age can be 5–6 minutes and source
measurement time is unknown (`market.go:285–303`). Pair-key separation is a
useful implemented protection. Cold start, eviction/reset and missing baseline
must remain no-volume-points, not fabricated prior volume. Optional context
such as buys/sells/market cap cannot repair missing baseline provenance.

MockMarket numbers are token-seeded, but timestamps are wall-clock based;
MockListener uses random selection and restarts its `mocksig-*` sequence
(`mock.go:39–51,115–135`). “Deterministic mock” does not mean a fixed replay
trace or a production-compatible namespace. Use independently fixed clocks,
identities and literals for future assertions; do not treat mock outcomes as
provider observations. See S8.

## 6. Separate observation-capture and typed-record evidence classes

These paths must not be combined into a claim of an integrated history index:

- **Current capture entry:** `internal/source/observation.go:41–56,180–196`
  routes to V2, with a credential-bearing RPC runtime and a separate keyless
  market request. It is not the ordinary keyless Set and was not invoked here.
  Source describes genesis, exact-mint account, confirmed tip and market slots,
  bounded by 20 seconds overall, four seconds per request and a 1 MiB body
  (`observation.go:186–196,222–258`). These code limits prove neither free
  eligibility nor actual billable/network-attempt counts or permitted retention.
- **Normalized V2 only:** request slots identify `NORMALIZED_ONLY`; response
  bytes/digests are not retained (`observation.go:115–129,243–286`). Market
  selection uses exact base mint and deterministic rational liquidity ordering
  (`observation.go:767–833`), but V2 projection removes the pair-address element
  and keeps numeric market facts (`observation.go:157–176`). Do not present that
  projection as a retained pool identity or pool-history series. Different
  capture versus HTTPMarket schemas are not interchangeable adapters.
- **Observed does not mean complete:** expected genesis/envelope, account units
  and explicit authority states are parsed (`observation.go:603–708`); a tip ≥
  account context only yields a measured slot difference, not one snapshot or
  an accepted gap threshold. Successful V2 capture is `OBSERVED_HOLD` with
  `SOURCE_TIMESTAMP_UNKNOWN`, `COSTS_UNKNOWN`, `COVERAGE_UNKNOWN`,
  `SLOT_POLICY_UNSET` (`observation.go:289–295,438–439`). First failure resets
  normalized V2 facts and retains a hold (`observation.go:127–129,284–286`).
- **Older raw-capture helper:** `observation.go:298–435` retains different V1
  raw-body/digest shapes. Its existence is not permission to change V2
  retention or reconstruct withheld bytes. Public entry at 41–45 calls V2.
- **Descriptive typed records:** `internal/model/source_observation.go:5–26`
  carries SourceID, optional requested commitment/floor, returned-slot-known,
  retrieval micros and digests; `Validate` checks representation, not source
  authentication (`source_observation.go:28–49`). `NetworkObservationV2` and
  `EntrySecurityFactsV2` also explicitly limit digest/validation meaning
  (`network_observation.go:5–35`; `entry_security_facts.go:8–35`). Reference
  search found only their own methods in inspected non-test production source,
  not a bridge into the four pillar reports. `SourceObservationV2` requires a
  raw digest; normalized-only capture deliberately withholds it. Any bridge
  needs an owner-frozen profile/retention decision, not a made-up raw digest.

The accepted actual source, source-specific measurement age, historical
coverage, allowed retention and account eligibility are UNKNOWN. Existing
local plans (`docs/test-readiness-20261215/wp11/observation.md:82–88`) already
require a separate exact future capture grant. No new access inquiry is needed
or authorized to document these gaps.

## 7. Next small delivery slices — proposals only, not assignments or a validation grant

First freeze a field register entry for the selected claim: source field/type,
unit, zero/null/sentinel meaning, mint/network/pool/account scope, measurement
and first-usable clocks, accepted age, requested/returned commitment and slots,
coverage boundaries, revisions/conflicts, retention and gate/score use.
**UNKNOWN stays UNKNOWN** until supplied by its factual or policy owner. See
`docs/next-phases-20261215/foundation.md:115–119` and
`docs/technical-completion-plan-20261129.md:458–470`.

Below, “tests” are future source paths/oracles only. None was run, granted a
command budget, or written. New paths are explicitly proposed and need an
owner/path assignment. Do not implement several rows as one broad patch.
Every positive oracle starts with independent complete synthetic facts; expected
results must not be calculated by the same production parser/helper under test.
Fault cases vary one fact at a time, including missing/null/malformed identity,
units, clocks and coverage. No oracle needs live accounts or provider calls.

### S1. One occurrence's provenance clocks and attribution class

- **Bounded claim:** retain notification slot, resolved transaction slot,
  optional chain time, first arrival/usable time and explicit heuristic versus
  qualified classification for one defined occurrence. Exact occurrence key,
  instruction/account discriminator, finality/revision rules: **UNKNOWN** pending
  Buffey/data-owner decision. Do not rename `At` into chain time.
- **Full path:** shared `internal/model/model.go:14–23` event representation →
  `internal/source/mock.go:98–144` fixed-clock fixture branch → real adapter
  `internal/source/listener_subscription.go` / `listener.go:124–136,180–203,283–324`
  → `internal/engine/engine.go:73–104` and hot-state interface. Assert in
  `internal/model/evidence_test.go`, `internal/source/listener_evidence_test.go`
  and `internal/engine/engine_test.go` (future additions, not current coverage).
- **Independent positive:** a literal attributed occurrence has notification
  slot N, independently supplied resolved slot R, optional block time and
  separately specified arrival/usable times; every field survives unchanged.
  A supported qualified example needs independent exchange attribution.
- **Fault:** block time absent remains absent; different wallet, unresolved
  confirmed lookup, conflicting slot evidence or transfer plus unrelated debit
  cannot become a qualified swap. Retain pending/unknown disposition rather
  than silently claim complete history. Stop if attribution policy is absent.

### S2. Duplicate neutrality first; historical membership separately

- **First bounded assertion:** an exact replay of the adopted occurrence changes
  no membership timestamp, absolute expiry, count or decision/cooldown. This
  alone does not implement historical replay or reconnect recovery.
- **Full path:** S1 event identity in `internal/model/model.go` → repeated
  literal delivery through `internal/source/mock.go` and the listener adapter →
  `internal/store/store.go:64–90` → `internal/engine/engine.go:80–104`.
  Proposed `internal/store/detection_test.go` plus existing engine test file
  must compare state pre/post, not only a final wallet count.
- **Independent positive/fault oracles:** one accepted occurrence followed by
  identical deliveries retains original membership/expiry; changed raw amount
  or mint under that occurrence becomes conflict, not overwrite. Simulated
  ambiguous store result returns unavailable, never “not seen, safe to retry”.
  A memory model cannot prove real Redis partial-application behavior.
- **Next separately bounded assertion:** an as-of query over A@100, A@200,
  B@180 returns A once in [90,120] only when usable/eligible by K; a late first
  availability at 130 excludes it at K=120. Future-only mutations leave the
  earlier view unchanged. This needs retained occurrence/revision/coverage
  records; changing the ZCOUNT upper bound is insufficient.
- **Dependencies/stops:** owner identity/time/membership policy (G09/WP02);
  immutable corpus (G02); separately assigned schema/cursor work and authorized
  Redis/DB target for persistence claims. No service call is authorized here.

### S3. Mint-age evidence, not a renamed pool timestamp

- **Bounded field:** a presence-bearing mint-creation fact with basis, identity,
  source, usable time and history coverage; retain both existing pool clocks.
- **Full path:** `internal/model/model.go` + `validation.go` → explicit known/
  unknown `MockMarket` in `internal/source/mock.go` → `HTTPMarket` in
  `internal/source/market.go` and an **owner-selected, currently UNKNOWN**
  mint-history evidence adapter/port in `internal/source/source.go` →
  `gateMarket`, diagnostics and retained-evidence recheck in `internal/engine`
  → `internal/model/validation_test.go`, `internal/source/market_enrichment_test.go`
  and `internal/engine/analysis_test.go` (future assertions).
- **Positive:** independently known mint creation inside the unchanged max-age
  policy passes the age assertion, with pool time reported separately.
- **Fault:** young returned pool on an old mint fails max age; young pool with
  unknown mint creation fails closed for a mint-age requirement. Missing/future
  creation, wrong mint and truncated creation history remain unavailable.
  **Do not invent an RPC capability, use first observed pool as mint creation,
  or silently replace the requirement with pool age.** A refusal-only slice is
  possible before actual evidence access; a real positive path waits for its
  accepted mapping and G02/G11 inputs.

### S4. Bind one authority observation to mint/network/source/time

- **Bounded field family:** authority evidence envelope only, before extending
  the same pattern to every pillar. Retrieval is not measurement time; accepted
  per-field freshness age and source binding are owner inputs, presently UNKNOWN.
- **Full path:** `SecurityReport` envelope in `internal/model/model.go` /
  `validation.go` → matching known/unknown `MockSecurity` in `source/mock.go` →
  `source/rpc.go` read/composite and `source/security.go` report combination →
  `engine.go:305–325`, `diagnostics.go:36–45`, `RecheckEvidence` and the inspected
  `pipeline/admission.go:67–77` reuse boundary → model validation, source
  `rpc_test.go`/`security_test.go`, engine `analysis_test.go` future assertions.
- **Positive:** a fixture with exact bound mint/network, permitted source and
  age inside an explicitly accepted bound preserves known revoked/active states.
- **Fault:** fresh market plus stale/future/wrong-mint authority data still
  refuses; missing authority remains missing, explicit null remains revoked,
  malformed authority cannot fall back to a clean report value. A partial report
  error cannot be hidden by fresh RPC flags. Stop on undefined conflict or age
  policy; do not bolt a raw-digest requirement onto normalized-only evidence.

### S5. Retain holder scan context before claiming snapshot provenance

- **Bounded field:** returned scan slot (and distinct retrieval end) alongside
  supply slot; not a new insider/control inference or exclusion policy.
- **Full path:** `internal/model/model.go:76–89` / validation → `MockBubble` in
  `internal/source/mock.go` → `RPCBubble` in `source/holders.go:39–129` → holder
  diagnostics/gate and evidence recheck in `internal/engine` →
  `internal/model/validation_test.go`, `internal/source/holders_test.go`,
  `internal/engine/analysis_test.go` future assertions.
- **Positive:** independently tabulated raw-account fixture aggregates split
  accounts to owners, reconciles exact supply and retains both distinct slots.
  Expected Top10 is an independently computed rational percentage, not an
  adapter-generated expected value.
- **Fault:** omitted/older scan context, missing material balance, repeated
  account, decimal conflict and source failure leave dependent fields unknown.
  A later slot does not become an atomic snapshot merely because totals match;
  the acceptable consistency policy must be supplied. Unknown insider/cluster
  fields continue to block even when owner concentration is computable.

### S6. One required missing measurement at a time: sell tax or independent mentions

Select **one**, not a multi-provider rollout. Existing unavailable behavior is
the baseline to preserve; a new positive mapping requires a real accepted
measurement contract, not a documented endpoint name.

- **Sell-tax option, full path:** `model.SecurityReport.SellTaxPct` /
  `validation.go` → `MockSecurity` → `HTTPSecurity`/`CompositeSecurity` and any
  newly owner-assigned measured-sellability adapter (path/source UNKNOWN until
  scope freeze) → `gateSecurity`, missing-field diagnostics and retained recheck
  → `model/validation_test.go`, `source/security_test.go`, `engine/analysis_test.go`.
  Contract must bind source units, mint/program, route/amount where relevant,
  tax scope, measurement/usable time and coverage. Positive literal measured
  zero is available 0%; absent sell tax with valid buy tax is unavailable;
  adverse/out-of-range/nonfinite/conflicting/stale data refuses. Transfer-fee
  configuration or successful historic sale alone is not measured swap tax.
- **Mentions option, full path:** `model.ViralityReport` count plus source/window/
  author/coverage binding → `MockVirality` → `source/virality.go` and an explicitly
  assigned collector (source/path UNKNOWN until eligibility/retention decision)
  → `gateVirality`, `Score`, diagnostics/recheck → proposed
  `internal/source/virality_test.go`, model validation and engine analysis tests.
  Positive oracle is a manually enumerated exact-mint, independently authored,
  deduplicated eligible window. Fault oracle distinguishes a **complete empty**
  window (known zero) from unavailable feed, repost duplicates and boost-only
  input (no mention measurement); optional DexPaid cannot repair the failure.
- **Stops:** unknown required scope/unit/eligibility/retention or inconsistent
  evidence. Do not choose thresholds, add spend, scrape restricted feeds, run
  simulations or make a provider call under this proposal. Leave every other
  unavailable required field rejecting.

### S7. Assertion-bounded historical-study versus decision-time separation

- **Bounded deliverable:** freeze a knowledge-time oracle without altering v1
  historical screening or granting cohort activation.
- **Full path:** `internal/walletstudy/study.go` Policy/Candidate/Event/Coverage
  types and validation → explicit synthetic local manifest/policy/capture/
  candidate fixtures in `internal/walletstudy/study_test.go` → file-only input
  adapter `cmd/nerau/wallet_study.go:74–117` → `Evaluate` and CLI report →
  `internal/walletstudy/study_test.go` / `cmd/nerau/wallet_study_test.go` future
  assertions. **No HTTP adapter is appropriate for this file-only slice.**
  `source.Mock*` is not an admission substitute. Shared `model.Signal.KOLCount`
  and the runtime gate remain unconnected; any new bridge needs its own
  model/mock/real-adapter/consumer/test profile and independence policy.
- **Independent positive:** a fully admitted synthetic dataset meets its frozen
  screen only for that reconstruction. Event t=100, first usable=130 is absent
  at decision K=120 and present in a later reconstruction if all other evidence
  qualifies. Admission/review first known later still cannot qualify at K=120.
- **Fault:** backfilled last outcome, unadmitted candidate, matching claimed
  completeness with gap, missing capture bytes or conflicting same-signature
  events cannot become a decision-time qualified wallet. Altering only facts
  unavailable at K must leave the earlier view unchanged. Preserve all three
  eligibility/authentication flags false. No economic algorithm rework or
  runtime tracked-wallet mutation belongs in this assertion slice.

### S8. One volume-baseline identity/presence assertion

- **Full path:** `model.MarketMetrics.PrevVolumeUSD` and `VolumeSurgePct` →
  explicit synthetic `MockMarket` → `HTTPMarket.history` pair/time selection →
  `engine.Score` and missing-baseline diagnostic →
  `internal/source/market_test.go`, `market_enrichment_test.go`,
  `internal/engine/engine_test.go` future assertions.
- **Independent positive:** same-pool literal current m5=60,000 and retained
  baseline=20,000 gives 200% growth, earning the existing 20 points only when
  the configured threshold admits it and required gates independently pass.
- **Fault:** other-pool sample, absent/zero baseline, stale sample, cold restart
  or reset yields no supported growth points; finite derived zero is not proof
  of a measured previous window. Keep baseline retrieval time/window uncertainty
  explicit if a later field is added. Do not reinterpret hourly volume or add
  synthetic volume to make the current sources pass.

## 8. Dependencies, unknown inputs and stop conditions

| Needed input | Accountable input / current disposition |
| --- | --- |
| Occurrence versus delivery identity; exchange attribution; instruction/account discriminator; processed/confirmed/finalized revisions; clock ties, future/late data and gap/cursor semantics | Buffey and data owner via Kenny. **UNKNOWN** beyond current heuristic implementation and the dated illustrative contracts. Do not adopt the fixture's occurrence key as production policy. |
| Requested versus acknowledged wallet membership, empty/unavailable cohort, beneficial independence, qualification cutoff and demotion version | Domain/data owners. **UNKNOWN** for an activated runtime qualified cohort. Tracked address count and v1 historical screen do not supply these facts. |
| Immutable historical source population, exact mint creation, coverage/lookback, absent partitions, corrections and retention/use rights | G02/data owner. **UNKNOWN** actual evidence. No DB/source search, history acquisition or raw-body reconstruction authorized here. |
| Field-specific source meaning, tax/LP/control scope, raw units, measurement/usable times and freshness/conflict policy | Field/source contract owner and Buffey; provenance review is separate. **UNKNOWN** where not encoded/provided. Keep current caps and unavailable rejection. |
| Provider/project/account entitlement, free/no-spend conditions, selected runtime, lawful access and permitted observation retention | G11/account owner via Kenny; **UNKNOWN** actual evidence. Existing code and moving docs do not answer these. No credential lookup or provider attempt. |
| Real Redis/cursor persistence behavior and actual isolated service/version/role/fault target | G07/target owner and separately assigned persistence work. **UNKNOWN**, not proved by local library source or a memory oracle. |
| Connection of normalized facts to accepted trust/reference records and any raw-digest versus withheld-data profile | Contract/source owners; coordinate with separately owned G03/G04/G06 work. No source authenticity or formal acceptance inferred from canonical encoding. |
| New implementation and validation scope | Original user/path owner: exact files, finite commands/time/resources, expected positive/fault outcomes, forbidden effects, receipts and rollback boundary must be separately assigned. Existing exhausted grants remain exhausted. |

Stop a dependent delivery on missing owner policy, unknown target/source identity,
uncertain coverage, malformed/conflicting evidence, unknown units/clocks,
retention mismatch or any required external side effect. Record the blocker;
do not substitute zeros, relaxed gates, a new paid/free provider, inferred
independence or invented timestamps. Preserve earlier immutable views when
later evidence arrives; only an explicitly timed revision may change a later
view. No missed-opportunity count can be recovered merely from observed counts
inside an unmeasured gap.

**Handoff boundary:** this file supplies local source-backed questions and
small future delivery paths. It changes no runtime behavior, original ledger
row, permission, cohort, source activation or readiness disposition. It neither
restarts the missing-handback search nor substitutes for the later authorized
whole-project review.
