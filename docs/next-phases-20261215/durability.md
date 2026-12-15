# History, ownership, accounting and recovery

[Phase map](README.md#phase-map) · [Foundations](foundation.md) · [Original cases](acceptance.json) · [Operations](operations.md)

The decisive experiment is a restart after a lost response. Process B has to discover what A committed, retain any remaining uncertainty and avoid repeating a sale. The following plans define how to distinguish those outcomes. They authorize no writes, service operations or transaction attempts.

## WP06

### Establish what historical records can prove

**Inputs and owners.** WP00, G02 for the historical population, G05 for the meaning of each fee and reserve component, and G06 for writer provenance. Kenny coordinates the data and target owners. Buffey reconciles the producer inventory. TroyHunt evaluates the provenance claim. Use the [operations inventory](../final-goal-and-operations-20261129.md), [three corrections](../technical-completion-plan-20261129.md#g06-corrections-and-engineering-prerequisites) and [strict decode boundary](../../internal/store/journal_decode.go). The following is a source-level update. Actual database actors and dispatch remain unverified.

#### Historical population

1. Request an owner-supplied immutable export manifest with chain, genesis, ledger and wallet scope, producer versions, units, cutoff and clock, included relations, opening balances, record counts, hashes and declared exclusions. Record the basis for completeness independently of the export. A zero-row file alone cannot establish an empty population.
2. Reconcile source counts by version, side, state and owner. Join order to attempt, signature, position generation, reservation, trade, sell or failure, outstanding reserve and any adjustment. Count missing and multiple matches in both directions. Preserve every unmatched record in an exception list.
3. Establish whether amounts came from exact raw observations or display projections. Require token decimals, swap principal, network fee including priority component, tip, rent locked and released, measured payer delta, generation and time evidence. Track absent, present-zero and contradictory values separately.
4. Apply the bounded F1-A correction only in its accepted scope. For historical F1-B, an old all-debit buy of 112 could represent principal 100, fee 5, tip 2 and recoverable rent 5, or principal 105, fee 5, tip 2 and no rent. Basis would be 107 or 112 respectively. The observed debit cannot select between them.
5. Classify each holding as supported under its original semantics, demonstrably reconciled, legacy exit review required, unknown, or contradictory. Allocate an owner and missing evidence to every exception. Keep unsupported positions monitored. No automatic sell, imputed entry, upward adjustment, backfill or removal follows from classification.
6. Reconcile opening plus movements to ending token, cash and reserve balances independently. Include unclosed holdings, unknown outcomes and settled transactions with continuing rent. Retain known conservative losses. A new valuation cannot fix a missing historical basis.

#### Eight writer paths to revalidate

The first six paths reach the [order journal](../../internal/store/orders.go) and [admission store](../../internal/store/admission.go). The legacy sinks are in [store.go](../../internal/store/store.go). The line references identify this working tree.

| Writer | Value and current destination | Producer and evidence to collect |
| --- | --- | --- |
| W1 | Attempt snapshot and projection on journal insert, `orders.go` 341–343 | Direct intent creation and admission both reach the insert. Capture the selected path and producer version. |
| W2 | Attempt snapshot on revision update, `orders.go` 246–269 | Bind previous revision, transition, validated shape and exact row count. Prove immutable projection remains stable. |
| W3 | Conflicting evidence claim, `orders.go` 521–525 | Bind original and conflicting identities and resulting review hold. The conflict grammar has its own validation. |
| W4 | Admission binding, `admission.go` 197–204 | Bind independent tenant, original pause epoch, revision, owner generation and immutable intent. |
| W5 | Nullable USD quote on journal trade, `orders.go` 724–725 | Identify the driver codec and null handling in atomic outcome application. |
| W6 | Nullable USD quote on journal position, `orders.go` 731–732 | Require the same transaction and matching position generation for a successful entry. |
| W7 | Legacy trade quote through `SaveTrade`, `store.go` 281–289 | Include [buy and emergency flatten](../../internal/pipeline/pipeline.go) at 369 and 519 and [automatic exit](../../internal/pipeline/positions.go) via `exitPosition` → `attemptExit` at 563. Three callers share this sink. |
| W8 | Legacy position quote through `OpenPosition`, `store.go` 329–339 | Entry reaches it at `pipeline.go` 395. A successful W7 followed by uncertain W8 requires reconciliation. |

1. Bind each writer to process or job, binary digest, entry point, selected configuration, dispatcher, operation, relation, columns, database, server, schema, search path, role, session, transaction and revision. List maintenance, migration, restore and import writers explicitly. Record evidence for each claimed exclusion and any unknown path.
2. Choose the claim. **Controlled typed producers** require evidence that every admitted actor enforces the typed contract and alternate producers are excluded. **Raw or imported origins** additionally require authorized original bytes and a validator before first normalization. The typed claim cannot support assertions about earlier duplicate spellings.
3. Trace the six domains. D0 holds original input bytes, D1 the typed value, D2 JSON payload bytes, D3 the encoded JSONB parameter, D4 the server JSONB value and D5 decoded readback. For non-null JSONB, text sends JSON while the pinned binary codec adds version byte 1. Distinguish SQL NULL, JSON null and missing field. D3 excludes the rest of the protocol packet. The selected target mode is unknown.
4. Use two synthetic inputs with the same last key value, one containing a duplicate key. A selected D0 validation path must distinguish them before normalization. D4 equality cannot prove this. For typed-only evidence demonstrate the admitted producer, its checks and target-enforced exclusions. See [storage research](research.md#storage).
5. Reconcile target ownership, privileges, inherited roles, functions, triggers, object replacement and schema-version controls with the declaration. A client marker or advisory lock alone establishes no principal identity. Require authorized target evidence for the negative writer case. No access inspection is requested here.

**Return.** Preserve a counted population manifest, bidirectional exceptions, the W1–W8 matrix and a D0–D5 evidence map. For the applicable branch use the proposed duplicate-origin or excluded-principal check from [WP06 in the technical plan](../technical-completion-plan-20261129.md#wp06--historical-basis-and-pre-jsonb-producer-boundary). Stop cutover if any writer lacks an accountable disposition, a historical obligation disappears or normalized data is used to infer missing originals.

## WP07

### Install one compatible storage contract

**Inputs and owners.** WP04, WP06 and WP05's finalized semantics for the accounting steps. Buffey owns storage implementation. Kenny and the target owner supply the schema and role decisions. Napoleon designs the fault schedules. TroyHunt reviews writer exclusion and ownership. G05–G07 require independent evidence. Current [order migration](../../internal/store/migrations/0001_order_journal.sql) and [admission migration](../../internal/store/migrations/0002_buy_admission.sql) remain immutable.

#### Storage and transaction order

1. Assign a fresh ordinal and component version for semantic storage. The historical proposal for another `0002` conflicts with the installed source numbering. Freeze migration bytes, preconditions, checksum, previous supported versions and rollback behavior before touching a target.
2. Separate installation from runtime checks. `NewPostgres` in [store.go](../../internal/store/store.go) executes schema SQL during construction. Plan an installed-schema check with read-only capability discovery, known migration digests and a controlled failure on unrecognized state. The ordinary startup identity should not silently perform DDL.
3. Partition the change into migration and compatibility, strict version dispatch, approval and preparation, evidence, atomic accounting and recovery. Proposed `internal/store/orders_semantics.go` and its tests should expose the [versioned operations](../semantic-route-contract-20261127.md#9-concrete-schemaapi-compatibility-plan) only after their contracts are frozen. Never silently map missing V2 fields to V1 zeroes.
4. Preserve the existing advisory owner namespace, wallet generation, shared mint reservations and signature uniqueness across versions. Serialize owner, wallet, sorted mints, sorted order IDs, reservation, exact position, sorted reserve assets and signature ownership in the agreed order. Reconcile where the tenant settings row is acquired with admission and pause before implementation. Test opposite transaction schedules with independent sessions.
5. `CreateIntentV2` binds the immutable intent and projection to the authorized ledger. For buys, specify how durable admission creates that intent and reservation in the same transaction. A second independent intent insert would bypass the admission contract. `RecordApprovalV2` uses a revision comparison even when the attempt state stays the same. Require referential integrity in both directions. `LoadApprovedV2` returns validated committed state. Readback never grants a new preparation opportunity.
6. `PrepareV2` stores permitted signature, message and approval identities, with no replayable wire payload. `FenceBeforeSendV2` must commit a may-have-sent state before one attempt can proceed. An identical repeated call returns descriptive state. An incompatible identity preserves a conflict and hold.
7. `RecordEvidenceV2` binds independently verified evidence to exact preparation and minimum outcome slot. `ApplyOutcomeV2` commits the journal revision, monetary components, trade or failure expense, position, reservation, reserve assets and accounting status together. Verify affected-row counts. Read back ambiguous results before deciding what remains to apply.
8. Exclude legacy writers across the entire supported scope before any cutover. Cover an old writer operating on a different mint, a competing owner and an unknown record version. An incompatible version stops writes and remains in the recovery report. Rolling back the application must leave new records intact and keep incompatible old writers disabled.

#### Money and reserve oracles

Use integer lamports and raw token units. Apply the [finalized accounting contract](../semantic-route-contract-20261127.md#8-finalized-evidence-native-accounting-and-rent) with measured gross input `I`, gross output `O`, total network fee `F`, priority component `P`, tip `T`, locked rent `L`, released principal `R` and payer delta `D`. Check `D = O - I - F - T - L + R` and cap **gross** obligations `I + F + T + L`. Never add `P` twice. Use wide checked intermediates. These small integers illustrate the arithmetic only.

| Literal input | Expected result | Independent failure mutation |
| --- | --- | --- |
| Buy with I=100, F=5, T=2, L=11 and O=R=0 | D=−118, economic basis=107, reserve=11. | A cap of 117 fails. Recording 118 as basis would expense recoverable capital. |
| Full sale of that lot with O=140, F=5, T=2, I=L=R=0 | D=133, realized=26, token inventory flat, reserve still 11. Combined cash change 15 plus the reserve equals 26. | Deleting the reserve with the position loses 11. A second sale of the same generation must fail. |
| A separately supported return of 11 from the exact reserve generation | Cash increases by 11, reserve falls by 11, PnL change is zero. | Wrong owner, recreation under a new generation or duplicate release must refuse. The initial candidate excludes target-token account closure. |
| Dust sale with O=3, F=5, T=2, basis=7 | Positive gross price, D=−4 and realized=−11. | A negative net amount cannot be used to fabricate a failed transaction. |
| Authenticated finalized failure with F=5, all other components zero | D=−5 and one expense of 5. No fill or position change. | Missing F or a separate tip movement requires review. A transport error alone proves no expense. |
| Known-time realized −6, time-unknown −4 and time-unknown +9 | Risk contribution −10 until valid attribution. Report unknown buckets separately. | A restart timestamp or retrieval time cannot supply the missing execution time. |

Also check exact rational price projection at token decimals 0, 6 and 9, raw amounts above `2^53`, integer limits and one unit past each allowed bound. USD absence preserves native accounting. A later [execution-time annotation](../semantic-execution-time-profile-20261127.md) must preserve monetary identity. Conflicting known times open a review.

**Loss-window decision.** [Current admission](../../internal/pipeline/pipeline.go) reads a rolling 24 hours. The V2 contract describes calendar-day risk. For a synthetic cap of 10 units, realize a loss of 10 at 23:59 and evaluate at 00:01 in the proposed accounting zone. The rolling window still blocks admission. A new calendar day alone would report zero known losses. Repeat with an unattributed loss and then a valid annotation. Record both risk views at each step. Freeze day boundary, zone, outstanding reservations and coexistence of the caps before switching. Preserve the current refusal until the policy is reconciled.

#### PostgreSQL schedules and faults

All 26 existing schedules below remain **unrun for this gate**. Source review counted the table-driven expansions in [settings tests](../../internal/store/settings_postgres_test.go) and [admission tests](../../internal/store/admission_postgres_test.go). A flag, test name or database prefix grants no access. A target assignment must specify host and server, database, schema, effective roles, search path, connection count, deadlines, checksums, permitted operations, failure injection, cleanup and owner.

| Group | Schedules | Evidence required from the future fixture |
| --- | ---: | --- |
| Settings initialization | 3 | Fresh defaults and reload, first toggle, explicit pause and repeat. Preserve exact returned values. |
| Settings interleavings | 5 | Existing row pause-first and buy-setting-first, read miss plus concurrent insert, first use buy-setting-first and score-first. Prove both actors reached the intended wait. |
| Settings parity and controls | 6 | 16 and 17 toggles, explicit pause/resume, tenant isolation, pre-cancel and exported adapter round trip. Reconcile committed revisions and returned state. |
| Admission ordering | 4 | Pause wins, authorization wins, pause/resume ABA and effective versus no-op revisions. Assert original capture remains bound. |
| Admission transaction boundaries | 4 | Authorization and preparation insert rollback, then lost COMMIT responses for each. Distinguish proven rollback from a server commit hidden from the caller. |
| Admission ownership and integrity | 4 | Server generation loss, exact owner backend loss, identity conflicts and SQL history/counter rollback. No fresh authority on error. |

Use independent sessions with server-observed waits and bounded barriers. The settings fixture expects Read Committed isolation and a separate actor pool supporting 17 simultaneous toggle actors. Account for its configured 20-connection ceiling and the fixture pool separately when sizing a disposable target. For a lost-response case, the fixture must observe the actual successful commit before suppressing its response to the caller. Confirm durable state independently.

Distinguish rollback, client loss, application death, database server restart and restoration. The [admission restart](../../internal/store/admission_restart_test.go) and [order restart](../../internal/store/orders_restart_test.go) fixtures have separate scope. A server restart needs the old and new server identities, unchanged stored bindings, owner replacement and evidence of no stale claim. A restored copy must include any gaps since its cutoff in its reconciliation report.

**Exit evidence.** Add A01–A09, applicable C cases and D cases with WP08. Each needs a preimage, intended mutation, observed result, allowed postimage and forbidden-effect counts. Require no orphan approval, duplicate expense, lost reserve, orphan reservation or accepted unknown version. On target drift, unobserved ordering or an uncertain cleanup owner, stop and retain the isolated evidence. Escalate cleanup only for the identified fixture.

## WP08

### Rebuild authority from committed state after every restart

**Inputs and scope.** WP05 and WP07. Buffey coordinates [admission staging](../../internal/exec/admission_stage.go), [journal staging](../../internal/exec/journal_stage.go), [journal ownership](../../internal/store/orders.go), [admission](../../internal/store/admission.go) and [assembly](../../cmd/nerau/main.go). Napoleon checks D01–D08. TroyHunt reviews one-use permissions. The private stages currently exercise injected dependencies. Production startup can build live dependencies before the legacy reconciliation step.

#### Three missing connections

1. Trace `newBuyAdmissionStage` through its `CreateIntent` adapter. The adapter obtains `NewAuthorization`, consumes `PreparationClaimed` and loads the existing record. The generic stage alone can call the ordinary intent creation method. In a future buy fixture, record which implementation receives that call. Require exactly one admitted intent and zero direct inserts outside admission. Define the separate sell authorization against a locked position generation. A buy pause must allow that sell path to progress.
2. Inspect `journalStage.run` between `validateAndSimulate` and `signApproved`. It carries approval in process memory. The proposed V2 path needs a committed approval revision before a permitted synthetic signer can be reached. Suppress the commit response once in a fixture. The database must retain the approval, the signer count must stay zero and a new owner must see an unresolved attempt. Keep the existing five-second step and 30-second stage ceilings unless reviewed separately.
3. Compare a new observation in `finish` with its existing `VERIFIED_OUTCOME` replay branch. New observations check the supplied minimum slot. Replay proceeds to accounting from a stored V1 receipt without recovering a V2 approval. For V2, load the linked approval, verify the stored floor and compare it with the exact evidence slot on both paths. With a floor of 800, a replay at 799 must produce zero accounting writes and retain the conflict. Missing approval keeps the order held. A V1 row cannot acquire the missing proof by upgrade.

#### Startup barrier

1. Resolve the selected mode, validated operator and tenant, chain, genesis, ledger identity and authorized schema without constructing the trading key path. A mismatch yields a visible unavailable state. Use WP01's constructor trace to prove the boundary.
2. Acquire the dedicated owner session and record its generation. Prove the one-process-per-ledger contract as well as the database wallet scope. Prevent competing legacy writers. Connect loss of ownership to immediate cancellation of future sensitive steps.
3. Keep writes paused for the recovery scan. Load every `RecoveryInventory` page with the same scope, generation and limit. Record progress and page counts. Detect repeated, missing, foreign and stale cursors. Require terminal enumeration and a consistency check before publishing a complete inventory. A prior process's success flag is insufficient.
4. Join orders, authorizations, claims, approval references, signatures, fencing state, reservations, token positions, reserve generations, historical blockers and conflicts in both directions. Detect receipts without positions and positions without a matching entry. Preserve a hold even with zero current positions when unsettled obligations exist.
5. Classify each order using the table below. Revalidate the exact durable record under the current generation before a permitted recovery mutation. If the inventory changes, invalidate the prior completion result and reconcile again under the approved bounds. Never use a cursor as a clearance token.
6. Restore risk views, pending reasons, duplicate suppression, stale prices, exposure and unknown losses. Publish hold reasons by scope. Continue supported risk monitoring even if admission is held. Maintain read-only visibility and escalation for holdings whose identity or owner prevents safe execution.
7. Only after the complete inventory, owner and capability checks can the selected disarmed test profile construct permitted workers. Actual signing remains separately gated. On shutdown close admission, cancel and join owned tasks, release generation-bound resources and retain unresolved state.

#### State and replay table

The labels describe transition evidence, including same-state records. They do not introduce new persisted enum values. The first three rows apply to buy admission. Both sides need the later approval, preparation, fence and accounting evidence. Follow the [admission contract](../admission-integration-contract-20261128.md#authority-and-ordered-operations) and [journal dependency order](../journal-integration-20261127.md#required-dependency-order).

| Last established boundary | Fresh path only | Readback, response loss or restart |
| --- | --- | --- |
| Candidate captured | Bind authenticated tenant, original revision, pause epoch, generation, exact intent and evidence. | Changed snapshot invalidates the candidate. Do not refresh an old capture. |
| Admission committed | Only `NewAuthorization` can attempt a preparation claim. | `ExistingAuthorization` describes prior state. Unknown response returns zero usable permission. |
| Preparation opportunity consumed | Only `PreparationClaimed` under current ownership enters the fresh preparation path. | Existing claim or missing response prevents another attempt, including after a validation failure. |
| Exact approval committed | The still-fresh attempt verifies committed bytes, ownership, expiry and current policy before any permitted synthetic signer invocation. | A committed approval discovered later does not restore freshness. Uncertain commit stops the attempt. |
| Preparation committed | Verify signature against the exact message and preserve preparation identity. | No automatic reconstruction, signing or dispatch from stored preparation. Unfenced abort or quarantine needs authoritative adjudication. |
| Send fence committed | Only a fresh `FenceRecorded` with current ownership and fresh evidence can proceed to the single simulated sender invocation. | `FenceAlreadyFenced`, unknown commit, loss or expiry means no send. Preserve possible delivery even if the process died before calling the sender. |
| Submission acknowledgment or silence | Seek finalized evidence against the local signature and exact preparation. | Never resend. Missing metadata, nonterminal state or uncertain inclusion retains the hold. |
| Verified outcome committed | Apply the exact stored components transactionally once. | Read state and resume only the authorized idempotent accounting step if still pending. No repeated external action. |
| ACCOUNTED or conflict | Return the matching committed result or preserve the conflicting claim and hold. | Repeated retrieval cannot produce another trade, realized credit or release. Conflicts require review. |

**Fault proof.** Interrupt immediately before and after every commit, after the real acknowledgment but before client receipt, and between fence and simulated send. Replace the owner at each barrier and mutate a caller-held copy of the approved data. Assert the old owner never advances, stored bytes remain stable, and the new process neither assumes failure nor reclaims a spent opportunity. Preserve signature, context floor and uncertainty for the entire review. Stop cutover if any replay produces fresh permission.

## WP09

### Switch the portfolio as one unit

**Inputs and scope.** WP01, WP03 and WP08. Buffey owns [pipeline](../../internal/pipeline/pipeline.go), [admission checks](../../internal/pipeline/admission.go), [accounting](../../internal/pipeline/accounting.go), [positions](../../internal/pipeline/positions.go) and [reconciliation](../../internal/pipeline/reconcile.go) in sequential changes. Kenny reviews the whole cutover, including [operator reads](../../internal/telegram/bot.go). Process-local guards currently help within one run. `Reconcile` can adjust quantities or close zero holdings without a complete order inventory.

1. Enumerate all callers that write or read trades, quantities, closures, peaks, settings, realized results, wallet holds, reservations and emergency outcomes. Make the selected backend explicit for the whole run. Keep the synthetic ledger isolated. Persistent mode must not write the legacy and journal paths for the same effect.
2. Authenticate tenant independently of the configured operator. Retain the original settings snapshot before analysis. Acquire qualified evidence and exact quote fields. Turn exact decimal or raw amounts into the canonical intent at their source. Do not recover them from the active floating-point `TradeRequest` quantity estimate.
3. Within the authorized reservation transaction, recheck owner, version, pause epoch, revision, evidence age, duplicate mint, active reservations, per-position and aggregate exposure, headroom, open count and loss limits. Reject stale snapshots even if settings changed back. Test two requests competing for the last unit of headroom.
4. Follow the [pause semantics](../admission-integration-contract-20261128.md#pause-completion). A committed pause blocks later admissions. A previously authorized attempt remains identifiable and may still be in flight. Report any unresolved drain. Never automatically retry an ambiguous toggle. A resume cannot clear a reconciliation hold.
5. Route a supported buy or exit through WP08 and consume the atomic result. Bind the position to its entry generation, raw amount, basis, opening facts, peak and thresholds. Preserve risk and escape evidence with the position. A failed open after a proven fill leaves a visible obligation. Snapshot or quantity conflicts cannot be treated as an empty position.
6. Evaluate stop-loss, take-profit, trailing stop, max-hold, stale-price and escape conditions independently of new-buy pause. Preserve the first pending exit reason across price outages and process restarts. Recheck a fresh mark and native quote before a simulated fill. Test simultaneous triggers, stale-to-fresh recovery and shared dependencies that never return in time.
7. Bind every sell to exact generation and remaining quantity. Reject an obsolete trigger after the token is closed and reopened. The initial semantic profile supports full sales only. Keep partial fills and foreign deposits outside automatic disposition until an approved exception policy exists. Never increase sale size solely to match an observed wallet balance.
8. Preserve the [current emergency boundary](../offline-verification-20261215.md#operator-response) for a verified acquisition with unusable basis before any position write. Guard by purchase identity. An ambiguous position write or sell must never cause a second liquidation. Require a durable disposition before enabling equivalent emergency behavior in the new path.
9. Replace balance-driven mutation in journal mode with reconciliation of owner, position, signature, reserve and recorded evidence. Test zero balance with unresolved sell, mismatched quantity with deposit and a foreign account. Keep them visible with reason and evidence needed. Do not manufacture realized PnL.
10. Switch risk reads, operator displays, buys, sells and recovery together behind an explicitly reviewed capability decision. Before rollback, prove no old process can independently issue another operation. If a compatibility check fails, retain the journal and enter an observable hold.

#### Exit behavior to preserve across restart

The [playbook](../../.agents/skills/nerau/SKILL.md#portfolio-and-risk) assigns 60 points to a newly enabled honeypot. The [monitor](../../internal/pipeline/positions.go) assigns 70 against a threshold of 70. [TestHoneypotAloneCrossesEscapeThreshold](../../internal/pipeline/escape_test.go) explicitly protects that stronger response. Keep 70 and ask the policy owner to reconcile the documentation. Replacing it with 60 would suppress a stand-alone trigger.

| Synthetic timeline | Required observation |
| --- | --- |
| Known safe entry, paused buys, then a new honeypot and no usable price | Retain the escape reason and alert. Simulated fills stay at zero until the mark and conversion are fresh. Restart before recovery and require one exit for the original generation when evidence returns. |
| Mint authority returns and top-ten share rises from 10% to 25%, then to 26% | The first increase equals 15 percentage points and adds zero. The second exceeds 15 and adds 22 to 55, crossing the threshold at 77. Test with other triggers inactive. A burn-ratio change alone contributes zero. |
| Two generations of the same mint, with an old queued trigger | Reject the old generation before dispatch even when quantities match. Leave the second holding and its entry snapshot intact. |
| Price peak update fails just before process A stops | Record the failure. Compare the last committed peak with the observed peak after B loads the position. Report the missing interval and preserve any pending exit. A newly initialized peak cannot prove there was no intervening trailing-stop trigger. |
| Security observations unavailable while a max-hold deadline passes | Show the unavailable input and continue time-based checks. In simulation, missing pricing retains an unfilled exit. The price-independent path still requires its own verified quantity and outcome. |

**Exit evidence.** Submit a caller map with zero active legacy financial writes in journal mode, a trace of admission and pause in each order, and per-generation counts for a normal exit, ambiguous sell, confirmed sell with failed accounting and an unrelated supported exit. Require independent monitoring throughout. A blocked asset must not erase another holding's risk obligations.

## WP10

### Demonstrate recovery with two independent processes

**Inputs and scope.** WP09 and the exact G07 target assignment. Napoleon specifies the experiment and expected results. Buffey owns the proposed `cmd/nerau/app_integration_test.go` and an assigned repository fixture, Kenny confirms assembly and TroyHunt checks isolation. Preserve the [refusal harness](../../internal/pipeline/harness_test.go), [synthetic scenario](../../internal/pipeline/selftest.go) and [CLI tests](../../cmd/nerau/selftest_test.go). Those cover memory behavior. The missing G08 proof needs actual repository operations through the application entry boundary.

1. Define the binary and fixture identities, permitted local service endpoints, disposable schema, prior version population, synthetic sources, forbidden constructors, permitted log fields and externally recorded counters. Require no funded material or live dispatch capability. Configure deterministic lifecycle barriers so process death can occur at a known boundary.
2. Start A using the real assembly under the future isolated profile. Record its process identity, schema capabilities, owner generation and completed inventory. Replay a known sequence with duplicates, one missing gate, one valid admission and a post-pause attempt. Check every stage and assert no execution work for refused events.
3. Let one synthetic entry reach verified atomic accounting. Independently inspect the committed identity, reservation, exact quantity, basis, reserve and monetary totals within the authorized fixture. End A completely. Confirm the owning process and session no longer exist before the replacement assumes authority.
4. Start B from the same binary and fixture in a clean process, with no shared heap or preloaded success flag. Record a new generation and complete inventory before new work. Compare its reconstructed facts with the independently recorded state. Keep admission paused and cause one supported exit via the monitor.
5. Reconcile one buy and one sell effect with zero open tokens, exact realized amount, any surviving reserve and no duplicate fees. Assert the simulated sender was invoked once per authorized order over both processes combined. Keep actual network dispatch, funded constructors and legacy writes at zero.
6. Repeat only the separately assigned fault branches below with independent namespaces and expected counts. Preserve a trace that proves each injected interruption occurred at its intended boundary. A timed-out setup has no evidentiary value for a later fault.

| Proposed schedule | Durable evidence before interruption | Required B behavior |
| --- | --- | --- |
| `TestWholeAppPersistentBuyRestartExit` | Accounted entry and active generation | Rebuild exact holding, refuse duplicate entry, monitor while paused, apply one exit. |
| Lost preparation response | A consumed a claim or committed preparation | No second claim, signature or send. Preserve the entry or exit obligation. |
| Death immediately after fence | One fence, zero observed sender calls | Zero sends from B. Preserve uncertainty even when the fixture knows A stopped early. |
| `TestWholeAppUnknownOutcomeRestartHolds` | Sender invoked once, outcome unavailable | Preserve the signature and exposure, suppress repeat sell and new entry, show hold and continue other supported risk checks. |
| Verified result before accounting | Complete authenticated synthetic evidence already durable | Apply exactly once if still eligible, with no new dispatch. |
| `TestWholeAppCommitUnknownNeverResubmits` | Actual commit succeeded, client response lost | Reconcile existing accounting and return the same economic result. No duplicate trade, fee, rent release or PnL. |
| Corrupt final page or incompatible version | Earlier pages appear complete | Refuse readiness before publishing any partial clearance. Surface the affected record for review. |
| Old owner or stale settings | Generation changed or pause/resume advanced epoch | No stale effect. New evidence and authority required for a new candidate. |
| Blocking notifier and cancellation | Exit outcome known, notification delayed | Preserve accounting, release worker resources in order and record bounded delivery failure. |

**Return.** Attach both process identities and exits, externally observed event order, data digests before and after, allowed side-effect counts, operator output, unexpected requests, child joins, unresolved state and fixture disposition. Separate OS isolation evidence from application transport counters. A real DB restart, restoration or physical failure needs its own proof. A mismatch blocks G08 and retains the disputed evidence for review.
