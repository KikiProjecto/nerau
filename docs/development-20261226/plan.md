# Nerau development dependencies · December 26, 2026

**Plan only.** Keep the [roadmap gate baseline](../../ROADMAP.md#gate-by-gate-closure-map) and all [205 indexed rows](../next-phases-20261215/acceptance.json) unchanged. WP numbers identify work, G numbers identify evidence requirements. Neither a file nor an upstream test pass clears a gate. Follow the [project rules](../../AGENTS.md) and [Solana playbook](../../.agents/skills/nerau/SKILL.md): required unknowns reject before scoring, advice cannot change decisions, buying pauses never disable risk or exits, and signing stays refused.

## Two separate next actions

1. **Independent local work:** the coordinator can scope **one** existing assertion for review without waiting for target facts or pretending to complete a WP. Start with [T1 / task 29](../evidence/paper-partial-capture-20261223/README.md): the Linux test already exists, execution **NOT RUN**. Compare its control (one collection, HOLD 20, three exact frames) with its fault (one collection, FAIL 30, opening frame only, five explicit nulls). Alternative: [task 09a](../test-readiness-20261215/tasks/independent-followups-20261223.md) already has [startup tests](../../cmd/nerau/startup_partial_resource_test.go) for reverse cleanup on constructor failure and worker joins; no execution evidence there. Do not recreate either file or combine budgets. Any execution needs a fresh separate grant.
2. **External handback:** [December 22 intake](../cli-return-20261222/reconciliation.md) records HOLD, not a return. The external CLI owner must supply the actual path/thread, base, full diff including untracked paths, manifest, raw commands/results, side effects and unresolved gate/row dispositions per the [handoff](../cli-agent-roadmap-handoff-20261129.md). Kenny reconciles these against the dirty checkout without replacing it. Only then schedule Kenny (integration), Buffey (domain/operations), Napoleon (engineering) and TroyHunt (security) to review the **same complete changed tree**. Preflight and local reports cannot substitute. Carry findings forward; re-review changed inputs before the final WP14 join.

## WP00 decisions to collect in parallel

These are requests, not adopted rules. Record owner, profile/version, independent positive and refusal examples, evidence and unresolved exceptions. Missing input stops its dependent claim, not unrelated design.

| Gate | Required return | Stop if absent |
| --- | --- | --- |
| G03 | Kenny + contract owner: [SC01–SC13](../development-contracts-20261223/simulation-evidence.md), required roles before response, empty/order/repetition, closure, presence, limits and source responsibilities. | No guessed coverage literals or parser. After handback review, accepted decisions, independent literals and assignment, limit the first WP04 slice to `internal/model/simulation_coverage.go` and `internal/model/simulation_coverage_test.go`. |
| G05 | Kenny + Buffey: finalized gross flows, fees/tips, rent ownership and reserve generation, [lot quantities](../development-contracts-20261223/lot-exit-contract.md), tolerances, failure costs, clocks and loss window. | Preserve F1-A containment; wallet net alone proves neither basis nor attributable quantity. |
| G06 | Kenny + target owner supply actual schema, codec, actors, principals, ACLs and exclusions. Buffey maps [W1–W8](../next-phases-20261215/durability.md#eight-writer-paths-to-revalidate), including W7 `exitPosition`; TroyHunt reviews. | No cutover from source alone. Distinguish controlled typed-only from raw/import claims needing originals; D2 JSON payload ≠ D3 encoded JSONB parameter. |
| G02 | Data owner via Kenny: immutable export identity, cutoff, population completeness and lot/basis/fee/rent lineage. | Keep F1-B exceptions visible and held; no inferred backfill. |

## Engineering sequence

Direct inputs follow the [technical graph](../technical-completion-plan-20261129.md#4-dependency-order-and-bounded-implementation-work) and [task IDs](../test-readiness-20261215/tasks/plan.md#dependencies). After WP00, **WP01, WP02, WP04 and WP06** can prepare independently. Assign one writer per path; serialize shared files and rebind inputs after each review. Use the [December 23 cards](../development-contracts-20261223/implementation-cards.md) as proposed boundaries, not assignments.

| WP · tasks | Direct inputs | Gates | Next observable result |
| --- | --- | --- | --- |
| WP00 · 00–04 | Checkout + original ledgers | G01–G06 | Kenny records baseline, owners, excluded effects, decisions and exact scope. Retain G01 only for its bounded offline packet. |
| WP01 · 09–10 | WP00 | G08 | Trace constructor isolation, cancellation, joins before cleanup and operator authority; coordinate pause epochs with WP07. |
| WP02 · 11–13 | WP00 | G09 | Buffey + data owner distinguish occurrence, delivery and revision. Duplicate changes nothing; gaps remain unknown; future arrivals cannot change past counts. |
| WP03 · 14–15 | WP02 | G02/G09/G11 | Carry one field through model, mock, adapter, gate and recheck. Prove missing/stale refusal independently of provider access; pool age cannot prove mint age. |
| WP04 · 05–06 | WP00 | G03/G04 | Deliver strict atomic records against independent bytes and digests, coverage first. Parsing cannot authenticate observations. |
| WP05 · 07–08 | WP04 | G04/G05 | Source owner + TroyHunt assess registry, program/runtime and ABI trust. Bind exact message, accounts, inner trace, simulation and finalized deltas; no route activation. |
| WP06 · 16–17 | WP00 | G02/G05/G06 | Reconcile history in both directions; map each writer to observed dispatch and privileges or an explicit gap. |
| WP07 · 18–21 | WP04 + WP06 | G02/G05–G07/G12 | Design versioned storage alongside WP05; require its finalized semantics before accepting accounting. Separate installation from startup; prove atomic replay and old-writer exclusion. |
| WP08 · 22–23 | WP05 + WP07 | G02/G04–G08 | Acquire ownership and recover **all** pages before admission. A missing page, lost commit reply or spent fence grants no fresh send. |
| WP09 · 24–26 | WP01 + WP03 + WP08 | G07/G08 | [One backend](../development-contracts-20261223/recovery-cutover.md) for entry, exits, emergency, risk and recovery. No competing legacy writes, repeat sell or invented fill during outage. |
| WP10 · 27 | WP09 | G07/G08 | Prove A persists a synthetic lot, fresh B recovers under new ownership with buys paused and one fake exit. Then isolate [R00–R16](../test-readiness-20261215/recovery.md#interruption-matrix); count sends and accounting independently. |
| WP11 · 28–31 | WP02 + WP03 + WP07 | G02/G09/G11 | In parallel with WP08–10, separate observation HOLD, journal recovery, wallet study and costed replay. Data owner + Buffey predeclare cohort, gaps, costs, nonfills and untouched holdout. |
| WP12 · 32–33 | WP10 + WP11 | G10/G13 | Kenny + workload owner set thresholds **before** measurement. Count offered work, due exits, drops, stalls, alerts and shutdown delays. |
| WP13 · 34 | WP12 | G07/G12/G13 | Platform owner specifies both binary dispositions, restore and rollback; retain foreign-UID, Darwin and power-loss limits. Workflow owner identifies existing revision and triggers; no duplicate observer. |
| WP14 · 35–39 | WP13 + reconciled return | G01–G14 | Kenny joins four independent dispositions, exact source/binary/input/operator/target evidence and each applicable original effect. Preserve dissent, exclusions and next owners. |

## Evidence and stop rules

- **Local:** preserve existing work and receipts. G01's nine commands and [advisor 2/2](../evidence/advisor-budget-20261223/README.md) are spent. [Source-origin](../evidence/source-origin-20261223/README.md) stopped at exit 124 before any test event; cause unknown, race and audit not run. No retry, wrapper, renamed subset, cache replay or transferred attempt. Current-tree build/test obligations remain separate and unevidenced here.
- **Before any new validation:** require an explicit [scope record](../test-readiness-20261215/tasks/plan.md#scope-record) with exact paths, tool/input identities, independent oracles, selectors, commands, isolation, finite resources, effects, reviewer and fresh receipt location. Stop at drift, first failure, timeout, skip, unexpected effect or missing evidence. Preserve actual outputs and holds; return the discrepancy rather than widening scope.
- **Target and runtime:** G07 needs target-owner authorization for disposable DB/Redis identities, roles, schema, faults and cleanup; process death, server restart and restore require distinct evidence. G11 needs account-owner eligibility, free/no-spend quota, retention, separate secure provisioning and a new exact binary/input/attempt grant. No probes or paid fallback. Apply the [security boundaries](../security-completion-plan-20261129.md) and [stage gates](../final-goal-and-operations-20261129.md#9-measurable-stage-gates): operational observation, paper, deployment, signing and funded/live use each require their own explicit authority. This plan grants none.
