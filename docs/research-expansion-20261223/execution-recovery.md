# Execution, accounting and recovery — local research

Date: **December 23, 2026 · Asia/Jakarta**  
Scope: `internal/exec`, financial ledger/store, `internal/paperjournal`, `cmd/nerau-paper`, and the directly connected accounting/reconciliation/exit-persistence boundaries.  
Disposition: **research only; no implementation, validation grant, gate closure or readiness determination.**

## 1. Method, ownership and evidence limits

This report is the only file written by this lane: `docs/research-expansion-20261223/execution-recovery.md`. The work consisted of local source/document reads and status inspection. No subagents, Go commands, tests, builds, formatter, validator, runner, old-receipt auditor, network/provider calls, DB operations, service control, restart/restore, provisioning, signing/trading or credential/`.env` operations were performed. Context7 was not retried. No source, test, migration, frozen scope, receipt or acceptance ledger was changed.

The existing missing-external-CLI-handback finding is an input, not something searched again here. This is not a handback, nor a review by or on behalf of Kenny, Buffey, Napoleon or TroyHunt. G02/G03/G05/G06 choices remain with their owners. The parent reports that the current source-origin result is **sealed timeout, exit 124, zero test events**; that is parent-supplied context, not a receipt audited here, a test pass or a retry/race/auditor grant. The unrelated source-origin and advisor packets remain independent.

Readiness/evidence boundaries come from `ROADMAP.md:75–161`: bounded G01 acceptance does not extend to the application; the nine-command cycle allowance is exhausted; G02–G14 remain as indexed. G07 needs an identified isolated DB/restart/restore scope, G08 a positive persisted application path, G09 causal paper evidence and G12 platform applicability. This report does not re-score those gates or the 205-row ledger. The technical plan distinguishes source implementation, bounded accepted evidence, runtime-unproven behavior and unsupported behavior (`docs/technical-completion-plan-20261129.md:34–46`). Those categories are kept separate below.

### Initial shared-worktree status

The following pre-existing entries were recorded and preserved. An untracked directory is not disposable; this is an intake snapshot, not attribution of other workers' content:

```text
 M docs/test-readiness-20261215/README.md
 M docs/test-readiness-20261215/research.md
 M docs/test-readiness-20261215/tasks/plan.md
 M docs/test-readiness-20261215/tasks/todo.md
 M internal/ai/xingchi.go
?? docs/evidence/advisor-budget-20261223/
?? docs/evidence/source-origin-20261223/
?? docs/research-expansion-20261223/
?? docs/test-readiness-20261215/tasks/independent-followups-20261223.md
?? internal/ai/xingchi_budget_test.go
?? internal/source/http_origin_contract_test.go
```

The owned report did not exist at intake. Provider adapters, general application lifecycle, formal security/actor gates and CI/package inventory are peer lanes. Pipeline reads here were limited to financial writes, fill consumers, reconciliation and persisted versus process-local exit obligations. A constructor/callsite lookup is not a lifecycle audit.

## 2. Inspected-file inventory — full versus partial

**Full** means the source/text was read end-to-end, not executed, compiled, formally verified or accepted. **Targeted** means only the listed ranges or excerpts were inspected; unlisted portions are not claimed. Test declarations establish intended cases only. No old receipt contents were executed or audited.

### Full reads

| Paths | Coverage |
| --- | --- |
| `AGENTS.md`; `.agents/skills/nerau/SKILL.md`; `ROADMAP.md`; `docs/research-expansion-20261223/REQUEST.md` | Full instruction/index text. |
| `internal/exec/exec.go` (1–451), `solana.go` (1–346), `verify.go` (1–172), `balance.go` (1–114), `fees.go` (1–72), `outcome.go` (1–18) | Full non-test files. |
| `internal/exec/journal_stage.go` (1–543), `receipt_components.go` (1–111), `admission_stage.go` (1–109) | Full non-test files; private/injected mechanisms, not production proof. These and the previous row cover all nine inspected non-test exec files. |
| `internal/store/orders.go` (1–1122); `internal/store/admission.go` (1–360) | Full order-journal/admission implementation. |
| `cmd/nerau-paper/main_linux.go` (1–261) | Full Linux CLI implementation. |
| `internal/model/pricing.go` (1–88); `internal/pipeline/accounting.go` (1–96); `internal/pipeline/reconcile.go` (1–82) | Full files, including current native/USD and balance-repair contracts. |
| `docs/semantic-execution-time-profile-20261127.md` (1–86); `docs/test-readiness-20261215/recovery.md` (1–57) | Full planning descriptions, not receipts of application recovery. |

### Targeted reads and explicit omissions

| Path | Inspected portions / limitation |
| --- | --- |
| `internal/store/store.go` | 125–460: financial schema/migrations, ledger writes and PnL queries; not the Redis implementation. |
| `internal/store/journal_decode.go` | 1–296; remaining helpers 297–403 not fully read. |
| `internal/store/migrations/0001_order_journal.sql` | 19–132, 289–346 and selected constraint/declaration searches; not a full SQL or principal/ACL review. |
| `internal/store/migrations/0002_buy_admission.sql` | Declaration/constraint searches only; not a full migration read or execution. |
| `internal/model/order.go` | 1–433; final helper section 434–480 not fully read. |
| `internal/model/model.go` | 140–225: financial/result model excerpt only. |
| `internal/pipeline/pipeline.go` | 35–132, 222–237, 280–551; financial backend choice, writes and conservative failure flags. |
| `internal/pipeline/positions.go` | 1–142, 225–329, 392–657; exit evidence/accounting/persistence. Not the whole scheduling/lifecycle or risk implementation. |
| `internal/paperjournal/journal_linux.go` | 1–109, 227–980, 1550–1763. Helpers 110–226 and provider-normalization validation 981–1549 not fully read. No provider completeness/eligibility conclusion follows. |
| `cmd/nerau/main.go` | Constructor references at 176, 180, 185 only; no whole-file/lifecycle review. |
| `cmd` and `internal` non-test callsites | Targeted journal/stage/recovery symbol searches. No production wiring of `OpenOrderJournal`, `RecoveryInventory` or the private stages was found in this search; this is a bounded static finding. |
| `docs/technical-completion-plan-20261129.md` | Targeted excerpts within 1–73, 106–210, 258–355: execution/durability/paper/exit/recovery and dependencies. Not full coverage; long combined output was truncated. |
| `docs/journal-integration-20261127.md` | 1–130, targeted integration/state rules. |
| `docs/semantic-route-contract-20261127.md` | Headings plus 589–709, finalized components/rent/time planning only. No whole route/trust review. |
| `docs/next-phases-20261215/durability.md` | 1–79 and 93–194; no claim of full coverage of 80–92. |
| `docs/wallet-study-protocol-20261127.md` | 61–93, 138–156, paper/causality requirements only. |

### Tests inspected as text, never run

- **Targeted body reads:** `internal/exec/accounting_test.go:296–344`; `internal/store/orders_test.go:129–225`; `internal/paperjournal/journal_linux_test.go:131–182,494–587`. Other sections of these files were declaration searches, not full reads.
- **Selected declaration-only inspection:** `internal/exec/verify_test.go`, `journal_stage_test.go`, `receipt_components_test.go`; `internal/store/orders_recovery_test.go`, `orders_fault_test.go`, `orders_restart_test.go`; additional declarations in `internal/paperjournal/journal_linux_test.go` and `cmd/nerau-paper/main_linux_test.go`. No full test-suite review is claimed.
- Useful declaration anchors, **not fresh results**: verifier ambiguity/decimals/account creation/closure/signature cases at `verify_test.go:184,223,261,327`; stage replay/lost-response/slot/rent cases at `journal_stage_test.go:715,751,877,910,918,1011`; recovery/decode/no-partial cases at `orders_recovery_test.go:217,286,607,683`; fault/restart fixtures at `orders_fault_test.go:149,321` and `orders_restart_test.go:34`; paper crash/recovery declarations at `journal_linux_test.go:818,953,1088,1336`.

Omissions include actual target/DB state, principals, mounted filesystems, process behavior, provider truth, binary identity and physical persistence. No source-origin test re-review, dependency provisioning or cryptographic algorithm/key-recovery research was performed.

## 3. Capability map: three different products, not one completed path

| Boundary | Current supported source behavior | Refusal or unproven extension |
| --- | --- | --- |
| Legacy `JitoExecutor` + `SolanaBuilder` | Native wallet-delta verification and exact local transaction/message binding exist. | **Current production Jupiter V1 builder always refuses at `sign` before signing** (`internal/exec/solana.go:264–285`). Basic structure is insufficient to authorize the assembled route. Earlier quote/RPC/provider code can still be reached before this refusal; do not invoke it as an allegedly side-effect-free probe. |
| Legacy mock/dry-run executor | Produces explicitly `Simulated` spot estimates with required price/conversion (`internal/exec/exec.go:419–451`). | Not `Verified`; no fees, slippage or rent model; synthetic signature is not chain proof. The dry-run application ledger is memory-backed (`internal/pipeline/pipeline.go:111–128`). |
| Private journal/admission stages | Injected validation → preparation → fresh committed fence → one sender call → component evidence → accounting sequencing. | Default validator unavailable; process-private approval is not durable V2 approval; no production validator/route/signer wiring (`internal/exec/journal_stage.go:50–74,130–147`). |
| Order-journal repository | Scoped ownership, generation checks, immutable records, reservations, atomic accounting and bounded recovery inventory exist as source. | Not opened by current application startup; no actual DB durability/principal/restart claim. `OpenOrderJournal` itself mutates owner-generation state (`internal/store/orders.go:114–141`). |
| Linux paper executable/journal | Filesystem journal, exact synthetic arithmetic, replay, locking, sync acknowledgment and conservative HOLD/error reports. | Separate from application order journal/positions; not a market-realistic fill path, DB recovery proof or portable/physical-persistence certificate. |

A successful fixture in one row supplies no missing authority, accounting semantics or integration in another.

## 4. Execution, fill verification and unit/cost accounting

### 4.1 Legacy execution: precise success and uncertainty

1. **Pre-submit refusal:** only Solana and valid buy/sell sides; buys need a fresh SOL/USD observation, frozen before build and rechecked before send. Dry run branches to simulation. A missing verifier refuses before building (`internal/exec/exec.go:103–145`). `UnimplementedBuilder` remains a refusing fallback, not an implied signer.
2. **Local identity before submission:** `BuiltTransaction.InRaw` must be nonzero; buys also need nonzero `MinOutRaw`. The signed bytes are decoded/bound to local signature, message digest and configured payer before `sendBundle`. Delivery/status/verifier errors after that point return `UncertainOutcome` with that locally bound identity (`internal/exec/exec.go:131–166,213–253`). This is uncertainty containment, **not** a durable resend fence.
3. **Bundle status is necessary, not sufficient:** the loop accepts confirmed/finalized status, rejects failure/error, multiple bundle records and multiple reported signatures, and requires the reported signature to equal the local one. Timeout explicitly says the transaction may still land (`internal/exec/exec.go:151–166,255–339`). An old description that the executor merely trusts an arbitrary first signature is not current behavior.
4. **RPC fill verification:** confirmed-commitment `getTransaction`, transaction/meta presence, expected payer, exactly one required signer, authentication of the returned transaction identity, no `meta.Err` and representable payer balances are required (`internal/exec/verify.go:44–78`). Requested-mint raw balances are summed across the transaction's touched accounts. Missing owners/amounts, repeated account indices, noncanonical raw amounts, conflicting decimals or overflow reject; expected direction must yield a nonzero delta (`verify.go:80–124,134–171`). Authentication of transaction identity does not independently authenticate all RPC metadata or a trusted execution graph.
5. **Success conditions:** buys require received raw tokens ≥ builder minimum and a negative payer SOL delta; sells require token debit **exactly** `built.InRaw`. Only then, after native result validation, is `Verified=true` set. Sell net SOL may be zero or negative; dust fees must not be erased. If post-fill USD valuation is unavailable, native evidence is retained, not replaced by the request's USD price (`internal/exec/exec.go:173–204`).

This verifier is a **confirmed wallet-net/touched-token-delta verifier**, not the future finalized gross-flow/account/CPI/component verifier. The legacy buy check does not separately prove a gross native debit ceiling, and the legacy sell builder does not carry/enforce a minimum gross native output in `BuiltTransaction`. Wallet direction alone cannot prove either cap or each fee/rent component. Current pre-sign refusal contains this integration gap; it must not be removed to demonstrate a positive path.

A landed failure is not a structured fee-only result on this legacy path: `meta.Err` makes `VerifyFill` return an error, and the caller returns an uncertain outcome (`internal/exec/verify.go:70–72`; `internal/exec/exec.go:161–164`). The fee-only journal capability below must not be projected onto that caller or treated as proof that every failed transaction expense already reaches the application ledger.

### 4.2 Units and the different meanings of cost

| Surface | Exact behavior and boundary |
| --- | --- |
| Builder input | Buy SOL is rounded into lamports; nonfinite/nonpositive/out-of-range/rounds-to-zero values refuse (`internal/exec/solana.go:83–109,334–345`). This float conversion is not a canonical historical accounting format. |
| Quote units | Typed price-impact fraction is converted explicitly to percent; slippage percent becomes basis points (`internal/exec/solana.go:143–183`). No value-magnitude unit guessing is justified. |
| Legacy sell size | Ignores requested quantity and quotes the entire **associated token account** raw balance (`internal/exec/solana.go:112–139`). It is not a generation-bound lot sale or a wallet-wide account scan. |
| Fee/tip | Tip floor selection is bounded by configuration and a 5,000,000-lamport cap, with configured-tip fallback (`internal/exec/solana.go:240–261`; `internal/exec/fees.go:13–18`). `TradeResult.TipSOL` copies the request (`exec.go:168–171`); it is not a measured actual tip component. Do not subtract that metadata again from an already wallet-net result. |
| Legacy native result | Buy `AmountSOL` is payer debit; sell `AmountSOL` is signed payer net credit/debit. `PriceSOL` is that native amount divided by token quantity, not a separately authenticated gross market execution price (`internal/exec/exec.go:181–198`). |
| Durable raw model | `OrderAmount` is uint64 encoded as a canonical decimal **string**; sell intent binds position ID, generation, raw quantity and nonzero cost basis (`internal/model/order.go:27–45,61–118`). Identity syntax is not network/genesis authentication (`order.go:48–50`). |
| Durable V1 profile | Input/output, base fee, priority fee, tip, rent locked/released and payer before/after all require explicit presence, including real zero (`internal/model/order.go:157–236`; `internal/exec/receipt_components.go:10–99`). A content digest establishes identity of a claim, not chain truth. |
| Finality/bounds in durable model | Finalized, positive slot, exact input, minimum output, gross debit/fee caps and fee-only failed outcomes are checked (`internal/model/order.go:289–332`). This stronger record contract is not produced by the legacy `Fill` shape. |

**Do not merge fee vocabularies.** In the current durable **V1** receipt profile, `FeeLamports = base + priority + tip`; gross debit includes that sum plus locked rent and, for buys, input. Credit is sell output. Payer conservation is `after − before = credit + rent_released − debit` (`internal/model/order.go:206–234`). The paper profile and proposed V2 plan instead name network total fee separately from tip; priority is a component of network fee, not another independent charge. Renaming a field without a versioned mapping would risk double-counting.

### 4.3 Exact journal accounting exists, with an intentional rent refusal

- New `VERIFIED_OUTCOME` transitions require a durable V1 profile. **New `ACCOUNTED` transitions reject either nonzero rent locked or nonzero rent released**, as well as unsupported/missing profiles (`internal/model/order.go:405–410`). Legacy aggregate snapshots may remain readable (`order.go:322–326`); readability is not permission to advance them. The stage also holds rent release (`internal/exec/journal_stage.go:344–350,387–395`). Do not describe observed rent fields as implemented reserve accounting.
- Under that supported zero-rent boundary, `deriveOrderAccounting` computes native net and realized PnL with big integers before any UI float projection. Sell realized value is `credit − debit − frozen position cost`; a landed failed transaction has fee expense and no token fill (`internal/store/orders.go:602–646`). An inspected test assertion uses debit `9007199254740993` and credit `9007199254740992` and expects exactly **−1 lamport** (`internal/store/orders_test.go:210–215`). This is an assertion in source, not a test result from this lane.
- `ApplyOutcome` guards revision/hold/reservation/position identity and performs trade insertion, exact buy-position creation or generation-bound full sell deletion, reservation change and `ACCOUNTED` record update in one transaction. Existing `ACCOUNTED` returns its existing record; a known chain failure is recorded as a distinct `fee` event (`internal/store/orders.go:671–772`). Atomic intent is source-supported; an actual lost-commit/restart outcome is not established here.
- PnL queries sum canonical numeric journal amounts and fail rather than defaulting a missing linked journal amount to zero. They retain legacy float compatibility; mixing old rows into a final float cannot recover missing raw precision or provenance (`internal/store/store.go:399–460`; `internal/store/orders.go:775–821`). Cashflow totals, realized PnL, open basis and reserve assets are different quantities; `PnL.NetSOL` alone does not establish all four.
- Journal trade time currently uses the recorded observation time; legacy result time is `time.Now`. Risk queries filter `trades.created_at` and use a rolling last 24 hours (`internal/store/orders.go:724–725`; `internal/store/store.go:403–411`; `internal/pipeline/pipeline.go:412–443`). Neither is an authenticated execution-time/calendar-day policy by itself.

**Planning boundary, not a newly chosen contract:** `docs/semantic-route-contract-20261127.md:589–709` proposes finalized components, `D = O − I − F − T − L + R`, priority as part of network fee, basis `I + F + T`, separately attributed rent reserve surviving token-position deletion, and explicit execution-time provenance. This report neither freezes nor implements that proposal. A historical debit of 112 alone can mean basis 107 plus reserve 5, or basis 112 plus reserve 0; do not infer a split (`docs/next-phases-20261215/durability.md:18`; `docs/test-readiness-20261215/recovery.md:46–48`). G02 lineage, G05 components/reserves and the time/day-loss policy must be supplied, not guessed.

## 5. Idempotency, reconciliation and recovery map

### 5.1 Repository/stage guarantees are narrower than exactly-once delivery

| Mechanism | Source fact | What it does not establish |
| --- | --- | --- |
| Single owner | Scope key is chain/genesis/wallet; network is additionally checked. A pinned DB session holds an advisory lock and increments generation (`internal/store/orders.go:96–141`). Every journal transaction rechecks generation and its own session lock (`orders.go:187–223`). | Actual principal/ACL authority, authenticated target identity or persisted application ownership have not been supplied. A public scope string is not an attestation. |
| Commit uncertainty | Commit failure discards the connection and returns `ErrJournalCommitUnknown` (`internal/store/orders.go:219–221`). | The error does not say rollback occurred. It grants no resend or duplicate accounting. |
| Reservations | Intent creation binds mint/origin identity, refuses conflicting/legacy holdings and requires exact generation/raw/basis for a sell (`internal/store/orders.go:310–378`). | Legacy `SaveTrade`/`OpenPosition` callers are not transformed into journal callers by these definitions. |
| Send fence | Only fresh `FenceRecorded` differs from `FenceAlreadyFenced`; already fenced never means a fresh attempt (`internal/store/orders.go:434–466`). | No guarantee a network call actually happened or happened exactly once. A spent fence with zero observed calls must still remain spent. |
| Evidence/review | Identical evidence/time replay is idempotent; contradictory evidence is quarantined, including stale-caller contradictions; uncertain sell review is sticky (`internal/store/orders.go:492–594`). | A later matching observation cannot silently erase earlier uncertainty or contradictions. |
| Strict decode/effect checks | Bounded decode, exact/presence-aware schema and paired receipt fields exist (`internal/store/journal_decode.go:143–176,198–291`). SQL declares raw domains, identity/signature/reservation uniqueness and deferred accounting consistency (`0001_order_journal.sql:19–22,63–116,289–346`). | Neither a full SQL/principal audit nor an assertion that deployed schema/actors enforce these declarations. Frozen SQL was not changed. |

The **private stage's current replay behavior** is explicit (`internal/exec/journal_stage.go:184–244,246–312,329–402`):

| Loaded state / response | Allowed source behavior |
| --- | --- |
| Absent record, fresh invocation | Validate current injected approval, sign through injected interface, persist preparation, acquire fresh fence, re-read current state/expiry, invoke sender once. Fresh approval has bounded lifetime; the file has 5-second step and 30-second run/approval ceilings (`journal_stage.go:22–26`). |
| Existing `INTENT`, `PREPARED`, aborted state | Replay refusal; do not reconstruct/sign/send recovered intent or preparation. |
| Existing `SUBMITTING` / `RECONCILIATION_REQUIRED` | Hold for separate recovery. No automatic resend or resolving observation that clears the hold. |
| Existing eligible `VERIFIED_OUTCOME` | Try accounting only, no sender; unsupported profiles/rent remain held. |
| Existing `ACCOUNTED` | Return the descriptive existing record, not another economic effect. |
| Owner/context lost, unknown fence/dispatch/accounting reply | Refuse; attempt durable reconciliation only while owner/context remains valid. Failure to write a reconciliation marker does not make the earlier fence safe to reuse. |

Fresh evidence is checked against the in-memory approval's minimum slot (`journal_stage.go:368`). Replayed `VERIFIED_OUTCOME` reaches `finish` without that original approval floor (`journal_stage.go:224–225,344–352`); the V1 durable record does not persist the future V2 approval contract. This is a contained integration limitation, not evidence of a production exploit. Private admission continues only after a fresh `NewAuthorization` and `PreparationClaimed`; readback/existing authorization is never fresh authority (`internal/exec/admission_stage.go:66–106`). No production consumer was found.

### 5.2 Recovery inventory is information, not clearance

`RecoveryInventory` validates scoped records/reservations/positions and owner-bound pagination, checks whole-scope holds/orphans and detects count/revision/hold drift across pages. Every page declares **`WritersMustBePaused=true` and `RevalidationRequired=true`**. It does not clear holds or mutate orders into a recovered state (`internal/store/orders.go:826–890,921–1007,1017–1092`). Pages are separate transactions, not a single immutable multi-page snapshot. A valid cursor or an earlier good page is not admission/signing authority. There is no current application inventory consumer in the inspected callsites.

Opening a real store is not an innocent observation experiment: `NewPostgres` connects, pings and executes base DDL (`internal/store/store.go:245–259`). Order-journal migration is a separate explicit operation (`internal/store/store.go:132–174`). No constructor, migration or DB check was run. Actual target and admitted writers remain unknown, for the security/operations peer and owners to resolve.

### 5.3 Current application financial path remains legacy and partly process-local

- The live financial path uses a Postgres ledger but not the private journal protocol; dry run uses the memory ledger (`internal/pipeline/pipeline.go:111–128,222–237`). A verified buy calls `SaveTrade`, then **separate** `OpenPosition`. Errors latch conservative admission/accounting holds and retain holdings where possible; this is not one journal transaction (`pipeline.go:352–407`). Emergency flattening is guarded and only applies to a verified live fill before a position is safely recorded; an ambiguous position write does **not** justify automatically selling (`pipeline.go:454–525`).
- Unresolved orders, sold/flattened suppression, accounting failure, unsaved loss and pending exits are process-local state (`internal/pipeline/pipeline.go:74–101,528–547`). A valid sell is marked sold before separate `SaveTrade` and `ClosePosition`; a failed close suppresses another sell **in that process** (`internal/pipeline/positions.go:523–627`). This is valuable protection, not fresh-process idempotency.
- Startup `Reconcile` iterates existing saved positions only. A successful zero-raw balance result deletes the row **without inventing a sell or PnL**; a differing positive quantity replaces the UI quantity; read failure retains the row (`internal/pipeline/reconcile.go:30–72`; `internal/store/store.go:376–396`). It does not discover an unrecorded buy, recover an uncertain order signature, establish historical basis/reserve, or reconstruct missing PnL.
- Balance reading preserves missing decimals versus real zero and verifies raw/display equality with rational arithmetic before UI projection. Explicit RPC `ErrNotFound` returns zero, whereas nil/malformed evidence errors (`internal/exec/balance.go:40–113`). But this is a **single derived ATA** lookup. It is not an inventory of all wallet token accounts. The fill verifier, in contrast, sums requested-mint accounts touched by a particular transaction. Their scopes are different.
- **Conditional consequence, not an observed incident:** non-ATA holdings, external transfers or extra tokens in an ATA could make balance repair and full-ATA liquidation diverge from a frozen lot's quantity/basis. Current signing refusal prevents exercising that live path here. The future contract must distinguish unknown from measured zero and holdings from generation-owned inventory before authorizing a sale; this report does not choose the replacement policy.

### 5.4 Exit obligations and peaks: protection present, restart proof absent

`internal/pipeline/positions.go:225–270` evaluates time/escape reasons without requiring a usable price. A pending reason is kept by position ID in memory (`positions.go:283–324`). With missing/stale price, the monitor can retain the exit and alert; simulated execution waits for both a fresh token mark and fresh SOL/USD rather than fabricating a fill (`positions.go:425–509,523–561`). Old descriptions of a price-outage max-hold automatically producing a simulated fill are not current behavior.

Observed peak tracking attempts a monotonic persistent update; SQL uses `GREATEST` and checks the exact update command tag. Write errors block new buys and missing positions hold the token (`internal/pipeline/positions.go:392–422`; `internal/store/store.go:349–373`). An uncommitted high-water mark and an in-memory pending exit still cannot be reconstructed from a lower reloaded peak alone. Fresh-process pending-reason/trigger-time/generation continuity is not proved.

One policy discrepancy must **not** be silently normalized: the skill describes honeypot severity 60, while code uses 70; mint loss contributes 55, and a strictly greater than 15-percentage-point top-ten increase contributes 22 against threshold 70 (`internal/pipeline/positions.go:225–270`; `.agents/skills/nerau/SKILL.md`, Escape monitor). Keep current safeguards unchanged and request policy reconciliation. Changing 70 to 60 would weaken a stand-alone trigger. Entry snapshots, generation attribution and absent security evidence remain distinct issues, not grounds to manufacture a mark or fill.

## 6. Linux paper journal and platform/durability boundaries

### 6.1 What current source supports

- CLI modes/flag combinations are explicit. Capture performs its credential preflight, but **reconcile and resume do not acquire new observations** (`cmd/nerau-paper/main_linux.go:37–155`). Bounded owned regular-file input is checked for symlink components, link count, permissions and stable identity (`main_linux.go:202–260`). No credential values/files were accessed by this research.
- Synthetic profile is fixed and bounded (at most 16 observations, a BUY and a SELL); required cost presence is explicit. The simulator accepts the synthetic fixture, checks ordering/freshness, uses integer/rational floor and slippage arithmetic and holds nonzero rent. Network total fee plus tip is charged; the priority component is not charged again. Full-lot quantity/basis/cash/realized PnL are tracked (`internal/paperjournal/journal_linux.go:242–347,487–600`). This is not AMM liquidity, market-impact or economically realistic execution evidence.
- Namespace handling uses Linux `openat`/`NOFOLLOW`, ownership/private-directory and regular-file/link/permission checks, exclusive creation and writer-exclusive/read-reconcile shared flock, with exact allowed contents (`journal_linux.go:614–755`). These are application filesystem controls, not a statement about an unknown mount's persistence semantics.
- Before acknowledgment, source checks inode/path stability, writes all bytes and syncs file, namespace and parent. An error poisons the writer and withholds acknowledged state; no same-process retry converts uncertainty into success (`journal_linux.go:758–850`). Replay is bounded and validates order/content identity/semantics; a torn tail HOLDs without truncating/salvaging or publishing a valid-prefix financial result (`journal_linux.go:853–923`).
- A writable `Complete` requires the current process's barrier even on a no-op replay. Interrupted observation becomes `UNKNOWN_HOLD`, not a new capture (`journal_linux.go:1604–1631`). Read-only reconcile can validate replay but reports **`durable_ack=false` / `NOT_ESTABLISHED_READ_ONLY`**; writable acknowledgment is only what the current process established through its barriers (`journal_linux.go:1634–1657`). Observation-only output HOLDs, has no financial values and does not verify original raw source bytes for normalized-only V2 records (`journal_linux.go:1697–1706`).
- `PASS`/exit 0 means supported fixture completion, HOLD is exit 20, failure is exit 30; action remains false and error reports withhold state (`journal_linux.go:58–106`). The CLI closes before emitting its report; close/output failure is failure, not success (`cmd/nerau-paper/main_linux.go:160–199`). The inspected test literal permits PASS with cash 9,400, fees 200 and realized **−600** (`internal/paperjournal/journal_linux_test.go:131–150`). PASS does not mean profit or an executable trade.

### 6.2 What remains unproved or unsupported

The implementation uses `_linux.go` and Linux syscalls; no Darwin, foreign-UID, filesystem/mount or hardware power-loss qualification is inferred. Process death, file replay, backend loss, server restart, restored history and physical power loss are separate claims. An acknowledgment after `Sync` is not proof of arbitrary device/controller behavior. No journal was opened or replayed here, and no physical or process-fault experiment ran.

The paper executable's private journal is not `OrderJournal`, the application positions ledger or its owner-generation recovery path. Current dry-run application state is also not this journal. `docs/test-readiness-20261215/recovery.md:5,44–57` explicitly labels all 17 application schedules unrun and separates observer/arithmetic examples from a real two-process experiment. Those descriptions are not new evidence or permission to replay old validation.

## 7. Ranked findings, with facts separated from hypotheses

Ranking is by financial/recovery consequence **if integration is later authorized**, not a claim of a live incident or a formal security severity.

| Rank / ID | Evidence-backed finding | Consequence, containment and remaining hypothesis |
| --- | --- | --- |
| 1 — ER-01 | Application financial writes remain separate legacy calls; key unresolved/sold/loss flags are process-local. Private durable mechanisms are not connected (`internal/pipeline/pipeline.go:74–101,352–407`; `internal/pipeline/positions.go:523–627`; `internal/exec/journal_stage.go:130–147`; `internal/store/orders.go:114–116`). | A positive durable repository fixture cannot establish restart-safe app accounting. **Hypothesis to test:** death after a fill/commit but before record/response may lose an obligation or in-process suppression. No such event was observed; current pre-sign refusal contains real execution. |
| 2 — ER-02 | Legacy verified fills prove wallet-net/touched-token deltas, not the full finalized gross-flow/cap/component contract; Jupiter V1 refuses signing (`internal/exec/exec.go:173–204`; `internal/exec/verify.go:44–124`; `internal/exec/solana.go:264–285`). | Removing refusal without a trusted typed route and independently measured components would overstate verification. Treat this as a protected boundary, not a refusal bug to bypass. |
| 3 — ER-03 | Full-ATA sell sizing, ATA-only balance repair and generation-bound journal lots are different accounting scopes (`internal/exec/solana.go:112–139`; `internal/exec/balance.go:40–89`; `internal/pipeline/reconcile.go:41–69`; `internal/model/order.go:70–118`). | **Hypothesis:** account transfers/extra inventory can cause incorrect attribution, closure or a post-dispatch quantity mismatch. Requires an explicit lot/inventory contract; a balance lookup alone cannot establish basis or a sell. |
| 4 — ER-04 | New accounting requires a complete profile and zero locked/released rent; historical basis/time provenance is not recoverable from aggregate debit (`internal/model/order.go:405–410`; `internal/store/store.go:403–411`; `docs/next-phases-20261215/durability.md:18`). | Nonzero-rent accounting/reserve release remains unsupported, not silently correct. Component/day-loss choices cannot be inferred or selected here. Absence of a rent observation must never become observed zero. |
| 5 — ER-05 | Fresh fence/readback protections and sticky review exist, but stage approval is process-private; recovered VERIFIED lacks the original persisted V2 approval floor. Inventory explicitly requires paused writers/revalidation (`internal/exec/journal_stage.go:50–74,224–225,368`; `internal/store/orders.go:1001,1017–1092`). | Fences/cursors/digests are not recovered authority. **Hypothesis:** unsafe future wiring could mistake them for clearance. No production consumer was found; missing target/approval policy prevents a closure claim. |
| 6 — ER-06 | Pending exits and failed peak persistence have conservative same-process behavior, but no demonstrated fresh-process reason/peak-gap continuity (`internal/pipeline/positions.go:283–324,392–422,425–509`). | A restart must not erase an obligation or claim a lower peak proves no missed trigger. Skill/code honeypot discrepancy is a policy follow-up, not permission to lower current severity. |
| 7 — ER-07 | Linux paper journal has meaningful explicit sync/replay/HOLD semantics, but is a separate synthetic product (`internal/paperjournal/journal_linux.go:758–923,1604–1657`; `docs/test-readiness-20261215/recovery.md:5`). | No inference to app/DB recovery, physical persistence, other platforms, realistic returns or readiness. Positive source assertions and declaration counts are not executed evidence. |

Positive protections worth preserving include exact locally bound transaction identity, explicit uncertain outcomes, signed negative net sales, canonical integer arithmetic, zero-presence requirements, fresh-versus-replayed fences, commit-unknown handling, quarantine, monotonic peak updates and no fabricated simulated fill during missing pricing. The report does not turn an unsupported path into a pass by treating those protections as end-to-end proof.

## 8. Unknown facts that must remain unknown

1. **Historical accounting:** exact G02 immutable dataset identity/completeness/cutoff, token-account lineage, decimals, gross flows, fees, reserve ownership and execution-time source. No DB/export/handback search was performed to fill these.
2. **Unchosen contracts:** G03 typed-field/multiplicity/approval semantics; G05 network-fee/tip/rent/basis and replay compatibility; attribution/day-loss timezone/rolling-versus-calendar policy; treatment of unexplained inventory and legacy holdings. Existing plans are proposals, not owner decisions supplied by this report.
3. **Actual actor/target boundary:** G06 admitted producers/dispatchers/principals and target/schema/ACL evidence, G07 exact disposable scope/roles/sessions/fault/retention/cleanup authority. Source constraints do not supply these facts. Formal assessment belongs to its peer lane.
4. **Persisted application assembly:** selected financial backend, durable approval/claim/hold/peak/pending-exit representation and complete recovery consumer with zero competing legacy writes. The private stage alone supplies none of these integration facts.
5. **Platform/storage:** intended OS/UID/mount/device, sync/locking assumptions, restore history and physical-failure applicability. Linux source is not proof for another target.
6. **Evidence identity:** no newly approved execution selector/budget or actual binary/input/observer/process receipt exists for this research. Parent-supplied exit124/zero events is not evidence that tests ran. No prior grant is reusable.

## 9. Narrow proposed next slices — none authorized or performed

Every proposal requires an explicitly assigned owner, exact path/diff, a genuinely distinct coverage delta and finite budget, prerequisites and independent oracle design **before** implementation or execution. If it repeats the exhausted scope under any wrapper/cache/selector, stop. Proposed roles below are not appointments or named-reviewer acceptance. Quantities in a proposed oracle are synthetic arithmetic, not trading/risk parameters or new G05 decisions.

### P0 — Policy/evidence intake only

- **Proposed owner/path:** policy/data owners; one future assigned document such as `docs/execution-policy-inputs-next.md` (not created). No source ownership granted.
- **Prerequisite:** supplied G02 lineage and explicit G03/G05/G06 decisions/evidence or an explicit unresolved disposition. Record versions, source identities, rent/fee vocabulary, time attribution and lot scope without choosing them by inference.
- **Independent oracles:** a complete evidence packet maps each required fact to its owner/source; debit-only 112, omitted rent and missing execution time remain UNKNOWN in the negative packet. Crash oracle is **not applicable to document intake**; no durability claim may be made.
- **Forbidden/stop:** no history lookup, receipt rerun, reconstruction of original bytes from normalized rows, invented handback or default-to-zero. Stop at a missing decision/identity and retain it as unresolved.

### P1 — Current zero-rent arithmetic/profile delta, pure tests only

- **Proposed owner/path:** accounting maintainer; a later bounded change in `internal/store/orders_test.go` and/or `internal/exec/receipt_components_test.go`, with one explicit owner for each path. No production fix is included by this proposal.
- **Prerequisite:** owner confirms this tests the existing supported V1 zero-rent boundary, not adoption of V2 rent semantics; identify a **new** coverage delta and separate validation grant.
- **Independent positive oracle:** hand-derived literal input 100 + base 3 + priority 2 + tip 2 gives debit/basis 107 with explicit zero rent; later gross credit 140 minus fee 7 gives net 133 and realized 26. Also preserve the one-lamport difference above 2^53. Expected literals must be prepared independently, not generated by the function under test.
- **Fault oracle:** remove one observed-zero flag, mismatch payer conservation, overflow a component, use unsupported profile or nonzero rent: no new ACCOUNTED transition. Fee-only failure yields the literal fee expense and no token fill; once-only application belongs to P3/P5. **Crash limitation:** a pure arithmetic test proves no persistence; commit/crash evidence is P3/P5, not an invented result here.
- **Forbidden/stop:** no DB constructors, outbound/signing, fixture/SQL digest rewrite or altered accounting thresholds. Stop if a passing case requires relaxing the rent/profile refusal or guessing legacy basis.

### P2 — Fresh-versus-recovered stage authority delta, synthetic only

- **Proposed owner/path:** execution maintainer; narrowly assigned `internal/exec/journal_stage_test.go` delta, after the relevant contract decisions. Do not activate `SolanaBuilder` or a production stage.
- **Prerequisite:** exact approved G03/G04/G05 reference, required approval-floor persistence semantics and a new bounded selector/budget. Private fakes must not be represented as trusted chain/SQL proof.
- **Independent positive oracle:** an independently counted fresh injected attempt has one preparation, one committed fresh fence, one synthetic sender call and one supported accounting effect; returned identities/components match literal fixtures.
- **Fault/interruption oracles:** lost fence acknowledgment, owner loss detected before dispatch and recovered INTENT/PREPARED/SUBMITTING allow zero sender calls from that invocation. A fresh attempt whose evidence is rejected for slot 799 against approved floor 800 has **already made one synthetic sender call**: require zero accepted outcome/accounting and no further sends, not a false zero-dispatch assertion. An existing ACCOUNTED record returns the same effect without another send. Check call counts separately from return values and final cash. A simulated lost reply is **not** an actual fresh-process crash proof; defer that to P5.
- **Forbidden/stop:** zero real network/key/provider constructors and no permission reconstructed from readback/digest. Stop if the proposed delta needs an unfrozen approval contract or weakens current pre-sign refusal.

### P3 — Repository recovery/commit-unknown delta on an assigned isolated target

- **Proposed owner/path:** repository maintainer plus separately assigned independent observer; a narrow future `internal/store/orders_recovery_test.go` delta. Existing fault/restart fixtures are references, not commands to run.
- **Prerequisite:** exact G07 target/role/schema/session/fault/retention/cleanup authority, G06 writer evidence and applicable G03/G05 profile. Without these, remain at design only. `NewPostgres`/`OpenOrderJournal` are mutating, not eligible probes now.
- **Independent positive oracle:** a complete page chain under one owner matches independently read immutable identities, reservations, exact raw amounts and holds; eligible zero-rent accounting yields exactly one linked economic effect.
- **Fault/crash oracle:** corrupt last page or ownership/cursor drift yields no partial clearance. For a commit with lost reply, an independent session proves whether commit happened; a clean replacement returns the same committed record without another trade/fee/close/send. Separately distinguish rollback from committed-but-unacknowledged and real backend loss from process death.
- **Forbidden/stop:** no shared/production DB, migration of frozen history, broad principal privileges, public endpoints, automatic reset/cleanup or real send. Stop on unknown target/writer, unexplained rows, failed injection, session/owner drift, effect-count mismatch or unapproved cleanup.

### P4 — Exact-lot reconciliation and exit-obligation contract, design first

- **Proposed owner/path:** portfolio/accounting owner; one later assigned document such as `docs/position-reconciliation-contract-next.md` (not created). A later implementation would need separate ownership of `internal/pipeline/reconcile.go`, the financial portions of `positions.go` and `internal/exec/balance.go`/`solana.go`; none is assigned here.
- **Prerequisite:** owner-selected inventory/account/generation contract, treatment of legacy holdings/unexplained zero, G02/G05 evidence, and explicit persistent pending-exit/peak-gap semantics. Coordinate lifecycle ownership with its peer, do not duplicate that work.
- **Independent positive oracle:** exact generation/quantity/basis and one supported exit remain matched across reconciliation. **Fault oracle:** non-ATA holdings, extra deposited units, missing decimals, stale old-generation reason and conflicting balance evidence cannot become a fabricated sell or invented cost split.
- **Crash oracle to specify:** A retains a pending reason or observes peak 1.40 after entry 1.00 but the write is unacknowledged; B must distinguish last committed facts from the missing interval and must not assert that a lower peak proves no trigger. Expected dispatch/retention policy must come from the owner, not this report.
- **Forbidden/stop:** no policy chosen here, automatic sale of excess inventory, fabricated PnL on zero balance, lowered escape severity or hidden legacy/journal mixing. Stop at any unresolved lot/generation/basis/obligation rule.

### P5 — One positive persisted application schedule, then separately bounded interruptions

- **Proposed owner/path:** application integration maintainer with independent observer; a later assigned `cmd/nerau/app_integration_test.go` slice, as proposed in the durability plan. This depends on actual authorized integration; the current refusing/memory paths cannot substitute for it.
- **Prerequisite:** P0 decisions, implemented/reviewed durable backend selection and recovery, exact G07/G08 scope and deny-outbound/refusal-key fixture. Every legacy financial writer must be independently counted, not merely assumed unused.
- **Independent positive oracle:** A accounts one synthetic lot; after A/session termination, B has a new owner generation, reconstructs the exact lot with buys paused and performs one independently authorized supported exit. Count one entry and one exit synthetic dispatch, one effect per outcome and exact owner-approved monetary totals. Do not infer success solely from matching final cash.
- **Fault/crash oracles, assigned individually:** death after a committed fence but before any call still gives B **zero** sends for A's order; unknown delivery preserves exposure/hold; verified-before-accounting permits only eligible accounting; accounted-but-lost-reply gives no duplicate trade/fee/credit/close. Keep per-order permission/call/reply/commit counters outside A/B. A separately authorized later order must have a new identity.
- **Forbidden/stop:** no real signer/sender/provider, funded component, live toggle, competing legacy writes, production restart, DB-server restart/restore or physical-failure claim. Stop on an unobserved fault boundary, absent obligation, stale-owner effect, unexpected outbound attempt or mismatched counts; preserve evidence instead of resetting and retrying.

### P6 — Linux paper journal: only a genuinely new fault/platform delta

- **Proposed owner/path:** paper-journal/platform maintainer; narrowly assigned `internal/paperjournal/journal_linux_test.go` or `cmd/nerau-paper/main_linux_test.go`, not a replay of their old validation packet.
- **Prerequisite:** identify a new requirement/diff and exact Linux namespace/filesystem/UID applicability, finite process/fault budget and independent expected bytes/state. Non-Linux, foreign-UID and hardware experiments require separate applicable targets/approval.
- **Independent positive oracle:** known synthetic bytes produce literal quantities/cash/PnL and the documented exit class; writable acknowledgment follows the current-process barrier, while read-only reconcile remains unacknowledged. A loss-making PASS must remain distinguishable from profit.
- **Fault/crash oracle:** injected write/sync/close failure must withhold overall success; output failure must not be mistaken for a complete successful report or proof that earlier durable writes rolled back. Independently distinguish partial output from a complete report plus successful exit. A fresh process seeing a torn tail or interrupted observation HOLDs without truncation, salvage, reacquisition or partial-prefix financial report. Record that the fault actually occurred; process-kill evidence is not power-loss evidence.
- **Forbidden/stop:** no provider observations, credentials, market execution, application DB, unsupported rent, destructive journal repair or old-receipt/runner replay. Stop on scope overlap with consumed validation, unknown mount assumptions or a requirement to weaken HOLD/error behavior.

## 10. Handoff boundary

The lane is complete as a local source/planning report. All tests and operational experiments above are **proposed, not run**; code assertions, inspected declarations, planning descriptions and parent-supplied result context are explicitly distinguished. No Go/build/test/formatter/validator result, target attestation, recovery completion, handback, four-owner acceptance or readiness is claimed. Implementation remains paused except for separately authorized work outside this lane; this report grants none.
