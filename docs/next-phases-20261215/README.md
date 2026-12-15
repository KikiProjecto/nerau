# Nerau next phases | December 15, 2026

**Start with four decisions.** Define which simulation results count as observations (G03), which finalized cashflows can be proved (G05), whose writes the ledger can accept (G06), and what historical inventory must remain on hold (G02). The first proposed code change covers one record in two files. The first meaningful persistence demonstration needs a second process that recovers the first process's obligations without repeating an order.

These plans supplement the [roadmap](../../ROADMAP.md#ordered-remaining-work). They preserve the [project rules](../../AGENTS.md), [Solana playbook](../../.agents/skills/nerau/SKILL.md), [technical plan](../technical-completion-plan-20261129.md), [security plan](../security-completion-plan-20261129.md), [operations plan](../final-goal-and-operations-20261129.md) and [CLI return contract](../cli-agent-roadmap-handoff-20261129.md#required-result-and-next-review). The work below is **proposed and unrun**. A reference to a prior receipt applies only to its recorded scope. No owner decision, change to an acceptance row, test allowance or operational permission is issued here.

The working scope is Solana spot. The [product boundaries](../final-goal-and-operations-20261129.md#supported-breadth-and-explicit-exclusions) keep perpetuals outside this plan. GMGN remains optional, advice has no execution authority and the active swap allowlist stays empty. The synthetic examples exercise engineering behavior only.

## First review

Use these four questions to turn [WP00](foundation.md#wp00) into an assignable change. Record the selected rule, reviewer, date, affected profile, one passing example, one refusal and any missing evidence for each decision. The examples below identify choices that would change behavior.

| Decision | Question for the owner | What to return |
| --- | --- | --- |
| [G03 simulation](foundation.md#account-roles-for-the-contract-review) | A venue uses the same account twice and a temporary account closes during the transaction. Which states need an observation, and what proves the closure? | A role-by-role request list, order and repetition rules, representation of absence, source responsibilities and size limits. A route with unrepresentable evidence stays unsupported. |
| [G05 accounting](durability.md#money-and-reserve-oracles) | A buy debits 118 units and leaves 11 in a recoverable account. Which evidence establishes the 107 basis? Would a loss just before midnight still block entry two minutes later? | Gross-flow equations, fee and reserve ownership, time attribution and loss-window policy. Preserve existing refusals while the policy is open. |
| [G06 writers](durability.md#eight-writer-paths-to-revalidate) | Does any accepted import arrive as raw JSON, or are all writers constrained to reviewed typed producers? | A choice per ingress, the actual writer and principal inventory and evidence for each exclusion. A normalized row cannot answer the original-byte question. |
| [G02 history](durability.md#historical-population) | An older holding has a total debit but no rent breakdown. What population and independent records could settle its basis? | A bounded inventory with cutoff, units, completeness checks and an exception list with a responsible owner. Keep unresolved holdings visible and held. |

**First implementation candidate.** After the applicable decisions and assignment, [WP04](foundation.md#first-assignment-once-the-contract-is-frozen) adds only the coverage descriptor and its tests. The decision record must distinguish what the parser can establish from what the [WP05 consumer](foundation.md#wp05) must verify. Missing database or historical evidence blocks claims that depend on it. It need not prevent independent design of the coverage record.

## Evidence at the starting line

The comparison uses `main` at `be4582d3589692989b5e17496e05db65007d41fb` **plus** the working tree. At intake it had 24 modified tracked and 15 untracked files. A clean checkout of that commit would omit the new self-test and other work. Use the [161-file source manifest](../evidence/offline-20261214/source.sha256), [packet checksums](../evidence/offline-20261214/SHA256SUMS), [run index](../evidence/offline-20261214/runs.json) and [verification limits](../offline-verification-20261215.md) together.

| Observation | What can be concluded | What would change the conclusion |
| --- | --- | --- |
| User's December 15 03:25:07 transcript matches the [saved self-test](../evidence/offline-20261214/self-test.json) field for field. | The reported synthetic path handled 10 events, produced 3 signals, admitted 1, bought and sold once, held missing tax and paused entry, and ended flat. The fixture yielded 0.1 simulated SOL. | A new binary identity, process-exit receipt and provenance would be needed to elevate the transcript to a separate sealed run. No return estimate follows. |
| December 14 scoped Linux checks recorded 540 ordinary names, 478 matching race names in four packages, scoped vet and two builds. | Bounded local development evidence, including lifecycle, retained evidence checks, operator views and one stalled dependency. | The paper command was built only. Persistent, platform, load and actual observation claims each need distinct evidence. Do not add race names to ordinary totals. |
| The [earlier overlap](../offline-verification-20261215.md#earlier-scope-error) involved 2,885 frozen G01 names. | Excluded from acceptance. G01 retains only its November five-phase packet. All nine authorized commands were consumed. | No reuse of the allowance through a broad pattern, subset, wrapper, cache or another agent. Check future scope against actual effects and name sets before launch. |
| Current model declarations match 16 of 29 named records. The V1 builder still refuses assembled transactions. | The remaining 13 descriptors, trusted graph, activation decision and connected effects remain separate work. | An independently derived literal proves encoding. Accepted provenance and supported runtime behavior require their own evidence. |
| The active pipeline and private journal stages have different write paths. | Existing order storage cannot establish restart safety for current buys and exits. | Recover a real disposable ledger across distinct processes, including an uncertain outcome, with the active assembly and forbidden-effect counts. |

## Phase map

Each link opens an implementation plan. The direct inputs reproduce the [existing dependency graph](../technical-completion-plan-20261129.md#4-dependency-order-and-bounded-implementation-work). The additional evidence conditions below still apply. WP numbers identify engineering packages. G numbers identify independent decisions about evidence.

| Package | Direct inputs | Observable handoff | Main gates |
| --- | --- | --- | --- |
| [WP00 · Baseline](foundation.md#wp00) | Current checkout and original ledgers | Frozen scope, decisions, authority and expected effects | G01–G06 |
| [WP01 · Application lifetime](foundation.md#wp01) | WP00 | Assembly trace, constructor isolation and ownership loss handling | G08 |
| [WP02 · Detection history](foundation.md#wp02) | WP00 | Retained events, gaps and reproducible as-of counts | G09 |
| [WP03 · Decision inputs](foundation.md#wp03) | WP02 | Per-field evidence, refusals and deterministic decisions | G02, G09, G11 |
| [WP04 · V2 records](foundation.md#wp04) | WP00 | Independent literals and strict decoders for the selected records | G03, G04 |
| [WP05 · Semantic verification](foundation.md#wp05) | WP04 | A closed synthetic route and explicit refusals for unsupported inputs | G04, G05 |
| [WP06 · Historical writers](durability.md#wp06) | WP00 | Population reconciliation, actor inventory and provenance decision | G02, G05, G06 |
| [WP07 · Persistence](durability.md#wp07) | WP04, WP06 | Versioned operations, exact cashflows, isolated DB proof | G02, G05–G07, G12 |
| [WP08 · Startup and dispatch](durability.md#wp08) | WP05, WP07 | Recovery barrier and one-use authority at each transition | G02, G04–G08 |
| [WP09 · Pipeline cutover](durability.md#wp09) | WP01, WP03, WP08 | One accounting path, continuous risk monitoring and durable holds | G07, G08 |
| [WP10 · Application proof](durability.md#wp10) | WP09 | Process A/B traces across success, uncertainty and recovery | G07, G08 |
| [WP11 · Observation and paper](operations.md#wp11) | WP02, WP03, WP07 | Separate observation, journal, wallet-study and paper reports | G02, G09, G11 |
| [WP12 · Operations under load](operations.md#wp12) | WP10, WP11 | Predeclared workload, denominators and measured exit service | G10, G13 |
| [WP13 · Packaging and restore](operations.md#wp13) | WP12 | Versioned delivery, qualified platforms and recovery rehearsal | G07, G12, G13 |
| [WP14 · Acceptance](operations.md#wp14) | WP13 | Independent whole-tree dispositions and supported-mode decision | G01–G14 |

**Scheduling.** After WP00, lifecycle, detection, pure record design and historical inventory can proceed independently on disjoint files. WP04 and WP06 converge on storage. WP07 schema design can begin there, while finalized semantics from WP05 are required before accepting accounting. WP08 and WP09 join the trust, ownership and pipeline work. WP10 and WP11 supply different inputs to WP12. Without duration and access evidence there is no defensible calendar completion date.

**Avoid circular dependencies.** Freeze provider field contracts and denial fixtures before requesting actual inputs. WP03 can prove that a field fails closed while G11 is open. Its actual positive path waits for authorized evidence. Define wallet independence and retain an empty eligible cohort until WP11 supplies reviewed data. WP02 can specify the cursor transaction and test literal sequences without creating a database. Actual persistence depends on WP07's schema and target. Freeze measurement objectives early, before WP12 sees results. A missing prerequisite blocks the dependent claim while independent design work can continue.

## Decisions to collect in order

| Gate | Decision and accountable input | Hold if absent |
| --- | --- | --- |
| G01 | Kenny retains the existing bounded join. Napoleon checks any future proposed selector set against the excluded scope. | No repeat validation. Preserve the earlier overlap report. |
| G03 | Kenny and the contract owner choose the [coverage rules](../g03-simulation-coverage-decisions-20261215.md), account roles, limits and source responsibilities. | No coverage golden or parser based on a guess. |
| G05 | Kenny and Buffey freeze gross flows, failure costs, reserve generations, time attribution, supported disposal sizes and tolerances. TroyHunt reviews provenance. | No allocation from wallet net alone. Preserve F1-A. |
| G06 | Kenny and the target owner choose typed-only or raw/import scope and supply admitted writers, exclusions, target and privileges. TroyHunt assesses the actual boundary. | Preserve the [corrected inventory](durability.md#wp06). Do not infer privileges from code. |
| G02 | Data owner supplies a bounded immutable population, cutoff, exclusions and fee, reserve and basis lineage. | F1-B remains open. Ambiguous historical holdings stay visible. |
| G04 | Contract and source owners specify accepted registry custody, deployed program, runtime, interface, route and independent observation evidence. | Empty production allowlist and explicit refusal. |
| G09 | Buffey and data owner specify event identity, revision clocks, completeness, cost scenarios, universe, holdout and use rights. | No performance or point-in-time claim. |
| G11 | Account owner establishes eligibility, no-spend limits and permitted retention. A new exact one-shot grant and separate secure provisioning would follow only if appropriate. | No key lookup, actual capture or retry of an earlier attempt. |
| G07 | Target owner identifies disposable services, versions, roles, checksums, fault boundaries, restarts, restore destination and cleanup. | DB and Redis integration schedules remain unrun. |
| G08 | Kenny accepts the isolated assembly boundary, recovery sources, authorized effects and complete A/B trace plan. | Local memory tests only support their own mode. |
| G10 | Workload owner signs off offered load, capacity mix, deadlines, tail limits, failure budgets and measurement duration before benchmarking. | No retrospective target or production capacity claim. |
| G12 | Platform owner declares Linux targets and disposition of foreign UID, whole Darwin and physical power loss. | Each unproved property stays explicit. |
| G13 | Workflow owner identifies existing automation, desired revision, ownership, triggers and delivery evidence. | Preserve existing monitoring. No duplicate poller. |
| G14 | Kenny joins Buffey's operations, Napoleon's engineering and TroyHunt's trust findings with his integration review of the same complete tree. | No automatic readiness promotion, deployment, signing or funded trial. |

## How to use the acceptance index

[acceptance.json](acceptance.json) is an additive planning index. Its 205 ordered entries cover 23 stages, 29 named records, 78 mandatory cases, 54 local controls and 21 `auth_r2` rows. The parent and joined ledger identities are pinned in `inputs_sha256`. The original owner, complete dependency, evidence and history remain in the parent identified by the [technical plan](../technical-completion-plan-20261129.md#3-gate-ledger-current-disposition-dependency-and-closure). No private artifact tree is copied here.

1. Find the exact `row_key`. Verify its one-based ordinal and full source `row_sha256` against the parent before attaching a future receipt. Hash the **original row**, including nested history, with the canonicalization described in the file. Reconcile both ordered key and complete row digests against the joined ledger.
2. `work_packages` expands the ranges and lists from [Appendix A](../technical-completion-plan-20261129.md#appendix-a--original-205-row-identitystatus-crosswalk). Five historical non-Solana rows remain inactive. An empty package list gives no implementation scope. WP01 and WP02 also have obligations from the technical plan outside the old row routing.
3. Named rows carry domain, source and present struct location or `null` at inspection. Mandatory rows carry exact fixture, expected code, required effect, original dependency IDs and source. Preserve leading zeros. Those IDs belong to the original contract and cannot be reinterpreted as WP or G numbers. Check [Appendix B](../technical-completion-plan-20261129.md#appendix-b--exact-original-whole-profile-oracles-78-cases) alongside them.
4. Distinguish `A` (fixture accepted), `R` (refused) and `U` (unknown). Of the 78 expectations, 16 are A, 38 R, 14 U, 6 R/U, 3 A/R and 1 U/A. The [ten mixed cases](operations.md#ten-cases-with-more-than-one-expected-result) need distinct branches or ordered recovery stages. The U/A case requires both uncertainty and recovery. These counts describe intended behavior only.
5. Keep PJ results and effects separate. OB expectations combine them in one field. An old raw-digest fixture cannot authorize retaining raw V2 observations. Preserve the original bounded status and record later evidence as a new layer.

## Evidence required for each future slice

Use the [CLI procedure](../cli-agent-roadmap-handoff-20261129.md) for the actual handoff. Each proposed test in the detailed plans includes a boundary, stimulus and observable result. Before running one, name its exact source, test files, executable, arguments, expected names, time and resource bounds, environment class, allowed target and effects. The [prior verification catalogue](../technical-completion-plan-20261129.md#6-future-verification-catalogue--not-run--not-authorized-now) is reference material. No broad Go invocation is scheduled by these documents.

| Evidence item | Minimum contents |
| --- | --- |
| Scope | Owner, parent and dirty diff, included and excluded paths, fixture and policy hashes, dependency receipts, approval reference and stop conditions. |
| Expected behavior | Row and branch, independent input and expected output, first boundary that must be reached, allowed state changes, effects that must remain zero, cleanup scope. |
| Actual behavior | Precise invocation, start/end clocks, versions, sanitized target identity, allowed raw output streams and hashes, true child exit, skips, timeouts, exact name multiset and observed state on both sides of the boundary. |
| Recovery | Before/after identities and counts, restart identity, uncertainty retained, joins, remaining resources, cleanup disposition and evidence held for review. |
| Review | Changed paths including untracked sources, limitations and denied checks, original row links, reviewer and date, unresolved decision owner and next action. |

Store permitted evidence under a fresh, owner-assigned repository path. Exclude credentials, raw provider material forbidden by policy and replayable signed payloads. On drift, scope errors, ambiguous commits or unexpected effects, stop the affected work and preserve evidence. Never repair by erasing history, retrying a consumed action or weakening a gate.

The [research register](research.md) separates primary-source facts from engineering proposals and explains which assumptions need target-specific checks.

## Inspection record

The December 15 planning review matched the original and joined ledger digests, all 205 historical row hashes and routes, the 78 expected results and effects, and the 107 named-record and case source locations. It compared the phase map with the technical plan's 21 direct dependencies. The 161 source entries and four files listed in the December 14 checksum packet matched their recorded hashes. These were static checks. No application test, Go command, market observation, database operation or acceptance decision was part of this review.
