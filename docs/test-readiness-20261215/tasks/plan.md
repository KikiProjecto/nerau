# Engineering assignments for test readiness

[Assessment](../README.md) · [Checklist](todo.md) · [Scenarios](../scenarios.md) · [Restart experiment](../recovery.md) · [Evidence register](../research.md)

The [project rules](../../../AGENTS.md), [roadmap](../../../ROADMAP.md), [technical scope](../../technical-completion-plan-20261129.md#4-dependency-order-and-bounded-implementation-work), [security plan](../../security-completion-plan-20261129.md), [operations goal](../../final-goal-and-operations-20261129.md) and [external CLI contract](../../cli-agent-roadmap-handoff-20261129.md) govern these proposed changes. The [existing phase documents](../../next-phases-20261215/README.md) supply the full field lists, accounting rules and case expectations. Use the [checklist](todo.md) to distinguish completed local work from remaining requirements and the [verification index](../../evidence/verification-20261215/README.md) for measured outcomes. Assignments below grant no additional authority.

## Dependencies

The 40 task IDs are stable across this plan and the checklist. WP numbers and G gates retain their original meanings. Each row names the direct engineering inputs. The independent decisions in the last column still apply. Start independent design after the applicable WP00 scope is clear. Require the relevant input receipts before making a dependent claim.

| Package | Direct inputs | Tasks | Required evidence or decision |
| --- | --- | --- | --- |
| [WP00](../../next-phases-20261215/foundation.md#wp00) | Baseline | 00–04 | G01 scope exclusion, G03, G05, G06, G02 decisions |
| [WP01](../../next-phases-20261215/foundation.md#wp01) | WP00 | 09–10 | G08 application boundary and task ownership |
| [WP02](../../next-phases-20261215/foundation.md#wp02) | WP00 | 11–13 | G09 occurrence, correction and gap policy |
| [WP03](../../next-phases-20261215/foundation.md#wp03) | WP02 | 14–15 | G02/G09 historical validity, G11 actual access |
| [WP04](../../next-phases-20261215/foundation.md#wp04) | WP00 | 05–06 | G03 literals and semantics, G04 identities |
| [WP05](../../next-phases-20261215/foundation.md#wp05) | WP04 | 07–08 | G04 source independence and G05 finalized facts |
| [WP06](../../next-phases-20261215/durability.md#wp06) | WP00 | 16–17 | G02 population, G05 basis and G06 writer evidence |
| [WP07](../../next-phases-20261215/durability.md#wp07) | WP04, WP06 | 18–21 | G05–G07, G02 and G12. Accounting needs WP05 semantics. |
| [WP08](../../next-phases-20261215/durability.md#wp08) | WP05, WP07 | 22–23 | G02 and G04–G08, including one-use authority |
| [WP09](../../next-phases-20261215/durability.md#wp09) | WP01, WP03, WP08 | 24–26 | G07/G08 active accounting and continuous risk monitoring |
| [WP10](../../next-phases-20261215/durability.md#wp10) | WP09 | 27 | G07/G08 named services and independently observed processes |
| [WP11](../../next-phases-20261215/operations.md#wp11) | WP02, WP03, WP07 | 28–31 | G02, G09, G11, separate paper journal and cohort |
| [WP12](../../next-phases-20261215/operations.md#wp12) | WP10, WP11 | 32–33 | G10/G13 targets, denominators and operator evidence |
| [WP13](../../next-phases-20261215/operations.md#wp13) | WP12 | 34 | G07/G12/G13 delivery, platform and restore scope |
| [WP14](../../next-phases-20261215/operations.md#wp14) | WP13 | 35–39 | G01–G14, same handback and complete changed tree |

### How to assign a change

- Use repository-relative paths. New files below are proposals. Assign each lettered part separately, typically one implementation file and one focused test, with the corresponding fixture if needed. The owner listed for a group writes its files unless a row explicitly names another owner. Reviewers prepare independent expectations without editing the same files. Sequence overlapping changes to `main.go`, `model.go`, `store.go`, `pipeline.go`, `positions.go` and `bot.go`. Rebind their input hashes after each approved change.
- Begin with an input, an independently calculated expected result, the boundary to reach and effects that must remain zero. Bind the exact historical row and branch from [acceptance.json](../../next-phases-20261215/acceptance.json) when applicable. Scenarios C01–C20 and recovery schedules R00–R16 supplement the original cases.
- Before execution, specify selectors, exact invocation, launch environment, named target, allowed effects, deadline and receipt location in the [future scope record](#scope-record). Preserve pre-change failure evidence where a defect is expected. After each correction compare the observed names and effects, including unexpected skips and early refusals. No broad command, subset, cache, wrapper or renamed test may repeat the spent G01 scope. The general project build and test requirement remains open.
- Keep unreviewed behavior unreachable from live paths. If a receipt disagrees, retain the evidence and withhold cutover. A rollback after persistent effects must preserve pending orders, reservations, exclusive ownership and the ability to read every stored version. Never restore or reset the shared checkout as a test cleanup step.

## WP00 decision packet

Kenny coordinates the packet. Napoleon checks the proposed test boundaries and independent examples. Buffey checks domain consequences. TroyHunt reviews provenance and authority. All outputs here are documents under a new assigned evidence directory. Only Kenny owns future changes to the roadmap and project rules.

| ID | Input and action | Acceptance and refusal |
| --- | --- | --- |
| 00 | Freeze HEAD, dirty diff, ordinary paths, symlinks, untracked additions, source/SQL/module identities, target class, allowed writes and denied operations. | Match both original ledgers and all 205 rows. Record excluded G01 names and effects. Drift or unknown target blocks the affected work. |
| 01 | Kenny and the contract owner resolve [G03](../../g03-simulation-coverage-decisions-20261215.md). Review the [six distinguishing cases](../simulation/README.md#what-the-examples-measure). Specify roles before observation, optionality, absence, transient closure, order, repetitions, limits and who verifies each fact. | Return a decision per variant and a literal success/refusal pair. Omitted required account B stays unknown even when requested A was returned. Unrepresentable closure keeps the profile unsupported. |
| 02 | Kenny and Buffey specify [G05](../../next-phases-20261215/durability.md#money-and-reserve-oracles) gross flows, fee ownership, generation, time attribution, supported quantities, tolerance and loss window. | Use the [seven arithmetic examples](../portfolio/test_accounting.py) for the 118 debit, 107 basis, 11 reserve and both midnight risk views. Missing ownership or an unclassified movement prevents automatic accounting. |
| 03 | Kenny and target owner select the G06 typed or raw/import claim per ingress. TroyHunt checks permitted producers and exclusions. | Identify required D2 payload and D3 parameter evidence separately. A stored JSONB value alone cannot prove original bytes. Record missing target evidence. |
| 04 | Data owner specifies G02 cutoff, complete population, authorized export, inclusion rules, clocks and treatment of legacy lots. | Provide a closed population example and an unresolved holding. Missing basis, rent history or cutoff stays on the exception list. |

### Scope record

For each assignment store one record with the following fields before any new command. A blank command means the assignment is still at design stage. The first proposed WP04 tests are named below. Their exact executable, selectors, output paths and permission must be recorded for the actual environment before running them.

| Section | Required entries |
| --- | --- |
| Identity | Task, subtask, WP, original row keys and hashes, branch of a mixed case, writer, reviewers, source and diff hashes, permitted files, fixture and policy digests. |
| Experiment | Expected sequence, first required boundary, independent result, exact positive and forbidden effects, named failures, expected child exit, dependencies and stop rule. |
| Authority | Approval reference and expiry where required, target and principal class, storage namespace, resource/time ceiling, network policy, expected spend, prohibited inputs and cleanup rights. |
| Validation | Exact argument vector and allowed name multiset, review of overlap by name and effect, tool and binary identities, isolation, cache disposition, clock origin and allowed receipt path. |
| Return | Observed steps and exit, permitted stream digests, skipped or unexpected names, fault proof, before/after state, failed attempts, review disposition and remaining obligations. |

## WP04 and WP05 record branch

Buffey owns the proposed Go paths. Napoleon derives independent literals and fault expectations. Kenny freezes policy, and TroyHunt checks provenance. Every decoder change needs a success case, a one-field mutation and a failure that leaves a prepopulated receiver unchanged. No shared codec rewrite or positive production constructor is in scope.

### 05 · First implementation after 00 and 01

1. In proposed `internal/model/simulation_coverage_test.go`, freeze the [six ordered fields and domain](../../g03-simulation-coverage-decisions-20261215.md#what-the-existing-code-proves) and expected digest derived outside the implementation. `TestSimulationCoverageV2LiteralAndPresence` covers the accepted list shapes, ordered associations and all required flags. Include a control with two valid keys and a different return association.
2. In that same test file, `TestSimulationCoverageV2MalformedUnsupportedAtomic` covers missing, null, false, wrong type, empty, repeated, reordered, invalid key, extra, duplicate, alias, trailing input, wrong version, at-limit and just-over-limit cases under the chosen profile. Distinguish an unavailable observation from a malformed descriptor. Record the expected classification for every fixture before implementation.
3. In proposed `internal/model/simulation_coverage.go`, add only the record, validation, canonical bytes, digest, strict parse and atomic assignment following [SimulationV2](../../../internal/model/simulation.go) and the [generic codec](../../../internal/model/semantic_codec.go). Compare against independent bytes in both directions. Pass the record and its limits to C11. Preserve the parent and current consumer behavior.

### 06 · Remaining descriptors after 05

Use one proposed model file and its `_test.go` per type in the [record sequence](../../next-phases-20261215/foundation.md#remaining-record-sequence). Resolve references in a separate consumer step. Do not mark an original row accepted because a type exists.

| Subtask | One record at a time under `internal/model` | Independent mutation |
| --- | --- | --- |
| 06a | `InterfaceManifestV2`, `RuntimeIdentityV2` | Replace one build identity or reorder decoded feature keys while retaining valid hash syntax. |
| 06b | `ProgramManifestV2`, `RoutePolicyV2` | Exchange two role templates, allow an undeclared child call or change a cap. |
| 06c | `SemanticIntentV2`, `QuoteEvidenceV2`, `ResolutionV2` | Move one raw unit, use another lot generation or add an unsupported account privilege. |
| 06d | `ProgramTraceV2`, `NativeFlowFactsV2` | Change a trace parent, omit a monetary movement or add a priority fee twice. |
| 06e | `FinalizedRequestPolicyV2`, `SemanticApprovalV2`, `FinalizedEvidenceV2` | Replace the message, request floor, source or time policy. Preserve immutable monetary identity. |

### 07–08 · Verify relationships after the required 06 records

| ID | Proposed file in `internal/exec` plus matching test | Result to return |
| --- | --- | --- |
| 07a | `semantic_policy.go` | Resolve accepted registry, runtime, deployment and independent source identities. Refuse a syntactically valid untrusted root. |
| 07b | `semantic_decode.go` | For one synthetic hop compare the whole instruction graph, effective privileges, units and order intent. Keep unsupported versions, lookup resolution and extra movements refused. |
| 08a | `semantic_simulation.go` | C11–C12 bind coverage to the exact message, role list, return context, inner trace and measured units. Reproduce [the bank fallback and index cases](../simulation/README.md#what-the-node-can-return). A stale source, missing role or zero remaining height margin yields no usable permission. |
| 08b | `semantic_outcome.go` | With G05, compare successful and failed finalized outcomes, account deltas, time uncertainty, fees and reserve generation. Require the local outcome slot floor. Tie each applicable P/W/I/S/E case to its prescribed effect. |

## WP01 application lifetime

Buffey owns the application changes. Napoleon checks constructor and shutdown order. Use C01–C04 with fake dependencies. Durable operator effects also need the WP07 storage protocol.

| ID | Files and boundary | Pass and fault evidence |
| --- | --- | --- |
| 09a | `cmd/nerau/main.go`, `startup_test.go` | Extend `startApplication` and `assembleTasks` expectations for recovery failure after partial construction. Record all acquired and released resources and zero early dispatch. |
| 09b | `cmd/nerau/app.go`, `app_test.go` | Keep `runApplication` as the shared runner. Cancel while one child returns and another is inside a call. All users finish before resource close. |
| 09c | `internal/telegram/bot.go`, `lifecycle_test.go` | Preserve final handler registration and join. Separate update receipt and polling acknowledgment from committed operator intent. |
| 10a | `internal/config/config.go`, `config_test.go`, `internal/model/settings_update.go`, `settings_update_test.go` | Freeze the intersection of config, supported storage and execution bounds. Preserve stricter limits. Distinguish inherited settings from explicit zero. |
| 10b | `internal/pipeline/pipeline.go`, `admission.go`, `admission_test.go` | Publish effective settings origin, availability and hold reason. Retain fail-closed read behavior and leave exits active. |
| 10c | `internal/telegram/bot.go`, `render_test.go`, `lifecycle_test.go` | Match `/start`, `/settings`, `/status`, desired state and revision to the same effective view. Reject stale or repeated actions. Demonstrate the dependency on 19a for durable replay. |

## WP02 and WP03 detection branch

Buffey and the data owner define attribution. Buffey implements one boundary at a time. Napoleon reviews replay and timing. TroyHunt checks evidence boundaries. C05–C10 provide the acceptance cases.

Use the [independent detection examples](../detection/README.md) when reviewing the proposed contract. Their clocks, cohort and order are fixture assumptions. Record each decision that differs and the expected change in the corresponding view. The application and persistent writes still need separate evidence.

| ID | Paths and work | Expected handoff |
| --- | --- | --- |
| 11a | `internal/model/model.go` and focused event tests | Freeze occurrence and delivery IDs, source revision, commitment, candidate cutoff and first usable time. Compare two reports of A with the two paths of `joint` in the [timeline](../detection/timeline.json). |
| 11b | `internal/source/listener.go`, `listener_subscription.go` and their tests, `listener_lifecycle_test.go` | Preserve the [tested socket and wallet binding](../../evidence/listener-20261215/README.md). Expose partial readiness and the last contiguous observation, independent of the exchange of acknowledgments. |
| 12a | `internal/source/listener.go`, `listener_evidence_test.go` and a focused history test | Preserve [balance evidence refusals](../../evidence/resolution-20261215/README.md). Reproduce the [three-record sequence](../detection/README.md#receiving-history-and-resolving-it) with null then success and separately a late conflict. Observe both cursor values and retained work at every commit. |
| 12b | `internal/pipeline/pipeline.go`, `pipeline_test.go`, `internal/source/mock.go` and its test | Distinguish empty from uninitialized. Apply a versioned wallet snapshot or explicitly show pending membership. Isolate mock restart identifiers. |
| 13a | `internal/store/store.go`, proposed `detection_test.go` | Design inert duplicate handling and a rebuildable projection. Test [the 700 versus 719 expiry example](../detection/README.md#why-changing-one-bound-fails), correction, outage and retention beyond 600 seconds. Actual service evidence waits for G07. |
| 13b | `internal/engine/engine.go`, `engine_test.go` | Compare `HandleBuy` with the [ten decision views](../detection/trace.txt). Preserve the single-process cooldown. Check distinct eligible wallets, explicit holds and zero analysis calls for unsupported counts. |
| 14a | `internal/source/market.go`, `virality.go`, `http.go` and focused tests including `market_shared_test.go` and `http_test.go` | Preserve [cancellation and cache isolation](../../evidence/market-20261215/README.md). The [December 16 builder receipt](../../evidence/redirects-20261216/README.md) records ordinary and race passes for 45 injected-transport variants and the direct-response control with a nil signing key; the source-client check still needs an observed origin request, exact 302 error and zero destination calls. Then exercise paced throttling under a controlled clock with an independent monitor. |
| 14b | One field per change using the path sequence below | Start with source identity, time, units and explicit presence. For fractions, prove 0.05 normalizes to 5% and 1.01 stays unavailable. Preserve explicit false and zero while omission remains unavailable; test freshness at 30 seconds and one nanosecond beyond; keep signed returns, copied quote provenance and pair age separate from mint age. Carry each unavailable observation through the final admission check. |
| 15a | `internal/engine/engine.go`, `diagnostics.go`, matching tests | Verify all four pillars before score. Exercise each [capability group](../../next-phases-20261215/foundation.md#field-contracts-and-delivery-order), including creator, independent wallet, distribution, timing and catalyst. A missing optional field must not earn points, and advice must not manufacture evidence. Record unsupported capabilities and the diagnostic reason for each unavailable pillar. |
| 15b | `internal/ai/advisor.go`, `xingchi.go`, `xingchi_test.go`, `xingchi_budget_test.go`, then `internal/pipeline/admission.go` and its test | Preserve the [one-request fixture](../research.md#request-boundaries): one tool-free POST, 600-token cap, no secret markers and immediate repeat refusal. The separate [December 23 scope and receipts](../../evidence/advisor-budget-20261223/README.md) record 23 named RUN/PASS pairs and one package PASS in each of ordinary and race modes, plus a successful saved-evidence audit, for exact-deadline, failure, invalid-identity, cancellation and concurrent-caller checks with a private clock seam. Its 2/2 Go invocations are consumed; the results do not establish actual wire retries or provider/global spend limits. After delayed advice or price, revalidate retained evidence, settings epoch and limits; decisions with absent, neutral or malformed advice must retain identical deterministic risk and execution fields. |

For 14b, first agree on a field, its admissible sources, unit, missing state, clock and bounds. Scope the model, validation, mock and fixture together. Next assign the selected adapter in `internal/source` and its test. Then assign the engine gate or score, diagnostics, admission recheck and focused tests. Coordinate these changes as one reviewed delivery. No partial field path qualifies as integrated. Unresolved source coverage stays unavailable.

## WP06 historical evidence

Kenny coordinates the data and target owners. Buffey traces each source writer. TroyHunt reviews which actors can reach it. Use the [history and producer inventory](../../next-phases-20261215/durability.md#wp06) with C13 and C16. An assigned export or target is still required for actual records.

| ID | Input and action | Evidence that completes the step |
| --- | --- | --- |
| 16a | After 02 and 04, pin the authorized population, ledger, opening inventory, cutoff, versions, exclusions and evidence for completeness. Count by wallet, side, state and generation. | Join attempts, signatures, balances, trades, open lots and reserves both ways. Reconcile opening plus movements to closing. Attach unmatched rows, uncertainty and their owners. An empty file alone leaves the population unknown. |
| 16b | Split measured raw flows from display projections. Separately classify reconciled, supported legacy, review-only, unknown and contradictory holdings. Use the [C16 replacement and split examples](../inventory/README.md) as reference cases. | Reproduce two distinct histories giving debit 112 and bases 107 and 112. Keep the ambiguous lot visible with no inferred basis, disposal or profit. Compare every account and movement even when the closing sum agrees. Retain raw integer units across display, intent, builder, fill and ledger; a float display of 9007199254740993 loses one unit, and conversion must reject values at the exclusive 2⁶⁴ limit before casting. |
| 17a | After 03, trace [W1–W8](../portfolio/README.md#eight-writer-sites) to each process, version, dispatch point, schema, session and principal. Include normal entries, emergency flattening, `exitPosition` → `attemptExit`, import and restore. | For every actor, record evidence for permission or exclusion. The [source map](../portfolio/inventory.json) leaves actual dispatch unknown. Missing ACL, ownership, function, trigger or alternate-writer evidence keeps G06 open. |
| 17b | Map D0 original input, D1 typed value, D2 JSON payload, D3 encoded parameter, D4 stored value and D5 readback, including text/binary format and SQL NULL. | Raw origin requires validation before normalization. Typed-only origin requires controlled producers and target-enforced exclusions. Use duplicate-key inputs with equal normalized values to demonstrate what D4 cannot prove. |

## WP07 storage and accounting

Buffey owns the proposed storage changes in `internal/store`. Kenny and the target owner freeze schema compatibility. Napoleon specifies the independent session schedule. Distinguish offline checks from the [26 disposable schedules](../../next-phases-20261215/durability.md#postgresql-schedules-and-faults). No target is assigned here.

| ID | Files and order | Expected proof |
| --- | --- | --- |
| 18a | `store.go` and a focused constructor test. Separate ordinary capability checks from installation. Only the assigned installer can select schema changes. | A read-only startup trace with zero DDL. Missing, changed or unsupported versions stop before workers start. Preserve checksums of migrations 0001 and 0002. |
| 18b | A newly assigned ordinal under `migrations`, its compatibility fixture and `orders_semantics.go`. Require version dispatch and shared reservations and signature ownership across versions. | Mixed versions remain readable under the approved profile. Test an old writer on another mint and a newer unknown record. Neither can bypass the owner or write after refusal. |
| 19a | `settings.go`, `admission.go` and operator ingress. Bind tenant independently, record update identity, desired state, revision and monotonic pause epoch in a coordinated transition. | Apply 14 settings schedules. A retry returns its disposition without a second toggle. A receipt cannot precede a durable decision. A failed response preserves uncertainty. |
| 19b | `admission.go` plus ordering tests. Agree on lock order with ledger ownership, tenant settings and wallet reservations. Capture before analysis and recheck at admission. | Pause first blocks authorization. Authorization first is reported in flight. A pause followed by resume invalidates the old epoch even with equal fields. Demonstrate each wait independently. |
| 20a | `orders_semantics.go` and one outcome fixture. After 08b, 16 and 18, bind approval, preparation, exact finalized evidence, owner, revision, lot and reserve. Commit all accounting effects together. | C13 verifies the affected identity and count. One failed step leaves no partial trade, fee, reserve or position. Proven rollback may permit the same accounting step under fresh ownership. A lost acknowledgment requires readback. |
| 20b | `orders.go`, `store.go` and projection tests. Keep integer lamports and token units authoritative. Reconcile to the [cashflow examples](../../next-phases-20261215/durability.md#money-and-reserve-oracles). | Buy debits 118, basis 107, reserve 11. Sale credits 133, realizes 26 and leaves reserve 11. Its later release realizes zero. Include dust, a landed failure, missing USD, values above 2^53, overflow and loss-window boundaries. Preserve separate timestamped USD conversion observations for buy and sell; the local simulated mock and dry-run paths both refuse sale valuation without the sell observation and remain unverified. Raw conversion must round 0.5 to one at zero decimals, refuse 0.49 when it rounds to zero, and reject the exclusive 2⁶⁴ limit and scaled overflow. |
| 21a | `settings_postgres_test.go` and `admission_postgres_test.go`. Bind 19's 14 settings schedules and the 12 admission schedules to isolated sessions. Capture actual wait, cancellation, commit, hidden reply and rollback separately. | Return a receipt for each of the 26 schedules including session counts and cleanup. No unexplained skip, lost conflict, orphan intent, duplicate reservation or new authority after response loss. |
| 21b | Separate order and admission restart fixtures. Verify transaction loss, owner backend loss, server restart and restoration under separate grants. | Show old and new identities, session release and full postimage. Mark restored gaps unresolved. Stop when any stale writer can still act. |

## WP08 authority and recovery

Buffey owns the integration. Napoleon reviews interruption points. TroyHunt verifies one-use authority and ownership. Use [state and replay rules](../../next-phases-20261215/durability.md#state-and-replay-table) and [R00–R16](../recovery.md#interruption-matrix).

| ID | Files and order | Expected proof |
| --- | --- | --- |
| 22a | `cmd/nerau/main.go` and `internal/store/orders.go`. Validate the disarmed profile and installed version, acquire the dedicated owner session and enumerate recovery pages under one generation. | No publication before terminal enumeration. A repeated cursor, changed scope, disappearing session, corrupt final page or incompatible version blocks clearance. |
| 22b | Proposed `internal/pipeline/recovery.go` and tests. Join claims, preparations, fences, conflicts, inventory, evidence, reservations, realized losses and reserves. | Each obligation has an owner and disposition. Include an unknown sell with no visible token and a position lacking an entry. Preserve read-only review and permitted independent monitoring during a hold. |
| 23a | `internal/exec/admission_stage.go`, then `journal_stage.go` with separate fixtures. Verify one admitted intent, one preparation claim, committed approval and fresh policy before the synthetic signer. | Recovered authorization, existing claim or response loss produces zero new permission. A mutated approval copy cannot change stored bytes. Sales need independent generation-bound authority. |
| 23b | `journal_stage.go` and matching stores. Verify the exact preparation and commit the send fence before the only permitted synthetic send. Bind the outcome floor on both arrival and replay. | A lost fence response or a recovered fence means zero sends by B. Floor 800 rejects slot 799. Missing approval or nonterminal evidence leaves a hold. Only verified, eligible accounting may resume once. |

## WP09 and WP10 application rehearsal

Buffey owns the active pipeline changes in sequence. Napoleon specifies the fixture. Kenny reviews the complete assembly and TroyHunt checks isolation. A local regression can support one behavior before the [persistent cutover](../../next-phases-20261215/durability.md#wp09).

| ID | Files and order | Acceptance boundary |
| --- | --- | --- |
| 24a | Starting with the [current application paths](../portfolio/README.md#application-paths), verify every read and write in `internal/pipeline/{pipeline,admission,accounting,positions,reconcile}.go` and `internal/telegram/bot.go`. Select a single backend for each mode. | Entry, exit, pending, emergency and operator totals originate in that backend. Persistent rehearsal has zero legacy financial writes. Memory simulations remain isolated. |
| 24b | Bind immutable source measurements, raw amounts, original settings, evidence clocks and exact risk limits in admission. Consume 23's outcome in one transaction. | Race two requests for the last unit. At most one succeeds. A confirmed fill whose accounting failed remains visible with no new admission or second liquidation. |
| 25a | `positions.go`, monitor tests and position mutations in `store.go`. Check one affected row, retain the highest usable observed price across a failed write, and surface accounting uncertainty. | C13–C15 cover zero rows, missing marks, a retracement during a store failure, accounting delay and independent paused monitoring. Keep the first exit reason. A failed close must never lead to another sale. |
| 25b | Persist the entry facts, peak, first pending reason, trigger time and missing interval with the position generation. Rebuild them in 22b. | On restart show any gap between observed and committed peaks. Keep the 70-point honeypot response. No estimated sale on a stale price or conversion. |
| 26a | Start with [paired amount tests](../../evidence/boundaries-20261215/README.md#what-passed), the [raw conversion receipt](../../evidence/units-20261215/README.md#what-the-amount-tests-establish) and [C16 inventory cases](../inventory/README.md). In `reconcile.go` and `internal/exec/balance.go`, compare the scoped account set, program, authority, mint, decimals, raw holdings and context with the attributed movements from 16. Check pending claims before any mutation. | Compare zero with absence, all eleven splits in both orders, extra and replacement deposits, partial disposal and an old trigger after reopening. Require zero automatic closes, upward adjustments or sales on unresolved lots. Preserve other monitored exits. At `9007199254740993` raw units, compare exact integers end-to-end rather than the display float. |
| 26b | Use synthetic construction only. Bind order, generation, account and exact raw units at intent, `BuildSell`, executor, verifier and `receiptMatches` using the [six source references](../inventory/scope.json). Compare each stage independently with the locked lot. | Change one field at a time and test agreement on an incorrect builder input. Require no dispatch on a preflight mismatch, no cast at or above 2⁶⁴, and no silent rounding of a raw balance to the display quantity. After a disputed fill retain the claim and hold without ordinary accounting. For the two matches check net 133, realized 26 and reserve 11 on readback. Recheck zero repeat calls after R05 and R06. |
| 27 | Proposed `cmd/nerau/app_integration_test.go` and a separately owned observer. Review the [expected checkpoint sequences](../restart/README.md). Complete R00 first, then each interruption in a fresh namespace. | Return independent process identities, exits, generation, durable images, sender counts, alerts and pending work. Any repeated dispatch, missing holding or unobserved boundary blocks G08. |

## WP11 evaluation

Buffey owns domain interpretation. Data and account owners supply the applicable scope. Napoleon checks independent calculations and TroyHunt checks retention. Keep [observation, study and paper evidence](../../next-phases-20261215/operations.md#wp11) separate.

| ID | Input and action | Required output |
| --- | --- | --- |
| 28 | [All 21 original requirements](../wp11/observation.md#original-observation-rows) now identify the evidence and remaining owner decisions. Reuse the existing V2 policy and collector. Require new authorization for a real observation. | C17 preserves the first failed slot, actual attempts and the unattempted suffix. Separate local refusal, interrupted recovery and the full observed HOLD. No retries or fallback. |
| 29 | Use the [54 PJ and OB controls](../wp11/controls.md), [November comparison](../history/overlap.tsv) and [December evidence](../research.md#paper-process-evidence). Preserve V1 and V2 policy differences and the foreign-UID, Darwin and power-loss limits. | Extend the [partial-capture fixture](../../evidence/offline-boundaries-20261215/README.md) with an exact opening frame, explicit null cash and one collector call. For lost output compare full journal bytes, state, digest and acknowledgment across recovery with zero further collections. Retain the helper's direct gap. Actual V2 recovery requires its own journal and grant. |
| 30 | `internal/walletstudy` and `cmd/nerau/wallet_study.go`. Pin population, eligibility, finalized history, missing partitions, FIFO, fees and flat-to-flat episodes. | The [first screen](../../evidence/wallet-study-20261215/README.md) and [follow-up](../../evidence/study-edges-20261215/README.md) cover rate, sample size, multiple lots, activity, late evidence and a fee correction. Verify the actual population, event attribution, cost lineage and linked-wallet exclusions. Preserve unknowns and keep activation and paper-review eligibility false under v1. |
| 31 | Use the [independent C19 examples](../wp11/replay.md) to specify occurrence, availability, review and correction clocks. Freeze the real cohort, variants, costs, linked participants and untouched holdout before looking at evaluation outcomes. | Compare the future implementation with the expected cutoff history and full-size examples. Report attempts, denominators, measured and assumed costs, sensitivity and incomplete intervals. No inference from the fixed-price sample. |

## WP12 and WP13 workload and delivery

| ID | Owner and work | Evidence to return |
| --- | --- | --- |
| 32 | Kenny and workload owner set target, resources, offer schedule, duration, latency objectives, pending-work and recovery limits. Buffey defines counters in the pipeline and operator views. | Inputs include due checks even if no worker starts. Split attempts, acknowledgments, finalized outcomes and accounting. Bound metric labels and check sensitive data exclusions. |
| 33 | Napoleon and Buffey run only assigned [workload schedules](../../next-phases-20261215/operations.md#wp12). Stall source, settings, accounting and notifier separately. Include bursts of 4,095–4,097, retries, cancellation and owner loss. | Compare offered versus completed, refused, blocked, timed out and unresolved. Include oldest unattended holding, per-stage tails, sample sizes, resource peaks and every missed exit. |
| 34a | Napoleon identifies existing automation, toolchain, dependencies, build inputs, platform, supported base image and disposition of both executables. TroyHunt checks intermediate and final contents. | C20 binds exact artifact and process identities, disarmed startup, UID, signals, storage and target. Keep PJ29, PJ38 and power loss explicitly limited until proven. |
| 34b | Buffey and target owner rehearse drain, exclusive handover, backup, isolated restore and compatible rollback. Kenny reconciles remaining obligations. | Compare recovery point and time with declared objectives. A restored copy preceding a possible send requires independent reconciliation of the missing interval before admission. |

## WP14 independent reviews

After the external CLI handback, request a separate review phase on one frozen changed tree, including inherited and untracked work. Use the [original row index](../../next-phases-20261215/acceptance.json) and [mixed outcomes](../../next-phases-20261215/operations.md#ten-cases-with-more-than-one-expected-result). These assignments record no approvals.

| ID | Reviewer | Independent disposition |
| --- | --- | --- |
| 35 | Kenny | Reconcile user scope, changed files, integration, dependencies and every original row. Trace one completed and one unresolved operation in both directions. |
| 36 | Napoleon | Check exact arithmetic, code, clocks, concurrency, fault schedules, artifacts, selectors, child exits and controls. Identify cases that stopped too early. |
| 37 | TroyHunt | Check trust roots, actual identity and ownership evidence, lifecycle, data minimization and forbidden effects. Distinguish synthetic isolation from deployed permissions. |
| 38 | Buffey | Check source capability, eligibility, wallet attribution, costs, nonfills, exits, operator response and remaining recovery obligations. |
| 39 | Kenny with all four dispositions | Join evidence by mode. Retain dissent, uncertainty, exclusions and named follow-ups. Rebind affected results after any correction. Publish the decision below. |

## Independent local follow-ups — December 23

The [source-grounded follow-up plan](independent-followups-20261223.md) ranks source redirect attribution, exact partial-paper opening bytes and startup cleanup-plus-error cases. Their three test-only files and six finite declarations now exist in the shared checkout. They remain unvalidated: the source-origin attempt has a recorded timeout, and no execution evidence is recorded here for the other five declarations. The current advisor-budget slice and these local edits do not authorize a replay or the blocked gate branches.

## Decision record

Make one dated entry per requested mode. Name its owner and reviewers, included artifacts and hashes, source revision plus dirty delta, fixture or target, principal and wallet state, time window, spend and resource ceilings, permitted effects, forbidden effects, abort conditions and recovery contact. Attach the achieved boundary, expected and actual counts, original row keys, branch-specific receipts, failures, unrun checks and missing inputs. Keep the historical ledger immutable.

Choose the narrowest supported disposition for that mode. Record what passed, what can be attempted under existing authority, what remains held and what falls outside scope. Give each open item a responsible owner and the next distinguishing experiment. A new operating window or target requires its own authority. No build, review or test can enable live signing by implication.

## Task 14a first bounded attempt — December 23

Candidate 1 from the [independent follow-ups](independent-followups-20261223.md) was assigned to the new `internal/source/http_origin_contract_test.go` only. [The frozen experiment](../../evidence/source-origin-20261223/README.md) made one ordinary invocation, which exited 124 at 600 seconds with zero captured named RUN/PASS events; no race or independent auditor invocation followed. Keep the first failure and do not reuse its unused conditional race allowance or silently widen the deadline. The assertions are written/formatted/statically reviewed, but their execution remains unproven. Any later diagnosis or validation needs a separate exact source/tool/cache/resource/time/effect assignment and finite budget, without replaying spent grants. The [additional domain research](../../research-expansion-20261223/REQUEST.md) is documentation-only and cannot supply missing target facts or validation results.
