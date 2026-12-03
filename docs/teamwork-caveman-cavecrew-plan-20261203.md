# Caveman/Cavecrew coordination plan — December 3, 2026

## Purpose and boundary

Caveman/Cavecrew delegation, if available and separately configured, is for task coordination, bounded implementation support, and independent review only. It is **not** Nerau runtime authority, a readiness gate, or evidence of acceptance. The user has since explicitly resumed bounded local development; repository safety rules and separate approval gates remain controlling. This document does not claim Teamwork linkage or external-action access.

This plan itself performs no provider, database, credential, live signing/trading, or deployment action. The Cavecrew skill installation is recorded separately above. Never put secrets or sensitive environment values in agent prompts, logs, or handbacks. Keep Nerau Solana-only; retain deterministic fail-closed gates and all current refusal/safety boundaries.

## Model target

Requested model target for each delegated subagent: **GPT-6.1 Sol max**. This checkout now contains a project-local `.codex/config.toml` default and three project-local custom-agent definitions with that model/effort. The active client still controls effective selection; receipts must verify actual model/effort before claiming compliance. No claim is made here about Caveman/Cavecrew model-routing capabilities.

The Cavecrew skill was installed from `JuliusBrussee/caveman`, ref `v5.1.0`, path `skills/cavecrew`, into `.agents/skills/cavecrew`. The installed skill is coordination guidance only; it is not Nerau runtime code. A ten-card read-only dispatch plan was added at `docs/cavecrew-dispatch-plan-20261203.md`, and ten explicit spawn attempts were made with the requested model/effort. Every attempt stopped before repository work because the configured account reported `gpt-6.1-sol` with `max` reasoning unavailable. No fallback model was used; the durable outcome is recorded in `docs/cavecrew-dispatch-receipt-20261203.md`.

Teamwork.com was researched but not connected. Its documented MCP endpoint is `https://mcp.ai.teamwork.com`, with account authentication and permission approval required. No Teamwork MCP entry, OAuth login, bearer token, workspace identifier, or mutating Teamwork action is present or authorized here. Teamwork linkage is **UNCONFIGURED**, not complete.

## Dispatch status — December 3, 2026

The local preference `agents.max_concurrent_threads_per_session = 10` was set in the ignored project-local `.codex/config.toml`; the active session still controls the effective cap. C01–C10 were each attempted independently with explicit `model = gpt-6.1-sol` and `reasoning_effort = max`. All ten returned an `UNAVAILABLE` result before analysis. The later retry/coordinator attempts recorded in `docs/cavecrew-dispatch-receipt-20261203.md` did not produce a verifiable GPT-6.1 Sol/max source review; one source-adapter attempt could not inspect the checkout. No qualifying independent review, accepted finding set, or reviewer sign-off is claimed. The dispatch was coordination activity only and did not authorize implementation, validation, provider access, database actions, secrets, signing, trading, deployment, or external Teamwork mutations.

## Parallel workstream map

The ten assignments are detailed in `docs/cavecrew-dispatch-plan-20261203.md`.
They were attempted read-only, but each crew stopped before repository analysis
because the requested account model/effort was unavailable. Their outputs are
not findings. Parallel work is permitted only across disjoint write sets;
reviewers may inspect other slices read-only, but no shared file may have
concurrent writers.

| Work package | Bounded workstream and write ownership | Dependency / boundary |
| --- | --- | --- |
| **WP01 — application ownership and cancellation** | One application owner for `cmd/nerau/main.go`, `cmd/nerau/app.go`, and `cmd/nerau/app_test.go`. Other agents are review-only for these paths. | These paths were already modified/untracked in the checkout at the time of this plan; reconcile current ownership and preserve their contents before any assignment. No production/provider/key construction or live wiring. |
| **WP02 — causal detection and replay** | Divide into three exclusive sub-slices: (A) `internal/model/model.go`; (B) `internal/source/listener.go` and its existing listener tests; (C) `internal/store/store.go` and the proposed `internal/store/detection_test.go`. Each path has one named writer; cross-slice integration is a later owner-reviewed change. | Freeze event identity, commitment/fork/gap, timestamp, dedupe-conflict, and ordering semantics first. Do not claim Redis behavior from a memory fake or replay proof from synthetic randomness. |
| **WP04 — pure V2 coverage record** | One owner for the proposed new `internal/model/simulation_coverage.go` and `internal/model/simulation_coverage_test.go` only. No edits to the generic codec or WP02’s `model.go` in this slice. | Requires the G03 and semantic-route-contract decisions for ordering, empty sets, multiplicity, presence flags, and exact fields. Independent literal and malformed-input evidence precedes consumer integration. |
| **WP11 — observation, paper, causal research** | Partition owners by paths: (A) `internal/source/observation.go` and its tests; (B) `internal/paperjournal/journal_linux.go` and its tests; (C) `internal/walletstudy/study.go` and its CLI/test pairs only for a separately named research gap. Do not let agents edit another partition’s files. | Requires approved profile, G11 access/retention/provisioning decisions and a distinct exact capture/validation grant where applicable. Preserve current refusal behavior; observed facts remain HOLD, never execution authorization. No provider call or credentials under this plan. |

The technical plan’s dependency order and accepted/open states still apply. In particular, the prior nine-command validation allowance is exhausted for its frozen scope: do not replay, retry, rewrap, cache-reuse, or subdivide it. A genuinely distinct validation scope needs its own exact authorization where required. Work-package labels do not authorize implementation or validation.

## Required subagent handback

Every worker returns one compact, durable handback in the owner-designated repository location, containing:

1. **Identity and scope:** work-package/slice ID; named owner and reviewers; requested model target and actual model status (`VERIFIED`, `UNVERIFIED`, or `UNAVAILABLE`); task objective; exact read/write allowlist; explicit exclusions; dependency/approval IDs.
2. **Baseline and delta:** timestamp and checkout/root identity; baseline status manifest and relevant pre-existing dirty/untracked paths; before/after hashes or equivalent immutable identity for changed files; complete added/modified/deleted/renamed path list. State that pre-existing work was preserved and identify any collision or handoff.
3. **Changes and evidence:** concise change summary; contract/invariant impact; exact repository-relative source, test, receipt, and evidence paths with hashes where available; mapping of each claimed result to the relevant acceptance item. Distinguish implemented, tested, bounded-accepted, runtime-unproven, refused, and unknown—do not promote readiness from a plan or partial result.
4. **Commands:** for each command, exact argv, working directory, relevant non-secret environment description, start/end time, exit status, and unedited receipt path/hash. Record test selectors and observed pass/fail/skip counts if run. Use explicit status for every planned command: `RUN`, `NOT RUN`, `SKIPPED`, `BLOCKED`, or `NOT AUTHORIZED`; explain the reason for all but `RUN`. Never represent a skipped or missing receipt as a pass.
5. **Effects and remaining work:** network/provider/DB/credential/live-execution effects (`NONE` unless directly evidenced); resources touched; failures, deviations, unknowns, unresolved owner decisions, rollback/recovery notes, and next bounded slice. Explicitly state that delegation does not grant runtime authority or readiness.

Do not include secrets, raw credentials, private keys, or sensitive environment values in receipts; redact without destroying the original evidence’s chain of custody, and say what was withheld.

## Stop and escalation conditions

Stop the affected slice without broadening scope if: a required contract, owner, target, identity, evidence input, or approval is missing or ambiguous; a path is already owned/dirty and ownership cannot be resolved; the requested model target is unavailable or unverifiable; a safety check fails; a dependency changes; a result requires external access or side effects not expressly authorized; a command would repeat the exhausted validation scope; a secret may be exposed; or a test would require weakening a gate, cap, refusal, or other safety control. Preserve the workspace and report the blocker, exact paths, and missing decision. Do not clean, reset, overwrite, relocate, or silently absorb another worker’s files.

## Review and readiness

Subagent output is untrusted until its source diff and evidence are independently checked. After any separately authorized returned implementation, retain the required whole-tree review by Kenny (integration), Napoleon (engineering), TroyHunt (security), and Buffey (domain/operations). Keep all G-gate and ledger states unchanged unless that review accepts exact evidence. This coordination plan itself closes no gate, changes no runtime behavior, and makes no readiness claim.

## Repository references

- `AGENTS.md` — hard rules, preservation requirements, paused implementation, and approval boundaries.
- `.agents/skills/nerau/SKILL.md` — Solana trading invariants and fail-closed pipeline requirements.
- `ROADMAP.md` — current readiness and G01–G14 status.
- `docs/status-and-changes-20261203.md` — cumulative source, test, documentation, and validation status for December 3.
- `docs/cli-agent-roadmap-handoff-20261129.md` — baseline preservation, exact handback, stop conditions, and four-owner review.
- `docs/technical-completion-plan-20261129.md` — WP01/WP02/WP04/WP11 scope, dependencies, and acceptance limits.
