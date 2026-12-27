# Nerau security, operations and approval-boundary research

**December 23, 2026 · Asia/Jakarta · exploratory, local static research only.**

Owned deliverable: `/home/kiki/Developments/nerau/docs/research-expansion-20261223/security-operations.md`.
This is **not** the formal post-CLI-handback Kenny/Buffey/Napoleon/TroyHunt review,
not a security acceptance, and not implementation, validation or runtime authorization.
No named reviewer was consulted or represented as approving this research.

## 1. Scope, preservation and evidence classes

The current assignment permits local reading and this one Markdown output. It
forbids child agents, Go/build/test/formatter/validator/runner execution,
provider/network/DB/service/provisioning/restart/restore/signing/trading actions,
and credential or `.env` reads. Context7 was not retried. No such action was
performed; no environment values, private bindings or external workspaces were
read. Local file reads, line-number searches and Git status/stat inspection are
research provenance, **not validation receipts**. All proposed oracles below are
**NOT RUN**. See `docs/research-expansion-20261223/REQUEST.md:8-23,36-54`.

Before writing, local `git status --short --untracked-files=all` showed existing
modifications to `internal/ai/xingchi.go` and
`docs/test-readiness-20261215/{README.md,research.md,tasks/plan.md,tasks/todo.md}`;
there were also untracked advisor-budget/source-origin evidence packets, two
new test paths, research intake files and an independent-followups document.
The initial tracked diff stat was five files, 26 insertions and seven deletions.
Those paths were preserved, not adopted as this worker's work. The owned output
was absent before creation. Evidence-packet names in status do not establish
packet contents, results or acceptance. Concurrent peer work is not a clean-tree
or byte-immutability claim by this worker.

| Label | Meaning throughout this document | Limit |
| --- | --- | --- |
| **C — documented contract** | A requirement or historical disposition actually read in the cited repository document. | Not proof that deployed code implements it; historical hashes/receipts are reported references, not freshly verified external bytes. |
| **I — inspected implementation** | Behavior visible in the cited current local source passages. | No compilation, execution, test result, dependency behavior, deployed revision or exhaustive audit is implied. |
| **U — missing deployment/owner evidence** | Target fact, policy adoption, identity, privilege, observation or operational receipt not established in this scope. | Remains **UNKNOWN**, not false, zero, excluded, safe or approved. |
| **P — proposed next scope/oracle** | A narrowly bounded request for later ownership, research or evidence. | Does not authorize creating its files, editing source, executing tests or producing external effects now. |

The November handoffs describe an earlier paused checkpoint; `ROADMAP.md:16-23`
records later bounded local development, and the December 23 request restricts
this lane to research. Neither older pause prose nor later local work should be
misrepresented as blanket permission. The missing CLI handback is a **known
input**, carried forward without another search (`docs/research-expansion-20261223/REQUEST.md:19-23`;
`ROADMAP.md:172-191`). Old source positions were re-resolved for the implementation
claims here; a historical sentence is not automatically today's source behavior.

**Disposition preservation [C]:** G01 stays accepted for its bounded five-phase
offline packet only; its nine-command cumulative allowance is exhausted.
G02-G12 stay open as indexed, G13 is existing automation retained rather than a
readiness pass, and G14 stays open. The 205 historical rows retain their original
keys, ordering, owners, expected effects, evidence and dispositions. No ledger
was read outside the repository, rewritten or re-scored, and this document adds
no acceptance overlay (`AGENTS.md:102-108`; `ROADMAP.md:84-161`;
`docs/final-goal-and-operations-20261129.md:67-88`).

## 2. Exact authority model: distinct meanings of “approved”

| Surface or actor | Actual authority / boundary | What must never be inferred |
| --- | --- | --- |
| Original user and a later exact assigned scope **[C]** | Authorizes only the stated paths, target, identity, effects, attempts and time/budget. Current effect allowance is documentation only. | A roadmap, earlier blanket encouragement, successful wrapper or teammate proposal is not a new DB/provider/key/runtime grant. `AGENTS.md:110-124`; `docs/cli-agent-roadmap-handoff-20261129.md:70-75,111-120`. |
| Kenny / Buffey / Napoleon / TroyHunt roles **[C]** | Kenny coordinates scope/join; Buffey integrates domain/operations; Napoleon reviews engineering; TroyHunt reviews security. Formal returned-project review waits for the actual CLI source/diff/evidence packet. | Naming an owner here does not supply their decision, attest an actual principal or launch the blocked review. `docs/final-goal-and-operations-20261129.md:329-346`; `docs/research-expansion-20261223/REQUEST.md:19-23`. |
| `Signal.Approved` **[I]** | Numeric/boolean evidence gates precede deterministic scoring; this flag reflects the configured score threshold after those checks. | Human permission, qualified provider access, an authenticated operator action, a semantic-route approval or a fill. `internal/engine/engine.go:182-228`. |
| Telegram settings/private operator **[I]** | Configured private chat can invoke the full bot's controls; allowlisted updates can alter only supported settings. | `/resume`, a callback or a settings row cannot clear reconciliation holds, remove the signing refusal or grant funds/provider/deployment authority. `internal/telegram/bot.go:622-650,777-811,920-933`; `internal/pipeline/pipeline.go:412-443`. |
| Semantic/durable approval **[C, U]** | Future acceptance must bind exact intent/message, source/program/ABI/policy, independent simulation, owner/settings epoch, wallet/network, ceilings, expiry and one-shot effects. | A descriptor, content digest, injected fake approval, readback or recovered fence is not administrative activation or another send opportunity. `docs/security-completion-plan-20261129.md:158-182`; `docs/semantic-route-contract-20261127.md:7-32`. |
| Relay/chain/accounting result **[C]** | Acknowledgment, verified outcome and durable accounting are separate boundaries with different evidence. | Bundle ACK = fill; quantity reconciliation = attributed sale; confirmed legacy result = accepted finalized-component accounting. `AGENTS.md:44-49`; `docs/security-completion-plan-20261129.md:184-194`; `docs/final-goal-and-operations-20261129.md:101-107`. |

### Separate effect grants, not an “approve all” ladder

Each later scope needs an authority reference, exact owner/path list, nonsecret
source/binary/input/profile identities, explicit allowed/forbidden effects,
finite attempts/deadline, positive and fault oracles, receipt location, and stop
conditions. Consumed actions remain consumed; recovery/readback does not renew
authority (`docs/security-completion-plan-20261129.md:176-182,367-379`).

- **Local source changes or offline validation [C, P]:** later assigned files and
  a distinct frozen scope; any command allowance must be new and finite. Do not
  replay/repackage G01 or reuse its cache/scratch as an authorization workaround
  (`ROADMAP.md:92-95,161`; `docs/research-expansion-20261223/REQUEST.md:21-23`).
- **Provider observation / external messaging [C, U]:** actual account owner
  supplies lawful free/quota/no-spend eligibility, secure provisioning and the
  exact origin/method/profile/mint/recipient/retention/attempt scope. Read-only
  data and Telegram messages are still external effects; 403/429/outage is not
  permission for fallback, identity rotation or probing another endpoint
  (`docs/final-goal-and-operations-20261129.md:112-128,211-218`).
- **DB, faults, process/server restart, restore and cleanup [C, U]:** distinct
  target/role/schema/session/action/preservation grants, including whether a
  destructive cleanup is allowed. A supplied DSN or fixture approval flag is
  not permission. Process death, server restart, backup restore and power loss
  are different proof levels (`docs/final-goal-and-operations-20261129.md:193,269-274`).
- **Deployment, custody, signing, funding or trading [C, U]:** each remains a
  separate explicit user decision after applicable gates. No capital, venue,
  wallet, size/loss bounds, timing or live attempts are selected here
  (`AGENTS.md:118-124`; `docs/final-goal-and-operations-20261129.md:218,311-313`).

Solana spot remains the documented supported boundary. Perps are unsupported at
this checkpoint; EVM execution and sending Solana material to an EVM wallet path
remain excluded. GMGN methods are optional enrichment methodology, not a runtime
CLI dependency or a required key (`AGENTS.md:14-26`;
`docs/final-goal-and-operations-20261129.md:13-20`).

## 3. Threat assumptions and actual-versus-planned identity evidence

Assets at risk include signing capability, exact native/token holdings, operator
intent, settings/pause state, order/fence/reservation history, source evidence,
credential confidentiality, audit integrity and availability of independent
exits. These are the contract's assets, not an assertion that a funded wallet or
a running deployment exists (`docs/security-completion-plan-20261129.md:64-77`).

| Influence / failure | Current inspected containment **[I]** | Required trust assumption or missing evidence **[C, U]** |
| --- | --- | --- |
| Issuer/metadata/social manipulation | Gate consumers read typed values; candidate-to-AI projection excludes metadata; metadata warnings survive as risk notes. `internal/engine/engine.go:273-351`; `internal/ai/advisor.go:17-39`; `internal/engine/diagnostics.go:15-35`. | Valid fields are not independently true facts. Exact mint/network/program, origin, coverage, timing and issuer/holder attribution still need source-policy evidence; playbook methods are not proof of implemented coverage. `docs/security-completion-plan-20261129.md:130-140`; `.agents/skills/nerau/SKILL.md:89-95`. |
| Provider/relay/network supplies stale, false, partial or contradictory data | Missing required pointers/nonfinite or invalid values refuse; retained gate recheck cannot manufacture points. `internal/model/validation.go:18-82`; `internal/engine/engine.go:255-302`. | Recheck reuses retained observations, not a fresh provider query. TLS/config/address syntax does not establish actual genesis, lawful access, completeness or semantic route truth. Source/data peer owns field-level qualification; this lane consumes those facts without re-auditing adapters. `internal/pipeline/admission.go:40-77`; `docs/security-completion-plan-20261129.md:134-148`. |
| Model/upstream malicious text, fabricated actions or outage | Explanation-only interface, copied evidence, strict advice shape, no tools, generic transport errors; engine preserves deterministic verdict. `internal/ai/advisor.go:13-39`; `internal/ai/xingchi.go:71-100,103-182,192-284`; `internal/engine/engine.go:221-228`. | Model wording cannot itself enforce policy. `store=false` is a request, not a retention attestation; actual provider privacy/free-access approval is missing. No runtime model call was made for this research. |
| Compromised/misbound operator session, old callback or duplicate update | Private-chat full-control predicate, stronger research sender predicate, bounded setting parser and atomic one-field SQL update. `internal/telegram/bot.go:777-811,882-933`; `internal/model/settings_update.go:29-81`; `internal/store/settings.go:76-119`. | Deployment pairing, allowed human/delegated sender model, callback replay policy and acknowledged pause semantics remain unproved. A token or chat identifier is not a fresh user action. |
| Old/concurrent process, DB maintenance/import actor or host operator | Process-local admission holds and a transaction-local business marker are visible. `internal/pipeline/pipeline.go:74-98,412-443`; `internal/store/orders.go:717-725`. | Local mutexes/cooldown are not interprocess exclusion. Marker/advisory lock is not authenticated SQL identity or ACL enforcement; admitted actors, bypass exclusions and coherent durable cutover remain G06-G08 inputs. `docs/security-completion-plan-20261129.md:216-249`. |
| Outage, restart, restore, full disk or notifier failure | Monitor is separately scheduled; notification calls have a bounded context; status exposes pending exits/holds. `internal/pipeline/pipeline.go:197-201,633-671`; `internal/pipeline/positions.go:327-383`. | Monitoring does not make refused routes executable, persisted holds crash-safe, alerts acknowledged or backup complete. Target storage semantics, recovery objectives, recipient/escalation and independent evidence remain missing. `docs/security-completion-plan-20261129.md:284-292`. |
| Build/deployment substitution or overprivileged runtime | Dockerfile declares a non-root runtime, but source tags/build directives are only scaffolding. `Dockerfile:2-23`. | Actual image digest/binary/source/config/profile, effective UID/caps/mounts/egress, build-context exclusions, secret injection, rotation and rollback compatibility are UNKNOWN. No image, service, host or dependency advisory was queried. `docs/security-completion-plan-20261129.md:278-290`. |

### G06: required actor/target/principal evidence, not another source inventory

**C:** The eight source-known writer sites do not enumerate all actual actors.
Keep W7's autonomous `exitPosition` dispatcher as well as buy/manual-sell paths;
that correction does not add a ninth SQL site
(`docs/final-goal-and-operations-20261129.md:140-153`). This document does not
re-audit the execution/accounting peer's writer algorithms.

**I:** `NewPostgres` connects, pings and executes schema SQL
(`internal/store/store.go:245-259`). `ApplyOutcome` sets
`nerau.order_writer` to a business order ID; SQL guards compare that setting
with journal-linked values (`internal/store/orders.go:717-725`;
`internal/store/migrations/0001_order_journal.sql:181-193,213-225`). These checks
must not be described as authenticating the DB role or excluding a role with
DDL/trigger-control/direct-write capability.

**U:** None of the following was established by target observation in this lane:

1. Actual server/cluster, database, schema, search path, chain/network/genesis,
   deployed application mode/revision and observation timestamp.
2. Each admitted app instance, autonomous exit/background job, operator/settings
   handler, import/migration/maintenance/backup/restore client, or its justified
   exclusion from the target.
3. Actor → exact binary/profile → producer → dispatcher → authenticated DB
   principal → object/column/operation → transaction/session/codec binding.
4. Effective memberships, relation/schema/function/trigger owners, grants,
   create/alter/drop/replace/disable privileges and bypass controls.
5. Installed migration/function/trigger identities/enabled state, history cutoff,
   unknown historical origin and coherent recovery/admission/cutover evidence.

Request **redacted owner attestations**, not DSNs/passwords/keys or permission to
inspect a target. The evidence requirements are already documented at
`docs/final-goal-and-operations-20261129.md:168-172` and
`docs/security-completion-plan-20261129.md:220-228`.

**C — preserve both unselected closure options:** controlled typed-only closure
requires actual provenance/principal/bypass-exclusion proof; it must not be vetoed
solely because upstream raw response bytes are absent. A necessary raw/import
claim instead needs evidence before its first normalization and an independently
approved retention boundary. Neither option is adopted here. JSONB cannot
reconstruct original spelling/duplicates. D2 means JSON payload; D3 means the
selected encoded JSONB parameter, not an entire PostgreSQL packet. Preserve
NORMALIZED_ONLY and historical UNKNOWN/holds; do not collect new raw bodies to
“solve” G06 (`docs/security-completion-plan-20261129.md:208-228`;
`docs/final-goal-and-operations-20261129.md:130-170`).

## 4. Ranked security/operations findings

Ranking is by possible consequence **if the affected mode is later activated**,
not an exploit demonstration, CVSS claim or new gate disposition. No live breach,
credential disclosure, provider fact or production configuration was observed.

### SO-01 — Highest: startup selection is not recovery-before-capability

- **I:** Startup now validates application config and Telegram pairing before
  store acquisition (`cmd/nerau/main.go:92-137`). This is a real improvement over
  stale handoff line positions and must not be reported as absent.
- **I:** The same production path constructs a balance reader, sources/advisor,
  and, when live flags select it, a key-bearing `NewSolanaBuilder`, before
  constructing/running the pipeline (`cmd/nerau/main.go:144-205`). The builder
  parses and retains the key (`internal/exec/solana.go:44-71`); pipeline
  reconciliation is later (`internal/pipeline/pipeline.go:132-173`). A builder's
  signing refusal does not prevent earlier key handling or store/network effects.
- **C, U:** Complete exclusive-owner/recovery-before-key/ingestion/admission is
  still the target contract, not an inspected deployed ordering
  (`docs/security-completion-plan-20261129.md:176-182,240-249`). The accounting
  peer owns durable-recovery integration; require its explicit startup barrier
  result, not a second implementation audit here.
- **P:** Until that dependency is independently evidenced in a new scope, do not
  treat normal startup, mock defaults or config validation as a safe inspection
  command. Missing target/owner/recovery evidence stops activation.

### SO-02 — Highest: a refused signer is not an authorized route or assured exit

- **I:** `SolanaBuilder.sign` performs structural checks and unconditionally
  returns the V1 intent-unavailable refusal (`internal/exec/solana.go:264-285`).
  Keep this refusal; no replacement or endpoint activation is proposed here.
- **C:** The semantic contract's active swap-route set is empty; a fixture,
  digest, ABI document or simulation pass does not activate it
  (`docs/semantic-route-contract-20261127.md:7-32`). Trusted exact-message,
  program/account/CPI, source-policy and independent outcome evidence are
  separately required (`docs/security-completion-plan-20261129.md:158-194`).
- **I, U:** The monitor is separately launched (`internal/pipeline/pipeline.go:197-201`),
  but monitoring is not evidence that a sell can execute while V1 signing remains
  refused. Effective deployed wallet/network/route/approval identity is UNKNOWN.
- **P:** Request identity-bound approval requirements and preserve no-action on
  unknowns. Do not remove the refusal to manufacture positive execution evidence
  or claim that a pause guarantees a successful stop-loss exit.

### SO-03 — High: operator state has bootstrap, replay and ordering distinctions

- **I — protections present:** `SettingUpdate` allowlists supported fields and
  finite ranges; the SQL update modifies one field atomically and returns its
  row (`internal/model/settings_update.go:9-104`;
  `internal/store/settings.go:76-119`). `/pause` and `/resume` set explicit state;
  callbacks may still request a toggle (`internal/telegram/bot.go:622-650,754-811`).
- **I — bootstrap distinction:** status uses non-creating `LookupSettings` and
  renders unavailable on failure (`internal/store/settings.go:37-51`;
  `internal/pipeline/pipeline.go:582-605`). Runtime uses `Settings`; a no-row
  result inserts `DefaultSettings`, whose `EngineRunning` is true
  (`internal/store/settings.go:54-73`; `internal/model/model.go:253-285`;
  `internal/pipeline/pipeline.go:608-626`). Read-error fail-closed behavior is
  present, but it is **not** the same as a missing-row bootstrap decision.
- **I — ordering distinction:** re-admission compares row values while ignoring
  `UpdatedAt`, then invokes the executor after the final read. It is not atomic
  with the settings write; the current `Settings` struct has no revision/epoch
  (`internal/pipeline/admission.go:19-23,40-77`;
  `internal/pipeline/pipeline.go:289-350`; `internal/model/model.go:253-270`).
  The inspected callback has no nonce, expected revision or expiry binding;
  storage explicitly warns that an error may follow commit and toggles must not
  be automatically retried (`internal/telegram/bot.go:777-811`;
  `internal/store/settings.go:76-77`). Value comparison alone cannot establish
  that no pause/resume ABA occurred between reads.
- **U, P:** Owner decisions are needed for first enrollment versus unexpected
  row loss, callback replay/expiry and pause-versus-in-flight semantics. Do not
  claim deleting a settings row is an authorized resume, a displayed unavailable
  value is a durable pause, or a retry of a failed toggle is safe. Resolve intent
  first; leave current source unchanged in this research.

### SO-04 — High: research and control senders have different trust predicates

- **I:** All research commands and `/analyze` use `guardedResearch`; full control
  commands use `guarded`, and setting callbacks recheck `authorize`
  (`internal/telegram/bot.go:163-190,777-787`). Full control checks matching
  configured private chat; research additionally requires matching non-bot
  `From` and excludes sender-chat/business delegation
  (`internal/telegram/bot.go:882-933`). The ordinary guard directly accesses
  effective chat/message, unlike the callback's partial shape checks.
- **I:** Full mode sets `DropPendingUpdates=true`; research mode does not
  (`internal/telegram/bot.go:195-200`). An update being dropped and an operator
  command being persisted/acknowledged are different events.
- **U:** No arbitrary-sender bypass is demonstrated: real Telegram envelope
  authenticity, deployment pairing and permitted delegated-sender model were not
  checked. Nor is there proof an old/repeated authorized callback is fresh
  intent, or that a pending pause survives a restart. Malformed envelopes and
  interrupted control delivery require inert fault oracles, not a live probe.
- **P:** Ask the operator/Kenny to freeze one explicit identity/replay/pending-
  update policy. Do not silently apply research behavior to controls, change
  update-dropping behavior or start a second poller in this lane.

### SO-05 — High: error confinement is uneven; there is a concrete body-to-log path

- **I — exact path:** non-200 tip-floor responses put a `%.200s` response excerpt
  into an error (`internal/exec/fees.go:43-48`); the builder logs that error via
  global `slog.Warn` (`internal/exec/solana.go:252-255`); normal logging is a JSON
  handler without a configured redaction hook (`cmd/nerau/main.go:209-214`).
  The swap HTTP helper likewise returns transport errors and bounded body text
  (`internal/exec/solana.go:298-315`). Size bounds/JSON escaping are not
  confidentiality or control-text policies. No real response/key was supplied.
- **I — narrower protections:** AI returns generic transport/status errors
  without echoing provider bodies (`internal/ai/xingchi.go:82-100`); analysis
  errors are replaced before research delivery (`internal/telegram/bot.go:452-467`);
  config dotenv parser errors are generic (`internal/config/config.go:154-162`).
  Bot-local logging replaces the exact Telegram token, including supported
  string/error/group values, but is not a global all-credential sanitizer
  (`internal/telegram/research.go:150-221`).
- **I, U:** Full Telegram handlers can log wrapped errors through that narrow
  logger (`internal/telegram/bot.go:140-152,638-644,800-803`;
  `internal/store/settings.go:115-118`). Whether any dependency error echoes a
  DSN, request URL/key or other sensitive value is not established; do not call
  it an observed leak or claim HTML escaping resolves it.
- **C, P:** Freeze a minimal typed, nonsecret diagnostic/sink contract first;
  trace constructor/provider/storage errors through logs, reports and Telegram
  with inert dummy-value oracles only under a later grant. Do not retain forbidden
  raw/digest response material or search current credentials for test values
  (`AGENTS.md:61-63`; `docs/security-completion-plan-20261129.md:150-154`).

### SO-06 — High: fail-closed typing is real but cannot authenticate source truth

- **I:** Required missing security/share/mention fields reject, and failed
  pillars return before scoring/advice (`internal/model/validation.go:18-82`;
  `internal/engine/engine.go:182-228`). Evidence recheck binds the market identity,
  local retrieval age and score support but performs no provider query
  (`internal/engine/engine.go:255-302`; `internal/pipeline/admission.go:40-77`).
- **C, U:** An approved numeric observation can still be false, incomplete,
  unattributed or stale at source. Valid JSON or a typed record does not resolve
  actual source/program/policy authority. Required missing facts must keep
  rejecting; do not weaken a gate to obtain a positive example. Unimplemented
  playbook methods remain targets, not automatically active checks
  (`.agents/skills/nerau/SKILL.md:62-95`;
  `docs/security-completion-plan-20261129.md:130-148,158-174`).
- **P:** Request the source/data peer's fact-level coverage/freshness interface
  and architecture peer's final-boundary consumer contract; do not duplicate
  their adapter or runtime-lifecycle audit. UNKNOWN policies remain UNKNOWN.

### SO-07 — Medium/high: metadata isolation must survive every presentation sink

- **I:** Market name/symbol sanitization records a warning; diagnostics retain
  that warning as a risk finding (`internal/source/market.go:240-245`;
  `internal/engine/diagnostics.go:34`). It does not claim that filtered content
  becomes trustworthy or that the warning alone automatically vetoes a token.
- **I:** The AI projection excludes metadata/free-form reasons and has no
  settings/key/executor interface (`internal/ai/advisor.go:13-39`); output action
  items/unknown advice keys are rejected (`internal/ai/xingchi.go:103-182,192-284`).
  The prompt is not the only boundary.
- **I:** Research output labels no-trade and unverified freshness, HTML-escapes,
  bounds fields/list items and strips control runes; notifications escape error
  text and disable link previews (`internal/telegram/research.go:258-387`;
  `internal/telegram/bot.go:290-298,344-375`).
- **U, P:** These inspected sinks do not establish that every image/export/log/
  terminal future consumer is safe or that ordinary-looking hostile text is
  trustworthy. Keep token metadata as data, avoid dereferencing its links, retain
  sanitization risk findings, and request a sink-specific rule before adding any
  new text channel. No model/provider call or cryptanalytic work is needed.

### SO-08 — High operational dependency: holds and alerts need an owner, not a reset

- **I:** The monitor continues independently of `EngineRunning`; live buy
  admission refuses accounting/unresolved holds, and `/resume` does not clear
  them (`internal/pipeline/positions.go:327-383`;
  `internal/pipeline/pipeline.go:412-443`). Status separates settings source,
  execution/hold state and store ping (`internal/telegram/bot.go:658-723`;
  `internal/pipeline/pipeline.go:649-685`). Missing settings errors pause new buys
  rather than stopping the monitor (`internal/pipeline/pipeline.go:608-624`).
- **I:** Notification delivery is context-bounded and reports failure without
  raw error text (`internal/pipeline/pipeline.go:633-646`). Research delivery is
  serialized/paced with at most one short-429 retry and explicitly disables paid
  broadcast (`internal/telegram/research.go:19-28,77-141`). Those research retry
  rules must not be credited to every other send path.
- **I, U:** Several hold/suppression structures are process-local, as their own
  comments disclose (`internal/pipeline/pipeline.go:74-98`). Delivery success is
  not human acknowledgment; ping/uptime is not readiness. Named alert recipient,
  fallback channel, acknowledgment/escalation timing, retention, RPO/RTO and
  restored-state authority remain unprovided. Accounting/recovery peer owns the
  durable mechanism, not this lane.
- **I, C, U:** Compose source has restart policies and named volumes, while the
  DSN template disables TLS (`docker-compose.yml:3-11,33-45`). These are not
  deployed settings, backups or restore proof. Docker tags are mutable references;
  non-root source intent does not attest effective deployed privilege
  (`Dockerfile:2-23`; `docs/security-completion-plan-20261129.md:278-292`).

## 5. Conditional operator controls and escalation contract

**P — tabletop only; no commands below are executed or newly authorized.**
The controlling requirements are `AGENTS.md:51-59`,
`docs/final-goal-and-operations-20261129.md:250-274` and
`docs/security-completion-plan-20261129.md:284-292`.

| Trigger | Safe decision / evidence to preserve | Escalation and stop boundary |
| --- | --- | --- |
| Required source fact, identity, policy or time/coverage unavailable | Reject/HOLD dependent new admission; retain nonsecret mint/network, source/profile/time, missing/conflict reason. | Source/data owner through Kenny; no guessed zero, fallback trust root, provider retry or relaxed gate. |
| Pause command fails, settings read is unavailable, callback result is ambiguous | Treat pause application/commit as unconfirmed; preserve requested explicit state, callback/action identity if available, receipt and last known settings. Keep independent monitoring. | Operator/Kenny decides a separately authorized containment/read scope. Do not retry a toggle, declare a durable pause from UI prose, or kill the monitor reflexively. Missing-row initialization needs SO-03's policy first. |
| Unknown send, COMMIT, trade/position write or ledger result | Preserve existing holds, exact public intent/message/signature references and last durable-state/evidence identifiers under approved retention. | Buffey/accounting-recovery owner plus Kenny; no second buy/sell, restart-to-clear, manual SQL/JSON change, synthetic fill/PnL or silent lock deletion. Actual outcome reads require their own grant. |
| Signer/route/source/actor/DB-principal mismatch or unauthorized effect | Stop the affected proposed action; keep evidence and do not grant broader capability. Preserve required exit/recovery handling rather than assume global shutdown is harmless. | User/Kenny and security owner choose target-specific incident actions; no alternate wallet/endpoint/account, permissions change or unapproved service control. |
| Alert channel unavailable or send times out | Record notification failure and unresolved financial/recovery state without secret-bearing payloads. A sent part count is not an acknowledged incident. | Named primary/backup responder and timing are UNKNOWN until owner decision. Do not silently consider the event handled or start an unsolicited external notification/poller. |
| Suspected secret exposure / hostile provider echo | Do not reproduce suspect material in this document, tests or shared artifacts; preserve only allowed nonsecret correlation/status. | Secure-provision owner and operator decide separately authorized containment, restricted evidence access and rotation. This research does not inspect or rotate credentials. |
| Restart/restore/rollback proposed after an outage | Preserve original history, ownership/fences, backup cutoff and post-cutoff uncertainty; maintain no-new-admission until authorized reconciliation. | Exact isolated target/action/cleanup grants and distinct process/server/restore evidence are required; no production restore, removed-target recreation or binary-only rollback claim. |
| Budget exhausted, source/evidence drift, unknown authority or peer-path conflict | Stop only dependent work, retain reached outputs and report exact mismatch/remaining input. | Kenny/parent obtains a new bounded scope; do not rewrap consumed commands, overwrite another worker or manufacture named approval. |

A later control receipt should distinguish **requested → authorized → applied or
commit-unknown → operator response**, include source/config/profile and nonsecret
target/actor binding, and identify pending work not recalled by cancellation.
This is an evidence-field proposal, not an implemented audit record. Alert
contents/retention and recipient consent must be selected before enabling it.

## 6. Ranked owner-input requests

Every request is for decisions or redacted evidence, **never secret values**.
The roles are routing proposals, not claims of current participation/approval.
Missing input blocks only its dependent action/claim; local research can remain
useful without relaunching the known missing-handback search.

| Priority / input | Proposed supplier | Smallest answer needed; dependency |
| --- | --- | --- |
| **P0 / O1 — actual authority and identity envelope** | Original user / Kenny; authorized operator, target and data owners | Chosen next mode/stage, target identifiers and observation date; admitted actors/principals/privileges and justified exclusions; allowed effects and explicit denied ones. G06/G07/G08/G12/G14. See section 3; not a request to query DB or host. |
| **P0 / O2 — startup and signing-capability boundary** | Kenny with Buffey and architecture/execution-recovery owners | Which accepted barrier establishes exclusive owner, complete recovery/holds, network/wallet/schema identity and disarmed capability before key/source construction? Provide source-bound interface evidence or UNKNOWN; keep V1 refusal. G04/G06-G08. |
| **P0 / O3 — operator enrollment, replay and pause semantics** | Actual operator / Kenny, with settings/admission owners | First row versus lost/deleted row; single human/delegated sender model; stale/duplicate callback behavior; explicit state versus toggle; pending-update/ack policy; in-flight pause and settings ABA requirements. Do not silently adopt new defaults or caps. SO-03/SO-04; G06/G08/G14. |
| **P0 / O4 — safe error and retention contract** | Security/secure-provision owner through Kenny; source/execution owners supply interface facts | Allowed status/error classes and nonsecret correlation fields per sink; handling for provider/URL/body/DSN echoes; restricted incident evidence policy. Preserve NORMALIZED_ONLY; no actual secret samples. SO-05/SO-07; G04/G06/G11/G14. |
| **P1 / O5 — trusted evidence and provider admission** | Source/data/account owners via their peer lane and Kenny | Field-level required/optional/presence/coverage/freshness/source-policy contract; declared source/route/program/network trust and lawful free quota/no-spend/retention decision. A hash or valid pointer is insufficient. UNKNOWN on absent evidence; no access probe. G03/G04/G11. |
| **P1 / O6 — alert, incident and workload policy** | Operator/workload owner, Buffey | Named recipient and backup, consent, severity, acknowledgment/escalation timing, alert failure containment, resource/cardinality/retention bars. Supply numbers or leave UNKNOWN, not invented deadlines. G10/G14. |
| **P1 / O7 — deployment, backup and recovery applicability** | Actual deployment/data/platform owners via Kenny | Exact release/image/source/config/UID/mount/egress/DB TLS/ACL facts; secret injection/custody responsibility; backup consistency/cutoff/access, RPO/RTO and isolated restore/rollback authority; applicable foreign-UID/Darwin/power-loss limits. G06/G07/G12/G14. |
| **P2 / O8 — fresh future research/validation scope** | User/parent through Kenny's frozen assignment | One owner per exact output/source path, baseline, finite budget and new oracle/receipt contract. Preserve current concurrent packets and all historical failures/skips. Current research and G01 receipts grant zero test/runtime attempts. |

Unselected `SimulationCoverageV2` multiplicity/empty-list policy, historical
lineage and finalized-component/reserve policy remain with their designated
contract/accounting owners, not re-decided here (`ROADMAP.md:138-159`). The
signed-price-change versus broad `*Pct` wording discrepancy is also an existing
owner decision, not a license to clamp values or create a new exception in this
lane (`docs/security-completion-plan-20261129.md:130-140,350-363`).

## 7. Smallest separately scoped local safety/research steps

**P only.** Each card below proposes **one new documentation output**, no source
edit, no test or helper execution, no external request, no secrets, and no new
worker spawned by this lane. The parent/user must assign its exact path and
finite read budget before work starts. These are not additions to the 205-row
ledger. If runtime evidence is later desired, first freeze a separate finite
implementation/validation/target grant; the following document oracles do not
count as executed fault tests.

### L1 — Freeze operator bootstrap/replay questions before changing controls

- **Proposed owner/path:** settings/admission owner coordinated by Kenny;
  `docs/research-expansion-20261223/security-operator-intent-proposal.md` only.
- **Read bound/dependencies:** existing SO-03/SO-04 anchors only in
  `internal/model/{model.go,settings_update.go}`,
  `internal/store/settings.go`, `internal/telegram/bot.go` and
  `internal/pipeline/{admission.go,pipeline.go}`; O3 supplies adoption decisions.
  Coordinate with architecture peer; no new lifecycle audit.
- **Positive document oracle:** separate legitimate initial enrollment, explicit
  pause/resume and one-field update; identify the exact persisted fact and
  acknowledgment needed for each. Mark which behavior exists versus is required.
- **Fault oracle to specify, NOT RUN:** deleted row after pause, stale/duplicate
  toggle, commit-response loss, malformed/wrong sender, pause-resume ABA and
  pause immediately after the final settings read. No default running state or
  displayed response may be mislabeled as durable intent evidence.
- **Stop/approval:** absent operator choice remains UNKNOWN. Stop on changed
  source/peer ownership or any need to write settings, send Telegram traffic or
  execute a fixture. Later implementation requires its own exact file grant.

### L2 — Close the smallest secret-bearing diagnostic design gap

- **Proposed owner/path:** security owner with execution/source interface input;
  `docs/research-expansion-20261223/security-error-sink-proposal.md` only.
- **Read bound/dependencies:** `internal/exec/{fees.go,solana.go}`,
  `internal/telegram/{bot.go,research.go}`, `cmd/nerau/main.go` and
  `internal/store/settings.go`; O4 chooses allowed diagnostics/retention.
  The concrete first edge is `fees.go:48 → solana.go:254 → main.go:214`.
- **Positive document oracle:** every mapped edge names input trust, allowed
  nonsecret error class, output sink and retained correlation evidence; keep
  actionable outage status without echoing body/request/credential material.
- **Fault oracle to specify, NOT RUN:** inert dummy response containing a fake
  token/URL query/DSN/control text, wrapped storage error, oversized/malformed
  body and cancellation. Require sink-specific expected/forbidden fields, not
  a blanket “every substring absent” claim or raw-response retention.
- **Stop/approval:** never use current keys or provider responses as examples.
  New retention, dependency changes, source edits or executable probes require
  separate exact approval; do not touch the frozen advisor/source-origin packets.

### L3 — Obtain an evidence form for G06, not target access

- **Proposed owner/path:** Kenny/authorized target-owner liaison;
  `docs/research-expansion-20261223/security-target-attestation-template.md` only.
- **Read bound/dependencies:** section 3 and existing security/operations/CLI
  handoff passages cited there; O1 supplies any later owner-returned attestation.
  No new SQL-site enumeration or private-workspace search.
- **Positive document oracle:** each claimed actor maps to exact target,
  binary/profile, producer/dispatcher, authenticated principal, object/operation,
  privilege/exclusion evidence, timestamp and claim-specific byte domain.
- **Fault oracle to specify, NOT RUN:** missing maintenance/exit actor, owner able
  to replace a trigger, business marker presented as role identity, unknown
  selected codec, JSONB reserialization presented as original bytes, and forced
  raw collection despite a controlled typed-only claim. Preserve UNKNOWN/holds.
- **Stop/approval:** stop any attempt to fill missing facts by DSN lookup, DB
  query, role change, import or raw capture. Actual target observations require
  a separately bound G06/G07 evidence grant; the form itself closes no gate.

### L4 — Make the operator's mode/capability labels precise

- **Proposed owner/path:** operator/security documentation owner with architecture
  peer interface input; `docs/research-expansion-20261223/security-mode-capabilities.md` only.
- **Read bound/dependencies:** `cmd/nerau/{main.go,research.go,inspect.go}`,
  `internal/config/config.go`, and SO-01/SO-02 anchors; O1/O2 choose the proposed
  release mode. Do not rework startup or paperjournal internals here.
- **Positive document oracle:** per mode identify dotenv loading, inherited
  environment strings, store/schema effects, key-bearing constructors, provider
  requests, Telegram polling and independent monitor availability.
- **Fault oracle to specify, NOT RUN:** `research --mock` mislabeled as offline
  despite Telegram polling; no-argument launch mislabeled inspection; dry-run
  with enabled trade flags assumed key-free; env inheritance mistaken for
  credential isolation; signer refusal mistaken for no key/network capability.
  Source locators: `cmd/nerau/research.go:18-58`, `cmd/nerau/inspect.go:18-54`,
  `internal/config/config.go:154-205,362-372`.
- **Stop/approval:** no service status check, binary invocation, environment read
  or launch is needed. Unexpected mode/capability is a scope question, never a
  reason to invoke it. Approval of labels is not approval to operate a mode.

### L5 — Write one no-execution incident tabletop

- **Proposed owner/path:** actual operator with Buffey/domain coordination;
  `docs/research-expansion-20261223/security-incident-tabletop.md` only.
- **Read bound/dependencies:** section 5 and existing operations runbook
  `docs/final-goal-and-operations-20261129.md:250-274`; O6/O7 supply responders,
  acknowledgment policy, backup boundaries and recovery objectives.
- **Positive document oracle:** a hypothetical explicit pause, held uncertain
  attempt and known position remain distinguishable; identify who may authorize
  each follow-up, what nonsecret evidence survives, and which monitoring must
  remain available. No step implies recall of an already sent transaction.
- **Fault oracle to specify, NOT RUN:** unavailable Telegram, commit-unknown
  pause, provider contradiction, disk/DB outage, failed join, stale backup and
  mismatched restored identity. No resend, reset, lock deletion or restore-based
  hold clearance; UNKNOWN timing/target facts stay visible.
- **Stop/approval:** do not turn the tabletop into a runner, scheduled loop,
  production service action or unsolicited notification. Any real containment,
  independent chain read, credential rotation or restore is separately approved.

## 8. Inspected-file inventory and deliberate omissions

All paths below are relative to `/home/kiki/Developments/nerau`. **Full** means
all substantive lines were read; **partial** means only the named passages or
symbol-search hits were inspected. Enumeration/status-only paths are not counted
as content inspections. This is a read inventory, not a hash manifest or a
whole-tree coverage certificate.
The owned `docs/research-expansion-20261223/security-operations.md` also received
a full manual readback; that self-read is not independent acceptance.

### Required documents and additional contract

| File | Inspection |
| --- | --- |
| `AGENTS.md` | Full, 1-124. |
| `.agents/skills/nerau/SKILL.md` | Full, 1-347. |
| `ROADMAP.md` | Full, 1-363, in bounded excerpts. |
| `docs/research-expansion-20261223/REQUEST.md` | Full, 1-54. |
| `docs/security-completion-plan-20261129.md` | Full, 1-395; overlapping excerpts recovered initially truncated sections. |
| `docs/final-goal-and-operations-20261129.md` | Full, 1-393. |
| `docs/cli-agent-roadmap-handoff-20261129.md` | Full, 1-140. |
| `docs/semantic-route-contract-20261127.md` | Partial, 1-80. Historical implementation statements here are not used to override later G01 strict-read acceptance. |

### Source and deployment interfaces

| File | Inspection |
| --- | --- |
| `cmd/nerau/main.go` | Full, 1-215. |
| `cmd/nerau/research.go` | Full, 1-59. |
| `cmd/nerau/inspect.go` | Full, 1-55. |
| `internal/config/config.go` | Partial, 140-245 and 262-524; additional function/error symbol-search hits only. This is reading loader source, not invoking it or reading environment values. |
| `internal/telegram/bot.go` | Partial, 1-218, 263-377, 452-516, 622-813, 882-935; additional function/control/error symbol-search hits elsewhere only. |
| `internal/telegram/research.go` | Partial, 1-390; remaining function symbol-search hits only. |
| `internal/model/settings_update.go` | Full, 1-105. |
| `internal/model/model.go` | Partial, 245-286 and default-setting search context. |
| `internal/model/validation.go` | Full, 1-83. |
| `internal/store/settings.go` | Full, 1-134. |
| `internal/store/store.go` | Partial, 237-263. |
| `internal/store/orders.go` | Partial, 708-740. Business-marker interface only, not a new accounting audit. |
| `internal/store/migrations/0001_order_journal.sql` | Partial search context, 181-193 and 213-225. No SQL execution or deployed-object comparison. |
| `internal/ai/advisor.go` | Full, 1-40. |
| `internal/ai/xingchi.go` | Full, 1-285, for authority/input/output/error interfaces. Existing concurrent budget changes are not this lane's edits or an independent packet acceptance. |
| `internal/engine/engine.go` | Partial, 71-245 and 255-351; additional advisor symbol-search hits only. |
| `internal/engine/diagnostics.go` | Full, 1-69. |
| `internal/source/market.go` | Partial, 221-250, plus metadata symbol-search hits at 81 and 244. No provider-origin experiment/test review. |
| `internal/exec/solana.go` | Partial, 26-125 and 237-346. |
| `internal/exec/fees.go` | Full, 1-72. |
| `internal/pipeline/admission.go` | Full, 1-78. |
| `internal/pipeline/pipeline.go` | Partial, 67-236, 239-365, 412-447 and 571-685; additional settings/hold symbol-search hits elsewhere only. |
| `internal/pipeline/positions.go` | Partial, 325-387 and settings/hold/monitor symbol-search hits elsewhere only. No exit/accounting algorithm re-audit. |
| `internal/pipeline/selftest.go` | Partial, settings-method symbol-search hits at 112-118 only; no runner invocation or oracle evaluation. |
| `Dockerfile` | Full, 1-23 as text; no build or image inspection. |
| `docker-compose.yml` | Partial, 1-14 and 33-45 as checked-in template text; no rendered environment, credential values, Compose invocation or deployment inspection. |

A settings-symbol search also returned **partial matching lines only**, not test
bodies or results, in each of the following files:

- `internal/pipeline/monitor_test.go` (156-157).
- `internal/pipeline/workflow_safety_test.go` (34, 421, 432, 481).
- `internal/pipeline/admission_test.go` (settings/operator/admission matches within 54-446).
- `internal/pipeline/pipeline_test.go` (69, 103, 122, 193).
- `internal/pipeline/peak_test.go` (39).
- `internal/pipeline/escape_test.go` (settings/exit matches within 159-334).
- `internal/pipeline/accounting_test.go` (155).

**Not inspected:** actual credentials/`.env`/private chat bindings; running
processes/services; real wallet/account/provider state; actual DB principal/ACL/
installed schema; external/private handback workspaces; external 205-row ledger
or receipt bytes; dependency/module-cache/advisory contents; CI runs or images;
full transaction, recovery, source-adapter, accounting or lifecycle algorithms;
current source-origin test code or independent receipt audit; peer research
outputs. File/path names seen in status or `rg --files` are not content coverage.
The parent owns REQUEST/inventory/coverage/synthesis; peer outputs and the two
concurrent evidence families remain outside this lane's write ownership.

## 9. Research result and return boundary

The useful result is a source-grounded separation of **authorization**, typed
safety checking, actual source/principal trust, operator intent, external effects
and recovery authority. The current tree contains meaningful local safeguards,
including newer settings/status/error controls; they do not supply the missing
actor/target/privilege, deployed binary, trusted-route, custody, incident or
operational evidence. SO-01 through SO-08 and O1 through O8 are research findings
and input requests, not formal reviewer dispositions.

Only this Markdown file was created/edited by this worker. No source, tests,
config, historical evidence, ledger or peer document was changed by this lane.
No new validation, provider, DB, deployment, signing or trading evidence is
claimed. No readiness stage, zero-risk assertion, complete-safety claim or named
reviewer approval follows from this research. The known missing CLI handback
continues to gate the separate formal four-owner review; these local findings
do not replace it or authorize starting it.
