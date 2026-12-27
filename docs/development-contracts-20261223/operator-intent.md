# Operator intent, enrollment and pause/admission contract proposal

**December 23, 2026 · research only · all proposed tests NOT RUN.**
Owned output: [operator-intent.md](/home/kiki/Developments/nerau/docs/development-contracts-20261223/operator-intent.md).
This is neither implementation, a policy freeze, formal Kenny/Buffey/Napoleon/TroyHunt acceptance, nor readiness promotion.
The report was absent at intake. No pre-existing file was changed; other researchers' paths were not adopted.

**Evidence labels:** **S** inspected static source; **C** read project contract/history;
**H** conditional consequence, not a reproduced incident; **P** proposed contract/oracle;
**U** owner choice or operational fact still UNKNOWN. Source/test inspection is not execution.
The recovery/backend-cutover lane retains that work; this lane examines only its settings/admission interface dependency.

## 1. Principal result: preserve what is already decided

1. **S:** ordinary runtime settings reads can initialize a missing row with running defaults;
   read errors instead pause buying, and operator display lookup does not create a row.
   These are three different outcomes, not one fail-closed bootstrap contract.
2. **S:** commands set explicit pause/resume state, whereas inline controls still send `set:toggle`.
   Neither the command guard nor callback handler establishes a persisted fresh operator intent.
3. **C/S:** revision/epoch logic and ABA tests are **already present in the private staged admission path**.
   Do not describe all Nerau admission as unversioned or ask owners to reselect its existing no-op rules.
   The November 28 contract already chooses admission-before-pause as identifiable in-flight work.
4. **S/H:** production `executeBuy` still compares plain settings and calls Buy later.
   A pause after its last settings read, or pause/resume restoring identical values, is not ordered by that comparison.
   This is a reachable source interleaving hypothesis, not an observed trade or a demonstrated live bypass.
5. **U:** legitimate enrollment versus row loss; actual authorized sender/delegation model;
   callback/command expiry, session invalidation, receipt retention, and any stronger no-send/drain promise remain inputs.
   A documented proposal cannot select them or activate the staged path.

## 2. Exact current paths and existing test boundaries

### 2.1 Enrollment, missing row and read failure

**S — current call chain:** [pipeline.go:255](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:255),
[executeBuy:289](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:289), and even
[monitor inventory:357](/home/kiki/Developments/nerau/internal/pipeline/positions.go:357)
call `p.settings` → `settingsStore.Settings` → `loadSettings`.
`loadSettings` SELECTs; only `pgx.ErrNoRows` causes conflict-safe default INSERT and another SELECT
([settings.go:46–73](/home/kiki/Developments/nerau/internal/store/settings.go:46)).
`DefaultSettings` sets `EngineRunning=true`; the base schema also defaults true
([model.go:253–285](/home/kiki/Developments/nerau/internal/model/model.go:253),
[store.go:178–187](/home/kiki/Developments/nerau/internal/store/store.go:178)).
Thus a non-control monitor read can be the initializing caller.

**S:** a returned settings error produces a paused fallback retaining the configured chat ID;
PG enabled without its adapter also disables configuration-backed buys
([pipeline.go:608–626](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:608)).
A blocked read is not a returned error; no latency guarantee follows.
PG disabled uses configuration-backed simulation settings, while Telegram mutation is read-only.
`/settings`/status display instead uses `OperatorSettings` → `LookupSettings`, validates the row,
and reports unavailable without initialization
([pipeline.go:582–605](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:582),
[bot.go:660–724](/home/kiki/Developments/nerau/internal/telegram/bot.go:660)).

**S:** `UpdateSetting` is an UPSERT too. A first numeric edit or resume can create running defaults;
a first explicit pause or toggle creates paused defaults. Only the selected field is changed on conflict
([settings.go:85–119](/home/kiki/Developments/nerau/internal/store/settings.go:85)).
No enrollment witness exists in these inspected interfaces. Absence alone cannot distinguish never enrolled,
accidental deletion, wrong tenant/schema, restore loss or unavailable history.

**Important dependency, not a backend re-audit:** private `loadAdmissionSettings` also attempts a
conflict-safe default INSERT before its locked read
([admission.go:102–140](/home/kiki/Developments/nerau/internal/store/admission.go:102)).
Simply changing callers to that API would not decide enrollment.
The explicit migration source rejects settings DELETE/TRUNCATE and counter rewrites;
actual installed schema/principal/bypass evidence is still a G06 input, not established here
([0002_buy_admission.sql:1–32](/home/kiki/Developments/nerau/internal/store/migrations/0002_buy_admission.sql:1)).

### 2.2 Sender, message, callback and lifecycle binding

**S:** full-mode commands use `guarded`; `/analyze` and research commands use `guardedResearch`
([registration:163–200](/home/kiki/Developments/nerau/internal/telegram/bot.go:163)).
The control predicate checks configured matching **private chat**. Research additionally checks
matching non-bot `Message.From` and excludes sender-chat/business delegation
([bot.go:882–933](/home/kiki/Developments/nerau/internal/telegram/bot.go:882)).
The callback rechecks private-chat authorization, not `CallbackQuery.From` against an enrolled actor.
This does **not** demonstrate that a contradictory envelope can actually arrive from Telegram.

**S:** `onSettingButton` requires callback/message/effective-chat shape, parses an allowlisted value,
then invokes one update, answers, and edits the message using the returned row
([bot.go:754–811](/home/kiki/Developments/nerau/internal/telegram/bot.go:754)).
There is no issued-panel lookup, expected revision/epoch, action identity, expiry or session check.
`CallbackQuery.Id` is used for answering, not mutation deduplication. Message date is not checked.
The fixture itself repeatedly uses one synthetic callback ID; its concurrent-toggle test expects 16/17
updates, not replay rejection. That is a present unit-test contract, not evidence of duplicate delivery.

**S:** pause/resume send explicit `SettingEngineRunning` updates; on error they do not claim success
([bot.go:622–651](/home/kiki/Developments/nerau/internal/telegram/bot.go:622)).
An error may follow a committed mutation; a failed Answer/Edit must never cause mutation retry
([settings.go:76–77](/home/kiki/Developments/nerau/internal/store/settings.go:76)).
Current callback success ignores Answer failure before attempting Edit; legacy callback/command replies
use contextless helpers. Store calls do receive `handlerContext`.
`startRunContext` records a local run time and retains canceled context for queued work, but does not
bind a callback session or persisted epoch
([bot.go:486–503](/home/kiki/Developments/nerau/internal/telegram/bot.go:486)).
Full mode drops pending updates; research mode does not. Neither choice proves a pending pause was applied.

### 2.3 Current production race versus existing staged contract

**S:** `tradeMu` serializes local buy work. Final order is risk read → latest settings read → value
comparison → evidence/time/quote checks → local `admitBuy` → `Executor.Buy`
([pipeline.go:280–350](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:280)).
`sameAdmissionSettings` removes `UpdatedAt`; `admitBuy` checks cancellation, exit revision/ownership
and holds, but not settings revision/epoch
([admission.go:19–22](/home/kiki/Developments/nerau/internal/pipeline/admission.go:19),
[pipeline.go:410–443](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go:410)).
An extra uncoordinated SELECT only moves the final-read/dispatch interval.

**C/S — already specified elsewhere:**
[admission integration contract:8–57](/home/kiki/Developments/nerau/docs/admission-integration-contract-20261128.md:8)
requires retaining the original pre-analysis revision, pause epoch and owner generation;
new authorization serializes with pause on the authoritative tenant row.
Pause committed first refuses new authorization; authorization committed first may continue while paused.
Readback is not a new preparation opportunity. A pause response can say **new admission stopped**,
not **no remaining transaction can send**, absent complete drain/reconciliation.

**S:** `AdmissionSettings.Apply` increments revision for an effective setting change and pause epoch
for either running-state transition; identical explicit updates do not increment either.
Counters are signed-BIGINT-bounded; metadata timestamps do not order decisions.
`AdmissionCandidate.Check` compares frozen expectations, not a refreshed candidate
([admission_revision.go:9–64,112–128](/home/kiki/Developments/nerau/internal/model/admission_revision.go:9)).
These mechanisms are private/unwired in production, not missing globally.
`Executor.Buy` entry is also not irreversible send: the inspected legacy executor builds and validates
before `sendBundle`
([exec.go:94–147](/home/kiki/Developments/nerau/internal/exec/exec.go:94)).
No live signer/route capability is asserted by this trace.

### 2.4 Existing deterministic assertions: static coverage, no fresh pass claims

| Existing declaration / exact source | What its body actually asserts; important limit |
| --- | --- |
| [settings_test.go:176–214](/home/kiki/Developments/nerau/internal/store/settings_test.go:176), `TestOperatorLookupOnlySelectsExistingRow` | One SELECT for existing/missing/partial; canceled lookup makes zero DB calls. No creation. |
| [settings_test.go:216–311](/home/kiki/Developments/nerau/internal/store/settings_test.go:216), fresh/existing/conflict/failure tests | Fresh/missing and conflict use SELECT/INSERT/SELECT = 3 calls; existing = 1; initial-read/insert/readback error = 1/2/3 calls and zero usable row. Does not distinguish enrollment from row loss. |
| [settings_test.go:157–174,339–491](/home/kiki/Developments/nerau/internal/store/settings_test.go:157) | Lost committed toggle makes one call, retains changed fake state, returns error; two serialized toggles make two calls and return false/true once each. These are fake SQL-statement oracles, not transport/DB acceptance. |
| [settings_safety_test.go:127–345,382–397](/home/kiki/Developments/nerau/internal/telegram/settings_safety_test.go:127) | Success: update→answer→edit, one mutation/two inert API requests. Failure/unknown commit: one mutation attempt, one failure answer, no edit/retry. Missing callback/message/chat: zero effects. Wrong chat/group/read-only/malformed: zero mutations and one answer. No actor/panel/replay binding asserted. |
| [settings_safety_test.go:414–630](/home/kiki/Developments/nerau/internal/telegram/settings_safety_test.go:414) | pause,pause,resume,resume = 4 explicit updates/4 replies; concurrent selected-field changes preserve pause. 16/17 identical-ID toggle fixtures expect 16/17 mutations and parity. Not a dedupe oracle. |
| [operator_settings_test.go:56–164](/home/kiki/Developments/nerau/internal/telegram/operator_settings_test.go:56) | Per display command, four reads, zero writes; status alone makes four health probes. Unavailable/wrong row hides controls; hold remains visible. Canceled status begins zero reads/probes/sends. |
| [admission_test.go:205–308,416–456](/home/kiki/Developments/nerau/internal/pipeline/admission_test.go:205) | Queued/quote/final-risk changes refuse before Buy: buy/admitted/traded = 0/0/0. Unchanged or timestamp-only quote case = 1/1/1 with a valid fake receipt. Changes occur before final settings observation, not after it. |
| [admission_test.go:531–549](/home/kiki/Developments/nerau/internal/pipeline/admission_test.go:531) | Execution error or nil receipt leaves approved=1, traded=0, no position. Approved is not a fill counter. |
| [admission_revision_test.go:20–103,194–225](/home/kiki/Developments/nerau/internal/model/admission_revision_test.go:20) | Existing pure no-op, ABA, immutable-copy, metadata and overflow assertions. ABA restores values with revision=2, epoch=2; old candidate still fails. |
| [admission_test.go:174–243](/home/kiki/Developments/nerau/internal/store/admission_test.go:174) and [admission_postgres_test.go:166–274](/home/kiki/Developments/nerau/internal/store/admission_postgres_test.go:166) | Fake and opt-in actual-target test definitions already distinguish new/readback/one-time claim, both pause/admit orders, ABA and no-op counters. No DB or these tests were run/read as current receipts here. |
| [monitor_test.go:86–89,148–202](/home/kiki/Developments/nerau/internal/pipeline/monitor_test.go:86) and [workflow_safety_test.go:471–489](/home/kiki/Developments/nerau/internal/pipeline/workflow_safety_test.go:471) | Paused-monitor fake: fast mint exits once, slow read remains owned and joins only after release. Pause/resume does not clear one unresolved token/pending exit or dispatch again. No saturation/SLO or restart durability proof. |

**C:** WP11 [README:5–42](/home/kiki/Developments/nerau/docs/test-readiness-20261215/wp11/README.md:5)
and [controls:5–85](/home/kiki/Developments/nerau/docs/test-readiness-20261215/wp11/controls.md:5)
are now explicitly read and hash-attested below. Their 54 controls concern earlier V1 paper/observation
scope, not Telegram operator-control acceptance. Foreign-UID/Darwin/actual observation and other exclusions
remain exclusions. Their saved checks and commands were **not executed**; their historical pass prose
is not fresh evidence for this proposal or PostgreSQL/application pause behavior.

## 3. Proposed state and decision records — no policy adoption

**P:** represent separate facts rather than deriving all authority from `EngineRunning`.
The names below describe a proposed interface, not an implemented Go API or new backend selection.

| Record / state | Proposed meaning and required separation |
| --- | --- |
| Enrollment observation | `KNOWN_NEVER_ENROLLED`, `ENROLLED(generation)`, `EXPECTED_ROW_MISSING`, `UNCLASSIFIED_ABSENCE`, `UNAVAILABLE`. `ErrNoRows` alone yields only absence, not legitimate enrollment or resume. A trusted witness/tombstone/approved no-reset profile must establish any stronger classification. |
| Settings observation | Exact tenant + raw stored settings + existing `(Revision, PauseEpoch)` + enrollment generation/profile. Availability/error is separate; inherited display thresholds are not stored revision evidence. Retain pre-analysis expectations; do not upgrade an old candidate with a later read. |
| Operator intent | Versioned intent ID; server-bound tenant and bot identity; admitted actor/delegation profile; explicit action/value; expected settings/enrollment binding where required; command or panel origin; lifetime/session policy ID. No identity may be taken solely from callback data. |
| Issued panel/action | Server record binds bot, tenant, actor scope, actual **bot settings-message ID**, panel/session generation, expected revision/epoch, allowed action and expiry rule. An opaque short handle may reference it; handle possession alone is not authorization. |
| Control decision | `APPLIED`, `NOOP`, `REPLAY_READBACK`, `STALE_OR_CONFLICT`, `UNENROLLED_OR_MISSING`, `UNAVAILABLE`, `COMMIT_UNKNOWN`. Receipt identifies this operation's result, not another operator's later state. All refusal/unknown results grant zero fresh execution authority. |
| Delivery observation | State commit outcome, callback Answer attempt, message Edit/Reply attempt, and any actual operator acknowledgment are separate fields. API success is not proof a human saw or accepted the control. |
| Admission observation | Original candidate binding plus **new versus existing** authorization identity. Admission is not preparation, dispatch or fill; do not merge their counters. See existing staged contract rather than inventing a parallel authority. |

**P — enrollment transitions:**
- Ordinary display reads never enroll. Pending an adopted enrollment profile, unclassified absence cannot authorize buying.
- Genuine enrollment needs an independently authorized creation intent and the exact initial values/profile; whether initial running is true or false is **U**, not chosen here.
- Once enrolled, a missing/mismatched generation is a missing-history/identity condition, not implicit re-enrollment. Retain exits' configured tenant identity without fabricating a running row.
- Concurrent creations return the established winner only if compatible; conflicting enrollment is not an UPSERT overwrite. A success requires a complete authoritative readback/receipt, not a default assembled after an error.
- A migration or restored legacy row needs an explicit adoption/lineage decision. The storage mechanism and actual principal enforcement belong to their owners; this document grants no schema operation.

**P — callback/command application sequence:**
1. Check cancellation and complete envelope shape; authenticate bot/tenant/actor and message kind using the adopted profile before persistence or rich replies.
2. Resolve a server-issued action or an explicitly accepted command policy. A delayed bare `/resume` cannot acquire historical freshness merely by reading the current row at receipt time. Decide confirmation/session/expiry treatment first; pause may have a distinct restrictive-action policy only if explicitly adopted.
3. For a previously committed identical intent, return a bounded receipt/readback, not a new mutation. A reused ID with a different actor/action/binding conflicts. Distinct callback query IDs for repeated clicks still refer to the same issued action; query-ID dedupe alone is insufficient.
4. For a new intent, atomically check enrollment, session/lifetime, expected revision/epoch and allowed action **with** applying the single-field mutation and recording its disposition. A pre-check followed by an unconditional update recreates the race.
5. Preserve existing effective-change/no-op counter rules. Prefer explicit target state; if toggle remains, it needs the same single-consumption authority. No automatic retry follows a mutation/commit/answer/edit error.
6. Render the operation's committed receipt/as-of revision. Out-of-order edits must not turn an older display into fresh authority; old action handles remain stale. Do not attribute a newer unrelated row to this action by a casual second read.
7. Issuance has its own partial outcomes: an action remains inactive until the actual emitted settings-message identity is known and bound. Send-response loss leaves issuance unknown/inactive, not another send or an unbound active panel. No atomic Telegram-send/DB-commit fiction is proposed.
8. Thread the run context through selected Answer/Edit/Reply paths and stop canceled queued work before new effects. Do not change pending-update dropping or add a poller as an incidental lifecycle fix.

## 4. Linearization choices and acknowledgment vocabulary

| Boundary / alternative | Ordering and honest claim | Disposition |
| --- | --- | --- |
| **L1 existing staged baseline: persisted pause versus durable admission** | Authoritative tenant-row serialization. Pause first → no fresh authorization; authorization first → named in-flight work may continue under its existing one-time claim/fence rules. Response: “new admission stopped”; outstanding work remains identified. | **C, already selected for staged integration**, not a new owner question. Production adoption still depends on the other lane's coherent cutover and target evidence. |
| **L2 single-process coordinator** | A shared control/admission mutex or actor can order local fake effects only if every local writer/dispatcher participates. It cannot bind another process, bypass writer or restored state. | **P, local seam only**; not a substitute for L1 or its database authority. Existing `tradeMu` is not shared by Telegram writes. |
| **L3 stronger dispatch cutoff** | Revoke/consume unspent permissions at the actual irreversible sender boundary; order pause closure against that boundary. Buy entry or another SELECT is not that boundary. Already-started external sends cannot be recalled. | **U/P, versioned amendment if wanted**. Do not silently replace L1's permission for already-authorized work or claim current `/pause` supplies it. |
| **L4 stronger drain acknowledgment** | Close admission first; enumerate prior admitted work; wait/cancel/reconcile under an owner-defined bound; report exact unresolved identities. Only a completed barrier can support its specifically defined quiescence claim. | **U/P, optional stronger operational promise**. Define whether “drained” means no unstarted send, no in-flight call, or terminal accounting. A timeout is pending/unknown, not drained. |

**P:** acknowledgments distinguish `REQUEST_RECEIVED`, `NEW_ADMISSION_STOPPED`,
`STOP_APPLIED_WITH_INFLIGHT`, `DRAIN_PENDING_OR_UNKNOWN`, and an owner-defined `DRAIN_COMPLETE`.
Do not say “paused” when only the request arrived or when its commit is unknown.
Neither pause nor resume clears risk/uncertainty/accounting holds.
Never hold the exit lock across settings/provider reads or across drain waiting;
risk/exits must keep their independent context and ownership. Process shutdown remains a different operation.

## 5. Owner decision table — exact missing inputs, no invented defaults

Roles below route future decisions; no named owner has accepted this report.

| Input | Proposed supplier | Required selection / what remains held |
| --- | --- | --- |
| Enrollment and legacy adoption | Actual operator + Kenny + settings/data owner | Explicit enrollment versus separately authorized bootstrap; exact initial values/running state; witness/generation and deletion/restore handling. Missing-row auto-initialization cannot be relabeled accepted intent. |
| Actor/delegation identity | Actual operator + Kenny/security owner | Single human versus enumerated delegates; exact bot/tenant mapping; business/forward/sender-chat/edited-command treatment. Strong research predicate is a reference, not permission to change controls silently. |
| Panel and command lifetime | Operator + settings owner | Session scope (run/restart/persistent), revocation, expiry clock/boundary and old `set:*` compatibility. Bare pause/resume may need different freshness rules; no TTL or permissive legacy fallback selected. |
| Concurrency/invalidation | Operator + engineering owner | Whole-row expected revision versus explicitly scoped field versions; panel replacement, two concurrent intended actions, receipt identity and out-of-order render handling. Preserve conservative candidate `(R,P)` comparison. |
| Replay and receipt retention | Operator/security + persistence owner | Bounded action/receipt capacity, retention, replay render policy, tombstone/session invalidation after eviction. Forgotten consumed actions must not become fresh; eviction is not reenrollment. |
| Stronger pause claim | Operator + Kenny/Buffey | Retain L1 baseline; choose whether L3/L4 is additionally required, exact in-flight set and grace/cancel/escalation targets. No blanket “zero sends after pause” inferred. |
| Ambiguous delivery/commit and alerts | Operator + domain/operations owner | Nonsecret receipt fields, readback authorization, primary/backup responder and actual acknowledgment/escalation policy. Current single-attempt/no-toggle-retry protections remain. |
| Actual scope/evidence | Authorized target owner + Kenny; recovery/cutover lane | G06 target/schema/principals/bypass facts and compatible enrollment/admission backend; G02 legacy lineage where adoption requires it; G03/G04/G05/G07/G08 dependencies unchanged. No target search or probe here. |
| Fresh implementation/validation card | User/parent through path coordinator | Exact bytes, owner, paths, independent literal fixtures/selectors, finite commands/resources/effects and first-failure stop. Current research grants **zero** validation/runtime attempts. |

## 6. Independently literal future oracles and exact dispatch counts

**P, NOT RUN:** use inert stores/BotClient/dispatcher and explicit channel barriers, not sleeps or live traffic.
Fixtures use tenant/actor `42`, bot `900`, settings-message `7`, panel/session `S3`, action `I7`;
these are synthetic labels, not actual target identities. A conditional single-human/session/expiry profile
is a **test input**, not the chosen operational policy. Other profiles require their own literal cases.

Counter legend: `U` = attempted settings-row mutation statements; `C` = effective committed settings
changes (not SQL transaction-COMMIT count); `G` = **fresh durable authorization grants**;
`B` = fake Executor.Buy entries; `D` = fake irreversible sender calls; `V` = accepted buy receipts;
`E` = recorded entries; `X` = fake exit dispatches. All are deltas from an independent observer.
`G` is not today's process `p.approved`; existing code increments that just before Buy and increments
`p.traded` only after receipt validation. Required future metric mapping must preserve that distinction.
Unless stated otherwise, every row has `G/B/D/V/E/X = 0/0/0/0/0/0`.

| Case / independently fixed history | Literal oracle, not an assertion derived by calling the implementation's Apply/Check helper |
| --- | --- |
| **O1 read-only absence/error** | One lookup, zero initialization, `U=C=0`, no settings snapshot falsely labeled enrolled/paused, all dispatch counters zero. Wrong tenant and partial scan also expose no usable row. This is already display behavior; runtime no-implicit-enrollment is a pending proposal. |
| **O2 approved enrollment fixture** | Profile explicitly requests **paused** values `.02 SOL / 2% / .0002 SOL / score 99 / KOL 8 / age 7`. One successful creation, `(R,P)=(0,0)`, `U=C=0` for updates. Two conflicting creators: one created row, zero overwrite; complete winner receipt or conflict. “Paused” is this fixture's supplied request, not a selected first-use default. |
| **O3 enrolled row disappears** | Given an independent enrolled-generation witness, one ordinary runtime/monitor lookup returns missing: zero INSERT, `U=C=0`, missing-history decision, `G=B=D=0`. Returning a default running row is a failure. Whether a trusted no-reset profile can prove never-enrolled remains separately bound. |
| **O4 existing counter semantics** | Start running `(9,4)`, buy `.02`. Explicit pause → `(10,5)`; repeat pause → `(10,5)`; resume → `(11,6)`; buy `.05` → `(12,6)`. Four mutation attempts, **three effective changes**, unchanged other fields. Timestamp-only change leaves `(12,6)`. No trade follows merely from these controls. |
| **O5 fresh issued numeric action** | Valid single-human fixture, paused `(9,4)`, action changes buy `.02→.05`: `U=1,C=1,(R,P)=(10,4)`, one answer and one edit of message `7`, no other field change and all dispatch counters zero. |
| **O6 duplicate click/delivery** | Two deliveries, same issued `I7`, including **different** callback query IDs: total `U=1,C=1`, same operation receipt, no second transition. If owner selects answer-only replay: answers=2/edits=1; if receipt-render replay: answers=2/edits=2. Both are exact alternative oracles, neither selected here. Two distinct fresh intents must not be collapsed merely because their values match. |
| **O7 wrong binding / malformed** | Individually vary actor `43`, bot `901`, tenant `43`, message `8`, session `S2`, expected revision/epoch, missing action, payload/action conflict or disallowed delegation in the selected fixture profile: `U=C=0`, unchanged row, all dispatch counters zero. Shape-less callback: zero API calls. For shaped rejection, freeze answer-only versus silent policy before asserting its exact send count. |
| **O8 freshness TOCTOU** | Envelope expected `(9,4)` is initially valid; another effective setting update commits `(10,4)` before atomic application. This request makes **zero effective changes**, grants zero authority, returns stale/conflict and no success edit. A CAS implementation may attempt one statement (`U=1`, zero affected rows); an authority-side checked implementation may use `U=0`. Freeze the selected seam's literal count, not a permissive “at most one” test. |
| **O9 expiry/session edge** | Toy clock boundaries are `100,200`, not a production TTL. For a selected half-open profile, now=199 accepts once; now=200 and 201 each reject with `U=C=0`. A closed-end profile instead accepts at 200 and rejects at 201. Expired/revoked session always grants zero authority. Clock unavailable/future-issued input is unavailable, never a guessed fresh action. |
| **O10 commit response lost / render failed** | Lost committed fresh mutation: observer sees `U=C=1`, exact new row/receipt; caller sees `COMMIT_UNKNOWN`, one failure answer, zero edit and zero automatic retry. Later authorized readback changes nothing. Edit failure after known commit: `U=C=1`, answer=1/edit-attempt=1; mutation is never repeated because delivery failed. |
| **O11 candidate ABA** | Original running candidate `(9,4)`; pause `(10,5)`; resume `(11,6)` restores **all plain settings values**. Original candidate: `G=B=D=V=E=0`. A separately captured/reanalyzed new candidate is a different request, not an in-place refresh. |
| **O12 pause after final read, before authorization** | Gate fake immediately after plain final-read return; commit pause before the authoritative admission boundary; release. `G=B=D=V=E=0`. This is the missing connected production ordering oracle; the current quote/risk tests do not reach this later boundary. |
| **O13 L1 authorization first** | Commit exactly one authorization, then pause. New competing candidate: zero new grant/Buy/send. Original fresh one-time path may reach `G/B/D=1/1/1`; block after fake send before any receipt, so `V=E=0`. Readback/replay adds `0/0/0`, not another claim/send. Pause acknowledgment names that in-flight order, not “zero possible sends.” |
| **O14 optional L3 pre-send cutoff** | Only after an explicit stronger-policy amendment: authorization/Buy reached, block before fake irreversible send, apply cutoff, release → `G=1,B=1,D=0,V=E=0`. Reusing this expectation as if it were L1 would silently change its contract. |
| **O15 send already started / unknown result** | Observe fake send count=1, then pause or lose its result. Counts remain `G=1,B=1,D=1,V=E=0` until separately verified outcome; no cancellation/replay produces D=2. A drain timeout reports unresolved work, not completed drain or a recalled send. |
| **O16 independent risk/exit and limits** | Under paused buys and returned settings-error/missing-row observation retaining tenant identity, one independently due inert position produces `X=1`, new `G/B/D=0/0/0`; do not turn off the monitor. Counter exhaustion at `9223372036854775807` refuses an effective counter increment with no usable result/change; identical explicit no-op retains its counters. No clock/overflow wrap may make an old intent fresh. |

For O13/O15 the observation barrier is deliberately **before** any receipt, so zero V/E is not a
zero-dispatch claim. Teardown must release/cancel and join each fake under an explicit expected terminal
outcome; no abandoned goroutine or manufactured fill. The actual sender seam and complete in-flight
inventory are dependencies supplied by the execution/cutover owner, not invented as implemented ports here.
No existing risk threshold, cap, hold, signing refusal, loss guard or sold-position suppression is relaxed.

## 7. Minimal sequential owner/path slices — proposed, not assigned or executable

One writer per slice; finish/review the owned diff before releasing shared paths to the next slice.
All paths below are exact existing paths unless explicitly marked a proposed new path.

| Slice | Proposed accountable owner / bounded files | Dependency and completion boundary |
| --- | --- | --- |
| **I0 decisions only** | Kenny routes actual operator/settings/security decisions in §5; parent integrates this report. | Preserve L1/no-op semantics; select enrollment, actor, session/lifetime, receipt and any stronger drain profile. UNKNOWN blocks only dependent branches. No code, target access or formal acceptance implied. |
| **I1 pure intent record** | Designated model owner: proposed new `/home/kiki/Developments/nerau/internal/model/operator_intent.go` and `/home/kiki/Developments/nerau/internal/model/operator_intent_test.go`. | Add only adopted typed envelope/decision/value validation; reuse existing `AdmissionSettings`, do not create a second counter model. Independent O4/O7/O9/overflow literals, no signer/storage capability. |
| **I2 enrollment + atomic intent/settings seam** | Designated settings owner: [settings.go](/home/kiki/Developments/nerau/internal/store/settings.go), proposed new `/home/kiki/Developments/nerau/internal/store/operator_intent_test.go`; coordinate the initializer at [admission.go:104](/home/kiki/Developments/nerau/internal/store/admission.go:104) with its owner, not a competing writer. | I0/I1 and accepted authority profile. O1–O3/O6/O8/O10 fake oracles first. Any required persistent witness/receipt schema needs a **separate exact migration path/target grant**, currently UNKNOWN; do not reuse/renumber `0002` or call a memory fake durable. No partial live adoption. |
| **I3 controller binding + selected context paths** | One Telegram writer: [bot.go](/home/kiki/Developments/nerau/internal/telegram/bot.go), proposed new `/home/kiki/Developments/nerau/internal/telegram/operator_intent_test.go`. | I2 accepted interface; retain allowlists/private-chat containment. Bind actual emitted settings-message, action/session and actor; O5–O10 with socketless BotClient, exact Answer/Edit/Reply counts and cancel/join barriers. Old-panel compatibility is explicit, not fallback. Do not widen into research quotas/KOL/PnL edits. |
| **I4 original capture + final admission wiring** | One pipeline writer, coordinated with the backend lane: [pipeline.go](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go), [admission.go](/home/kiki/Developments/nerau/internal/pipeline/admission.go), proposed new `/home/kiki/Developments/nerau/internal/pipeline/operator_intent_test.go`. | Adopt original pre-analysis version binding and L1 only as part of that lane's complete reviewed integration. O11–O13/O15/O16; add O14 only if amended policy exists. Preserve exit-lock independence; no extra SELECT as a claimed linearization fix and no dual financial backend. |
| **I5 separately scoped connected evidence** | User/path coordinator assigns exact later selectors, artifacts and independent review; G06/G07/G08 owners supply any actual target evidence. | Test definitions are not passes; actual DB barriers/COMMIT loss/drain traces require their own grant. Do not execute WP11/old source-origin/G01 runners, copy their allowances, or substitute local fake counts for actual target order. |

## 8. Reading declarations, source versions and capability limits

Read date **2026-12-23**. Hashes are SHA-256 of observed bytes, not proof of operational freshness,
whole-tree immutability or acceptance. “Full” means text read; targeted ranges are inclusive and
are not promoted to full coverage by heading/locator searches. No linked document is credited unless listed.

| Read project Markdown, absolute path | Substantive line ranges | SHA-256 |
| --- | --- | --- |
| [AGENTS.md](/home/kiki/Developments/nerau/AGENTS.md) | Full 1–124 | `1aa327f47a86fe8d7fc349997787225dfc6002db0606fc6ecec355ad69833b06` |
| [Nerau skill](/home/kiki/Developments/nerau/.agents/skills/nerau/SKILL.md) | Full 1–347 | `e4095241c11b3d282407ebcbae40426a3826997ff4593479eee55794f8138b2a` |
| [ROADMAP.md](/home/kiki/Developments/nerau/ROADMAP.md) | Full 1–363 | `4baf3082229fe3cb14945a14b2b743b7434d47f75b7b11d6285a871c5a4f74b9` |
| [REQUEST.md](/home/kiki/Developments/nerau/docs/development-contracts-20261223/REQUEST.md) | Full 1–70 | `98994c845f22e7e6b34838298d23a28170ed0fc3e62323397ff610e1767fec82` |
| [Prior synthesis](/home/kiki/Developments/nerau/docs/research-expansion-20261223/synthesis.md) | Full 1–473 | `b18a5a2261fe58ede96672a58c82d9459d98d44520f7095c9a138f555fbdd4bc` |
| [Prior architecture map](/home/kiki/Developments/nerau/docs/research-expansion-20261223/architecture.md) | 1–88,138–189,206–213,252–271; headings elsewhere only | `ee2518bfb0d74ba2a922c3a40ab49fa472ef455587faf9090fae2e4918d52a09` |
| [Prior security/operations map](/home/kiki/Developments/nerau/docs/research-expansion-20261223/security-operations.md) | 1–55,208–258,350–428; headings elsewhere only | `d6e101fe26c499c0b4b7a86ef7903f74a7b8e6bafcbd3db705c9ccbf69377d42` |
| [Security completion plan](/home/kiki/Developments/nerau/docs/security-completion-plan-20261129.md) | 1–27,266–277,337–366; headings elsewhere only | `b6ebc35c6279e5944adf0a19a8ef88b1627500813e9fad9845d74130c75e58d7` |
| [WP11 README — newly attested](/home/kiki/Developments/nerau/docs/test-readiness-20261215/wp11/README.md) | Full 1–42; no commands executed | `f1d1c9bca8568b681ec3fda44205d973544a9bed33f553ffe7c83c3dc033583f` |
| [WP11 controls — newly attested](/home/kiki/Developments/nerau/docs/test-readiness-20261215/wp11/controls.md) | Full 1–85; no commands executed | `2615ec2ee2688bfaf17d08c11e82797052d193d042eddce273260aadef07f834` |
| [Admission integration/failure contract](/home/kiki/Developments/nerau/docs/admission-integration-contract-20261128.md) | Full 1–132 | `50f144cdf3b0277363509642c050db9b292616e99c8539eaa3655bcaf74b9816` |

**Other exact local read extents:** runtime/test references in §2 were re-resolved from local source.
Full bodies read:
[store/settings.go](/home/kiki/Developments/nerau/internal/store/settings.go),
[store/settings_test.go](/home/kiki/Developments/nerau/internal/store/settings_test.go),
[model/settings_update.go](/home/kiki/Developments/nerau/internal/model/settings_update.go),
[model/settings_update_test.go](/home/kiki/Developments/nerau/internal/model/settings_update_test.go),
[model/admission_revision.go](/home/kiki/Developments/nerau/internal/model/admission_revision.go),
[pipeline/admission.go](/home/kiki/Developments/nerau/internal/pipeline/admission.go),
[telegram/settings_safety_test.go](/home/kiki/Developments/nerau/internal/telegram/settings_safety_test.go),
[telegram/operator_settings_test.go](/home/kiki/Developments/nerau/internal/telegram/operator_settings_test.go).
Targeted source/test reads:
[model/model.go](/home/kiki/Developments/nerau/internal/model/model.go):245–286;
[store/store.go](/home/kiki/Developments/nerau/internal/store/store.go):174–193;
[store/admission.go](/home/kiki/Developments/nerau/internal/store/admission.go):30–161;
[migration 0002](/home/kiki/Developments/nerau/internal/store/migrations/0002_buy_admission.sql):1–34;
[model/admission_revision_test.go](/home/kiki/Developments/nerau/internal/model/admission_revision_test.go):1–103,180–225;
[store/settings_postgres_test.go](/home/kiki/Developments/nerau/internal/store/settings_postgres_test.go):20–62,82–165;
[store/admission_test.go](/home/kiki/Developments/nerau/internal/store/admission_test.go):174–243;
[store/admission_postgres_test.go](/home/kiki/Developments/nerau/internal/store/admission_postgres_test.go):166–274;
[pipeline/pipeline.go](/home/kiki/Developments/nerau/internal/pipeline/pipeline.go):1–105,240–445,570–630;
[pipeline/positions.go](/home/kiki/Developments/nerau/internal/pipeline/positions.go):330–387;
[pipeline/admission_test.go](/home/kiki/Developments/nerau/internal/pipeline/admission_test.go):1–125,205–308,363–458,517–588;
[pipeline/workflow_safety_test.go](/home/kiki/Developments/nerau/internal/pipeline/workflow_safety_test.go):471–490;
[pipeline/monitor_test.go](/home/kiki/Developments/nerau/internal/pipeline/monitor_test.go):1–91,147–202;
[telegram/bot.go](/home/kiki/Developments/nerau/internal/telegram/bot.go):1–86,90–209,228–262,486–518,622–724,731–823,878–941;
[telegram/research_test.go](/home/kiki/Developments/nerau/internal/telegram/research_test.go):81–111;
[exec/exec.go](/home/kiki/Developments/nerau/internal/exec/exec.go):90–178.
Definition/keyword locators elsewhere in these test files,
[pipeline/positions_test.go](/home/kiki/Developments/nerau/internal/pipeline/positions_test.go),
and the execution source directory were not substantive whole-file reads or a backend/recovery audit.
[go.mod:1–47](/home/kiki/Developments/nerau/go.mod:1) was read fully; SHA-256
`1b400c5eee8d3499390322e31de480eb28891188be8f1b37725b8e50cf650965` declares gotgbot `v2.0.0-rc.36`.

**Installed primary source, no downloads:** base directory
`/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36` is present.
Its version-located bytes are not independently authenticated upstream/deployed-module identity.

| Installed source link / read extent | Observed byte SHA-256 |
| --- | --- |
| [ext/context.go](/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36/ext/context.go), 1–182 | `43e770fb1ad72e73e255e3df248c27d1748472f8b91322d31c8ac96e698a5f80` |
| [ext/updater.go](/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36/ext/updater.go), 71–86,101–124,202–226 | `be665076f9c3ff9ef18d39020957a812f04829fdeb45e5bd53c66e75f6357d72` |
| [ext/handlers/callbackquery.go](/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36/ext/handlers/callbackquery.go), full 1–48 | `ce257f2170ea80a9a8b751950314d73cb2620758a3df39203c72664ec6d53bd6` |
| [gen_types.go](/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36/gen_types.go), 1181–1210,3298–3316,3328–3355 | `997891b628805fb947b39b061212f4662b18edf9a1434581c1cd5fa8c90bb16f` |
| [gen_helpers.go](/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36/gen_helpers.go), 1–29,513–528 | `8b40ac237a6cc663490b4158dadfd98a238bfb45426083359c72dd349000c208` |
| [gen_methods.go](/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36/gen_methods.go), 68–93 | `505521ee81d77014233109f65e258d7308e6bc8d34c3a11e025d034110c5d923` |

**S capability limits from these bytes:** `ext.NewContext` derives callback user from `cq.From` and
chat from its message, including a synthesized partial inaccessible message; effective chat alone
is not a second sender check. Callback handler registration adds no replay authority.
`DropPendingUpdates` invokes webhook deletion; polling sets its next local offset before enqueueing,
without a settings-commit handshake. Callback Answer's convenience method uses background context. None proves
operator enrollment, delivery authenticity, application processing or durable control receipt.

**Public primary documentation, accessed 2026-12-23:** Telegram Bot API moving page
`https://core.telegram.org/bots/api#callbackquery`, plus `#inlinekeyboardbutton` and `#inaccessiblemessage`.
Observed page header: Bot API **10.5**, November 22, 2026; not the cached Go version or deployed truth.
It documents query ID, sender, optional message/inline identity and data; callback data can outlive the
message's matching buttons. The query has no click-time field. Callback payload capacity is 1–64 bytes;
an inaccessible message has date zero. These support server-side binding, not application freshness,
permission, enrollment or exactly-once guarantees. No bot/account/API endpoint was contacted.

## 9. Final boundary and effects

**Unresolved inputs:** §5 decisions, actual schema/principal/profile facts, coherent admission/cutover
integration and its actual dispatch seam, missing external CLI return, fresh bounded validation authority,
and later explicit same-tree four-owner review. Existing G01/G02–G14 and all 205 row dispositions stand.
WP11 reading closes a reading-attestation gap only. No ready-to-test/live claim follows.

**Executed effects:** local file/line/hash reads and public primary-document fetches; the sole write is
this report. **Zero** child agents; Go/test/build/vet/formatter/project-validator/runner/auditor invocations;
credential/.env reads; runtime-provider/Telegram/RPC/account calls; DB operations; process control;
signing/trading/deployment/provisioning. Context7 was not retried, no graph result claimed, and no broad
CLI-handback search repeated. No provider token-usage/billing event was available; none is invented.
