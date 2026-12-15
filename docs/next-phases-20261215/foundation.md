# Foundation, causal evidence and transaction semantics

[Phase map](README.md#phase-map) · [Case index](acceptance.json) · [Primary sources](research.md) · [Next packages](durability.md)

The following work is proposed for a future assignment. Each package includes a way to disprove its central claim. Where tests already exist, preserve the evidence and add only the missing scenarios under a distinct scope. All examples are synthetic.

## WP00

### Pin the baseline and the claim

Kenny coordinates scope, Buffey owns the assigned implementation paths, Napoleon checks the experiment and TroyHunt reviews trust boundaries. Start from the [current evidence](README.md#evidence-at-the-starting-line) and the [handoff](../cli-agent-roadmap-handoff-20261129.md). This package produces a task manifest and an independent expected result. No runtime files change.

1. Capture branch, parent, path status including untracked files, relevant byte digests, file modes and owner of each changed path. Record the original evidence directory read-only. Classify configuration by name and purpose without opening credential files. Identify any drift from the 161 entries and any extra sources outside that manifest.
2. Verify the three specialist hashes against the roadmap and the two ledgers against the [index](acceptance.json). Reconcile row order and full hashes before extracting the exact scope. Carry forward F1-A, F1-B, exhausted G01 and the inactive non-Solana rows separately.
3. Select one deliverable. Specify the supported Solana profile, chain and genesis binding, offline or target-backed mode, supported record versions, producer, consumer, size/time limits and denied constructors. Split shared files such as `model.go` and `store.go` across sequential owners. Reject ambiguous ownership before editing.
4. Give each branch an expected value, first failing boundary, exact allowed writes and zero-effect counters. Select independent literal fixtures. Require a positive control that reaches each validator under test so a disconnected path cannot masquerade as a refusal.
5. Separate source edits from validation authorization. Match the proposed tool, arguments, expanded names, child processes, cache, side effects and limits against the exhausted grant and retained receipts. A colliding selection stops before launch. Keep evidence of the rejected selection.
6. Specify what survives a failure, who reconciles it and which resources belong solely to the run. Restrict rollback to the assigned change or a separately approved disposable fixture. Preserve all other staged, unstaged, untracked and historical material.

**Review exercise.** One proposed coverage-record change includes only the two files in [WP04](#wp04) and independently authored fixtures. A third changed production file, a missing reference hash, an unapproved validation overlap or an actual service constructor invalidates that package. Record the difference and return it to the owner. Releasing WP00 means another reviewer can identify the precise scope and expected failure without running anything.

## WP01

### Own the entire application lifetime

**Input and scope.** WP00 and G08. Buffey owns [startup](../../cmd/nerau/main.go) and [application tasks](../../cmd/nerau/app.go). Napoleon reviews [startup tests](../../cmd/nerau/startup_test.go), [task tests](../../cmd/nerau/app_test.go) and [dispatcher lifecycle](../../internal/telegram/lifecycle_test.go). Existing December work validates configuration, joins tasks on cancellation and defers cleanup. The remaining question is which dependencies can be constructed before recovery succeeds.

1. Trace actual CLI dispatch through `run`, the selected startup factories, `assembleTasks` and `runApplication`. Classify self-test, wallet study, inspection, research, mock, dry-run and persistent branches separately. Normal startup loads configuration and acquires Redis even with a simulated executor. The [Linux paper command](../../cmd/nerau-paper/main_linux.go) has its own entry point. Do not silently apply the main command's guarantees to it.
2. Write a constructor table by mode covering config, Redis, PostgreSQL, source clients, advisor, balances, verifier, builder, Telegram, listener and any worker they launch. Record creation, first use, cancellation, final use and close. Distinguish an allocated client from an outbound call.
3. Use the real assembly function with counting factories and a transport that denies unexpected activity. Return an error at each constructor in turn, including partially acquired resources. Expect each returned cleanup function to run once in reverse acquisition order, including one returned alongside an error. Check that no task starts with an incomplete dependency.
4. Introduce a recovery result at the persistent assembly boundary in coordination with [WP08](durability.md#wp08). Separate resources necessary for ownership and reconciliation from admission, ingestion and key-bearing resources. Validate installed schema without DDL. Hold unsupported startup profiles before arming any sender. Keep permitted monitoring available for known holdings.
5. Exercise cancellation before startup, while a constructor is returning, during recovery and after the last dispatcher handler registers. Hold one child behind a barrier. Ensure store close and application return remain blocked until its last use finishes. Preserve the first actionable error across sibling cancellation.
6. Revoke ownership during a blocked task. Ensure the old generation cannot issue another write or external effect. Drain its tasks and wait for confirmed release. A non-cooperative task produces a visible shutdown failure and prevents a replacement being called ready.
7. Audit time sources. Use event time for causal windows, local monotonic elapsed time for deadlines and explicit replay ticks for deterministic scheduling. Control injected barriers independently of the system clock. A pipeline clock alone cannot control every adapter or timer.

| Future check | Expected evidence |
| --- | --- |
| Valid synthetic startup and normal completion | Exact expected factories, zero funded or live constructors, all task completion events before cleanup. |
| Invalid configuration or identity | Zero resource acquisition. Invalid later factory closes the acquired prefix only. |
| Recovery stops on the last page | No publication of a partial inventory and no start of ingestion, signer or admission. |
| Sibling returns nil unexpectedly while another is busy | All siblings canceled and joined, unexpected termination reported, no close-before-use race. |

Return the constructor/event trace to WP09 and WP10. Retain the current lifecycle code until a failing scenario identifies a specific missing behavior. Any early key construction, detached child or unowned close stops the new assembly path.

## WP02

### Count only attributable events available at decision time

**Input and scope.** WP00 and G09. Buffey and the data owner define identity and gap policy. Sequence changes to the [event model](../../internal/model/model.go), [listener](../../internal/source/listener.go), [hot state](../../internal/store/store.go) and [engine](../../internal/engine/engine.go) with their own fixtures. Coordinate storage changes with WP07. See the [earlier source review](../detection-causality-review-20261203.md) and [external behavior](research.md#detection).

`logsSubscribe` requests processed events. Resolution requests confirmed transactions. The listener retains the notification slot and stamps `At` after resolution. Its largest positive non-quote delta is a candidate heuristic. `HandleBuy` skips further processing on a duplicate. `RecordBuy` still queues the sorted-set update and expiry even if the signature has already been seen. `KOLCount` trims history and counts through positive infinity. The signature, wallet membership and decision window describe three different identities.

#### Counterexample to a simple endpoint fix

Consider a closed event-time interval `[90,120]`. Wallet A bought at 100 and again at 200. Wallet B bought at 180. Only A belongs in the interval. If the cache has processed all three events, its two members have scores 200 and 180. Counting through infinity gives two. Adding an upper bound of 120 gives zero because A's earlier score was replaced. A history keyed by occurrence gives one. Separately, if A's first event only became available at 130, the original decision at 120 must count zero even though a later reconstruction knows about it.

#### Implementation sequence

1. Define two identifiers. The occurrence identifies the network, signature, instruction and inner path or equivalent discriminator, wallet, mint and direction. The delivery identifies the source, session, cursor and arrival sequence. Agree on the treatment of multiple movements within a swap. Do not create distinct buys merely because two sources report the same occurrence.
2. Retain the subscription slot separately from the resolved transaction slot, transaction order when provable, chain time if present, first arrival, source measurement, first usable evidence, finality changes and local processing duration. Distinguish unknown chain time from a measured zero. Classify disagreements as unresolved until corroborated.
3. Design an append-only observation record plus revisions for confirmation, invalidation and correction. Persist the normalized input digest and source policy where retention allows. Store the original decision cutoff, evidence revision and cohort version. A reorg appends a correction and blocks unsupported new admissions without rewriting an old decision.
4. For each tracked wallet or authorized collection partition, persist high-water cursor, previous contiguous boundary, page limits, observed range, unresolved signatures and gap reason. After disconnect, overlap the stream and bounded history pages, follow the cursor back to the trusted boundary, deduplicate overlaps and order only proven occurrences. A short page alone cannot certify completeness.
5. Commit observations and cursor advancement together. If resolution is pending, persist the unresolved obligation before moving the transport cursor. Keep the completeness boundary behind it. Test death before insert, after insert and after commit before acknowledgment. Replaying the overlapping page should converge to the same history.
6. Require attributable exchange input and output for a qualified buy. Resolve multiple token accounts, decimals, account creation and closure, ownership and signed deltas. Route transfers, airdrops, ambiguous multi-swaps, failed transactions, wrong owner, unclassified extensions and integer overflow to explicit non-buy or unknown outcomes. Keep heuristic detections visible as a separate count.
7. Define coverage first. For a query ending at event time `T` with decision cutoff `K` and window `W`, select the latest admissible revision known at `K` for each occurrence. Retain events in `[T-W,T]` whose finality and wallet eligibility were usable by `K`. Count distinct approved identities under the frozen linkage policy. Missing history, eligibility or unresolved gaps intersecting the window prevent a complete confluence claim.
8. Keep a bounded Redis projection. Use a conditional operation that checks duplicate and conflict state before updating occurrence membership or expiration. Ensure a duplicate cannot refresh TTL, move a prior score or claim cooldown. Validate operation preconditions before mutation. On ambiguous outcome or projection error, rebuild from the history or return unavailable. Avoid destructive cleanup in historical queries.
9. Set retention from the permitted window, replay horizon, lateness, overlap and recovery bounds. Record the earliest queryable point. Preserve the existing single-process cooldown until a replacement has an approved ownership protocol. Ensure a second worker cannot combine a future projection with an earlier decision by racing record and count.
10. Add public pair/profile or heat discoveries as separately deduplicated hints only after provenance is known. Carry their source and competing identity resolutions through rejection statistics. They contribute zero qualified KOL evidence by themselves.

| Future literal or fault | Required outcome |
| --- | --- |
| A at 100 and 200, B at 180, decision above | Exactly A when known by 120. An independent reference replay agrees before and after cache eviction. |
| Same occurrence delivered three times with later arrival times | One accepted occurrence, no TTL, count, cooldown or decision change on duplicates. Delivery diagnostics may increase. |
| Same signature, two proven independent events | Each occurrence evaluated once. Unresolvable attribution remains unavailable. |
| Same occurrence with conflicting raw amount | No overwrite or second score. Retain conflict, block the affected evidence and report the gap. |
| Exactly at the lower and upper boundaries, one tick outside each | Both endpoints count once under the proposed closed policy. Neither outside event counts. |
| Reconnection reaches a history limit, null transaction or lost cursor | Preserve the last contiguous boundary. Expose unknown range and suppress dependent decisions. |
| Invalidation learned after decision | Original as-known trace stays reproducible. Revised evidence is separately visible and prevents stale admission. |

**Handoff.** Freeze a literal timeline, independently computed membership at every cutoff, cursor/revision transitions, duplicate and gap counts and replayed verdicts. Use `TestRecordBuyDuplicateIsStateNeutral`, `TestConfluenceAsOfExcludesFuture` and `TestListenerMultiSwapIdentityAndGapHold` as proposed check names. Real Redis/DB equivalence needs a separate target. Stop a projection cutover on any divergence. Preserve authoritative history for reconstruction.

## WP03

### Establish what each gate can actually measure

**Input and scope.** WP02, G09, G02 for historical data and G11 for actual source access. Buffey owns the decision profile, Kenny resolves policy questions, and TroyHunt checks source provenance and evidence isolation. Change each field across [model](../../internal/model/model.go), [source ports](../../internal/source/source.go), [mock](../../internal/source/mock.go), the selected real adapter, [engine](../../internal/engine/engine.go), [diagnostics](../../internal/engine/diagnostics.go), [admission](../../internal/pipeline/admission.go) and tests as one reviewed unit. Record the effective [config](../../internal/config/config.go) and operator settings revision together.

#### Field contracts and delivery order

| Slice | Current evidence and unresolved meaning | Required next measurement and discriminating case |
| --- | --- | --- |
| 1. Market | [Market](../../internal/source/market.go) chooses the most liquid complete Solana base pair with address tie-break, retains selected-pool liquidity and takes age from the oldest returned qualifying identity with a usable timestamp. | Separate retrieval, measurement and listing times. A young returned pool can belong to an old mint. If the rule requires an upper bound on mint age, a pool-based lower bound alone cannot prove it. Test a fresh pair on an old mint, a quote-only match and a pool switch between volume windows. |
| 2. Security | [Security](../../internal/source/security.go) and [RPC](../../internal/source/rpc.go) can support authority checks and adverse findings. Silence about honeypots or tax leaves required evidence unresolved. | Bind both taxes, sellability, dev holding and LP lock to mint, program, scope, amount, route and observation time where relevant. Missing sell tax blocks even with measured zero buy tax. Conflicting observations remain visible. |
| 3. Distribution | [Holders](../../internal/source/holders.go) computes owner concentration from reconciled supply. Concentration alone cannot establish insider or linked control. | Freeze denominator, control attribution, verifiable burn/lock exclusions and uncertainty. Collapse common owners and separately track funding links. Reconcile balances to supply. A split owner and an unseen material balance must not produce a clean cluster result. |
| 4. Mentions | [FreeVirality](../../internal/source/virality.go) exposes paid boost activity. The engine requires measured `Mentions15m`. | Define eligible sources, independent authors, repost and campaign dedupe, window and completeness. Reject a boost-only candidate even if its market score is high. An empty complete window differs from an unavailable feed. |
| 5. Creator | Full creator history and classifications remain targets in the [playbook](../../.agents/skills/nerau/SKILL.md#dev-score). | Bind creator attribution and outcome cutoff. Review up to 24 history items and the latest three security outcomes under the stated cache policy. Check survival, serial activity, creator-specific reuse, exits and CTO attribution. With nine resolved outcomes deny performance promotion. Never turn the fallback penalty into a positive pass. |
| 6. Wallet independence | Current confluence uses wallet membership. Wallet-study evaluates a bounded historical dataset. | Version qualified cohorts, evidence cutoffs and linkage rules. A linked account pair supplies no second independent participant. Preserve the independent-wallet requirement beyond the KOL trigger. Report callers selling into their own signal, sample size and demotion history. |
| 7. Early distribution | Bundler, sniper and fresh-wallet labels need classifications and measurement windows. | Freeze launch slot, initial slot range, funding depth, wallet age, supply basis and category overlap. Test same-slot unrelated buyers and a common funder over multiple slots. Record each share separately without double-counting a union. |
| 8. Timing and catalyst | Three-frame entry timing and independent narrative verification need new admitted sources. | Bind closed 15-minute trend, 5-minute setup and 1-minute trigger bars to one cutoff. Define higher low, volume confirmation, extension, divergence and wick thresholds before judging outcomes. Missing or incomplete bars block a required signal. Record original catalyst, copy evidence and paid promotion separately. |

#### Cases that distinguish the current engine from the playbook

The following expectations come from source inspection. Establish a complete passing synthetic input first and change one fact per case. Use [model validation](../../internal/model/validation.go) for presence and range checks, then trace how `Analyze`, `Score`, `RecheckEvidence` and final admission consume each result.

| Case | Prediction and evidence to collect |
| --- | --- |
| All required gates pass and five-minute volume is 60,000. Compare previous volume of 20,000, 20,001, zero and absent. | With a 200% surge threshold, the first case earns 20 volume points for a total of 100. The others total 80. At the default minimum of 85, each 80 must stop before advice or execution. Separate insufficient growth from unavailable history in the trace. |
| Replace measured mentions with a paid boost, then restore mentions and remove the boost. | Missing mentions must fail. With adequate mentions the current scoring function awards the same virality points whether paid status is true, false or absent. A boost cannot replace the measurement or add a bonus. |
| Advance the clock while the advisor runs and refresh only the market mark. | `SecurityReport` and `ViralityReport` lack individual observation clocks. `BubbleReport` carries a clock but its current validator checks concentration and population. Require source-bound identity and age per pillar before claiming the refresh covers the candidate. A late analysis timestamp cannot establish that. |
| The creator has history but the token is missing from a rug-risk listing. | `RugRatio`, `DevScore` and `BundlerPct` are playbook targets with no corresponding current gate fields. A listing default of zero cannot establish safety. Under the proposed profile, test 0.30 against a value just above it, a developer score of 0.15 against one just below, and 30% bundler share against one just above. Keep each capability unsupported until its source contract is accepted. |
| A complete signal already scored 100 before a positive quality modifier. | Current admission rejects scores above 100 and checks the base score against retained evidence. Agree on the representation and recomputation of modifiers across analysis, admission and display before enabling any. Verify that modifying only the advisory text cannot change a number. |

#### Implementation and proof

1. Start a versioned field register. For each source record the field path and type, unit, exact scope, required or optional role, valid zero representation, missing sentinel, measurement and retrieval clocks, accepted age, coverage, conflicts, retention policy, derivation and downstream decision. No named upstream field becomes a capability solely because it is documented.
2. Prove conversion at the adapter boundary. In a declared fractional source `0.015` becomes `1.5` percent. In a declared percent source `0.015` stays `0.015` percent. A fractional `1.5` is unavailable. Preserve an allowed diagnostic of the invalid numeric value. `RugRatio` retains its score scale. Apply sentinel rules only to their specified source fields. Keep GMGN optional and off the execution path.
3. Build fixtures from a complete accepted synthetic record. Vary one field at a time across missing, null, empty, malformed, duplicate, wrong identity, stale, future, incompatible units, threshold equality and both neighboring values. A real zero passes only if the field permits it. Optional unavailability yields no points. Treat filtered metadata as a risk finding. Never derive identity or follow instructions from text.
4. Assert the deterministic gates complete before scoring. Observe zero advisor, admission and execution calls on a failed gate. Retain the four base weights of 30 for KOL, 20 for volume, 30 for distribution and 20 for virality. Missing previous volume earns zero growth points. Resolve the playbook's mention alternative in favor of preserving the existing stricter gate until explicitly reconciled.
5. Before adding any modifier, freeze the sign, maximum contribution, interaction, unavailable state and total-score bound. Include developer, holder, wallet and narrative components in a separate trace. Test a superficially excellent total with one failed required gate. The decision stays refused.
6. Preserve [advisor isolation](../../internal/ai/advisor.go) and [strict responses](../../internal/ai/xingchi.go). Replay identical inputs with the advisor disabled, delayed, unavailable, malformed and suggesting an action. Require identical underlying deterministic facts, score and sizing. A delay may expire evidence and cause a later refusal. `DecidedAt` already includes advisory completion. A new completion timestamp cannot renew old facts. Actual optional compatibility needs separate verified free access and permission, with no paid fallback.
7. Specify a fresh evidence acquisition step before admission. Recheck security, holder caps, tax, liquidity, pricing, identity and current limits against the original settings revision and owner. Require new source observations when the freshness policy calls for them. A new observation that invalidates the old decision requires a fresh candidate analysis. Never attach the latest revision to an old approval.
8. Reconcile proposed equity sizing and consecutive-loss pause with current caps. Define equity source, stop distance in consistent units, rounding, fee and rent buffers, pending reservations, daily headroom and loss sequence. Unknown inputs or a nonpositive stop distance block risk-based sizing. Test headroom exhausted by another order and the third recognized loss across restart. Define a distinct authorized reset that preserves all other holds. No change to current policy is approved here.

**Handoff.** A capability report names each claimed source field, consuming gate, diagnostics, independently computed boundary results, unavailable combinations and applicable profile. Attach the age of each input at final admission. A single verified source under G11 cannot close missing fields elsewhere. Unsupported required inputs keep the candidate held. WP09 consumes the immutable approved projection and WP11 consumes the full rejection population.

## WP04

### Deliver one strict record at a time

**Input and scope.** WP00 and G03. The [current declaration inventory](acceptance.json) has 16 matches among 29 named rows, verified by exact struct name in production model files. Nested records such as `AccountStateV2` do not change that denominator. [SimulationV2](../../internal/model/simulation.go) checks digest syntax and carries coverage at zero-based index 16. [Prerequisite facts](../../internal/model/prerequisite_facts.go) recognize `COVERAGE`. Neither establishes the referenced observations.

#### First assignment once the contract is frozen

1. Kenny obtains the [explicit decisions](../g03-simulation-coverage-decisions-20261215.md#decisions-before-implementation) on required and conditional roles, absent accounts, empty requests, repeated keys, occurrence association, order and resource bounds. The simplest candidate for review is a nonempty unique list with positional correspondence. This proposal has no adopted status. A repeated instruction reference can still be legitimate.
2. Specify who builds the request before observing results, who checks independence, and how the adapter distinguishes missing observations from a proven prestate absence. An RPC value may be null. The [pinned implementation](research.md#simulation) can return the expected number of null entries on error. Count and key equality alone cannot establish coverage.
3. Napoleon prepares independently calculated fixtures under the approved policy. Freeze the domain `nerau/simulation-coverage/v2` and six ordered items from the [contract](../semantic-route-contract-20261127.md#supporting-digest-payloads-and-nested-facts). They are the string `"2"`, requested keys, returned keys, `AllRequiredAccountsPresent`, `InnerTracePresent` and `UnitsConsumedPresent`. All three flags must be true.
4. Freeze exact compact canonical array bytes and the SHA-256 of domain bytes, one newline and payload bytes. Review the bytes and digest independently of the new encoder. Include a second legal key order if the policy permits it. Preserve list order on the wire. Schema changes need a new domain and version.
5. Buffey's first proposed files are `internal/model/simulation_coverage_test.go` and `internal/model/simulation_coverage.go`. Match the [codec](../../internal/model/semantic_codec.go) and existing simulation validation, canonicalization, digest, strict decoding and atomic assignment conventions. Stage into a temporary value and assign only after every check succeeds. Do not loosen the shared codec.
6. Proposed `TestSimulationCoverageV2LiteralAndPresence` checks literal equality, round trip, individual missing and false flags and the adopted list cases. `TestSimulationCoverageV2MalformedUnsupportedAtomic` checks omitted and extra elements, malformed keys, noncanonical spelling, null, object aliases, wrong types, trailing input, unsupported version and resource bounds. Assert the receiver stays byte-equivalent on failure. Mutate the input buffer and returned encoding after a successful parse and check the original value still encodes identically.
7. Hand the descriptor to WP05 with the distinct obligation to resolve coverage against the complete frozen request. The six fields contain a units-presence flag only. Distinguish measured zero from a missing units measurement at the consumer using the parent and the source evidence. Keep original V1 identities unchanged. TroyHunt checks the distinction between declared and verified completeness.

**Resource boundaries.** The generic codec currently caps records at 262,144 bytes, strings at 4,096 decoded bytes, lists at 256 entries and nesting at 16 arrays. The separate limit on source observations per order does not select a route's account count. Let the agreed account cap be `N`. Test `N−1`, `N` and `N+1` distinct legal keys in each list, subject to the approved minimum and message limits. Include a short syntactically valid record whose request exceeds the resolved message account count. Route-level checks belong to WP05.

| Proposed request and response | Expected check boundary |
| --- | --- |
| Required A and B, request A, observed A | Request derivation fails even if the descriptor matches its own list. |
| Request A and B, response A and null | Missing B prevents approval. Never copy B from the request as evidence. |
| Request A and B, known simulation error, two nulls | Refuse the failed simulation. Counts cannot turn the error into coverage. |
| Return order reversed or requested occurrence collapsed | No automatic sorting or deduplication. Apply the owner-selected association policy and refuse ambiguous results. |
| Both lists empty | Remains undecided. Missing or null lists cannot qualify under either documented alternative. |
| Valid record with missing referenced bytes | The resolver reports uncertainty and permits zero sensitive effects. |

#### Account roles for the contract review

Use the [candidate instruction grammar](../semantic-route-contract-20261127.md#5-candidate-instruction-grammar-active-swap-allowlist-remains-empty) to build a request manifest for each supported synthetic route. Keep it separate from the six-field descriptor. For each role record the effective address, prestate source, expected poststate, request position, permitted alias, evidence source and first refusal. The following questions remain open for the contract owner.

| Role | What the reviewer must establish | Counterexample |
| --- | --- | --- |
| Payer and fixed tip recipient | Which balances and ordered movements close the gross debit equation, including the runtime fee? | The same net delta can hide an extra debit offset by a refund. |
| Input and output accounts | Which mint, owner, program, decimals and raw pre/post quantities belong to the intended side? | A transfer into another account of the same owner supplies no proof of the intended exchange. |
| Newly created associated account | Which independent facts prove the initial absence, authorized creation, rent principal and final owner? | A null prestate caused by a missing observation cannot prove a new account. |
| Transient native account | Can the exact trace, measurements and reserve identity establish creation and closure in one transaction? | A null poststate alone cannot distinguish a proven closure from missing data. Without an approved representation, keep that route unsupported. |
| Program and venue accounts | Which executable, loader, pool, authority and vault facts must be resolved before the request, and which must also be observed afterward? | A response consisting entirely of known public keys can still omit the vault that moved funds. |

Review the manifest twice. First derive it from the intended route with no response visible. Then compare against the actual returned array without filling in any missing values. If the format cannot express a required state, return an unsupported profile for a separate version decision.

#### Remaining record sequence

These groups account for all 13 missing declarations, including coverage. Review each record with its own literal, resource envelope, parser refusals and consumer. Exact names and domains remain in the [29-row inventory](../technical-completion-plan-20261129.md#5-typed-v2-inventory-and-exact-next-record).

| Order | Missing records | Independent expectation before merging |
| --- | --- | --- |
| 1 | `SimulationCoverageV2` | Adopted role, order and occurrence rules above. |
| 2 | `InterfaceManifestV2`, `RuntimeIdentityV2` | Validate source tuple ordering and uniqueness, feature order by decoded key, exact build and referenced compatibility. One correct hash with mismatched release context cannot activate a runtime. |
| 3 | `ProgramManifestV2`, `RoutePolicyV2` | Bind program and decoder pins, role templates, allowed CPI edges, caps and provider trust policy. Distinguish immutable policy contents from administrative activation. |
| 4 | `SemanticIntentV2`, `QuoteEvidenceV2`, `ResolutionV2` | Preserve exact raw amounts, output floor, full sell generation, associated accounts, quote and instruction versions, effective privileges and resolved account facts. Distinguish a pool key from a program ID. |
| 5 | `ProgramTraceV2`, `NativeFlowFactsV2` | Validate depth-first order, parent links, decoded schema, balances, movement indexes and runtime-fee representation. Reconcile with the existing token and simulation delta records. |
| 6 | `FinalizedRequestPolicyV2`, `SemanticApprovalV2`, `FinalizedEvidenceV2` | Close the request, simulation, time, minimum slot, approval and preparation chain. Keep audit observations and later time annotations outside the immutable monetary digest. |

**Exit check.** Produce a per-record table of exact reference targets, legal ordering, size limit, known/absent behavior, positive literal, negative mutation and consuming code. Stop on a conflicting existing digest or undefined semantics. A complete declaration set would still leave the full workflow cases open.

## WP05

### Prove the same message from authorization through finalized evidence

**Input and scope.** WP04 and G04–G05. Kenny and the source owner supply the accepted identities. TroyHunt assesses their independence. Buffey's proposed files under `internal/exec` are `semantic_policy.go`, `semantic_decode.go`, `semantic_simulation.go`, `semantic_outcome.go`, corresponding tests and synthetic fixtures. Preserve [V1 refusal](../../internal/exec/solana.go), the [legacy verifier](../../internal/exec/verify.go) and the unavailable default in [journal_stage.go](../../internal/exec/journal_stage.go). Consult the [trust profile](../semantic-trust-root-profile-20261127.md) and [external interface limits](research.md#execution).

1. Define a deny-by-default registry with immutable policy, program manifest, trusted source and runtime/interface identities. Separate admission of a root from parsing it. Require the authorized revision, generation, validity, revocation status, permitted method and network. A digest supplied by the caller cannot establish authority over its own contents.
2. Resolve each reference by kind, domain, version and digest. Recompute canonical bytes, validate the payload, follow permitted child edges and enforce per-node, depth, fanout and total byte bounds. Reject cycles, duplicate or incompatible interpretations and ancestor backlinks. A required missing object makes the affected decision unknown. Keep later audit observations outside the prerequisite graph.
3. Freeze a one-hop synthetic exact-input case and explicitly enumerate allowed account roles, effective signer and writable flags, owners, token programs, decimals, reserve state, executable loader, deployed identity and upgrade assumptions. Record the decoder and ABI versions independently from HTTP API and route labels. Keep active production routes empty.
4. Parse the exact unsigned message within the [candidate grammar](../semantic-route-contract-20261127.md#5-candidate-instruction-grammar-active-swap-allowlist-remains-empty). Enforce one payer, version, canonical lengths, no trailing input and approved limits. Treat unsupported lookup descriptors, extra privileges, delegates, hidden transfers, unrecognized extensions and split routes as explicit refusals. Allow repeated instruction indexes only in authorized roles. The System program's zero key has a different role from a payer key.
5. Check quote, token pair, exact input, minimum output, slippage units, fixed recipient and independent gross debit caps. Bind the instruction graph and all inner invocations to their role templates. Reconstruct trace order and ownership from the accepted inputs. Verify component arithmetic independently. Never lower a frozen floor to match a later quote.
6. Simulate only the matching unsigned envelope against the independent fixture. Under the [current contract](../semantic-route-contract-20261127.md#7-exact-message-simulation-and-the-durable-sign-boundary), use base64 encoding, confirmed commitment, a minimum context slot, `sigVerify=false`, `replaceRecentBlockhash=false`, requested accounts and inner instructions. Verify known null error, each requested state, complete trace, measured units, delta and fee estimate. Unsupported observation coverage leaves the adapter unavailable.
7. Bind `MinOutcomeSlot` to the accepted simulation context. Re-evaluate policy status, evidence age, context spread, the blockhash and last valid block height at each sensitive transition. Keep slot, block height and elapsed time separate. A newer slot cannot renew an expired height. A changed message or policy invalidates the former approval.
8. Validate independently supplied finalized facts against preparation, exact signature, message, genesis, slot floor, metadata, pre/post states, all account creations and closures, token and native flow. Validate failure fees separately. Acknowledgment, missing transaction, timeout, or apparent wallet direction alone leave unresolved outcomes held. Record conflicts without overwriting the previous claim.
9. Prove boundary reachability by counting registry reads, message decode, simulation and outcome validation. Select synthetic inputs that reach each intended boundary. Keep actual wallet, signer, provider and sender constructors at zero for this package. Store only permitted digests and normalized facts.

**Freshness boundary.** [SimulationV2](../../internal/model/simulation.go) accepts an observed block height equal to the last valid height. The [private stage](../../internal/exec/journal_stage.go) requires remaining headroom and refuses equality. Record both outcomes at heights 99, 100 and 101 with last-valid height 100, a fresh time limit and all other facts valid. Only 99 passes both checks. Repeat with height changing from 99 to 100 during readback and after the fence. Preserve the stricter stage refusal and the outstanding fence. Decide each consumer's margin explicitly before connecting the two paths.

| Required case group | Future validation focus | Failure that must be visible |
| --- | --- | --- |
| P01–P08 | Inactive root, narrowly accepted synthetic graph, version mismatch, unavailable pin, policy substitution | `TestSemanticPolicyInactiveRootRefuses` reaches policy and produces no approval. |
| W01–W09 | Amount precision, version, account descriptors, privilege and length validation | An unsupported or truncated message cannot produce partial resolution. |
| I01–I09 | Role reuse, exact graph, recipient, CPI closure, debit caps and extensions | `TestSemanticOneHopExactGraph` accepts the one declared synthetic graph and rejects one added movement. |
| S01–S10 | Required coverage, context, independent source, height expiry and mutation between stages | `TestSimulationBindsExactMessageAndCoverage` proves a single changed byte prevents reuse. A committed fence remains held on later failure. |
| E01–E11 | Exact finalized success, failure, missing costs, contradictory observations and time enrichment | `TestFinalizedEvidenceRequiresMeasuredFlowClosure` never accepts an unattributed flow or duplicates a monetary effect. |
| C01–C14 | Cross-version behavior, semantic references, reserve generation and stable ordering | Carry each affected case into WP06–WP10. A codec check alone cannot prove storage or recovery. |

**Handoff.** For each applicable branch preserve the [original result and effect](acceptance.json), actual message digest, policy and source identities, earliest refusal and exact invocation counts. WP07 receives validated component semantics. WP08 receives an unavailable-by-default validator specification with an isolated positive fixture. Revoke a disputed profile for new work, retain all previously fenced obligations and send them to reconciliation.
