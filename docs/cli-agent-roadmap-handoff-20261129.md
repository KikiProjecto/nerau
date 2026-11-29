# External CLI agent handoff — Nerau whole-roadmap progress

**Prepared November 29, 2026.** The user will send this handoff to a separate
CLI agent to accelerate focused work across the entire Nerau roadmap and linked
docs. This is a staged software-work request, not approval to use funds, keys,
providers, production databases, or live execution.

## Read first

Use the repository at `/home/kiki/Developments/nerau`. Read, in order:

1. `/home/kiki/Developments/nerau/AGENTS.md` and
   `/home/kiki/Developments/nerau/.agents/skills/nerau/SKILL.md`.
2. `/home/kiki/Developments/nerau/ROADMAP.md`.
3. `/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md`.
4. `/home/kiki/Developments/nerau/docs/security-completion-plan-20261129.md`.
5. `/home/kiki/Developments/nerau/docs/final-goal-and-operations-20261129.md`.
6. Existing architecture/acceptance sources as needed, especially
   `PROGRESS.md`, `README.md`, `docs/readiness-audit-20261127.md`,
   `docs/journal-integration-20261127.md`,
   `docs/admission-integration-contract-20261128.md`,
   `docs/semantic-route-contract-20261127.md`, and
   `docs/resources.md`.
7. The bounded offline acceptance and G06 evidence referenced by the roadmap.
   Treat them as scope evidence only; do not edit historical receipts or
   reinterpret them as production proof.

Current required in-repo specialist docs. Kenny checked each repository file
against its final reported hash on November 29, 2026:

- `/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md` —
  Napoleon, completed; SHA-256
  `fade73f88617d4fa004bb4cded885ab7bd514ba46d9cef3c2d7d23608dd2e025`.
- `/home/kiki/Developments/nerau/docs/security-completion-plan-20261129.md` —
  TroyHunt, complete; SHA-256
  `b6ebc35c6279e5944adf0a19a8ef88b1627500813e9fad9845d74130c75e58d7`.
- `/home/kiki/Developments/nerau/docs/final-goal-and-operations-20261129.md` —
  Buffey, completed; SHA-256
  `6a48c4b6ec87c67374b5cc10724f06793a852100a8c3949000f37149b04a12c1`.
- `/home/kiki/Developments/nerau/ROADMAP.md` and `/home/kiki/Developments/nerau/AGENTS.md` —
  project-level current-status and scope entry points.

If a specialized doc is missing, stop at that dependency and report it. Do not
silently invent the absent requirements.

## Baseline and repository hygiene

All requested documents and implementation reports must be written under `/home/kiki/Developments/nerau`; use `docs/` for supporting plans and evidence summaries. Repository copies are authoritative. Do not rely on chat attachments or agent-private artifact folders as substitutes. “Ready” must be tied to exact evidence and remaining gate state; do not claim absolute or error-free readiness.

This checkout was already broadly modified and included many untracked files
before this handoff. Before changing anything, capture `git status --short`,
`git diff --stat`, and the file list; retain them as a baseline in your own
work log. Do not run `git clean`, `git reset`, destructive checkout, broad
formatting, or remove/replace untracked files. Do not overwrite or relocate
accepted evidence. Do not assume a dirty file belongs to your task; map owners
and source before editing. Avoid commits unless the user separately requests
one.

## Objective and work style

Advance the complete roadmap in **small, focused, dependency-ordered slices**;
this is not a mandate to implement every open gate in one giant change. Build a
coverage matrix for G01–G14, the current 205-row acceptance ledger and every
required `expected_effect`; identify implemented, tested, offline-accepted,
synthetic-DB-only, runtime-verified, and unknown states separately. Preserve
row IDs/order/owners and existing approvals. Resolve blocking contract decisions
before implementation. Work only on the next owner-approved slices, with one
owner per file and no overlapping concurrent edits.

For each proposed slice, state: goal, exact files, owner, dependencies, invariants,
API/data changes, acceptance tests including missing/malformed/partial/fault
cases, exact commands, evidence location, resource effects, stop condition and
recovery/rollback. Continue while work is in scope; if an external decision or
new approval is required, leave a concise, evidenced blocker rather than
widening scope.

Follow the core invariants: Solana only; fail closed on absent safety evidence;
deterministic hard gates precede scores; AI is advisory and has no gate/size/
stop/exit authority; no fabricated prices, signatures or PnL; verify finalized
transaction and matching balance delta before calling a fill; preserve one
position per token/process ownership, idempotent exits, exposure/daily-loss
limits, stop-loss/take-profit/trailing/max-hold and duplicate guards. Do not
weaken a gate to get a green test.

## Current acceptance boundary

- G01 is accepted only for the bounded five-phase offline packet. Cycle 3's
  ordinary and race outputs contain exactly 2,885 selected RUN/PASS pairs plus
  one package PASS each. The exact cumulative validation allowance (9 commands)
  is exhausted: **do not replay, retry, rewrap, cache-reuse or subdivide that
  same frozen validation**. A later, genuinely separate test scope may require
  a new exact user authorization.
- Full readiness remains **OPEN**. G02–G14 have their roadmap/ledger states;
  G13 means existing automation was retained, not whole-system readiness.
- G03 needs a frozen `SimulationCoverageV2` contract: empty-list and
  multiplicity semantics, request-order requirements, three presence flags,
  declared fields and precise source/file ownership.
- G06 remains open despite a prepared inventory. Preserve Troy's exact findings:
  (1) raw-original capture cannot be a blanket closure veto for a controlled
  typed-only path; (2) include W7's `exitPosition` dispatcher; (3) label D2 JSON
  payload bytes separately from D3 encoded JSONB parameter bytes. Still missing
  are authorized actual target/database/schema identity, admitted actor and
  authenticated DB principal/ACL/ownership boundaries, observed dispatch and
  claim-specific provenance. Keep unknown facts explicitly unknown.
- G07/G08 require exact isolated database/restart/restore and positive persisted
  application-path scopes. No such target/runtime permission is implied here.
- G11 provider eligibility and secure provisioning, G12 platform applicability,
  G09 replay/paper evidence, G10 workload/observability, and G14 final joined
  receipts remain open per `ROADMAP.md` and the 205-row ledger.

## Forbidden without separate explicit approval

Do not use, read, print, copy or request credentials or `.env` values. Do not
sign, submit, buy, sell, send transactions, fund a wallet, run live trading,
restart a production service, mutate a production/database target, run a JSONB
conversion, provision or change a provider/key/account, call a paid API, or
publish external effects. Do not install/enable permissions, disable controls,
change targets, widen network scope, or switch chains. Offline code changes do
not grant any of these permissions. Keep secrets out of logs, tests, reports and
handoff artifacts.

## Required result and next review

Return a compact report with:

- baseline status and exact files changed (including new/deleted files),
- each G01–G14/205-row item advanced, unchanged or blocked, with evidence links,
- exact command, exit status, test coverage and raw receipt for each permitted
  test; clearly say `NOT RUN` when not run,
- preserved/changed contracts, risk notes, open owner decisions and next bounded
  slices,
- explicit statement that the work does not activate live trading or claim
  readiness beyond demonstrated evidence.

After the user says the whole-roadmap CLI work is finished, return the complete
source diff and evidence manifest for the **four-owner whole-project review**:
Kenny (integration), Napoleon (engineering), TroyHunt (security) and Buffey
(domain/operations). The four reviewers then analyze the entire updated Nerau,
reconcile the roadmap and plan the next steps. Do not mark full readiness before
that review and all applicable G14 evidence are complete.
