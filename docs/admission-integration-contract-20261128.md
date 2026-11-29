# Admission integration and failure contract

November 28, 2026. Owner: Buffey. This contract defines the next staged
integration; it does not activate the production dispatcher or signer.

## Authority and ordered operations

1. Authenticate the tenant independently of the order's configured operator.
   Obtain `AdmissionSnapshot` on the owned journal before analysis. Retain its
   revision, pause epoch and owner generation; never refresh an old candidate
   with a newer snapshot. Complete intent construction and evidence capture
   must retain those original expectations.
2. Analyze and establish the exact complete intent, immutable projection and
   evidence digest. `CaptureAdmission` validates their binding to the retained
   snapshot. A syntactically valid digest is not source authentication.
3. `AdmitBuy` is the durable admission boundary. Pause and admission serialize
   on the authoritative tenant row. Pause committed first rejects stale buys;
   authorization committed first remains an identifiable in-flight order.
   `NewAuthorization` alone permits attempting a preparation claim.
   `ExistingAuthorization` is readback, never another preparation opportunity.
4. `ClaimBuyPreparation` must return `PreparationClaimed` on the current owner.
   `PreparationExisting`, errors and unknown results stop automatic execution.
   Claim commitment consumes the preparation opportunity even if validation or
   signing later fails. Recovery may authoritatively abort/quarantine an
   unfenced order; it must not resume signing because no fill was observed.
5. The private staged executor validates/simulates the exact intent, checks
   current ownership, then permits one signer call. Persist exact preparation,
   obtain a fresh `FenceRecorded`, recheck owner/approval freshness and make
   one sender call. `FenceAlreadyFenced` and unknown fence results never send.
6. Acknowledgment is not a fill. Observe finality, exact transaction/message,
   complete intent bounds, wallet/token balance deltas and costs. Persist
   verified evidence, then atomically apply trade, position and ACCOUNTED
   effects in the separate accounting transaction. Recover durable outcomes
   and accounted results idempotently; never repeat send or ledger effects.

The new admission-stage adapter is private and inert. Its only fresh path is
`AdmitBuy(NewAuthorization) -> ClaimBuyPreparation(PreparationClaimed) -> Load`.
The existing staged executor then owns validation, preparation, fencing,
observation and accounting. The adapter never calls legacy `CreateIntent`.
Startup and `Pipeline.executeBuy` remain outside this new path until their
separate cutover criteria below are implemented and checked.

## Pause completion

The persisted settings write is the linearization point for new admission.
An already committed authorization may continue while paused under the
accepted store contract. A pause response may claim “new admission stopped”
only after that write succeeds. It must not claim “no transaction can still
send” without draining or reconciling every prior authorization/claim/fence.

Any drain coordinator must track exact tenant/order/owner identities, close
admission before awaiting in-flight work, allow risk/exits to continue, bound
waiting with cancellation, and expose unresolved orders. A toggle with an
unknown commit cannot be retried as another toggle. Repeated explicit pause
may reconcile current state without fabricating a fresh epoch transition.
Multiple processes must use the database authority; a process mutex cannot
provide cross-process pause or ownership guarantees.

## Failure/replay oracle

| Boundary | Durable outcome may exist? | Automatic retry allowed? | Required recovery |
| --- | --- | --- | --- |
| Admission error before proven rollback | Yes | No | Read authorization under new authoritative owner |
| Authorization readback | Yes | No fresh claim | Preserve exact old binding, reconcile |
| Claim response lost | Yes | No | Read claim; never interpret presence as fresh winner |
| Validation/signing failure after claim | Claim exists | No new signing | Abort/quarantine via separate authority |
| Prepare/fence response lost | Yes | No signing/send | Inventory and reconcile exact durable state |
| Sender response lost | Transaction may land | No resend | Observe exact signature/message and reconcile |
| Outcome/accounting response lost | Yes | No repeated external effect | Reload then idempotently apply verified outcome |
| Owner loss, death or database restart | Any prior commit | No old-owner action | New generation, inventory, bounded recovery |

All error paths return zero usable fresh decisions. A readback success is not
proof that an earlier attempt failed or that a new caller can repeat it.

## Acceptance schedules

Independent PostgreSQL sessions must prove both pause/admit orders through
server-observed blocking barriers; same-journal goroutines are insufficient.
Test stale revision and pause/resume ABA, no-op counters, initialization races,
cross-wallet/same-tenant contention, complete rollback of intent/reservation/
authorization, claim rollback, exact owner-lock loss and owner generation
replacement. Lost-commit tests must consume real COMMIT acknowledgment before
withholding the response. A synthetic error before COMMIT does not establish
committed durability; proven rollback requires a separate assertion.

Restart preparation persists both migration checksums, exact order/admission/
claim identities and postmaster start time. Recovery requires a newer server,
advancing owner generation, unchanged durable bindings and no stale claim or
send. Cleanup removes only the exact fixture schema created by that run.

Opt-in flags and database-name prefixes are safeguards, not user permission.
Actual execution requires an approved isolated target and owned cleanup scope.
An absent approval must skip before DSN lookup, connection or schema creation.
Skipped scenarios remain UNRUN. The fourteen earlier settings schedules must
also run on the approved target; they are not covered by admission fake tests.

## Production cutover prerequisites

- Startup verifies schema/checksums and acquires journal ownership before
  constructing any key-bearing builder, ingestion or dispatcher. Inventory
  all recovery pages and resolve/hold every incomplete order first.
- The analysis pipeline retains the original settings revision/epoch and owner
  through exact quote/intent construction; its current float `TradeRequest`
  cannot substitute for a complete raw-amount `OrderIntent`.
- Replace legacy separate trade/position writes as a complete reviewed cutover.
  Do not run both accounting paths for one fill.
- Authenticate semantic policy, program/instruction allowlists, lookup-table
  resolution and simulation. The current unavailable semantic validator stays
  unavailable until those checks exist; an adapter must never manufacture an
  approval from a parsed message or successful test signature.
- The production receipt adapter verifies full intent identity/bounds, actual
  costs and finality. Legacy `VerifyFill(signature,mint,side)` lacks the full
  intent and preparation contract required by the durable staged path.
- Test cancellation, pause/drain behavior, owner loss and receipt failures
  without live signing or broadcast, then independently review the full path.

## Wallet and live-release gates

The retained cohort has 77 unknown wallets and zero qualified. Its empty
economic events and independent admissions cannot establish the required
30 resolved outcomes and exact 7/10 net-win screen. Public account ownership,
leaderboard rank, two incomplete signature pages and five sampled transactions
are not complete trade history or cost basis. Qualification requires frozen
opening/closing balances, complete pagination, finalized supported swaps,
transfers separated, actual fees/tips/failed costs, mint semantics, rent and
independent reconstruction admission. Missing coverage stays unknown.

Signing/live release additionally needs explicit target account/wallet, budget,
slippage/risk and deployment authorization after all earlier gates pass. No
current code/test/report or this task's continuation activates that permission.
No persistent service, provider/Telegram send, funded transaction, deployment
or real database copy is part of this contract's offline verification.
