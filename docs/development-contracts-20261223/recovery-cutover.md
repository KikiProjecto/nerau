# Recovery-first construction and all-writer cutover · December 23, 2026

**Research contract, not implementation or acceptance.** Scope is this file only.
`F` = inspected source/document fact; `P` = proposed future contract/oracle;
`U` = missing owner decision or operational evidence. No named-reviewer verdict.

Checkout observed at 12:34 WIB: HEAD `0bba35fd0ce5e6fb019bd18133571147cb2f71eb`.
HEAD does not identify the extensively modified/untracked working product.
The intake status was read; every pre-existing path is outside this lane's ownership.
The original ceiling was December 23, 2026 13:11:35 WIB / 06:11:35 UTC.
After a server interruption the next clock read was 13:38:25 WIB: no new window
was assumed. This saved-before-interruption report received bounded reference/
wording and metadata finalization only; remaining unreviewed details stay named.

## 1. Distinct result and inherited boundaries

F: Normal assembly selects the legacy executor and separate ledger calls; the
private journal/admission stage is not its backend. A recovery inventory method
is not a connected startup barrier. The new contract below identifies the
**whole writer boundary**, not a buy-only adapter or a new executable port.

F: Existing constraints, gate dispositions and all 205 ledger rows remain unchanged.
G02/G03/G05/G06 decisions, actual DB identity/principals and G07 scope remain U.
No tests, build, formatter, project validator, old runner/auditor, Context7 retry,
DB/provider/RPC/Telegram/account call, key access, process/service action, signing,
trading, deployment, migration or cleanup was performed by this lane.

Operator enrollment/callback/pause-epoch design belongs to
[operator-intent.md](/home/kiki/Developments/nerau/docs/development-contracts-20261223/operator-intent.md).
Generation-bound quantities, basis, ATA/deposit scope and peak/exit-obligation policy
belong to [lot-exit-contract.md](/home/kiki/Developments/nerau/docs/development-contracts-20261223/lot-exit-contract.md).
Those companion reports are proposals, not permission or dependency closure.

## 2. Current construction and why the barrier is missing

| F: current step | Exact source | Effect/reachability, not runtime evidence |
| --- | --- | --- |
| Validate configuration, acquire Redis, optionally Postgres, then assemble/run tasks | [main.go:92](/home/kiki/Developments/nerau/cmd/nerau/main.go:92) | Normal entry; reverse cleanup defers exist. No journal owner/recovery slot. |
| Postgres construction | [store.go:246](/home/kiki/Developments/nerau/internal/store/store.go:246) | Pool/connect/schema path; not an inert read-only constructor or suitable research probe. |
| Balance reader, source set, advisor, engine, selected executor | [main.go:144](/home/kiki/Developments/nerau/cmd/nerau/main.go:144) | Non-dry-run selection constructs `NewSolanaBuilder`/`NewRPCVerifier` before pipeline reconciliation. Reading constructor source is not acquiring these capabilities. |
| Bot/pipeline construction, both runtime tasks | [main.go:196](/home/kiki/Developments/nerau/cmd/nerau/main.go:196), [app.go:40](/home/kiki/Developments/nerau/cmd/nerau/app.go:40) | Tasks run concurrently; cancel/join exists but is not readiness sequencing. |
| Pipeline reconciliation | [pipeline.go:133](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:133), [reconcile.go:33](/home/kiki/Developments/nerau/internal/pipeline/reconcile.go:33) | Local legacy balance/ledger reconciliation, not journal inventory/approval recovery. |
| Journal owner and paged inventory | [orders.go:116](/home/kiki/Developments/nerau/internal/store/orders.go:116), [orders.go:1021](/home/kiki/Developments/nerau/internal/store/orders.go:1021) | Defined, not called by normal assembly. Ownership acquisition itself writes generation state. |

F: Current Jupiter V1 assembly remains refused before signing
([solana.go:285](/home/kiki/Developments/nerau/internal/exec/solana.go:285)).
A constructor-order defect is not evidence that a live transaction was possible.
The private validator also remains unavailable by default
([journal_stage.go:70](/home/kiki/Developments/nerau/internal/exec/journal_stage.go:70)).
No proposal below removes either refusal.

## 3. All-writer/backend matrix

`Live-selected` means statically selected by non-dry-run assembly, not observed execution.
With disabled trading/dry-run, [pipeline.New:111](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:111) selects its in-memory simulation ledger; do not
mistake that process-local product for the separate paper executable or durable journal.

| Writer/caller and current backend | Current reachability / persistence | P: mandatory cutover disposition |
| --- | --- | --- |
| Buy: `executeBuy → executor.Buy → SaveTrade → OpenPosition` ([pipeline.go:280](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:280); [store.go:273](/home/kiki/Developments/nerau/internal/store/store.go:273), [store.go:327](/home/kiki/Developments/nerau/internal/store/store.go:327)) | Live-selected; separate SQL operations, no atomic buy/journal/position boundary. Simulation uses memory. | Authenticated retained admission + exact intent + one preparation claim; one canonical atomic outcome application, zero legacy calls. |
| Autonomous price/max-hold/security/pending exit: `managePositions/managePosition → exitPosition → attemptExit → Sell` ([positions.go:330](/home/kiki/Developments/nerau/internal/pipeline/positions.go:330), [positions.go:515](/home/kiki/Developments/nerau/internal/pipeline/positions.go:515)) | Runtime monitor; independent of buy pause. Local exiting/sold/unresolved guards; separate trade save and close. | Same canonical backend/owner as buy; exact generation/lot contract; persist obligation and suppression; retain risk supervision. |
| Manual exit / operator sell | No such command among normal registered handlers ([bot.go:171](/home/kiki/Developments/nerau/internal/telegram/bot.go:171)); no current operator-exit writer identified in bounded pipeline/Telegram scan. | Record ABSENT, not “integrated.” Any future manual exit is a new authorized caller of the same backend, never direct `Sell`/SQL. |
| Unrecorded holding emergency flatten: `flattenUnrecorded → attemptFlatten → Sell → SaveTrade` ([pipeline.go:448](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:448)) | Known live buy receipt + unusable `positionFromBuy` basis, **before any position write** ([pipeline.go:376](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:376)). Ambiguous `OpenPosition` errors hold without flatten. `flattenedBuys`/unresolved/unsaved loss are process-local; flatten trade save is separate SQL. | Cannot reuse legacy emergency accounting after buy cutover. Require accepted durable recovery/holding lineage; unknown lot/basis holds, no invented sell intent. |
| Fee-only failure | Legacy executor/verifier error path does not provide a successful failed-cost ledger application; private `ApplyOutcome` supports fee-only outcome ([orders.go:602](/home/kiki/Developments/nerau/internal/store/orders.go:602), [orders.go:671](/home/kiki/Developments/nerau/internal/store/orders.go:671)). | Account an authenticated failure/cost exactly once through selected backend. Do not translate error/timeout into “zero fees” or a fill. G05 semantics U. |
| Unknown buy/sell/flatten outcome | `unresolved`, `buyAccountingFailed`, `soldPositions`, `flattenedBuys` and pending-exit guards ([pipeline.go:85](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:85), [positions.go:526](/home/kiki/Developments/nerau/internal/pipeline/positions.go:526)); process-local, not durable history. | Durable reconciliation/claims/wallet holds before retry capability; late success requires evidence, not another send. Restart never clears uncertainty. |
| Confirmed sell, ledger close | `attemptExit` marks sold, attempts trade save then `ClosePosition` ([positions.go:599](/home/kiki/Developments/nerau/internal/pipeline/positions.go:599)); legacy close deletes by ID ([store.go:391](/home/kiki/Developments/nerau/internal/store/store.go:391)). | Trade, generation-checked position deletion, reservation release and ACCOUNTED must share one transaction. Lost close acknowledgment never permits second sell. |
| Startup repair / quantity reconciliation | `Pipeline.Reconcile` ([reconcile.go:33](/home/kiki/Developments/nerau/internal/pipeline/reconcile.go:33)) through `UpdatePositionQuantity`/`ClosePosition`; ordinary assembly supplies balances only for live+persistent mode, so repair targets legacy SQL, not simulated holdings ([store.go:378](/home/kiki/Developments/nerau/internal/store/store.go:378)). | Enumerated repair authority only; no unjournaled overwrite/delete of generation-bound lot; unexplained zero is not a realized exit. Cross-reference lot lane. |
| Peak/exit-obligation writer | `observePeak → UpdatePositionPeak`; pending reason/observed peak and related holds partly local ([positions.go:288](/home/kiki/Developments/nerau/internal/pipeline/positions.go:288), [positions.go:392](/home/kiki/Developments/nerau/internal/pipeline/positions.go:392)). | Include durable obligation/peak-gap policy in boundary; policy U. Preserve existing holds rather than replace financial backend while forgetting risk state. |
| Daily loss/exposure/duplicate admission | `checkBuyRisk` reads positions/`RealizedPnL` plus `unsavedPnL`; `admitBuy` serializes local execution ([pipeline.go:412](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:412), [pipeline.go:528](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:528), [store.go:403](/home/kiki/Developments/nerau/internal/store/store.go:403)). | Same canonical outcome projection and durable holds as exits. Current admission queries a rolling 24-hour cutoff and adds adverse-only local unsaved PnL; intended day/attribution/basis profile remains U. No mixed/lost loss source. |
| Settings initialization and updates | Runtime `Settings` may INSERT missing defaults; `LookupSettings` is non-creating; `UpdateSetting` writes SQL ([settings.go:30](/home/kiki/Developments/nerau/internal/store/settings.go:30), [settings.go:54](/home/kiki/Developments/nerau/internal/store/settings.go:54), [settings.go:78](/home/kiki/Developments/nerau/internal/store/settings.go:78)). | Count initialization as a writer; exclude it before recovery/enrollment authority. Pause/admit atomicity belongs to operator lane; not solved by another settings read. |
| Journal/admission writes | `OpenOrderJournal`, `CreateIntent/AdmitBuy`, claim, prepare, fence, evidence, reconciliation, abort, outcome and reservation/wallet changes ([orders.go:116](/home/kiki/Developments/nerau/internal/store/orders.go:116), [admission.go:211](/home/kiki/Developments/nerau/internal/store/admission.go:211), [admission.go:287](/home/kiki/Developments/nerau/internal/store/admission.go:287)) | Defined SQL-backed methods; production dispatcher disconnected. Owner/fence/readback guards are mechanisms, not target/ACL or recovered semantic approval proof. |
| Schema/repair principals and alternate writers | Base schema startup plus explicit migration methods; actual DB actors, jobs, raw/import paths, owners/ACLs U. | All-writer claim cannot close from Go call graph alone. G06 target/principal/codec boundary and chosen typed-only/raw-import scope are required. |

F: Private atomic accounting writes canonical trade and buy position or deletes the
exact sell generation, updates reservations and journal state inside `j.run`
([orders.go:671](/home/kiki/Developments/nerau/internal/store/orders.go:671)).
Its current ACCOUNTED transition refuses nonzero locked/released rent
([order.go:408](/home/kiki/Developments/nerau/internal/model/order.go:408)); no new rent
semantics or support is implied. Migration triggers are not actual least-privilege
principal evidence; current legacy mutators cannot be assumed compatible with them.

## 4. P: recovery-first construction state machine

These are **proposed orchestration states**, not existing exported APIs.
No new implementation/test/migration/runtime grant is created by naming them.

| State and transition guard | Permitted capability / invariant |
| --- | --- |
| B0 INERT: parsed nonsecret configuration; mode and backend identity fixed | No credential-bearing builder, signer, sender, ingestion, bot polling, settings initialization or financial mutation. |
| B1 TARGET-BOUND: exact separately approved target/schema/principal/checksum evidence | Verification path must not call current auto-DDL `NewPostgres` as a supposed read-only probe. No provisioning/migration hidden in construction. |
| B2 OWNER-BOUND: pinned owner session and generation acquired on selected backend | Acquisition explicitly counted as a durable effect. Ownership context binds every subsequent page/action; old owner has no authority. |
| B3 INVENTORY: all keyset pages read, validated and staged privately | Page one is never readiness. Retain claims, reservation bindings and wallet review holds; cursor validity alone grants nothing. No usable valid-prefix publication after late failure. |
| B4 DISPOSITION: every scoped order/holding classified under supplied G02/G03/G05/G06 policy | Readback is not a fresh claim/fence. Resolve only with authority; otherwise retain named durable HOLD. Recovered verified evidence needs accepted approval/source/slot binding. |
| B5 SEALED-PLAN: owner still current; complete inventory and hold/position/loss views agree | One selected backend; all old financial writers disabled in the proposed assembly. No key-bearing capability yet; no dual accounting or optimistic empty-ledger assumption. |
| B6 RISK-READY: independent monitor/reconciliation/alert consumer connected to complete state | Held exposure remains visible; buy pause does not stop risk obligations. Whether a held scope can start read-only supervision is an explicit owner policy, not automatic sell clearance. |
| B7 ADMISSION-READY: operator enrollment + atomic admission authority connected | Ingestion/commands only after barrier; route semantics still fail closed. Persisted pause is not proof earlier orders cannot send. |
| B8 EXECUTION-CAPABLE: only after separate accepted adapters and explicit runtime authorization | All sends remain current-owner/exact-intent/fresh-claim/fresh-fence constrained. Current refused signer/validator stays refused until separately replaced/reviewed. |
| Any failure/owner loss → HELD or startup failure | Revoke new work; preserve durable obligations; bounded cancel/join before release. Never resume stale sender or claim running risk protection when startup never reached B6. |

P: Construction can be split into an inert plan, an owner/inventory/disposition
barrier and a post-barrier capability factory. This is a required seam **shape**,
not a claim that a recovery integration port or accepted V2 approval record exists.
B3 completion does not clear any hold. A session loss between B5 and a sender must
still be caught by per-action ownership checks; a startup-only boolean is inadequate.

## 5. P: minimum atomic cutover boundary

1. One wallet/network/genesis/operator/backend identity covers buys, all exit
   causes, emergency flatten/recovery, outcome application and risk projection.
2. Select new versus legacy **once for the entire financial lifecycle**, not per
   order side or error path. Preserve dry-run isolation as a distinct product.
3. Versioned schema/checksums, exact-lot/admission/outcome contracts and recovery
   coordinator must agree before new writer capabilities exist. Preserve historical
   migrations `0001`/`0002`; any new ordinal/compatibility profile is owner-selected.
4. Disable legacy trade/open/quantity/close/repair entry points for the new scope;
   merely attaching a journal to `executeBuy` leaves exits/flatten/loss mixed.
5. Migrate no unknown legacy lot implicitly. Adopt/reconcile/hold from supplied
   lineage; rollback cannot switch a committed new fill back to legacy accounting.
6. External writer/principal closure is an additional G06 boundary. No custom
   session setting or trigger replaces admitted-actor/ACL evidence.

U: Exact API, migration number, immutable profile, approval persistence and takeover
adjudication are unfrozen. The matrix defines the minimum review set, not a patch. Its completeness claim
is bounded to the normal `cmd/nerau` financial lifecycle and named methods above;
unknown DB actors/repair jobs remain an explicit external-writer gap. Atomic
backend selection is not a transaction wrapped around signing/network I/O: only
canonical outcome/trade/position/reservation/accounted effects share the DB commit.

## 6. P: inert counters and future literal oracles (NOT RUN)

All future cases need a new exact authorized scope. Fakes stand in for capabilities;
no fixture below permits a real signer, RPC send, service restart or DB mutation now.

Counters should distinguish constructor **attempts** from successful construction:
`baseDDL`, `ownerAcquire`, `inventoryPages`, `inventoryComplete`, `settingsInit`,
`builderCtor`, `verifierCtor`, `listenerStart`, `botPoll`, `validate`, `sign`,
`prepare`, `freshFence`, `replayedFence`, `send`, `observe`, `applyAttempt`,
`accountedTransitions`, `tradeRows`, `positionCreates`, `positionDeletes`,
`legacySave/Open/Quantity/Close`, `heldOrders`, `riskStart`, `buyAdmissionOpen`.
Record identity/generation/profile and ordered barrier events, not secrets.

| Future schedule | Independently literal expected result |
| --- | --- |
| Positive synthetic construction | Owner acquired once; complete terminal page observed before capability factory; `riskStart=1` before `buyAdmissionOpen=1`; each selected post-barrier constructor exactly once; every pre-barrier capability counter zero. |
| Target/checksum/owner refused | No later stage; all capability/ingestion/settings-init/financial counters zero. Failure is not startup success. |
| Valid first recovery page, later page error | `inventoryPages≥2`, `inventoryComplete=0`; `builderCtor=verifierCtor=listenerStart=botPoll=riskStart=buyAdmissionOpen=0`; no published partial financial state, hold release, send or accounting effect. |
| Owner lost after inventory, before capability construction | No construction/admission; retained holds and newer-owner recovery required. Session/generation replacement must invalidate stale cursor/action. |
| Owner lost after construction, before signing/sending | Inject loss at an acknowledged ownership-check barrier: zero subsequent stale-owner sign/send/accounting; observe cancel/join. A sender already entered cannot be recalled; classify it as potentially sent and reconcile, not a false zero-send assertion. |
| Fresh order positive, synthetic zero-rent profile | `sign=1`, `send=1`, one fresh fence, one ACCOUNTED transition, one trade, exact buy position or sell deletion; all legacy financial counters zero. Independent arithmetic example for the supported zero-rent wallet-net subset: declared buy debit `1,000,005` lamports, sell credit `1,000,004`, realized `−1` lamport; raw position/fee fields must also be predeclared. These synthetic amounts are not live parameters or G05 choices. |
| Claim/prepare/fence committed, response lost | Lost claim response: `sign=send=0`. Lost prepare/fence response: signer may already be 1 but `send=0`; no second signer or readback-to-send. Read exact durable identity under authority; claim presence is not a fresh winner. |
| Sender response lost | Total send attempts remains 1 across repeated recovery; observe exact prepared identity; no new signer/sender. Unknown outcome retains claim/hold and has zero fabricated accounting. |
| Replayed `FenceAlreadyFenced` | `replayedFence=1`, `send=0` for that invocation regardless of stored signature/bundle. |
| Outcome/ACCOUNTED commit response lost | Reload same outcome/order under authority; total committed trade/position/ACCOUNTED effects exactly 1, even if `applyAttempt>1`; no resend. |
| Sell filled, close response lost/fails | No second sell; loss/exposure and position hold remain conservative until canonical transaction readback resolves. Never infer missing position means a sale. |
| Confirmed fee-only failure | Exactly one cost outcome/trade, zero buy position creation/sell deletion, reservation/hold disposition matches accepted contract; replay creates zero additional cost. |
| All-writer interception | Drive buy, monitor exit, flatten/recovery, repair, settings-init and loss reads separately; assert selected backend and explicit zero legacy writes. Manual-exit row remains absent until independently implemented. |

### Existing fixture references, not new evidence

F: [WP08:302](/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md:302)
identifies existing fake-stage tests:
`TestJournalStageAccountsOnceWithoutPersistingPayload`,
`TestJournalStageCancellationAndOwnerLoss`,
`TestJournalStageCommitAcknowledgementLossNeverResends`, and
`TestJournalStageReplayCannotClearCommittedUncertainty`. The documented oracles
are sequencing, cancellation/owner loss, accounting once and no replayed send;
actual current test bodies were **not re-reviewed or run in this continuation**.
They do not establish a complete constructor barrier or persisted app cutover.

The same [technical plan:303](/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md:303)
labels `TestRecoveryAllPagesBeforeAdmission` and repository-stage fault cases as
**proposed**, not existing implementation. Its
[WP10:331](/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md:331)
proposes a real scoped-repository A → terminate → fresh-owner B → recovered exit
schedule. Existing construction/join files are
[startup_test.go](/home/kiki/Developments/nerau/cmd/nerau/startup_test.go) and
[app_test.go](/home/kiki/Developments/nerau/cmd/nerau/app_test.go); no current body
coverage or result is credited here beyond inherited source-routing context.
Thus §6 gives an exact future oracle contract, not a claim those integration
fixtures already exist or permission to run the historical selectors.

## 7. Remaining owner inputs and evidence register

- U G02: immutable historical population/cutoff, raw quantities/decimals,
  lot/fee/rent lineage and disposition of unexplained/legacy holdings.
- U G03/G04: typed coverage/multiplicity, trusted validator/outcome source,
  durable approval reference and recovered simulation-floor authority.
- U G05: fee/tip/rent/reserve/basis/failure-cost policy and backward compatibility.
- U G06: typed-only versus raw/import choice; actual target/schema/principals,
  ownership/ACLs/codec paths and all admitted writers/repair dispatchers.
- U G07/G08/G10: isolated fixture identity, approved sessions/fault/cleanup/restart
  scope; connected positive-path criteria and bounded cancellation/progress SLOs.
- U operator/lot policies: follow companion reports; no choices made in this lane.

This research makes no implementation, receipt, four-owner review, gate closure,
current-tree test success, usable live exit, or readiness claim.


## 8. Hash and read-extent register

Hashes below identify raw file bytes observed at finalization, not a historical
receipt or proof those bytes were constant throughout a concurrent session.
FULL means text read, not every linked dependency mastered. A truncated combined
output is not promoted to a full read. Prior historical source reads are inherited
context; only explicit continuation extents receive the credit listed here.
No public/moving documentation or dependency fetch was performed in this lane;
local working source is distinguished from unknown installed/runtime behavior.

| Input (absolute path) | Credited extent in this continuation | Observed raw SHA-256 |
| --- | --- | --- |
| [AGENTS.md](/home/kiki/Developments/nerau/AGENTS.md) | FULL; project constraints | `1aa327f47a86fe8d7fc349997787225dfc6002db0606fc6ecec355ad69833b06` |
| [.agents/skills/nerau/SKILL.md](/home/kiki/Developments/nerau/.agents/skills/nerau/SKILL.md) | FULL; domain invariants | `e4095241c11b3d282407ebcbae40426a3826997ff4593479eee55794f8138b2a` |
| [docs/development-contracts-20261223/REQUEST.md](/home/kiki/Developments/nerau/docs/development-contracts-20261223/REQUEST.md) | FULL; effect/path/time scope | `98994c845f22e7e6b34838298d23a28170ed0fc3e62323397ff610e1767fec82` |
| [ROADMAP.md](/home/kiki/Developments/nerau/ROADMAP.md) | Conservative targeted credit: 1–180, 241–363; initial combined output truncated; no full attestation | `4baf3082229fe3cb14945a14b2b743b7434d47f75b7b11d6285a871c5a4f74b9` |
| [docs/research-expansion-20261223/synthesis.md](/home/kiki/Developments/nerau/docs/research-expansion-20261223/synthesis.md) | FULL, 1–235 and 236–473 | `b18a5a2261fe58ede96672a58c82d9459d98d44520f7095c9a138f555fbdd4bc` |
| [docs/research-expansion-20261223/architecture.md](/home/kiki/Developments/nerau/docs/research-expansion-20261223/architecture.md) | Heading/routing search only now; inherited narrowed map, not full credit | `ee2518bfb0d74ba2a922c3a40ab49fa472ef455587faf9090fae2e4918d52a09` |
| [docs/research-expansion-20261223/execution-recovery.md](/home/kiki/Developments/nerau/docs/research-expansion-20261223/execution-recovery.md) | Heading/routing/recovery matches only now; inherited narrowed map, not full credit | `8c1148b97f104d9d5bbb4cabf3e8dcf2ecfddaa917de3afe65b0ebbea19b0d00` |
| [docs/admission-integration-contract-20261128.md](/home/kiki/Developments/nerau/docs/admission-integration-contract-20261128.md) | FULL, 1–132; newly explicit full-read declaration | `50f144cdf3b0277363509642c050db9b292616e99c8539eaa3655bcaf74b9816` |
| [docs/technical-completion-plan-20261129.md](/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md) | 71–95, 279–337, 436–473; other bundled lines truncated; not full | `fade73f88617d4fa004bb4cded885ab7bd514ba46d9cef3c2d7d23608dd2e025` |

Direct source extents: `main.go:36–210`; `app.go:1–78`;
`pipeline.go:105–237,280–550`; `positions.go:1–55,544–628`;
`reconcile.go:1–82`; `settings.go:24–83`, plus function/callsite routing in the
matrix files. Other store/stage/SQL/monitor details use the explicitly supplied
prior source-read context and narrowed maps, not a fresh full source audit.
Companion operator/lot reports are cross-reference-only, not accepted/reviewed
content in this lane. Linked original evidence and actual DB principals were
not inspected or inferred. No full-project, test-body or dependency coverage claimed.

**Effects/handback:** this worker wrote only this report. Parent/peer concurrent
changes are not attributed to this worker; preservation reconciliation belongs
to the parent. No unfinished shell execution was intentionally left running;
server-interrupted read output is not credited as a result. Provider events
available here supplied no token-usage or billing totals; none is invented.
