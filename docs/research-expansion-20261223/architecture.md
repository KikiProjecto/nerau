# Architecture and lifecycle research — December 23, 2026

## 1. Scope, method and authority

**Disposition: source-grounded research and future plans only. No validation grant, gate closure, runtime acceptance or readiness promotion.** This worker owns and writes only `docs/research-expansion-20261223/architecture.md` in `/home/kiki/Developments/nerau`.

The inspection follows `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, `ROADMAP.md`, and `docs/research-expansion-20261223/REQUEST.md`. The intake contains **148 indexed Markdown documents**; that is not this worker's reading coverage. Full versus targeted reads are enumerated below. Detailed provider/provenance, financial accounting/journal, security acceptance and test-receipt auditing belong to the other assigned researchers. References to their boundaries here describe application dependencies, not substitute audits.

Only local file/line inspection, filename/definition searches, and read-only Git status/diff-stat metadata were used. **No agents, tests, builds, formatting, validators, runners, network/provider calls, database/service/provisioning commands, signing or trading were invoked. No credential or `.env` file was read.** Context7 was not retried. Test bodies below are source declarations, not passing receipts. Cached dependency source is local/version-located evidence, not proof of cache integrity, deployed versions or successful runtime behavior.

The existing missing external-CLI-handback finding is retained as an input, **not re-searched**. No named Kenny/Buffey/Napoleon/TroyHunt whole-tree review was started or impersonated. G02/G03/G05/G06 owner decisions, the 205-row ledger, exhausted G01 cycle allowance and all separate operational approvals remain unchanged (`ROADMAP.md:92–107,135–161,172–175`; `docs/cli-agent-roadmap-handoff-20261129.md:85–140`).

### Worktree baseline and preservation

The initial `git status --short --untracked-files=normal` reported these pre-existing entries; directory entries are not a recursive file manifest:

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

The owned report did not exist at intake. Later read-only tracked diff metadata still described five changed files, 26 insertions and 7 deletions. That is a concurrent-worktree observation, not an immutable source freeze or ownership claim over another worker's changes. None of these pre-existing files/artifacts was changed by this worker; the advisor/source-origin work and other researchers' reports were not inspected for their substantive results.

## 2. Inspected-file register

Ranges are inclusive and refer to the inspected local checkout. “Full” means the file body was read, not that all of its behavior was validated. Reading a caller containing accounting operations does not make this an accounting audit.

### Repository documents and declarations

| File | Read extent / purpose |
| --- | --- |
| `AGENTS.md` | **Full**; hard rules and scope/approval boundaries. |
| `.agents/skills/nerau/SKILL.md` | **Full**; current-vs-target pipeline, risk and advisor requirements. |
| `ROADMAP.md` | **Full**; dependencies, historical evidence limits, unchanged gates and missing handback input. |
| `docs/research-expansion-20261223/REQUEST.md` | **Full**; disjoint research ownership and forbidden actions. |
| `docs/application-lifecycle-slice-20261203.md` | **Full**; top-level join design and historical Telegram residual. |
| `docs/advanced-development-slice-20261203.md` | **Full**; dated parser/lifecycle follow-ups and evidence limits. |
| `docs/technical-completion-plan-20261129.md` | **Targeted**: 48–124, 156–238, 296–336, 458–472; mechanism map, WP00/WP01/WP03, startup/cutover/application proof, owner decisions; heading/locator searches elsewhere only. |
| `docs/security-completion-plan-20261129.md` | **Targeted**: 5–26, 230–276; lifecycle/ownership/control requirements, not a security acceptance review. |
| `docs/final-goal-and-operations-20261129.md` | **Targeted**: 90–109, 250–268; intended workflow, pause, shutdown and recovery semantics; headings elsewhere only. |
| `docs/cli-agent-roadmap-handoff-20261129.md` | **Targeted**: 46–58, 85–140; preservation, unchanged authority and return contract. No handback filesystem search. |
| `docs/research-expansion-20261223/markdown-inventory.json` | **Partial**, first 100 lines only; intake format, not a reading/completeness certificate. |
| `go.mod` | **Full**, dependency declarations only. Declares Go 1.27 and gotgbot/v2 v2.0.0-rc.36; no toolchain/dependency check was run. |

### Runtime source and local test definitions

| File(s) | Read extent / purpose |
| --- | --- |
| `cmd/nerau/main.go`, `cmd/nerau/app.go` | **Full**; mode dispatch, construction, resource ownership, task cancellation/join. |
| `cmd/nerau/inspect.go`, `cmd/nerau/research.go`, `cmd/nerau/selftest.go` | **Full**; separate non-trading entry paths. No command was executed. |
| `cmd/nerau/app_test.go`, `cmd/nerau/startup_test.go` | **Full**; existing inert failure/join/construction oracles. |
| `internal/engine/engine.go`, `internal/engine/diagnostics.go` | **Full**; ingress, pillar fan-out/join, gates, scoring, advisor and diagnostics. |
| `internal/pipeline/pipeline.go`, `internal/pipeline/admission.go` | **Full**; assembly, workers, buy admission, settings, local holds, notifications and status. |
| `internal/pipeline/positions.go` | **Full**; monitor scheduling, risk/escape/pending exits, locks and completion ownership. No numerical accounting re-audit. |
| `internal/pipeline/reconcile.go` | **Full**; startup placement and return/cancellation behavior only; legacy balance adjustment is not journal recovery. |
| `internal/pipeline/selftest.go` | **Full**; connected synthetic scenario boundary versus production assembly. |
| `internal/pipeline/lifecycle_test.go`, `internal/pipeline/monitor_test.go` | **Full**; join and limited independent-position fault scenarios, not receipts. |
| `internal/telegram/bot.go` | **Targeted**: 1–313, 403–728, 777–941. Construction, run/join/notify, handler contexts, status/control, KOL updates and guard predicates. PnL/position display code was read only for context propagation, not financial acceptance. Rendering/keyboard portions outside these ranges were not read. |
| `internal/telegram/lifecycle_test.go` | **Full**; callback lifecycle, joining wrapper and injected-client polling/notify tests. |
| `internal/telegram/research.go` | **Targeted**: 1–110, 205–275; bounded delivery and analyzer context/capacity contract. Remaining rendering/redaction implementation not audited. |
| `internal/ai/advisor.go` | **Full**; consumer-owned advisor port and copied candidate data only. `xingchi.go` and its current experiment/receipts not re-audited. |
| `internal/source/source.go` | **Full**; consumer interfaces and mock/real assembly selection only. |
| `internal/source/listener.go` | **Targeted**: 1–162; fixed-wallet lifetime, reconnect loop, session cancellation/join and channel send. Resolution/provenance internals excluded. |
| `internal/config/config.go` | **Targeted**: 105–142, 265–296, 418–455 plus validator-definition locators; risk type, application validation and representable monitor intervals. No environment/config values were read. |
| `internal/model/model.go` | **Targeted** declaration context around 215–286; process stats and settings fields/defaults. Other models not audited. |
| `internal/pipeline/{admission_test,workflow_safety_test,pipeline_test,positions_test,escape_test}.go`, `internal/telegram/settings_safety_test.go`, `internal/engine/analysis_test.go` | **Declaration/locator searches only**, not full-body reviews. Their names identify existing test intentions, not verified coverage/results. |
| `internal/source/{listener_subscription,mock}.go` | **Lifecycle locator searches only**; no adapter/provenance review. Other enumerated filenames/line counts, including `cmd/nerau/wallet_study.go`, were not substantive reads. |

### Installed dependency evidence, no download

For the following references, **GB** means `/home/kiki/go/pkg/mod/github.com/!paul!son!of!lars/gotgbot/v2@v2.0.0-rc.36`:

- `GB/ext/updater.go`: **targeted**, 90–294; polling startup, update production, stop ordering and cancellation.
- `GB/ext/dispatcher.go`: **targeted**, 167–222; receive → WaitGroup registration → handler launch → wait.
- `GB/ext/botmapping.go`: **targeted**, 196–230; polling-context cancellation, writer join, then update-channel close.

These are not web research, runtime Telegram evidence or a fresh dependency-integrity audit.

## 3. Actual call/data/control flow

### 3.1 Entry modes are separate products

`cmd/nerau/main.go:30–48` dispatches one-shot/research modes **before** normal application startup:

- `self-test` calls the closed synthetic `pipeline.RunOfflineSelfTest` (`cmd/nerau/selftest.go:12–34`). It is not `startApplication` or production construction.
- `inspect` builds source/engine objects, supplies **zero KOL confluence**, no advisor and no executor; its own 20-second context bounds the call (`cmd/nerau/inspect.go:18–54`). Non-mock inspection can still call data sources; “read-only” does not mean network-free or authorized here.
- `research` creates an analyzer and `NewResearch` Telegram surface, with no ledger/listener/position monitor/advisor/executor in this route (`cmd/nerau/research.go:17–59`). Manual `/analyze` also supplies zero confluence and rejects an unexpectedly approved result (`internal/telegram/research.go:224–255`).
- `wallet-study` is a separately dispatched route; its internals were not read in this architecture slice.

The normal path is:

```text
run: signal context → load config → startApplication
  validate application config/operator consistency
  acquire Redis → optionally acquire Postgres
  assembleTasks
    optional live balance reader
    resolved source.Set + optional advisor → engine
    mock OR configured Jito executor (live builder/verifier only in live branch)
    Telegram Bot ← StatsProvider forwarding view ← Pipeline
  runApplication(child context)
    ├─ Bot.Run → poll → updater + joiningDispatcher + handlers
    └─ Pipeline.Run
         startup checks + mode-specific wallet loading + legacy Reconcile
         child context
           ├─ listener → buffered BuyEvent channel (capacity 4096)
           ├─ configured analysis workers → handle → engine → executeBuy
           └─ position monitor → bounded per-position workers → exit decision
  after both task returns: close Postgres, then Redis
```

Anchors: `cmd/nerau/main.go:49–57,92–141,144–206`; `internal/pipeline/pipeline.go:105–219`.

### 3.2 Construction and lifetime ownership

| Owner | Owned resource/work | Cancellation/join/cleanup mechanism and limit |
| --- | --- | --- |
| `startApplication` | Acquired Redis and optional Postgres close callbacks | Defers immediately when a callback is supplied; reverse-order cleanup after `runApplication` returns; checks cancellation between acquisitions. Constructor injection exists **now** (`cmd/nerau/main.go:92–141`). Real store constructor internals were not re-audited. |
| `runApplication` | Named Telegram and pipeline task goroutines | One child context; buffered result per task; first returned task causes sibling cancellation; all results are received before return. Parent cancellation reaches the child context, but return still depends on cooperative task completion (`cmd/nerau/app.go:40–78`). No timer abandons a task. |
| `Pipeline.Run` | Listener, analysis workers, monitor | Child context; one WaitGroup; listener return or parent cancellation causes cancel then Wait. A nil listener return becomes an unexpected-stop error (`internal/pipeline/pipeline.go:175–219`). Workers/monitor do not have separate error-result channels. |
| `SolanaListener.session` | WebSocket and context callback | Cancellation closes socket; deferred cleanup joins an already-started `context.AfterFunc` callback before final close (`internal/source/listener.go:81–97`). Reconnect is inside the same `Run` lifetime, using the same wallet argument (`58–103`). |
| `Engine.Analyze` | Four pillar calls | Four `errgroup.Group` functions write separate observations/error slots, deliberately return nil, then all join. They share the caller context rather than fail-fast cancellation on one pillar error (`internal/engine/engine.go:160–181`). No wrapper here can force a noncooperative adapter to return. |
| `managePositions` | Ticker, per-ID watch state, bounded worker slots | `max(2, Workers)` slots; one active check per ID; deferred worker Wait before monitor return. Watch state survives completed checks while the position remains visible (`internal/pipeline/positions.go:273–387`). Capacity is not proof of fairness or bounded dependency duration. |
| `Bot.poll` | Updater/dispatcher and published client | Handler run context derives from task context; polling starts before client publication; synchronous stop on cancellation; client cleared on return (`internal/telegram/bot.go:135–215,496–503`). |
| `joiningDispatcher` | Consumer-loop completion, then handler completion | Waits until wrapped `Start` returns, then invokes wrapped `Stop` (`internal/telegram/bot.go:217–237`). This is an actual current source improvement over the dated residual in the December 3 docs. |

The local pinned stop chain supports that last ordering: `Updater.Stop` calls `StopAllBots` before dispatcher stop (`GB/ext/updater.go:244–279`); `botData.stop` cancels polling, joins update writers and closes their channel (`GB/ext/botmapping.go:206–221`); the dispatcher exits its channel range before the wrapper calls its WaitGroup wait (`GB/ext/dispatcher.go:177–217`). This establishes a **source-level argument for the single polling-bot assembly**, not a measured all-goroutines or deployed shutdown guarantee. An owned handler that does not return can still delay the join.

### 3.3 Decision and admission data path

1. A worker reads settings, then calls `Engine.HandleBuy` (`internal/pipeline/pipeline.go:255–276`). The engine validates the event shape, records/dedupes through `hotState`, counts KOLs, applies an in-process 30-second token cooldown, analyzes and caches the resulting signal (`internal/engine/engine.go:73–134`). Event lineage/dedupe correctness remains the data researcher's domain.
2. Four concurrent pillar calls are joined. Deterministic gates and KOL confluence are evaluated before score/advisor; rejected signals retain diagnostics and return without advisor work (`internal/engine/engine.go:160–221`; `internal/engine/diagnostics.go:7–69`).
3. Only an approved signal can reach `Advisor.Explain`. `FromApproved` copies numeric/boolean facts into a new candidate (`ai/advisor.go:17–39`); explanation error appends an unavailable note without changing the deterministic verdict (`internal/engine/engine.go:221–232`). Advisor latency still occupies the analysis worker until return; it is not on the position-monitor call path.
4. The worker rejects a non-approved, under-threshold or paused signal before `executeBuy`. Pause does **not** skip detection/analysis/cache/advisor work already selected by `HandleBuy` (`internal/pipeline/pipeline.go:255–276`).
5. `executeBuy` serializes local buys with `tradeMu`, rechecks settings/evidence, caps the configured amount, reads risk, obtains the native quote, rereads risk/settings and rechecks evidence/time (`internal/pipeline/pipeline.go:280–345`). `admitBuy` briefly TryLocks `exitMu` and rejects changed exit state, active exits or holds (`412–443`).
6. The executor is called only after those local checks; receipt validation and local hold/accounting paths follow (`internal/pipeline/pipeline.go:346–407`). **This is not a durable atomic admission protocol.** `sameAdmissionSettings` compares values except `UpdatedAt`; `validateBuyAdmission` reuses retained observations and explicitly does not query providers or make settings atomic with Buy (`internal/pipeline/admission.go:19–22,40–78`; `internal/engine/engine.go:255–279`). Fresh full-source reanalysis and owner-chosen evidence expiry remain WP03 dependencies, not established by rerunning a retained object's gates.
7. Execution/accounting calls are identified for ordering only. Whether chain outcomes, canonical amounts or durable journal application are adequate is reserved to execution/recovery research. Current assembly chooses the legacy `Executor` port; no recovery-inventory/owner lifecycle is wired through this construction path (`cmd/nerau/main.go:144–206`; `internal/pipeline/pipeline.go:105–173`).

### 3.4 Pause, holds, exits and process stop are different controls

| Control/state | New buys | Detection/analysis | Existing position work | Evidence boundary |
| --- | --- | --- | --- | --- |
| `/pause` commits `EngineRunning=false` | Rejected at worker and repeated admission checks once observed | Continues | Monitor has no `EngineRunning` branch | `internal/telegram/bot.go:622–651`; `internal/pipeline/pipeline.go:255–276,289–322`; `internal/pipeline/positions.go:330–387`. |
| Settings read returns an error | Falls back to a paused setting | Still attempted | Monitor keeps configured operator ID and continues inventory after the read returns | `internal/pipeline/pipeline.go:608–626`. A blocked read is different from a returned error. |
| No settings adapter with PG configured | Configuration-backed new buying is disabled | Still possible | Default operator ID remains available for monitoring | `internal/pipeline/pipeline.go:608–616`. |
| No PG configured | Configuration-backed simulation settings | Continues | In-memory simulation monitor | Telegram pause/settings mutation is read-only, not an effective persisted pause (`internal/telegram/bot.go:632–637`). |
| Local accounting hold / unresolved outcome | Local admission refuses | Continues | Known positions remain monitor-visible; an unresolved token/already-sold ID is suppressed at sell ownership | `internal/pipeline/pipeline.go:81–101,393–400,412–443`; `internal/pipeline/positions.go:523–549,588–620`. Persistence/restart correctness not claimed. |
| Controller/listener fatal return or process-context cancellation | Stops as tasks cancel/join | Stops | **Monitor also cancels/joins** | `cmd/nerau/app.go:54–63`; `internal/pipeline/pipeline.go:203–219`. “Exits never paused” does not mean they survive process shutdown. |

Exit decisions belong to pipeline, not Telegram or the engine. `exitDecision` evaluates price-based stop/take-profit/trailing rules and the price-independent max-hold rule (`internal/pipeline/positions.go:225–241`); escape severity uses entry-vs-current evidence (`250–270`). A triggered exit reason is remembered through transient failures (`288–324,467–470,539–560`). Simulation requires measured fresh mark/conversion and leaves an exit pending when missing; it must not manufacture an executable exit (`559–560,630–642`). This does not imply a live route is usable while the documented signing refusal remains in force.

### 3.5 Failure propagation is deliberately uneven

- **Returned task failure:** application cancels/joins siblings and retains the first observed non-cancellation error; unexpected normal/canceled task completion becomes an error when the parent was not canceled (`cmd/nerau/app.go:54–78`). This is returned-error supervision, not progress/health supervision.
- **Listener session disconnect:** reconnect/backoff remains inside listener Run, so no application task need fail and the monitor can remain active (`internal/source/listener.go:58–78`). No completeness/gap claim follows.
- **Per-event engine/store failure:** log and drop that worker's event; no root cancellation (`internal/pipeline/pipeline.go:257–260`). Required gate failures are rejected signals rather than runtime-task failure (`internal/engine/engine.go:188–214`).
- **Monitor inventory read failure:** log and retry on the loop; no failure result reaches `Pipeline.Run` (`internal/pipeline/positions.go:357–362`). A blocked settings/inventory dependency stalls scheduling until it returns or cooperatively cancels.
- **Notification failure:** warn, do not change execution/accounting success and do not retry here (`internal/pipeline/pipeline.go:633–646`). Newer notify sends carry cancellation/deadlines; a successful ping/counter cannot prove operator delivery.
- **Local uncertainty/accounting failure:** admission remains held rather than automatically retrying. A process restart is not a resolution mechanism; production recovery integration remains open. No store/journal acceptance is inferred here.

## 4. Findings and small proposed slices

**Labels:** F = directly inspected source/document fact; H = conditional fault consequence or unproved behavior, not an executed reproduction. Severity describes consequence if the relevant path is used, not likelihood or current live authorization. All changes/oracles below are **proposed and NOT RUN**. Kenny must assign an exact owner/path scope and a separate finite validation budget before implementation/testing. Buffey is a proposed implementation/domain owner, not an agent dispatched by this report. Shared files such as `positions.go` and `bot.go` must be handled sequentially by one assigned owner, never by overlapping workers.

### ARC-01 — HIGH: startup recovery/owner barrier is not the assembled lifecycle

- **F:** `assembleTasks` may construct the live balance reader and builder/verifier before `Pipeline.Run` performs legacy position reconciliation (`cmd/nerau/main.go:148–185`; `internal/pipeline/pipeline.go:133–173`). Pipeline validates persistent live prerequisites and refuses listener start on reconciliation error; that containment is real source behavior, but no full journal recovery/owner/version barrier is called here. Local holds live on the Pipeline object (`internal/pipeline/pipeline.go:81–101`).
- **H:** Restarting this assembly cannot be credited with restoring all prior unknown-order/sell holds or canceling a stale durable owner. A successful balance scan would not establish it. This is a documented integration gap, not a newly demonstrated duplicate trade.
- **Proposed owner/paths:** Buffey, coordinated by Kenny, first freezes a recovery-first application phase diagram and inert constructor-order fixture in `cmd/nerau/main.go` and `cmd/nerau/startup_test.go`. Only after accepted repository/stage contracts should an explicitly reassigned slice wire recovery before key-bearing construction. Do not invent a journal port, migrate a schema or dual-write legacy/V2 accounting in this research slice.
- **Positive oracle:** an inert trace records validate → acquire allowed resources → acquire accepted owner/version → consume every recovery page → keep/resolve accepted holds → construct supported tasks, with no key-capable constructor before the barrier. **Fault oracle:** late-page malformed data, owner loss, cancellation or unknown recovery result produces zero key-capable/listener/admission construction, retains holds and closes only acquired resources after joins.
- **Dependencies/stop:** G02 history, G03 typed semantics, G05 accounting policy, G06 actual target/actors/principals plus WP07–WP09/G07–G08. Unknown identities or contracts stop the cutover; a fake barrier cannot close them. Existing refusal and local guards stay.

### ARC-02 — HIGH, contract gap: pause acknowledgement is not linearized with final buy dispatch

- **F:** `/pause` uses an explicit non-toggle setting update (`internal/telegram/bot.go:632–651`). Buy processing rereads values, but `admitBuy` only checks local cancellation/exit/hold state; the last settings read is earlier (`internal/pipeline/pipeline.go:314–350,412–421`). The selected `model.Settings` has no persistent revision/pause epoch (`internal/model/model.go:254–270`), and value comparison excludes `UpdatedAt` (`internal/pipeline/admission.go:19–22`).
- **H:** A controlled pause committed after that final read can be followed by the waiting Buy call. Whether an already-admitted operation is permitted to drain must be decided by the owner; no present observation proves an unauthorized trade or that a pause recalls a submitted transaction. An additional uncoordinated read would merely move the race.
- **Proposed owner/paths:** Kenny/Buffey freeze pause-vs-admission ordering and drain semantics first. Then Buffey may introduce the accepted admission decision/revision consumption into `internal/pipeline/pipeline.go`, `internal/pipeline/admission.go`, `internal/pipeline/admission_test.go` only in a new exact slice. Store transaction APIs and Telegram acknowledgement semantics require separately assigned companion slices owned by their current researchers/owners, not guessed here.
- **Positive oracle:** in both explicitly ordered histories, pause-before-admit yields zero Buy calls; admit-before-pause is reported according to the approved in-flight policy, without pretending cancellation retracts a send. **Fault oracle:** hold a fake at the last-read/dispatch boundary, commit a pause, change settings and change them back, or lose commit acknowledgement; stale revision/epoch never grants a fresh attempt. Zero automatic toggle/dispatch retry.
- **Dependencies/stop:** accepted durable admission/settings contract, G03/G05/G06 and complete cutover semantics. Keep current rereads/caps meanwhile. Do not redefine `/pause` as recovery clearance or globally stop the monitor.

### ARC-03 — HIGH: global sell critical section limits independent exit progress

- **F:** `attemptExit` marks a position active, releases the mutex for native-quote work, then holds the single `exitMu` across Sell, receipt checks and trade/position writes (`internal/pipeline/positions.go:523–620`). `attemptFlatten` has a corresponding shared sell section (`internal/pipeline/pipeline.go:463–523`). Notifications occur after release, which is a useful existing improvement (`internal/pipeline/positions.go:515–520`).
- **H:** One slow Sell or ledger write can hold every other exit behind the same mutex. The independent worker pool proves neither independent execution nor bounded exit latency. Current monitor fault tests cover market/security/conversion/notification, **not** a stalled Sell or accounting call (`internal/pipeline/monitor_test.go:78–90,148–202`).
- **Proposed owner/paths:** Buffey first adds barrier-based cases to `internal/pipeline/monitor_test.go` only. A later sequential slice may touch `internal/pipeline/positions.go` and `internal/pipeline/pipeline.go` after Kenny/Buffey choose wallet-level dispatch serialization, per-position generation ownership and finite execution/accounting budgets. Do not simply remove the mutex or parallelize live wallet sends.
- **Positive oracle:** two supported positions complete exactly one owned exit each with stable revision/cap behavior; notifications cannot hold the sell lock. **Fault oracle:** stall Sell or SaveTrade/ClosePosition for A, make B due, and measure the exact blocked/progress state; cancellation reaches dependencies and Run cannot return/close stores until released. Any required B-progress property must be explicit before changing serialization.
- **Dependencies/stop:** G05 accounting and durable owner/position-generation contract, G06 writer identity, WP08/WP09 and owner-selected scheduling requirements. If preserving serialized wallet safety conflicts with a proposed latency bound, record the conflict rather than weakening ownership or duplicating sells.

### ARC-04 — HIGH: bounded monitor pool is not fair scheduling or a price-independent time deadline

- **F:** the coordinator blocks sending into `slots` while enumerating positions (`internal/pipeline/positions.go:335–385`). With all slots occupied by nonreturning dependencies, it cannot advance that inventory or process another tick. Each per-position check waits on market, then security/bubble, and can send warnings before the final max-hold decision (`425–509`). `now` for that decision was captured before these calls (`383,505`).
- **H:** at `Workers=1`, two stalled checks occupy the minimum two slots and a third due position is not visited. A single position's crossed max-hold deadline can also wait behind its own market/security/notifier call; “max-hold does not need a price” is true of the pure rule, not an independent wall-clock execution deadline. The existing two-position/one-stall fixture does not cover pool saturation or the same-position delayed deadline (`internal/pipeline/monitor_test.go:148–183`).
- **Proposed owner/paths:** Buffey, sequential to ARC-03, first extends `internal/pipeline/monitor_test.go`. After Kenny/Buffey freeze fairness, per-dependency cancellation budgets and time-exit precedence, a separate small slice may change scheduling/decision-time use in `internal/pipeline/positions.go`. A narrowly scoped clock/tick seam is optional only if needed; `p.now` is not already a whole-runtime virtual clock.
- **Positive oracle:** one active check per ID, bounded concurrency and watch continuity across ticks; nonstalled positions receive their approved scheduling opportunity and exactly one exit attempt. **Fault oracle:** fill every slot, add another due position, cross max-hold while a dependency is blocked, and cancel at slot admission. Assert the agreed fairness/deadline result, pending/unfilled simulation on missing mark, all workers joined and no fabricated proceeds. Use barriers/virtual scheduling, not sleeps as a correctness oracle.
- **Dependencies/stop:** G10 workload/SLO decisions and WP09 risk policy, not invented numerical guarantees. A timeout cannot forcibly stop an arbitrary Go dependency; do not abandon goroutines, create unbounded replacements or close shared resources while work remains alive.

### ARC-05 — MEDIUM: context-aware Telegram notify is not universal handler cancellation

- **F:** `Notify`, card upload, research delivery, analyzer calls and operatorReply use explicit contexts (`internal/telegram/bot.go:263–300,303–312,457–467,660–724`; `internal/telegram/research.go:77–110,230–255`). Many legacy replies/callback operations do not receive `handlerContext`: e.g. pause acknowledgement, settings callback Answer/EditText, KOL messages and positions/PnL replies (`internal/telegram/bot.go:563–618,632–651,777–861,884–900`). State writes increasingly do receive it. The joined dispatcher drains handlers, including queued updates.
- **H:** caller cancellation may not interrupt those contextless reply operations, or may be followed by an additional reply attempt after a canceled state operation. This is a cancellation/delivery seam, not proof of an infinite network hang; installed client defaults and transport cooperation still matter. A joined outer dispatcher does not solve noncooperative handlers.
- **Proposed owner/paths:** Buffey, `internal/telegram/bot.go` plus proposed new `internal/telegram/control_lifecycle_test.go`, replaces only the selected legacy send/callback calls with context-carrying helpers and guards canceled queued work. No auth policy expansion, retry/toggle behavior or research quota change.
- **Positive oracle:** authorized pause/settings/portfolio responses use the supplied run context and persist exactly once where appropriate. **Fault oracle:** an injected BotClient blocks until context cancellation; canceled/queued command does not begin a new store or send effect; an acknowledged or ambiguous store commit is never retried because its reply failed. Joining still waits for active handler completion.
- **Dependencies/stop:** current command/callback fixtures and chosen shutdown reply policy. Preserve the pinned dispatcher wrapper, context-aware newer surfaces and private-chat guards. No actual Telegram message is authorized.

### ARC-06 — MEDIUM: returned-error supervision does not reveal stalled monitoring

- **F:** only listener completion is sent to Pipeline.Run's error channel; event failures and monitor inventory errors are log-only (`internal/pipeline/pipeline.go:182–219,257–260`; `internal/pipeline/positions.go:357–362`). `ProcessStats`/`Stats` report counters/holds and store pings, not last completed monitor sweep or oldest active check (`internal/pipeline/pipeline.go:649–688`; `internal/model/model.go:215–230`). The listener interface also does not specify channel-close ownership (`internal/source/source.go:38–42`); consumers silently return on a closed event channel (`internal/pipeline/pipeline.go:238–250`), whereas the inspected production listener never closes it in its streaming path.
- **H:** tasks can remain alive while monitoring makes no useful progress, or a future listener implementation could terminate workers by closing the channel while keeping its own Run alive. This latter case is a port-contract hypothesis, not a demonstrated production behavior. Store ping success is not monitor health.
- **Proposed owner/paths:** Kenny/Buffey first freeze degraded-state/alert semantics and listener channel ownership in a newly assigned lifecycle documentation slice. Then one Buffey slice can add internal progress bookkeeping and fault cases in `internal/pipeline/{pipeline.go,positions.go}` and proposed `internal/pipeline/progress_test.go`. Any operator exposure is a separate small vertical slice through `internal/model/model.go`, `internal/pipeline/pipeline.go`, `internal/telegram/bot.go` and its scoped display test, not an adapter-only field.
- **Positive oracle:** completing a real fake-backed sweep advances a progress observation; successful pings alone do not. **Fault oracle:** settings/inventory failure, blocked check, closed event stream and lost listener progress produce the defined degraded/unknown state without falsely advancing it, clearing holds, stopping exits via a buy pause, or claiming successful recovery.
- **Dependencies/stop:** G10 exact health/SLO policy. Do not turn every transient read error into automatic process termination: the owner must decide how safe exit/observation mode survives a controller/listener fault. No second watchdog service or automatic restart is proposed.

### ARC-07 — MEDIUM: controller and pipeline start without notification readiness ordering

- **F:** both tasks launch concurrently (`cmd/nerau/app.go:43–52`; `cmd/nerau/main.go:203–206`). Telegram publishes its client only after StartPolling (`internal/telegram/bot.go:193–207`); an earlier Notify returns unavailable (`263–274`). Pipeline may emit reconciliation or early execution alerts before then; failed delivery is only logged (`internal/pipeline/reconcile.go:55–69`; `internal/pipeline/pipeline.go:633–646`).
- **H:** an early critical alert can be lost to the intended Telegram recipient even when both tasks subsequently keep running. No failure was reproduced and no claim is made that the current logs are absent or insufficient under an approved policy; an end-to-end delivery guarantee simply is not established.
- **Proposed owner/paths:** Buffey first adds an inert readiness-order scenario in `cmd/nerau/startup_test.go`; Kenny/operator decides log-only versus bounded queued delivery versus startup readiness semantics. Only then separately reassign `cmd/nerau/main.go`, `internal/telegram/bot.go` and their exact tests for the chosen minimal mechanism. Do not block risk exits indefinitely on UI availability, duplicate critical messages blindly or invent durable outbox/accounting semantics here.
- **Positive oracle:** ready client receives an early synthetic alert once under the chosen policy. **Fault oracle:** hold polling startup, trigger an alert, fail/cancel polling, and verify explicit undelivered/held delivery state and joins—never a false “delivered” result or a lost execution hold.
- **Dependencies/stop:** owner-selected notification guarantee, bounded queue/overflow policy if selected, G10 operations contract. No provider/contact grant is implied.

### ARC-08 — MEDIUM: stored KOL changes are not active subscription changes

- **F:** wallet loading and the displayed pipeline wallet count occur at startup; Listener.Run receives that slice (`internal/pipeline/pipeline.go:144–188,550–568,650–655`). Reconnect reuses its same wallet argument (`internal/source/listener.go:58–65,81–103`). `/kol_manage add` acknowledges a stored change and mentions restarting; remove acknowledges removal without identifying the unchanged subscription lifetime (`internal/telegram/bot.go:814–859`). No dynamic-subscription port appears in this assembled interface (`internal/source/source.go:40–42`).
- **H:** the operator may confuse the stored set, active subscriptions and status count. This report does not infer the downstream confluence/economic impact of an individual removed wallet; that requires the data worker's hot-state analysis.
- **Proposed owner/paths:** Buffey's immediate future UI-only slice: `internal/telegram/bot.go` and proposed `internal/telegram/kol_control_test.go`, distinguishing stored-vs-active effect for both add/remove and removing any implication that an unapproved restart is a recovery action. A later dynamic-subscription design belongs jointly with the data/listener owner and needs a separate source/control path assignment, not an opportunistic restart here.
- **Positive oracle:** each acknowledged mutation describes only its proven stored effect; list/status identify their source/snapshot. **Fault oracle:** mutate while a fake listener holds its original list, fail the store operation, and cancel a handler; no claim of updated subscription or successful mutation on failure, no automatic restart or hold clearance.
- **Dependencies/stop:** owner-approved hot-update/reconnect policy and data semantics. Preserve process-local holds; no live resubscription/service command or historical backfill is authorized.

## 5. Documentation comparison: retain history, distinguish current source

| Document statement / anchor | Inspected code comparison and research conclusion |
| --- | --- |
| Technical plan WP01 still proposes creation of `app.go` and warns about early top-level return (`docs/technical-completion-plan-20261129.md:198–209`; assembly row at 52). | `cmd/nerau/app.go:21–78` and `cmd/nerau/main.go:92–141` now provide task join plus constructor-owned cleanup. Those old creation/early-return claims are historical, not current missing-code findings. Production-wiring coverage and durable ownership are separate gaps. |
| December 3 lifecycle doc describes runner/caller close order and unbounded joins (`docs/application-lifecycle-slice-20261203.md:19–33,73–85`). | Mechanism matches the current runner; constructor seams and explicit startup cleanup tests now additionally exist (`cmd/nerau/main.go:62–141`; `cmd/nerau/startup_test.go:62–184`). Their presence is not proof they ran. Keep the deliberate no-abandonment rule. |
| December 3 residual says Telegram exposes no consumer-loop join (`docs/application-lifecycle-slice-20261203.md:104–120`; `docs/advanced-development-slice-20261203.md:137–145`). | Current `joiningDispatcher` supplies that wrapper join, with local pinned ordering and test definitions (`internal/telegram/bot.go:217–237`; `internal/telegram/lifecycle_test.go:117–230`). Do not repeat the old residual as if the wrapper were absent; retain handler cooperation/uncancelled-call limits in ARC-05. |
| WP01/WP03 warn that current checks are not full fresh analysis (`docs/technical-completion-plan-20261129.md:207,224–237`). | Still true in the relevant sense: `currentTime` is a limited seam; retained `RecheckEvidence` runs gates without refetch; advisor completion does not refresh original observations (`internal/pipeline/admission.go:12–17,40–78`; `internal/engine/engine.go:230–232,255–279`). Provider time/availability policy remains external to this report. |
| WP09 proposes slow-position, pending-price and pause-isolation cases (`docs/technical-completion-plan-20261129.md:318–322`). | Bounded per-position scheduling, pending reasons and corresponding named monitor/fault tests now exist. Their limits are narrower than blanket independence: ARC-03/04. No price-independent simulated fill or passing receipt is inferred. |
| Historical mechanism map describes only a refusal harness (`docs/technical-completion-plan-20261129.md:57`; WP10 at 324–336). | `internal/pipeline/selftest.go:42–88,122–145,224–287` now defines a positive isolated synthetic pipeline sequence with a missing-field refusal, simulated entry, pause and exit. It invokes `p.Run` directly with injected objects, not production `startApplication`, a real settings transaction or persistent recovery. Do not call it merely refusal-only, or call it positive persisted G08 proof. |
| Dated documents record Go/gofmt unavailable and tests NOT RUN (`docs/application-lifecycle-slice-20261203.md:46–63`; `docs/advanced-development-slice-20261203.md:47–65`). | Those are dated statements. This worker neither reran checks nor audited newer receipts/toolchain status; do not project a historical Windows/toolchain limitation onto the current host or turn current test names into passes. Receipt reconciliation belongs to validation-delivery research. |

Hash-indexed historical specialist plans were not rewritten. This report is the additive current-source comparison; any future index/status correction is the parent's separately scoped documentation work.

## 6. Recommended dependency order, not an execution queue

1. **Freeze contracts, not code assumptions:** retain missing handback and obtain owner answers for pause/drain, monitor fairness/deadlines, serialized wallet dispatch, degraded-safe mode and notification guarantees. G02/G03/G05/G06 are not delegated to this researcher to decide.
2. **Small socketless lifecycle slices after reassignment:** ARC-05 selected controller context propagation and ARC-08 stored/active wording can be scoped independently of a live cutover. ARC-03/04/06 fault fixtures should first describe the required policy and current limits, not change risk thresholds or turn a deliberate serialized lane into concurrent sends.
3. **Production assembly proof without pretending to recover:** reuse the existing constructor seam/join tests; instrument forbidden constructors and phase order in the actual assembly route. `startup_test.go` currently replaces the entire `tasks` constructor, so it does not itself prove the internals of production `assembleTasks` are socketless, complete or correctly ordered. ARC-01/07 must keep that distinction.
4. **Only after accepted dependencies:** connect recovery/owner/version and final durable admission coherently for both buy and sell, preserving local guards until replaced. G03/G04/G05/G06/WP07–WP09 decisions and accepted evidence precede this wiring. Reconciliation is not recovery; no partial journal adoption or dual accounting path.
5. **Separate later validation request:** exact assigned files, frozen source/input identity, existing/proposed selector names, expected event counts, finite command/time budget, deny-outbound boundary, failure/join oracles and raw evidence destination. No such execution scope is granted here; do not replay exhausted G01 or touch the concurrently frozen source-origin/advisor packets.

## 7. Explicit unknowns, dependencies and stop conditions

- **G02:** Kenny/data owner still supplies the bounded immutable historical dataset/identity/cutoff/completeness/lineage. Neither synthetic lifecycle nor balance reconciliation supplies it.
- **G03:** Kenny/contract owner still freezes `SimulationCoverageV2` presence, empty/multiplicity/order and exact path semantics. No inferred encoder/API/fixture is proposed as accepted.
- **G05:** Kenny/Buffey still freeze finalized component/reserve/fee/rent and admission/risk semantics; this report does not accept accounting or decide wallet-level concurrent sends.
- **G06:** actual target/schema/principals/ACL/dispatcher proof remains unknown. Preserve the typed-only versus raw/import alternatives, W7 exit dispatcher inclusion, and D2/D3 distinction exactly as indexed in `ROADMAP.md:96–103,138–142`. No target discovery or DB action was performed.
- **G08:** current source-level positive simulation and joins are not connected production/persisted recovery acceptance. **G10:** no numerical workload, exit latency, fairness or shutdown SLO was invented. **G11/G12/G14:** provider eligibility, platform applicability and joined acceptance remain outside this research.
- **Failure policy:** whether controller/listener failure should terminate the process immediately or retain a restricted monitoring mode is not frozen here. Current returned-failure behavior cancels both tasks. Never create detached immortal monitors, clear a hold through restart, or claim an already dispatched transaction was recalled.
- **Dependencies deliberately not inspected deeply:** source provenance/model completeness, store/principal mechanics, order journal/accounting, real signer/verifier path, DB/restart/restore receipts, source-origin experiment, advisor-budget implementation and CI/delivery results. Refer to the other disjoint reports when delivered; this worker did not read or edit them.
- **Stop before future work** on missing scope/owner/target identity, a moved or concurrently owned path, failed safety prerequisite, missing local dependency, permission to fetch/provision, external side effect, schema/ledger mutation, credential need, unknown dispatch outcome or a request to reuse an exhausted validation allowance. Record UNKNOWN/HOLD rather than widening scope or faking a measurement.

**Deliverable boundary:** only this Markdown report was written. All proposed source/test changes and oracles remain plans; no implementation, command receipt, new approval, formal review, readiness promotion or live capability is created by this document.
