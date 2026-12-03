# Nerau Cavecrew dispatch plan — December 3, 2026

## Purpose and current boundary

This plan divides a source-grounded deep review of the current Nerau checkout
into ten independent Cavecrew work packets. It is written before dispatch. The
checkout root is `C:\Users\libra\Downloads\nerau` (Windows); older roadmap
references to `/home/kiki/Developments/nerau` identify the intended repository,
not this machine's literal path. The current baseline and dirty/untracked paths
were recorded before planning; preserve them all.

All ten assignments are **read-only**. They may read the exact allowlisted
sources and adjacent tests/docs only to resolve a cited call or type. They may
not edit files, run formatters or Go validation, install software, invoke
providers, inspect credential values, access or mutate a database, start
services/containers, sign, trade, deploy, commit, reset, or clean. The previous
nine-command G01 validation allowance remains exhausted; no assignment may
replay or subdivide it. No task closes a gate, changes readiness, or supplies
missing owner/target evidence. Findings are proposals pending local verification
and the required owner review.

Each spawn must explicitly request `gpt-6.1-sol` and `max`. The project-local
Codex concurrency preference is set to ten, but that setting is not proof that
the active account/backend supports the requested model, effort, or ten live
threads. Record each launch outcome honestly. Do not silently substitute a
different model or reasoning level. If an assignment cannot launch on the
requested target, preserve it as pending rather than falsely counting it as a
completed crew.

## Progressive work protocol (required for every crew)

1. **Baseline/map:** confirm the repository root and inspect only the assigned
   paths; record exact symbols, callers/callees, test names, and any dirty path
   ownership collision. Do not infer from a filename or roadmap statement.
2. **Trace:** follow the assigned behavior from entrypoint to effects and back
   through error/cancellation paths. Separate implemented behavior, test-only
   behavior, documentation claims, and unresolved/unknown evidence.
3. **Challenge:** test the contract mentally against positive, missing,
   malformed, partial, duplicate, cancellation/fault, and boundary cases as
   applicable. State which cases are already deterministic tests and which are
   only proposed; do not execute tests.
4. **Handoff:** return a path-and-line-anchored report with severity, evidence,
   smallest safe next slice, exact acceptance evidence still needed, open owner
   decisions, and a clear `NOT RUN` status for validation. Say explicitly that
   the assignment made no file or external changes.

Do not treat metadata, comments, plans, fixtures, mocks, simulated results,
absence of an error, or a passing local unit test as proof of live provider,
database, signer, fill, platform, identity, ACL, or production behavior.

## Ten independent dispatch cards

### C01 — WP01 top-level application lifecycle review

- **Role:** `cavecrew-reviewer` (read-only; findings only).
- **Objective:** independently review the current lifecycle slice and determine
  whether sibling tasks are canceled and joined before caller-owned resources
  close, while preserving the primary failure and parent cancellation behavior.
- **Read allowlist:** `cmd/nerau/main.go`, `cmd/nerau/app.go`,
  `cmd/nerau/app_test.go`, `docs/application-lifecycle-slice-20261203.md`, and
  only directly referenced lifecycle APIs/tests if required.
- **Trace milestones:** (a) construction order and deferred cleanup; (b) task
  start/result ordering; (c) parent cancellation before/during startup; (d)
  normal, substantive-error, and cancellation returns; (e) blocked/noncooperative
  task and sibling shutdown; (f) test synchronization and flake risks.
- **Required handback:** findings ordered by file/line; for every finding give
  a concrete interleaving or missing assertion, severity, and minimal correction
  idea. Confirm whether current tests actually demonstrate cleanup ordering.
- **Do not:** alter implementation or declare it validated. Go/gofmt are
  unavailable in this environment and no lifecycle test has run here.

### C02 — WP02 detection causality and Redis event identity

- **Role:** `cavecrew-investigator` (source map plus design-risk report).
- **Objective:** trace the buy event from listener decoding through
  `model.BuyEvent` to `Redis.RecordBuy`/`KOLCount`; enumerate where duplicate,
  out-of-order, conflicting, or late events affect candidate counts.
- **Read allowlist:** `internal/store/store.go`, `internal/source/listener.go`,
  `internal/source/listener_test.go`, `internal/model/model.go`, directly
  relevant event tests, and the WP02 sections of
  `docs/technical-completion-plan-20261129.md`.
- **Trace milestones:** (a) event identity fields and trust source; (b)
  signature-deduplication versus wallet sorted-set writes; (c) pipeline partial
  failure/duplicate outcomes; (d) time-window inclusivity, future timestamps,
  expiry and destructive trimming; (e) exact unresolved owner choices for
  commitment/fork/gap/conflict/retention/as-of semantics.
- **Required handback:** call graph with `path:line`, scenario matrix including
  duplicate signature/same wallet, same signature/conflicting payload,
  different signature/same wallet, late/future event, and retry after partial
  Redis effect; distinguish source facts from proposed policy. Recommend the
  smallest contract freeze before any code.
- **Do not:** use a memory fake to claim Redis atomicity or mutate Redis.

### C03 — WP03 AI response parser and untrusted-content boundary

- **Role:** `cavecrew-reviewer` (read-only security review).
- **Objective:** verify that model-generated advice cannot create actions,
  bypass gates, smuggle malformed/ambiguous structured output, or leak secrets;
  examine outer response parsing separately from inner advice decoding.
- **Read allowlist:** `internal/ai/xingchi.go`, `internal/ai/xingchi_test.go`,
  `internal/ai/advisor.go`, `internal/config/config.go`, and directly referenced
  model validation/types.
- **Trace milestones:** (a) prompt/evidence boundary and attacker-controlled
  token metadata; (b) tool/action item rejection; (c) HTTP status/body/redirect/
  size/deadline behavior; (d) duplicate/case-alias/unknown/trailing JSON keys,
  empty arrays, control characters and size boundaries; (e) advisory-only
  consumer and error/log paths.
- **Required handback:** concrete findings plus a deterministic test matrix for
  absent, malformed, duplicated, case-aliased, oversized, truncated, tool-like,
  and valid responses. Label proposed hardening separately from current behavior.
- **Do not:** send an API request, read environment secret values, or change AI
  enablement/policy.

### C04 — WP04 `SimulationCoverageV2` / G03 contract decision packet

- **Role:** `cavecrew-investigator` (contract comparison; no implementation).
- **Objective:** compare the semantic-route contract with current simulation
  model/codec code and prepare explicit alternatives for unresolved coverage
  semantics without choosing for the owner.
- **Read allowlist:** `docs/semantic-route-contract-20261127.md` around the
  `SimulationCoverageV2` contract, G03 portions of the technical plan,
  `internal/model/simulation.go`, simulation state/types and adjacent tests.
- **Trace milestones:** (a) required and optional field inventory; (b)
  requested-versus-returned account identity and presence flags; (c) empty-list,
  order, multiplicity, duplicate, missing and malformed input semantics; (d)
  current generic codec/version compatibility; (e) owner decisions required
  before introducing a model type or golden fixture.
- **Required handback:** a side-by-side table of existing contract text, current
  code, gap, decision owner, and at least two literal policy alternatives for
  each unresolved empty/order/multiplicity issue. Give a proposed new-type/test
  file boundary only; make no edits.
- **Do not:** invent G03 acceptance or relax a missing-evidence refusal.

### C05 — WP05 semantic execution and signer/verifier boundary

- **Role:** `cavecrew-reviewer` (read-only security boundary review).
- **Objective:** map the production execution wiring and refusal points, then
  identify what is and is not established by offline executor/semantic tests.
- **Read allowlist:** `internal/exec/exec.go`, `internal/exec/solana.go`,
  `internal/exec/verify.go`, `internal/exec/journal_stage.go`, their directly
  relevant tests, `cmd/nerau/main.go`, and semantic-route/trust/execution-time
  contracts in `docs/`.
- **Trace milestones:** (a) default/unimplemented builder; (b) constructor and
  config preconditions; (c) request build/sign/submit/verify call edges; (d)
  confirmation/error/balance-delta evidence; (e) journal-stage scope versus
  reachable production callers; (f) remaining G04/G05/G08 blockers.
- **Required handback:** source-bound flow diagram, refusal/activation matrix,
  path/line citations, exact offline evidence versus live-unproven boundary,
  and smallest next non-live review/contract slice.
- **Do not:** construct keys, call an RPC/quote endpoint, sign, submit, or wire a
  live path.

### C06 — WP06 G06 writer provenance and pre-JSONB boundary inventory

- **Role:** `cavecrew-investigator` (documentation/code crosswalk).
- **Objective:** independently verify the producer/dispatcher/principal
  inventory and the three recorded design corrections against checked-in code;
  pinpoint evidence that cannot be obtained from this repository.
- **Read allowlist:** G06 sections of
  `docs/security-completion-plan-20261129.md`,
  `docs/technical-completion-plan-20261129.md`, `docs/journal-integration-20261127.md`,
  `internal/store/`, `internal/exec/`, and directly relevant pipeline callers.
- **Trace milestones:** (a) each claimed writer and dispatcher; (b) include
  W7 `exitPosition`; (c) separate D2 JSON payload bytes from D3 encoded JSONB
  parameter bytes; (d) preserve typed-only versus original-raw/import
  alternatives; (e) list actual target/schema/actor/ACL/ownership/dispatch facts
  absent from the checkout.
- **Required handback:** writer-to-call-site matrix with `path:line`, evidence
  class, and unknown status; explicitly state why repository evidence cannot
  identify the real DB target/principal. Include no guessed identities.
- **Do not:** connect to or inspect any database, credentials, ACLs, or runtime.

### C07 — WP09 exit monitor liveness, safety, and idempotence

- **Role:** `cavecrew-reviewer` (read-only safety review).
- **Objective:** trace position monitoring and exit decisions while paused,
  with missing prices/security, executor uncertainty, close failure, and
  concurrent ticks; check that all decisions remain in pipeline and duplicate
  sell prevention is real within its stated scope.
- **Read allowlist:** `internal/pipeline/positions.go`, related position,
  escape, lifecycle, reconciliation and workflow-safety tests, plus directly
  called engine monitor lifecycle code.
- **Trace milestones:** (a) monitor start/stop and paused-engine interaction;
  (b) missing/invalid mark and max-hold/stale alert behavior; (c) security
  escape evidence validation; (d) unresolved submissions and receipt checks;
  (e) close-ledger failure and in-process versus restart-safe idempotence; (f)
  sequential processing/latency and locking interleavings.
- **Required handback:** invariant-by-invariant matrix (implementation, test,
  evidence limit, gap), concrete interleavings, and deterministic local test
  proposals. Separate established behavior from cross-process guarantees.
- **Do not:** execute or simulate a trade, change thresholds, or claim live fill.

### C08 — WP11 observation, paper-journal, and wallet-study boundaries

- **Role:** `cavecrew-investigator` (read-only data lifecycle audit).
- **Objective:** map source observations into persisted/paper/research outputs;
  verify provenance, coverage, retention, platform constraints, and the
  boundary between observation and trading authority.
- **Read allowlist:** `internal/source/observation.go` and tests,
  `internal/paperjournal/journal_linux.go` and tests,
  `internal/walletstudy/study.go` and tests, corresponding CLI/filesystem tests,
  and their dated protocol/profile docs.
- **Trace milestones:** (a) event identity/cursor/provenance and gap accounting;
  (b) paper record integrity and filesystem safety; (c) Linux build-tag versus
  other-platform behavior; (d) wallet-study manifest/input and output
  boundaries; (e) data retention/coverage assumptions and source calls; (f)
  refusal/HOLD status not becoming execution permission.
- **Required handback:** end-to-end path graph and field/provenance table,
  test coverage map for missing/malformed/duplicate/partial data, platform
  limitation list, and exact separate approval needed for any capture/provider
  run.
- **Do not:** access a paid/live provider, read secrets, create real output data,
  or claim complete Solana history.

### C09 — WP12 HTTP source and Telegram lifecycle/resource review

- **Role:** `cavecrew-reviewer` (read-only reliability/security review).
- **Objective:** audit source HTTP bounds and Telegram/pipeline shutdown against
  cancellation, no-blind-retry, non-secret rendering, and exit-loop continuity.
- **Read allowlist:** `internal/source/http.go` and tests, source listener
  lifecycle tests, `internal/telegram/bot.go`, Telegram settings/research and
  accounting tests, and only directly referenced configuration.
- **Trace milestones:** (a) timeout/body limits/content decoding/redirect
  restrictions; (b) cooldown and retry behavior under 429/5xx/context cancel;
  (c) response/body closure; (d) bot and listener cancellation/join semantics;
  (e) logs and rendered output for API/session tokens; (f) exit monitor continues
  when admission/engine pause or Telegram fails.
- **Required handback:** endpoint-free trace and fault matrix; list assertions
  already present, missing deterministic tests, and any specific leak/resource
  risk. Provide safe next-slice recommendation with exact files.
- **Do not:** make network requests, inspect `.env`, or change retry budgets.

### C10 — WP13 packaging and documentation/code consistency

- **Role:** `cavecrew-investigator` (read-only release-surface inventory).
- **Objective:** reconcile checked-in build/deployment/documentation claims with
  actual Go commands, platform build tags, Docker targets, refusal behavior,
  and the current readiness boundary.
- **Read allowlist:** `Dockerfile`, `docker-compose.yml` if present,
  `cmd/nerau-paper/`, `cmd/nerau/`, `README.md`, `ROADMAP.md`, package/run docs,
  and packaging/readiness sections in the technical and security plans.
- **Trace milestones:** (a) binaries/entrypoints actually built by packaging;
  (b) Linux-only target and alternate-platform behavior; (c) docs that imply
  signing/trading while code refuses; (d) migrations/DDL startup implications;
  (e) distinction between source/doc checks and deploy/runtime proof; (f) list
  minimal additive documentation fixes and separate owner approvals.
- **Required handback:** claim-to-source table with exact lines, discrepancy
  severity, narrow correction suggestion, and confirmation that no image,
  container, service, or deployment was run.
- **Do not:** build images, start Compose, migrate a DB, restart production, or
  edit frozen/hash-indexed specialist plans.

## Shared return format

Each crew should return: `C0N / status`; checkout/path allowlist confirmed;
progress through the four protocol stages; source findings in path/line order;
positive/missing/malformed/fault test matrix; decisions/approvals still open;
proposed next bounded slice; exact command evidence status (`NOT RUN`); and
effects (`files changed: none; network/provider/DB/credential/live-execution:
none`). If model or effort could not be verified or the requested model is
unavailable, report `UNAVAILABLE` and stop—do not use a fallback model.

## Coordination order and stop rules

Dispatch C01–C10 as independently bounded read-only tasks. Keep them
simultaneous only where the runtime accepts; otherwise use all available slots
and refill a slot when a crew finishes. Collect each task once, close completed
threads promptly, and locally verify every cited line and every absence claim.
Do not ask an agent to resume or modify another agent's scope. Coordinator
integrates results, resolves overlap, chooses one small implementation slice
only when its contract and ownership are clear, and separately records any
blocker.

If the requested model is unavailable, stop launches rather than silently
substituting. If any report proposes lowering a gate, using guessed missing
data, using GMGN runtime credentials/CLI, mixing EVM paths, invoking external
side effects, repeating the exhausted validation, or promoting readiness,
reject that recommendation and preserve the existing boundary. All G01–G14
states and the 205-row acceptance ledger remain unchanged pending the required
evidence and owners.

## Research used to plan the dispatch

- Local evidence: `AGENTS.md`, `.agents/skills/nerau/SKILL.md`,
  `ROADMAP.md`, `docs/technical-completion-plan-20261129.md`,
  `docs/security-completion-plan-20261129.md`,
  `docs/final-goal-and-operations-20261129.md`,
  `docs/cli-agent-roadmap-handoff-20261129.md`, the G03 semantic contract, and
  the source/test paths named by the ten cards.
- Official Codex subagent configuration documentation confirms that the
  per-session concurrency setting is a configurable cap, while explicit
  per-spawn model/effort settings take precedence over defaults:
  <https://learn.chatgpt.com/docs/agent-configuration/subagents#global-settings>.
- The setting describes a configured cap only; this document does not claim
  runtime availability of ten threads or the requested model.
