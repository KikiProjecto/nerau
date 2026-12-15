# Portfolio persistence and writer inventory

[Assessment](../README.md) · [Assignments 16–17](../tasks/plan.md#wp06-historical-evidence) · [Assignments 24–27](../tasks/plan.md#wp09-and-wp10-application-rehearsal) · [Machine inventory](inventory.json)

**G06 is open.** This December 15 supplement locates eight JSONB writes in the [application source snapshot](../../evidence/application-20261215/source.sha256). Three callers share the legacy trade writer, including the independent exit monitor. Moving just the buy caller to the journal would leave both sale paths and several readers on the old contract. The inventory supplies partial evidence for tasks 17 and 24. Actual processes, selected driver settings, principals, permissions, historical population and stored effects remain unknown.

## Eight writer sites

Each location gives the first line of SQL and the line where Go arguments begin. The [journal](../../../internal/store/orders.go) and [admission store](../../../internal/store/admission.go) use the P1 owner session. The [legacy store](../../../internal/store/store.go) uses the P0 application pool. These are source group names. Their database identities could coincide. Each slash in a caller path denotes another call.

| ID | Group | SQL/bind | Columns | Go arguments | Source callers |
| --- | --- | --- | --- | --- | --- |
| W1 | P1 | `orders.go:343/343` | `nerau_order_journal.snapshot`, `nerau_order_journal.projection` | `$2=blob`, `$3=projection` | `CreateIntent`, `AdmitBuy/admitBuyTx` |
| W2 | P1 | `orders.go:261/261` | `nerau_order_journal.snapshot` | `$1=a` | `mutate`, `FenceBeforeSend`, `RecordEvidence`, `ApplyOutcome` |
| W3 | P1 | `orders.go:525/525` | `nerau_order_conflicts.claim` | `$2=blob` | `finish` |
| W4 | P1 | `admission.go:204/204` | `nerau_buy_admissions.binding` | `$5=blob` | `AdmitBuy` |
| W5 | P1 | `orders.go:724/725` | `trades.usd_quote` | `$11=r.Projection.USDQuote` | `finish` |
| W6 | P1 | `orders.go:731/732` | `positions.entry_usd_quote` | `$6=p.USDQuote` | `finish` |
| W7 | P0 | `store.go:283/288` | `trades.usd_quote` | `$18=res.USDQuote` | `executeBuy`, `flattenUnrecorded/attemptFlatten`, `exitPosition/attemptExit` |
| W8 | P0 | `store.go:331/338` | `positions.entry_usd_quote` | `$15=pos.EntryUSDQuote` | `executeBuy` |

* **W1–W4** use locally encoded bytes. W1 creates the initial attempt and projection together. W2 updates the attempt against an existing revision. `mutate` covers preparation, abort and reconciliation transitions. W3 stores a conflicting claim through `RecordEvidence`. W4 binds the admission in the same transaction as intent creation. Keep each value's grammar distinct.
* **W5–W6** pass nullable quote values to the driver. The private [stage](../../../internal/exec/journal_stage.go) calls `RecordEvidence` and `ApplyOutcome` from `finish` at lines 378 and 392. `ApplyOutcome` writes a trade or fee, opens a position only on a filled buy, handles the matching close on a filled sell and updates journal state in its transaction. Those branches need separate receipts. The [admission stage](../../../internal/exec/admission_stage.go) also constrains who can create a buy intent and claim preparation.
* **W7–W8** pass nullable quote values independently. In [pipeline.go](../../../internal/pipeline/pipeline.go), W7 occurs at 367 for a buy and 517 for a flatten. W8 occurs at 393. In [positions.go](../../../internal/pipeline/positions.go), `exitPosition` delegates at 518 to `attemptExit`, which reaches W7 at 608. These locations supersede the earlier [phase plan's line numbers](../../next-phases-20261215/durability.md#eight-writer-paths-to-revalidate) for this snapshot. The presence of an interface call leaves actual dispatch unproved.

## What changed since November 29

The original inventory directory contained `inventory.md`, `inventory.json`, `source-bindings.json` and `readback.json`. All four, the separate review and the three pinned pgx files matched their original digests. The [parent hashes](inventory.json) identify the packet and review. Of its 75 project inputs, 58 match and 17 have changed. The additional non-test files are [app.go](../../../cmd/nerau/app.go), [command self-test](../../../cmd/nerau/selftest.go), [pipeline self-test](../../../internal/pipeline/selftest.go) and [subscription handling](../../../internal/source/listener_subscription.go). The December [28-file change list](../../evidence/verification-20261215/source-delta.tsv) uses a later intake and includes tests.

The [security review corrections](../../security-completion-plan-20261129.md#72-preserve-and-apply-the-three-g06-documentation-corrections) apply as follows.

1. **G06-DOC-1.** A controlled typed producer can be assessed without universal upstream raw capture. For either path establish the actual producers, dispatch, principal exclusions, history, recovery and coordinated changeover (E1, E3 dispatch, E4, E5, N3–N5). Original-byte, duplicate-origin and selected raw/import claims additionally require evidence before the first normalization (E2, E3 raw, N1–N2). An unsupported past origin remains unknown under F1-B. Preserve `NORMALIZED_ONLY` and existing holds. This review authorizes no new capture.
2. **G06-DOC-2.** The older search already contained the monitored sale in `positions.go` at line 348. Today's W7 row follows the new helper through the same sink. There are still eight SQL sites.
3. **G06-DOC-3.** Keep D0 original input, D1 typed Go value, D2 JSON payload, D3 selected encoded JSONB parameter, D4 stored JSONB and D5 decoded readback distinct. For a non-null JSONB parameter in the pinned codec, text carries D2 and binary prepends byte `0x01`. SQL NULL has no payload. It differs from JSON `null`, a missing member and zero bytes. Record the domain, format and length of each permitted digest. A D3 digest excludes surrounding protocol framing.

The [PostgreSQL protocol](https://www.postgresql.org/docs/16/protocol-flow.html#PROTOCOL-FLOW-EXT-QUERY) separates simple queries from extended Bind messages. The pinned [pgx connection](https://github.com/jackc/pgx/blob/v5.11.0/conn.go#L689-L708) also supports client interpolation. A Go `$n` placeholder alone cannot establish a distinct Bind parameter or its format. Verify the actual mode before claiming D3. See the [codec evidence](../research.md#portfolio-source-evidence). Two inputs such as `{"v":1,"v":2}` and `{"v":2}` can yield the same D4. A D5 read cannot recover the original spelling.

## Application paths

| Boundary | What the current code does | Required observation before cutover |
| --- | --- | --- |
| Construction | [Assembly](../../../cmd/nerau/main.go) 144–204 can construct a balance reader, builder and verifier before `Pipeline.Run` reconciles. [NewPostgres](../../../internal/store/store.go) 246–262 applies schema SQL. | Separate installation from startup verification. Exercise disarmed constructors with controlled dependencies. Block input until the ledger owner and recovery inventory are established. |
| Mock and dry run | [Pipeline.New](../../../internal/pipeline/pipeline.go) 105–132 gives both modes memory positions, no persistent trade writer and no balance reader. PostgreSQL can independently supply settings. With PostgreSQL present, `Run` checks for zero persistent positions for the chat or refuses startup. | A successful mock round trip cannot prove the next process will reconstruct a persistent holding. Prove that a fixture cannot reserve, fence or release any real identifier. |
| Persistent path | The constructor selects PostgreSQL for financial state only with enabled, non-dry execution and a non-nil pool. `validateLiveStartup` rejects missing dependencies. No selected non-test Go call opens an order journal, reads `AdmissionSnapshot` or calls `RecoveryInventory`. | Create a separately reviewed, isolated application fixture. Preserve the live refusal. Never enable trading to test persistence. Verify one selected backend and zero legacy financial writes. |
| Admission | [Settings equality](../../../internal/pipeline/admission.go) 19–23 ignores `UpdatedAt`. `checkBuyRisk` reads positions and realized PnL separately at 434 and 438, then includes unsaved adverse PnL. `admitBuy` checks exit activity, revision and holds. | Pause and resume during a blocked quote. Keep displayed values equal. Prove an earlier epoch cannot create a reservation and a replayed update cannot create a second disposition. Race the last unit of headroom. |
| Entry | `executeBuy` verifies a receipt, attempts W7 and then W8. Failed W7 can leave a visible holding. W8 uncertainty or conflict holds new buys without automatic liquidation. | Hide a committed reply independently at each boundary. Verify the exact trade, holding, reservation and hold from a second session. A missing acknowledgment supplies no authority to sell. |
| Emergency | When position construction fails before W8 on a matching fill, `flattenUnrecorded` may reach the emergency sale and W7. The original purchase signature identifies the local guard. | Preserve the original fill and any possible sale across process loss. Verify zero second sale and one durable disposition of remaining exposure. |
| Monitor | `managePositions` reads settings and holdings at 357–358. `observePeak` attempts a monotonic write at 404. A transient failure preserves the observed high in the watch and blocks new buys. A conflicting row also blocks sales of that token. | Compare the stored and observed highs and first pending reason before and after restart. Another independently verified holding must retain monitoring during a buy pause. |
| Sale | `attemptExit` calls `Sell` at 576. For a valid receipt and basis it marks the position sold locally, attempts W7 at 608 and closes the position at 615. Each write can fail separately. | Lose each response. Require one accounting effect for a proven outcome, no second sale and an outstanding obligation wherever resolution is incomplete. |
| Reconciliation | [Reconcile](../../../internal/pipeline/reconcile.go) 41–63 reads positions and a balance per mint. It closes on zero raw balance or replaces a mismatched quantity. The [reader](../../../internal/exec/balance.go) 57–89 checks the associated token account and maps `ErrNotFound` there to zero. | Reconcile the full authorized account set, ownership, generation, partial disposals and unsettled orders before changing a holding. A zero in one account cannot resolve a pending sale. |
| Sell quantity | [BuildSell](../../../internal/exec/solana.go) 115–140 uses the current raw associated-account balance. [receiptMatches](../../../internal/pipeline/accounting.go) 70–83 compares the request with a relative tolerance of `1e-6`. | Compare intent, locked lot, builder input, exact evidence and accounting in raw units. A one-unit change at a million units can fit that tolerance. It must still fail exact full-lot identity. |
| Operator and risk views | [Telegram](../../../internal/telegram/bot.go) 544–621 distinguishes simulated holdings and realized totals from persisted positions and lifetime cash flow. PostgreSQL `RealizedPnL` and `PnL` combine legacy and journal rows. The risk caller requests a rolling 24 hours. | From the same selected backend reconstruct cash, open basis, reserves, realized amounts and unresolved debits. Label each clock and reporting period. Show the two [midnight risk views](../../next-phases-20261215/durability.md#money-and-reserve-oracles) before selecting G05 policy. |

The process stores `pendingExits`, `exiting`, `soldPositions`, `flattenedBuys`, `unresolved`, `exitRevision`, `buyAccountingFailed` and unsaved adverse PnL in memory. A clean heap loses these protections. Persist the underlying facts and replay each unresolved obligation under its owner generation. Do not clear uncertainty because the new process has empty maps. The [local peak experiments](../../evidence/position-20261215/README.md) cover one watch's lifetime.

## Original cases and distinguishing checks

These 31 [original cases](../../next-phases-20261215/acceptance.json) remain open. The [semantic contract](../../semantic-route-contract-20261127.md#10-adversarial-acceptance-matrix) defines A as an accepted fixture, R as rejection and U as unknown. Split mixed codes into separate fixtures. Here `C01` through `C14` mean compatibility cases from the original ledger. The newer [engineering scenarios](../scenarios.md) use a separate numbering system. No check below grants authority or records a runtime pass.

| Case | Expected | Distinguishing experiment and effect |
| --- | --- | --- |
| D01 | U | Hide approval commit acknowledgment. Recover its exact bytes with zero signing attempts on either run. |
| D02 | R | Remove a required approval reference or supply an orphan. Check rollback across both records. |
| D03 | R | Change identity on replay of an approval, signature or preparation. Retain a conflict and prohibit another approval, signature or dispatch. |
| D04 | R | Supply an invalid synthetic signature or a different verification identity. Refuse before preparation or fence. |
| D05 | U | Lose the owner before a dependency or after its commit. Check for no later detached effects and preserve any fence. |
| D06 | U | Lose a fence acknowledgment or stop before dispatch. Recover possible delivery and permit zero resends. |
| D07 | U | Drop or replace a sender reply. Keep the original local identity and count one invocation across processes. |
| D08 | U | Fail the reconciliation write or lose its acknowledgment. The existing fence and hold survive both replays. |
| A01 | A | Separate the enduring reserve from transient native-account rent. Verify gross cap, cash conservation and basis independently. |
| A02 | A | Gross proceeds 3 less fees and tip 7 give net −4. With basis 7 record a filled sale at a positive gross price and realized −11. |
| A03 | R | Offer returned reserve principal as sale proceeds. Preserve its separate owner and reject the sale classification. |
| A04 | R | Charge an identified priority component twice. Require the measured total network fee exactly once. |
| A05 | U | Give only a net debit of 112. The histories with bases 107 and 112 cannot be distinguished. Preserve the hold. |
| A06 | A | Close the full lot with 11 still reserved. Require the separate reserve in fresh inventory. |
| A07 | A | Remove optional execution time and USD facts from a complete native result. Account once and retain every time-unknown adverse debit without positive credit. |
| A08 | A | Check the 0, 6 and 9 decimal examples against exactly half a SOL per token. Also distinguish adjacent raw quantities above 2^53. |
| A09 | R | Count one internal wrap, unwrap or rent movement twice. Refuse the duplicate without deleting the trace. |
| C01 | A | Compare all original V1 canonical values and digests after migration. No invented approval or rewritten basis. |
| C02 | R | Present V1 verification as V2 approval. Retain an explicit legacy blocker without inferring a slot floor. |
| C03 | R/U | Refuse unsupported version writes. A record whose meaning cannot be recovered remains visible and blocks clearance. |
| C04 | R | Require target evidence that a prior unscoped writer cannot write even on another mint after cutover. |
| C05 | R | Compete across versions under one advisory namespace and generation. Require one owner. |
| C06 | R | Repeat a signature, origin or reserved mint across versions. Observe one ownership decision. |
| C07 | U | Keep the open generation of a V1 accounted buy in the explicit legacy review inventory. |
| C08 | U/A | Distinguish rollback, lost response and committed readback. A possible send stays held. Eligible committed facts recover once across all economic effects. |
| C09 | R | Give simulated orders persistent identifiers. Prove they cannot modify the persistent claims. |
| C10 | A/R | Resolve the valid reference graph. Change an ancestor or introduce a back reference and require refusal before approval. |
| C11 | R | Remove a type tag or prerequisite kind. A syntactically valid digest cannot establish the missing semantics. |
| C12 | R | Attach an invented instruction or destination to a metadata fee. Require the typed runtime fee and exact measured total. |
| C13 | A/R | Release the matching reserve once. Recreate the account under a fresh generation and refuse old, stale or duplicate releases. |
| C14 | A/R | Compare set permutations for one digest. Reject duplicate members or noncanonical encoded order while preserving semantic list order. |

## Independent accounting examples

The seven [arithmetic checks](test_accounting.py) reproduce the proposed [G05 examples](../../next-phases-20261215/durability.md#money-and-reserve-oracles). They use synthetic integers and an illustrative fixed 1,440-minute day. The production loss window, time zone and treatment of unsettled exposure still require a decision. No example authenticates a fill, establishes ownership, changes F1-A or selects a trading profile.

| Comparison | Expected result | Decision it isolates |
| --- | --- | --- |
| Two histories each debit 112 | A principal of 100 plus fee 5 and tip 2 leaves 5 reserved. Principal 105 with the same costs and zero rent leaves nothing reserved. | A single historical debit supports both 107 and 112 as possible bases. Keep the actual lot unresolved without component evidence. |
| Add a transient lock and refund of 3 to the 118 purchase | Net debit stays 118. The gross requirement rises to 121. A ceiling of 120 fails. | Counting refunds before applying the ceiling would admit a purchase above the gross limit. |
| Sell the lot and release the reserve separately | The sale leaves 1,015 cash and 11 reserved. Returning 11 later yields 1,026 cash with realized PnL unchanged at 26. | A reserve can outlive the position. Its generation and ownership still need proof. Target-token account closure remains outside the candidate profile. |
| Loss of 10 at 23:59, measured at 00:01 | Rolling risk includes −10. The new calendar day includes zero. | A calendar-only change could release the full cap two minutes after a loss. Keep current protections pending G05. |
| Replace the known loss with −6 plus undated −4 and +9 | Rolling risk includes −10 and calendar risk includes −4. After attributing −4 to the prior day, calendar risk returns to zero. The undated +9 supplies no headroom. | Preserve the unknown bucket and original monetary identity when appending a time annotation. |

The examples also distinguish gross price from a negative net sale, check a fee-only expense, reject missing components and compare integer ratios above the exact range of a floating-point display. The cap and conservation checks assume the supplied measurements. They cannot establish that a reserve came from the right account or that a lost reply had a durable effect.

## Next recovery experiments

1. Kenny and the authorized owners identify the target, schema, search path, installed versions and timestamp. Buffey maps each admitted process and job to its binary, dispatch site, column, operation, session, transaction, revision and authenticated principal. Include P2 installation, P3 import, maintenance and restore, and P4 isolated fixtures. TroyHunt reviews actual permissions, inherited rights, functions, triggers, object replacement and justified exclusions. A client order marker, Go type or advisory lock cannot prove permissions. Retain only permitted redacted evidence.
2. Kenny and Buffey compare the independent examples with the proposed G05 policy, including ownership, loss attribution, generation and missing components. The data owner supplies an authorized G02 population and cutoff. Retain each unmatched lot, signature, unresolved attempt and reserve on a named exception list.
3. With the required contracts and separately approved G07/G08 target, Napoleon observes [R00](../recovery.md#interruption-matrix) first. Starting at 1,000 synthetic lamports, A records one purchase, leaving 882 cash, 107 basis and 11 reserved. B acquires a different generation, discovers one lot under a buy pause and closes it once on fresh synthetic evidence. Require 1,015 cash, realized 26, reserve 11, two unique orders, two single-use fences, two controlled calls and zero legacy financial writes. Reserve return requires a separately supported fixture.
4. Use fresh fixtures for R05 (fence with zero calls), R06 (one call without a terminal result), R08 (rollback) and R09 (commit without acknowledgment). Count effects independently before and after replacing A. B may resume only proven accounting. It must never send A's order. R11, R13 and R14 cover owner loss, pause replay and the missing peak. Complete every remaining schedule under its own scope. Record a missed checkpoint as untested.

## Recheck the supplement

From this directory, the portable commands use only repository files and the Python standard library. The optional last command also reads the four historical inventory files, the separate review and `json.go`, `jsonb.go`, `pgtype_default.go` under the supplied pgx v5.11.0 `pgtype` directory. Supply only the original approved locations.

```sh
sha256sum -c SHA256SUMS
python3 -B check.py
python3 -B test_portfolio.py -v
python3 -B test_accounting.py -v
python3 -B check.py "$inventory_directory" "$review_file" "$pgtype_directory"
```

The [checker](check.py) verifies all 168 inputs, scans 73 non-test Go files for 65 selected calls and matches each table column to its numbered argument. It checks the guide's writer table and the original keys and result codes for the 31 cases. The 10 [regression tests](test_portfolio.py) alter copies in memory. The lexical scan recognizes the forms in this pinned tree only. It cannot resolve interface dispatch, discover external writers or certify the prose interpretation of a case. Source drift requires a new comparison. No application, SQL or earlier G01 command runs here.
