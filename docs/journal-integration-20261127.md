# Journal integration and acceptance gates

November 27, 2026 (Asia/Jakarta). Integrator: Buffey.

**The funded workflow is not accepted.** A local implementation, an offline
test pass, a database rehearsal, deployment and funded activation are separate
stages. Completion requires evidence for every applicable gate below. A skipped
test is unverified work, never a successful database check.

This inventory reconciles TroyHunt's source audit, Napoleon's dependency
analysis, the actual saved Codex history and current source inspection. Native
Cavecrew agents reviewed the PnL correction and mapped the runtime gaps. No
fresh operational state is inferred from their reports. The earlier research
deployment was verified on November 26 at 08:11 UTC; its current service state
was not queried during this continuation. Persistent teammate messaging was unavailable in the earlier recovered toolset.
It is now available: Napoleon received the bounded offline staged-executor
assignment and the subsequent independent review findings. Their work is not
accepted merely because a request was delivered.

## Source checkpoints and remaining gaps

| Area | Current source evidence | Acceptance still required |
| --- | --- | --- |
| PnL compatibility | `internal/store/store.go` reads optional journal fields through JSONB keys. Non-journal legacy rows retain their totals. Missing canonical numbers on a journal-linked row cause errors. | These cases now pass on the explicitly approved synthetic PostgreSQL target, including populated-before-migration legacy rows and exact native aggregation. Production rollout remains separate. |
| Order model | `internal/model/order.go` validates states, exact raw amounts, frozen identity, preparation and finalized outcome shapes. | Bind caller-supplied identity/finality to actual authenticated network and chain evidence. A digest alone is not verification. |
| Journal storage | `internal/store/orders.go` and explicit `migrations/0001_order_journal.sql` provide ownership, reservations, transitions, fences and atomic accounting code. | Scoped synthetic migration/constraint/lock/rollback/commit/client-death/server-restart tests now pass. Production consumers, deployment/backup recovery and application integration remain open. Startup does not apply the journal migration. |
| Recovery inventory | Local `RecoveryInventory` enumerates scoped attempts, reservations and sticky holds in bounded pages, retaining integer quantities and position/owner generations. It rejects missing wallet holds across the whole scope. | PostgreSQL readback and reopened-owner/server-restart tests now pass; all pages still require paused writers, final revalidation and runtime recovery integration. A cursor or completed enumeration grants no admission/sign/send permission. |
| Signing | `internal/exec/solana.go:sign` refuses every assembled Jupiter V1 route before signing. | An approved versioned semantic route adapter and independent exact-message simulation. No accepted route is established by basic structural checks. |
| Submission | `internal/exec/exec.go:execute` builds, sends and verifies without journal integration. `bundleStatus` accepts the first reported signature. | Bind locally known signature/message to the durable attempt and exact chain response; fence before a single send; never resend an ambiguous dispatch. |
| Offline staged executor | New private `journal_stage.go` and tests sequence fake validator/signer/sender/evidence dependencies around the journal contract. Ed25519 signature verification and minimum-outcome-slot binding are corrected and independently re-reviewed; three focused race-enabled repetitions pass. No production callsites exist. | No trusted semantic route, authenticated chain-evidence adapter or production ownership-cancellation integration is implemented. Mock sequencing is not end-to-end delivery/recovery proof. |
| Semantic design and v2 foundation | `docs/semantic-route-contract-20261127.md` is complete for its independently reviewed design scope. Retained evidence verifies 22 source bodies and 21 registry pins. The released codec, `CoreIdentityV2`, syntactic `ProviderTrustRootV2` descriptor and `ExecutionTimeFactsV2` value leaf passed Buffey's independent reviews and offline verification. | The 78-row matrix is not accepted as implemented or executed end to end; leaf tests cover encoding/value/identity subcases only. Other v2 records, provider permissions/acceptance, durable approval, trusted semantic adapters and runtime consumers remain unimplemented. The route allowlist is empty. |
| Outcome evidence | `internal/exec/verify.go:VerifyFill` uses confirmed wallet-net observations and discards chain failure as an error. | Finalized success/failure, separate gross input/output and measured fees, expected signature/message, rent effects, integer units and explicit unknown states. |
| Startup | `cmd/nerau/main.go` constructs the key-bearing builder before pipeline recovery. `validateLiveStartup` checks storage/balances. | Network/wallet/schema verification, exclusive journal ownership and completed recovery before key-bearing executor construction, ingestion or new buys. |
| Accounting and exits | Buy and sell paths still perform separate legacy trade and position writes. `BuildSell` uses current token-account balance. | One atomic `ApplyOutcome` path; frozen exact sell quantity/generation; deposits or mismatches require reconciliation. Transition buy, sell, position loading and reconciliation together. |
| Crash safety | Buy-persistence hold, unresolved orders, sold-position suppression and unsaved loss remain process-local. | Durable equivalents and real process-death/connection-loss recovery tests before removing any existing guard. Restart never clears uncertainty. |
| Reconciliation | `internal/pipeline/reconcile.go` scans saved positions and adjusts/closes by balance. | Discover orders lacking a saved position and attribute chain effects before balance reconciliation; no invented fill, signature or basis. |
| Research operations | Separate research command is wallet/executor-free; local cancellation/paced delivery and process-only status exist. | Deployment is separate. Recent-result/source-health observer, budgets, safe counters and sustained observation remain open. Uptime is not provider health. |
| Source evidence | Verified honeypot=false/sellability, measured tax, linked-cluster and independent mention evidence remain unavailable. Adverse honeypot=true findings are retained. Market retrieval is timestamped; other pillars lack a full freshness contract. | Provenance, observation/retrieval time, coverage and missing reasons through model/mock/adapter/consumer/tests. Missing safety evidence keeps rejecting. |
| Ingestion | `internal/source/listener.go` uses balance/spent-quote heuristics and arrival time, with no persistent catch-up cursor. | Semantic attribution, block time/slot, signature/instruction dedupe, ordered replay, reorg/failure/version handling and explicit reconnect gaps. |
| Market/discovery/evaluation | Selected-pool liquidity, pool-age lower bound and in-memory volume samples exist. Free-resource research is not runtime adapter wiring. | Qualified free sources, actual OHLCV windows, complete mapping/freshness/budgets and held-out, cost-aware paper evaluation before strategy-performance claims. |
| Release operations | User-approved synthetic migrations and process interruption ran only in a temporary private-socket PostgreSQL cluster. No Nerau service, application DB, trade or deployment was changed. | Backup/restore rehearsal, compatible application/schema recovery, writer exclusion, CI/replay/observation evidence and separately approved activation. |

Source locations are identified by symbols because line numbers move as local
changes are integrated. Broader requirements also remain in `ROADMAP.md` and
the shared `buffey-bot-technical-plan-20261126.md`.

## Required dependency order

1. **Finish compatibility and recovery discovery.** Preserve pre-migration PnL
   without automatically migrating. Discover outstanding attempts, open
   reservations and sticky holds by wallet/genesis scope without remembered
   IDs. Bound page size, validate identity/cursors and preserve exact units,
   position generation and owner generation. Readback never grants a send or
   clears a hold. Pagination must not imply an immutable multi-page snapshot
   while writers are active.

2. **Rehearse storage in an owned disposable database.** Obtain an explicit
   disposable target and cleanup scope. Do not inspect or use application
   credentials or production data. Cover populated legacy fixtures, duplicate
   or missing live signatures, existing holdings, migration checksum mismatch,
   rollback, concurrent ownership/signature claims, stale revisions, connection
   loss, uncertain commits and abrupt process death. Replaying an outcome must
   create exactly one accounting event and position effect. A failed chain
   transaction creates a fee event, never a fill. Verify exact integer totals.
   Existing graceful-close and manual-unlock tests do not prove crash recovery.

3. **Freeze the semantic contract and versioned adapter together.** Remove the
   old circular dependency between endpoint and intent design: first agree on
   the required fields and supported route version, then implement decoding
   and policy binding. Bind permitted programs/instructions, resolved lookup
   accounts, mint pair, payer/recipient, exact input, output floor, maximum
   debit, fee/tip ceilings and destination, blockhash/expiry and network.
   Configuration changes must not rewrite an existing approval. Independently
   simulate the exact validated message with explicit freshness/signature
   policy. Reject authority/approval changes, extra transfers/debits/signers,
   foreign recipients, unknown variants, unresolved lookup keys, fee inflation
   and stale context. Keep all current V1 routes refused; an endpoint switch
   requires its own reviewed decision.

4. **Implement the staged executor and exact outcome adapter.** Persist INTENT;
   validate and bind simulation; sign only through the approved gate with bytes
   retained in memory; persist PREPARED public signature/message/blockhash/
   expiry; obtain a newly committed fence; send once. PREPARED currently needs
   a signature, so it cannot precede signing under this model. A replayed fence,
   ambiguous commit, lost ownership or cancellation never authorizes another
   send. Preserve the locally known signature if the HTTP response vanishes.
   A database commit and an HTTP dispatch are not one atomic transaction.
   Test lost/substituted responses, confirmed-but-not-finalized outcomes,
   failed-chain fees, rent effects, negative-net dust sells and amounts above
   2^53 using fake dependencies; uncertainty stays unresolved.

5. **Wire startup recovery before live construction and admission.** Verify
   authenticated network/genesis/wallet and schema; acquire ownership; enumerate
   all pages and reconcile before constructing key-bearing execution, starting
   ingestion or admitting buys. Unfenced INTENT/PREPARED must be authoritatively
   aborted or quarantined, never automatically sent. Reconcile fenced states
   without resubmission, apply VERIFIED_OUTCOME idempotently and never repeat
   ACCOUNTED effects. Perform this before legacy balance reconciliation. Sticky
   review holds need a separately reviewed auditable resolution mechanism.

6. **Transition accounting and exits as one integration.** Remove duplicate
   legacy writes only after both buy/sell consumers, exact position loading and
   reconciliation use journal accounting. Scope exposure, reservations and PnL
   consistently by wallet/network/operator; isolate simulation. Preserve paused
   buys with active exits, price-independent security/max-hold handling,
   unknown-basis alerts and monitoring of unrelated positions during another
   token's uncertainty. Bound notifier/provider delays and test shutdown and
   ownership loss. An active monitor cannot execute an exit while routes remain
   refused. Retain process guards until durable replacements pass restart tests.

7. **Resolve legacy holdings and operations.** Do not auto-adopt legacy rows or
   invent wallet attribution, raw units or USD basis. Establish evidence-backed,
   exit-only handling of ambiguous holdings. Rehearse backup/restore and writer
   exclusion before a separately authorized production migration. The guarded
   journal schema cannot safely be managed by old quantity/close APIs; replacing
   the binary alone is not a rollback plan. A restored snapshot must be
   reconciled with subsequent chain activity before trading resumes.

8. **Close source and release gates.** In parallel with offline engineering,
   qualify only free programmatic resources, provider budgets and evidence
   contracts. Free manual websites do not imply free API entitlement. Preserve
   paid-promotion labels and do not claim independent attention. Defer broader
   discovery, chart timing and strategy claims until their evidence exists.
   Complete CI, replay, operational and source-coverage acceptance before any
   separately approved funded activation.

## Ownership and acceptance policy

Buffey owns integration, onchain evidence policy and verification. Napoleon's
received proposal covers recovery/executor/runtime implementation; TroyHunt
supplied the independent source audit. Proposed later ownership is not a sent
or accepted assignment. This continuation uses native agents only for the
explicitly bounded local work and independent checks; it does not impersonate
either persistent teammate.

No partial report closes a task. Record what was implemented, what actually
ran, every skipped check and the exact remaining prerequisite. Continue work
that does not require the missing prerequisite. Database proof, deployment and
funded activation must never be inferred from compilation or mock tests.

## Earlier offline verification (storage superseded below)

After the independent review correction, fresh full offline tests, race tests,
`go vet ./...`, `go build ./...` and `git diff --check` passed. The six checked
model/store/migration files kept identical hashes throughout the final checks
and the readback afterward. The existing journal implementation before the
new inventory section is unchanged; the migration is unchanged.

Nine PostgreSQL test/subtest cases were explicitly skipped: four required-hold
corruption regressions, recovery paging/reopened-owner integration, the original
journal integration suite, legacy PnL without and with migration, and fee-only/
mixed PnL. The database test DSN was removed from the test environment; no
application credential was used. These skips leave SQL execution, locks,
constraints, durability and actual crash recovery unverified. The independent
source reviewers reported no remaining concrete findings after corrections;
that is source review, not database or operational proof.

The complete check record is at
`/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/buffey-journal-recovery-verification-20261127.json`.
No Nerau service was restarted, no migration executed, no real transaction
signed/submitted, and nothing was deployed or committed.

## Approved PostgreSQL rehearsal — completed checks

The user explicitly approved an isolated synthetic database and owned cleanup,
then approved a temporary user-owned PostgreSQL process when Docker proved
unavailable. The matching server package was extracted without system
installation after repository-checksum and package-signature verification.
TCP was disabled; only a private Unix socket was used. Application credentials,
application data and production services were excluded. `fsync`,
`synchronous_commit` and `full_page_writes` remained enabled.

Real SQL execution found two defects absent from the prior offline proof:
`leading` was a reserved PL/pgSQL variable name, and PostgreSQL rejected the
`{1,256}` regex repetition bound. The migration now uses `leading_zeros` and
an allowed-character regex with an explicit 1–256 length bound. Its checksum
therefore changed; no previously deployed migration is asserted or overwritten.

Executed acceptance includes:

- Existing empty/legacy/migrated/mixed/fee-only PnL and recovery cases, including
  intentionally malformed hold fixtures and genuine query failures.
- Populated-before-migration history and holdings, unchanged legacy row content
  and totals, imported live-signature ownership and no invented position adoption.
- Atomic rejection/rollback for missing, blank and duplicate legacy signatures;
  migration replay and checksum mismatch refusal.
- Concurrent signature claims and accounting replay, lock loss, stale/conflicting
  evidence, sticky holds and exact raw quantities above 2^53. A buy/sell roundtrip
  preserves a one-lamport net and realized profit; SQL domain bounds are checked.
- Real server COMMIT frames consumed by a test transport before dropping the
  response, for both submission fencing and accounting. The repository returns
  commit uncertainty, discards the owner, and recovers committed effects without
  granting another send or creating duplicate rows.
- An abruptly killed owner process with a committed fence and an uncommitted
  generation update: takeover preserves the fence, rolls back the uncommitted
  write and does not fabricate accounting.
- Immediate PostgreSQL server shutdown and automatic WAL recovery. The fixture
  requires a strictly newer `pg_postmaster_start_time()`, preserves exact records,
  reservations/holds and accounting identity, and rejects a fresh submission
  fence. A negative run without a server restart is explicitly rejected.

Independent review corrected the restart fixture's original false-positive gap:
owner generation alone did not establish a database-server restart. The revised
fixture and actual external crash/recovery were rechecked. The complete store
suite passed three race-enabled repetitions against PostgreSQL with unchanged
source hashes. Its only ordinary-suite skips are the isolated child helper and
externally driven server-restart fixture; those mechanisms were executed through
their dedicated paths. No database acceptance test was skipped for a missing DSN.

Evidence is under
`/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/buffey-journal-postgres-20261127/`.
`store-verification.json` records repeated real-database checks;
`server-crash.json` and its logs record external interruption, negative control
and recovery. Final full-project checks, the corrected offline executor snapshot
and owned cleanup are recorded separately below.

## Final source checks and owned cleanup

The corrected private executor was read back and independently re-reviewed with
no remaining findings. It verifies the payer's Ed25519 signature over the approved
message, rejects wrong-key and nonzero-tampered signatures before PREPARED/fencing,
and rejects new outcome evidence older than the approved simulation slot. An
outcome at the exact approved slot is accepted. Recovery of an already durable
VERIFIED_OUTCOME applies durable model/projection constraints; it does not invent
an ephemeral simulation artifact. Durable semantic-policy/context binding remains
part of the future production adapter and recovery contract.

Three focused race-enabled executor test repetitions passed with no skips and
unchanged source. Fresh full-project tests and full race tests against the
approved synthetic database passed, together with formatting, vet, build and
tracked-file whitespace checks. All Go, SQL, module and checksum source hashes
remained unchanged throughout and after the suite. The two expected ordinary-suite
helper skips are covered by their earlier dedicated interruption/restart paths;
no database acceptance case was skipped for an absent connection string.

The first final-report wrapper incorrectly treated Git's ordinary added-file
diff status as a whitespace failure. Its original report is retained, not rewritten
as a successful run. The checker was corrected and the affected check rerun over
all 49 untracked Go/SQL/Markdown files, with clean, trailing-space and blank-EOF
controls. No source correction or full-suite rerun was required. Final evidence:

- `final-acceptance.json`: passing suite outputs, stable source and corrected
  whitespace evidence, including the original wrapper-error explanation.
- `executor-focused.json` and `executor-independent-review.json`: focused
  repeated tests and the scoped independent review.
- `cleanup.json`: verified shutdown and removal of the owned temporary root,
  private socket, cluster, extracted package/binaries and matching pointer.

The user first stopped the rehearsal server cleanly. Within the existing isolated
rehearsal authorization, it was restarted only for final database-backed checks,
then stopped again automatically. Final shutdown was independently checked before
removal. Synthetic server/error-attempt logs were retained in the evidence
directory. No rehearsal PostgreSQL server or cluster remains.

**Accepted scope:** local journal storage on the synthetic PostgreSQL target and
the private, fake-dependency executor sequencing. **Not accepted:** the funded
workflow or runtime integration. Production callers are still absent; semantic
route validation, authenticated finalized evidence, startup recovery/ownership
cancellation, atomic buy/sell runtime accounting, legacy operations, source
coverage and release gates remain open. Napoleon's final two-file release was
received and its hashes match the integrator-verified snapshot. Their four
excluded signing tests all passed in the integrator's unfiltered full and race
suites; their database skips are covered by the integrator's real synthetic
PostgreSQL checks. The offline-stage handoff is therefore closed for its stated
scope, without inheriting those exclusions as acceptance gaps.

The semantic-route contract is now corrected and independently reviewed for its
design scope. Its frozen SHA-256 is
`f1ce35baf066aae33415d4c7271b1dda3565b7b44a5b498e2ff454641f4e6447`.
Mechanical checks verify 22 successful source bodies, 21 registry pins and
78 unique adversarial matrix rows. Two independent reviews accepted the prior
design snapshot; a further scoped independent review accepted the three-line
array-depth clarification in this frozen snapshot. Earlier reviews retain their
original hashes and scopes; no review is relabeled. The 80 protected baseline Go/SQL/module files stayed
unchanged during that design task. The matrix is an implementation plan, not
78 executed tests. Source pinning does not establish current chain deployment,
endpoint availability or a trusted swap ABI. No executable route is accepted.

Napoleon released `internal/model/semantic_codec.go` and
`semantic_codec_test.go` for integration. Buffey verified both released hashes,
read the implementation/tests and obtained two further independent integration
reviews with no findings. Fresh focused tests pass (33 test events), focused
race tests pass across three repetitions (99), and unfiltered full offline tests
and full race tests each pass (680). Vet, build, formatting and whitespace
checks pass. Each full run records 21 database/helper skips; no database was
connected or recreated. Those skips provide no new database acceptance and do
not replace the retained earlier v1 storage rehearsal.

All 80 preexisting Go/SQL/module files remain unchanged, and the complete
82-file source snapshot stayed unchanged throughout verification. Accepted
scope is the strict private v2 canonical codec and syntactic `CoreIdentityV2`
only: exact number strings, escaping, options, resource ceilings, raw canonical
decoding and domain-separated identity hashing. Literal independent golden
fixtures and unchanged v1 reference digests pass. The foundation creates no
administrative trust, approved semantic intent, other v2 records, durable
approval, SQL migration or production consumer. Its hashes are:

```text
semantic_codec.go       05bd579b77d14f124ee997cc694655bfdcb73fccaed30e7c11381363a0d00253
semantic_codec_test.go  88fa43ef439db4bc3a5b762c9a2a167493eb0171ba303cdd53bf1b226f8b3b94
```

Integrator evidence is retained in Buffey's
`artifacts/buffey-semantic-codec-20261127/verification.json` and independent
review record. No new route is accepted by these tests; the remaining typed
record/reference graph and profile-level adversarial cases remain open.

The released `internal/model/semantic_trust.go` and `semantic_trust_test.go`
are now independently accepted for the syntactic `ProviderTrustRootV2`
descriptor only. Buffey verified both released hashes, the unchanged 82-file
source baseline, the exact 84-file current source set and the frozen base/profile
hashes; two fresh static reviews found no issues. The root profile remains
`04027ce53d346297c9ac65856f50298f52187044b32ad434236bdd6ece4c19f1`.
Fresh combined root/foundation tests recorded 171 passing entries; race x3
recorded 513. Each unfiltered full test/race run recorded 818 passing entries
and 21 explicit database/helper skips. Vet, build, formatting and tracked/added
file whitespace checks passed. All 84 source hashes remained stable. No root
references exist outside its two released files in `internal` or `cmd`.

Acceptance evidence is in Buffey's `artifacts/buffey-semantic-trust-20261127/`.
The scope exception is retained: a worker made one generic external connector
discovery request. Buffey independently inspected only the exported completed
worker-turn byte range: the arguments contained the generic query and session
metadata request, with no project contents or credentials, and no subsequent
app-execution call was recorded in that turn. The sanitized audit preserves
these boundaries; intent, backend processing and other turns are not established.
Code acceptance does not erase the external request or certify full procedural
compliance. No discovery was reproduced during the audit.

A valid descriptor does not activate a provider. Policy permission enums,
referenced-root graph validation and administrative acceptance remain unfinished.
The time leaf, under `docs/semantic-execution-time-profile-20261127.md`, passed
two independent reviews, six preimplementation literal payload/digest fixtures
and full offline verification. This accepts `ExecutionTimeFactsV2` value
encoding only; authenticated time observations, evidence resolution and
append-only annotation integration remain separate acceptance gates.

At the user's request, three separate native support workers were dispatched:
independent canonical fixture specifications, the next implementation dependency
map, and acceptance/status review. They have read-only project scope and no
write ownership over Napoleon's files. Buffey owns integration and final
verification; dependent implementations wait for released interfaces.

**Remaining boundaries:** this establishes only synthetic single-server behavior
on this local Linux host. It does not prove host power-loss/storage-controller
behavior, Windows interruption, production backup/restore, deployed-schema
compatibility or end-to-end trading recovery. The production semantic adapter,
exact authenticated outcome reader, startup recovery before key-bearing
construction, coherent buy/sell accounting integration, legacy operational
handling, source evidence and release gates remain open. All Jupiter V1 routes
remain refused. There was no live provider call, application credential read,
Nerau restart, funded signing/submission, trade, deployment or commit.

## Whole-agent readiness audit — November 27

`docs/readiness-audit-20261127.md` records the resumed engineering, source,
latency and evaluation assessment. Two independently reviewed bounded fixes are
accepted locally: exact owner/mint aggregation in the listener and rechecking a
new 429 cooldown before queued HTTP admission. Balance co-movement remains a
heuristic; generic pacing is not provider-specific quota acceptance.

Fresh full offline, race and coverage runs each recorded 980 test/subtest pass
events across 11 packages and the same 21 database/helper skips. Source focused
tests, repeated source race tests, vet, build, formatting, whitespace and the
actual keyless mock-inspection command passed. Statement coverage was 61.2%,
not a reliability or win-rate percentage. All 86 source/module/SQL hashes were
stable through verification; only the four assigned source files changed from
the preceding accepted snapshot. No database was contacted or recreated.

The full agent is still not accepted for end-to-end paper or funded testing.
Open findings include final queued-buy freshness/settings checks, joined
shutdown, serial exit dependencies, unknown-price paper outcomes, replay-time
and duplicate semantics, trusted routes, durable runtime recovery/accounting,
source qualification and operational release gates. These are planned tests
and implementation work, not implied fixes. All Jupiter V1 routes stay refused.
No deployment, service change or funded operation occurred.
