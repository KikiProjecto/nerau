# Cross-package readiness scenarios

[Assessment](README.md) · [Tasks and dependencies](tasks/plan.md) · [Recovery schedules](recovery.md) · [First packet](../evidence/verification-20261215/README.md) · [Supplement](../evidence/contracts-20261215/README.md)

Use `readiness-20261215:Cnn` for these engineering scenarios. The [original ledger](../next-phases-20261215/acceptance.json) has separate `mandatory_case_rows:C01` through `mandatory_case_rows:C14`. Keep both identifiers when linking evidence. The shared number confers no equivalence. The full scenarios below remain proposed. Links identify smaller experiments that have run.

For each variant freeze the source, input, clock, preimage, independently expected postimage, target and first boundary that must be reached. Collect a trace of that boundary and count effects from outside the code under test. A test that stops during setup cannot demonstrate a later refusal. A missed boundary, unexpected request, missing record or ambiguous outcome leaves the claim open. Use synthetic identities throughout the local exercises. Actual observation, service writes, migrations and restart need their own authority.

## Operator controls

### C01 · Construction and settings availability · 09a, 10a–10c

1. Trace configuration, chat validation, Redis, PostgreSQL, sources, operator and task creation in order. In config-backed mode test amount 10 SOL, slippage 50% and tip 0.1 SOL at their upper bounds. Accept explicit zero tip. Reject zero amount, zero slippage and each excess before Redis acquisition.
2. Feed an existing paused row with thresholds different from config. Compare admission with `/start`, `/status` and `/settings` using the same input. Observe the lookup count and require zero initialization writes from display. Replace the row with absence, partial data, another tenant, an error or a canceled read. Expect unavailable status and zero buy permission. Preserve independent exit checks.
3. Break a constructor after acquisition. Confirm reverse cleanup, no early listener or signing path, no successful ping duration on failed ping. [Local settings evidence](../evidence/operator-settings-20261215/README.md) covers selected constructors and reads. Recovery before publication remains open.

### C02 · A pause hidden by equal values · 10b, 19, 24b

The [model test](../../internal/model/admission_revision_test.go) at line 50 passed both schedules in the [supplement](../evidence/contracts-20261215/README.md#what-changes-for-the-roadmap). It checks the captured epoch independently of the application. The following exercise requires the application path.

Capture a candidate at revision 8, epoch 3. Block its quote. Commit pause and then resume, restoring all displayed values even within one timestamp unit. Release the quote and expect rejection of the original epoch with no reservation or send. A new candidate must earn a fresh decision. Reverse the order so authorization commits first. Show one in-flight obligation and a pause against later entries. Retry the same operator update after losing its reply. Require one durable disposition. Resume must preserve every reconciliation hold. Use [R13](recovery.md#interruption-matrix) for the process boundary.

### C03 · Polling acknowledgment · 09c, 19a

Deliver one authorized pause, one duplicate and one unauthorized update through a fake transport. Independently record receipt, handler registration, durable disposition, the first higher-offset request and the delivered reply. Interrupt on either side of each step. An update must be recoverable before acknowledgment can discard it. An unauthorized action changes nothing. A replay produces the prior result without a second toggle. Include pending updates at startup, a stale inline callback and an unavailable store. The current polling path still needs durable recovery.

### C04 · Cancellation and ownership · 09a–09c, 34b

Block a final handler after registration. Terminate one sibling unexpectedly, cancel during a constructor and cancel during a quiet socket read in separate runs. Observe admission closing, cancellation propagation, last dependency use, worker and handler completion, unlock and resource close in order. Preserve the first actionable error. A late task using a closed resource or an application return before its last child is a failure. Repeat the design with a stalled notifier under the assigned shutdown budget.

## Detection and history

### C05 · Socket identity · 11b

Use two wallets, reverse acknowledgment order and deliver a notification between acknowledgments. Require zero resolutions before full acknowledgment, then emit only the wallet bound to that subscription and socket. Reject a colliding server ID, prior-session ID, malformed signature, unknown request, wrong resolved owner and a partial handshake. Compare IDs 9007199254740992 and 9007199254740993 exactly. At 257 early validated notices refuse the session. A complete handshake can reset backoff. Record the unresolved interval after disconnect. [Socket fixtures](../evidence/listener-20261215/README.md) cover the local binding and buffer.

### C06 · Resolution and membership gaps · 11a, 12

The [independent page sequence](detection/README.md#receiving-history-and-resolving-it) returned received/resolved prefixes of 0/0, 3/1 and 3/3 as the missing record arrived and the pending record resolved. In a separate variant, a conflict reduced completeness to 1 while retaining all three records. These positions come from a supplied order. The next test must establish that order and its coverage.

- Present a processed notification, then confirmed null, then confirmed success after reconnect. Keep the contiguous cursor behind the gap until a durable observation or explicit reviewed disposition exists. Overlap two pages and crash on either side of the cursor write. Expect one attributable occurrence. Preserve conflicting slots, unavailable ordering and an exhausted page limit as unresolved.
- Start with 1,000 lamports and end with 995 after a fee of 5. Remove the fee. Hide a prior token holding by removing its owner in a separate response. Neither can support a buy. Keep explicit zero distinct from missing and `[]` distinct from absent history. [Resolver evidence](../evidence/resolution-20261215/README.md) covers these inputs. Positive balance deltas alone cannot establish swap semantics.
- Compare a new wallet store with intentional removal of the final wallet under nonempty seed configuration. Only a proven new store can bootstrap. Show requested versus active subscription membership until the version changes. Reconnect and restart must preserve the removal. Keep independent monitoring active when no wallet is subscribed. This distinction is still missing.

### C07 · A decision as known at its cutoff · 11a, 13

The [replay](detection/README.md#which-count-was-knowable) matched all ten decision views, including reversed and triplicated histories. At the first cutoff, A was attributable but an unresolved gap and a pending observation prevented a complete count. The [three-event calculation](detection/README.md#why-changing-one-bound-fails) separately returned 2 for the lower bound, 0 with both bounds and 1 from retained occurrences. Actual expiry, cooldown and cache reconstruction remain open.

Use [the historical example](../next-phases-20261215/foundation.md#counterexample-to-a-simple-endpoint-fix). A bought at 100 and 200, B at 180. For `[90,120]` with evidence usable by 120 expect A only. If the first event became usable at 130 expect zero known participants at 120. Report any coverage gap separately. Test the endpoints and one tick outside each. A duplicate must preserve the original expiry instant, event time, membership, cooldown and verdict. A conflicting revision must remain visible. Evict and rebuild the projection, then repeat the query beyond the current 600-second retention period. A signature shared by two wallets needs independent attribution before either can count twice across identities.

## Decision inputs and execution

### C08 · Measured facts and units · 14a, 14b, 15a

The [source redirect fixture](research.md#request-boundaries) passed both modes with zero destination requests and a returned error free of the synthetic marker. Its assertion does not count the origin or require status 302. The [December 16 builder packet](../evidence/redirects-20261216/README.md) records ordinary and race passes for 45 endpoint, destination and status combinations plus a direct-response control. The injected transport asserts one origin call, the exact original status, zero redirected calls and zero forwarded marker; the signing key is nil. For the source-client follow-up, count one request at the origin and verify its exact HTTP 302 refusal. Compare with an origin that never responds. Both should leave the measurement unavailable, with distinct reasons and no follow-up request.

The [account evidence checks](../evidence/boundaries-20261215/README.md#what-passed) cover partial security reports, malformed mint data and both token programs in the holder fixture. Twelve accounts resolve to eleven owners. The fixture still lacks cluster evidence. The [field-presence tests](../../internal/model/validation_test.go) establish that JSON `false` and numeric zero remain measured values, while omission remains unavailable; percentages outside 0–100 and nonfinite values are unavailable. Keep the top-ten calculation separate from the gate that requires linked-wallet coverage.

Start from a passing synthetic candidate. Remove, null, age or corrupt one mandatory measurement at a time. Include missing sell tax, chain or mint mismatch, wrong pool side, unknown authority, unavailable wallet independence and sanitized metadata. Require a reason at the gate and zero score-based override, advice, admission or order effects. For a fraction-based adapter, 0.05 means 5%, and 1.01 is unavailable. Keep percentage sources in their own units. Omitted optional growth data earns zero growth points. Preserve an explicitly measured zero and signed negative return. Record pair age and mint age separately. `NativePrice.Validate` accepts an observation exactly 30 seconds old under a 30-second policy, and refuses one nanosecond older, as well as missing, zero, negative, future and nonfinite rates or missing timestamps. `TradeResult.ValueUSD` preserves the supplied quote timestamp and copies its value; a missing quote clears valuation rather than retaining stale USD.

### C09 · Advice cannot change risk · 15b, 24b

The [advisor fixture](research.md#request-boundaries) observed one tool-free POST across two immediate calls. It bounds output at 600 tokens, disables tools, storage and streaming, and checks synthetic secret markers are absent. The second immediate call is refused. It does not yet prove the exact 60-second expiry, failure behavior or simultaneous-call count. To measure the full request limit, freeze the clock at the first attempt. Test success and transport failure separately. At 59.999 seconds require zero further calls. At 60 seconds release two callers at once and count one new attempt. Observe the payload and admission separately.

Run identical clocks with absent, neutral, malformed and delayed advice. Preserve gate verdict, score, caps, size and exit rules. Mutate a copy of the candidate and supply misleading metadata. Verify the retained decision bytes. Advance the clock during the delayed variant beyond price validity or change a setting after the final quote. Expect zero admission under stale evidence. Compare each decision time against actual completion of analysis and advice.

### C10 · Shared market requests · 14a, 25a

Have analysis and a monitor request one mint. Cancel each caller first in separate runs. The survivor gets the same measured response from one request. Cancel both while the transport is blocked. Require cancellation and completion of the abandoned request and prevent a late result replacing a newer cache entry. Mutate returned promotion data and read again. Check expiry at five seconds, backward clocks, canceled cache hits and finite deadlines including time in the pacing queue. [Local flights and cache checks](../evidence/market-20261215/README.md) leave actual quotas and exit service under saturation unmeasured.

### C11 · Simulation coverage · 01, 05, 08a

The [parent tests](../../internal/model/simulation_test.go) passed in the [three-package supplement](../evidence/contracts-20261215/README.md). They check digest syntax and binding. They leave account coverage unresolved.

The [independent comparison](simulation/README.md) passed ten checks. All 16 two-key requests met the count bound, nine contained only message keys, two covered the right pair and one respected the frozen order. Given message `[B,C,A]`, request `[A,B]` and message balances `[8,2,11]`, expect `[11,8]`. Simulate a lookup that returns a bank value for X in `[A,X]`. Require rejection even with two non-null responses. The [37 examples](simulation/cases.json) cover both candidate policies. No G03 rule or executable route was adopted.

Kenny and the contract owner first resolve the [G03 variants](../g03-simulation-coverage-decisions-20261215.md#decisions-before-implementation). Freeze required roles A and B before observing a response. A request for A alone cannot satisfy that profile. Missing B after requesting both stays unknown. Compare absent, null, empty, repeated, reordered and closed observations, measured zero units, missing trace and stale context. Check independent canonical bytes and digests, unchanged receiver on failed decode and an exact link to the approved message. No usable authority follows from syntactically valid flags alone.

### C12 · Trusted route and outcome · 06–08, 23

Exercise one synthetic supported route with a pinned registry. Change one source identity, runtime, effective privilege, child call, amount, owner, signature or expiry boundary. Count validations at the intended stage. Unsupported versions and zero remaining height margin must refuse. With an approved minimum outcome slot of 800, slot 799 cannot reach accounting even during replay. At 800 require all other checks. A sender acknowledgment or silence leaves the order unresolved. Follow [R01–R09](recovery.md#interruption-matrix) to test authority across interruption. No real signer or sender is part of this fixture.

## Portfolio and exits

### C13 · Accounting identity · 02, 16–21, 24–25

Use the [current writer table](portfolio/README.md#eight-writer-sites) and [arithmetic examples](portfolio/README.md#independent-accounting-examples) to distinguish the active backend from legacy effects. Count each trade and position operation by writer and generation. Require zero W7 and W8 writes during the proposed persistent rehearsal, including any emergency or monitored sale. Preserve the original [accounting and compatibility rows](portfolio/README.md#original-cases-and-distinguishing-checks) separately from this scenario.

Freeze gross input 100, total fee 5, tip 2, reserve 11. Check debit 118 and basis 107. Sale output 140 less 7 gives credit 133 and realized 26. A later matching return of 11 changes cash and reserve with zero additional income. Repeat one write, return zero or two rows, change generation, fail between mutations and hide a successful reply. Compare all components through a second session. Include dust, unknown loss time, native-only accounting and quantities above 2^53. [Command-tag checks](../evidence/position-20261215/README.md) cover the local interpretation only. Target effects remain open. Existing value tests distinguish explicit measured zero from missing, retain signed negative and zero SOL sale proceeds as known losses, reject unrepresentable/nonfinite inputs and preserve the buy quote independently of the sell quote. The paired mock and dry-run simulation uses a separate conversion observation for each side and refuses a sell when its conversion is missing; both paths remain explicitly simulated and unverified.

### C14 · Exit service under load · 25a, 32–33

After G10 targets are assigned, independently schedule N−1, N and N+1 checks for N monitor slots. Stall every slot, then the settings read, serialized accounting region and notifier separately. Inject a due exit for another holding while buys are paused. Count all due checks, including omitted ticks, oldest unattended age, first alert, completion and pending work. With 90 timely, 6 expired and 4 queued, report 90/100 timely. Cover 4,095–4,097 offered events and cancellation with a full queue. No workload or latency result is claimed.

### C15 · Lost peak and first exit reason · 25

Entry 1.00, high 1.40, then 1.30 and 1.04 give a 25% trailing threshold of 1.05. Fail peak writes with buys paused. Require one warning for repeated transient failures, no lower retry and one simulated trailing exit. A repair preserves the hold. On missing-row conflict suppress sales of that token while another holding remains monitored. Separately introduce a new honeypot with no usable price. Keep the 70-point trigger, first reason and alert. Only fresh mark and conversion can support a simulated fill. [Peak tests](../../internal/pipeline/peak_test.go) cover local behavior. [R14](recovery.md#interruption-matrix) addresses loss of the process.

### C16 · Exact inventory · 16, 26

**Independent result.** The [nine checks](inventory/results.txt) matched all [39 examples](inventory/examples.json). In the two matches a ten-unit sale clears the lot, credits 133 lamports, realizes 26 and keeps 11 reserved. All 37 other examples withhold credit. Splitting the ten units across A and B holds in both orders, even if B is empty. These examples assume only A is attributed. An equal-sized replacement without attribution stays unknown.

**Application checks still required.** The [paired balance tests](../evidence/boundaries-20261215/added.tsv) reject ambiguous rows in both orders. The [raw conversion tests](../evidence/units-20261215/README.md#what-the-amount-tests-establish) accept 0.5 at zero decimals as one raw unit and refuse 0.49 as zero after rounding. They reject the exclusive 2⁶⁴ limit, overflow, invalid decimals and nonfinite values; the nearest float below 2⁶⁴ maps to 2⁶⁴−2,048. For `9007199254740993` raw units at zero decimals, the display rounds down by one. Keep the raw quantity throughout the full sale. At 1,000,000 compare both adjacent values against the [different tolerance denominators](research.md#account-coverage-and-exact-quantities). Compare the actual raw builder input with the locked quantity before any simulated dispatch.

Split a ten-unit lot across two accounts, add a foreign deposit and simulate partial disposal in separate runs. Compare wallet authority, account membership, decimals, lot generation and basis with exact intent and verified outcome. One zero balance with an unresolved sale must preserve an obligation. An unsupported partial, excess or mismatched quantity cannot create a sale or adjust the lot automatically. Reopen the same mint and deliver the old exit. Require zero new effects. Current balance-driven reconciliation cannot establish these guarantees.

Interrupt the sale after the fence and again after one lost reply using distinct [R05 and R06 fixtures](recovery.md#interruption-matrix). In each case read the pending claim in a fresh process. Check that a changed balance confers no permission to retry. For a proven full sale, read the reserve under its original asset generation after the token position disappears. Keep unrelated monitored exits active.

## Evaluation and delivery

### C17 · Observation holds · 28

The [21-row comparison](wp11/observation.md#original-observation-rows) traces the historical 403, V2 design, six reviewed files and December CLI test change. The [negative cases](wp11/observation.md#first-refusal-and-recovery) cover 21, 14, four and seven first failures at the respective slots, two cancellations and six scanner-only checks. Local preflight refusal, HTTP refusal and four successful projections can all return 20. Compare the first reason, normalized facts, attempted slots and remaining suffix. Require zero fallback. Actual transport deadlines, permitted data and fresh keyless recovery need the [G11 evidence](wp11/observation.md#before-any-real-observation).

### C18 · Journal and output loss · 29

The [control map](wp11/controls.md) distinguishes all 42 PJ and 12 OB rows. Compare the four-frame result with a two-frame entry prefix, missing terminal newline and altered realized amount. The [nine compiled outcomes](../evidence/paper-cli-20261215/README.md) preserve byte identity and receipt scope. In the [separate V2 experiment](../evidence/paper-recovery-20261215/README.md) output failed after 17 bytes. New keyless processes recovered without further collection. Keep collision, lock, sync, close, foreign ownership, platform and physical durability claims separate.

**Distinguish two exit-30 cases.** The [partial-capture test](../evidence/offline-boundaries-20261215/README.md#what-the-fixtures-establish) passed both modes. It checks one journal newline, unavailable state, a nil cash lookup and no durable acknowledgment. Next count exactly one injected collection, verify the full opening frame including its terminator and check explicit null cash separately from an omitted field. Require no observation frame or trailing fragment.

For lost output, the complete journal already exists. Compare bytes across read-only reconciliation and synchronized resume, both returning HOLD. The [parent and child evidence](research.md#paper-process-evidence) identifies the twelve child reports per mode. A direct invocation of the child helper outside its special context returns immediately and cannot demonstrate recovery.

### C19 · Wallet study and causal replay · 30–31

**Measured in the [compiled v1 study](../evidence/wallet-study-20261215/README.md).** Buying three units for 90 and selling one for 40 with costs of 3 yielded a period result of 7, open gross basis of 60 and zero completed episodes. Selling the remaining two for 50 with another 2 in costs produced one episode at −5. Only 21/30 passed both the count and rate checks. The 20/30 and 21/29 candidates failed on different criteria. A missing partition and absent independent admission produced two unknowns. The study reported one qualified, four unqualified and two unknown candidates. All eligibility and authentication flags stayed false. Changing the expected capture digest produced exit 1 and no report.

**Measured in the [timing and cost study](../evidence/study-edges-20261215/README.md).** Two purchases of two units for 20 and 40, then a sale of three for 54 with 4 in expenses left an open unit with basis 20 and a period result of 10. The fractional case preserved a period result of −2/3. A repeated failed attempt counted once. Its missing cost kept the sign unknown until a separate revision supplied 3, producing a loss of 1. The activity interval included its start and excluded the cutoff.

**Replay control.** The [late sale](../evidence/study-edges-20261215/fixtures/backfilled.json) became available one microsecond after cutoff. At cutoff retain the open unit and 29 sales, flag the incomplete history and withhold qualification. At the later freeze the compiled historical screen counted 30 sales and 21 wins. Preserve both views. A prospective cohort also needs its own review and freeze.

**Independent reference.** The [cutoff calculation](wp11/replay.md#seven-timing-examples) found all seven reviews postdated the cutoff. The fee files lack a separate revision clock. The [timeline check](wp11/replay.md#proposed-execution-timeline) decides at 230 with earliest arrival 280. Exclude a price at 240. Expiry at 270 gives no fill. Six of ten units under full-size policy distinguishes a proven shortfall from incomplete depth. An unavailable exit leaves inventory open. A correction at 320 cannot rewrite the earlier result. The production implementation and prospective evaluation remain open.

### C20 · Artifact, shutdown and restoration · 34–39

Record builder inputs, published executables, platforms and target explicitly. Compare build context, intermediate layers and final runtime independently. Require disarmed startup and measure drain, resource release and a replacement owner's first action. Restore a copy predating a possible send and block clearance until the missing interval is reconciled. Exercise mixed-version rollback with an active reserve and unresolved sale. Hand back the same tree and per-mode evidence to all four reviewers. A Linux CLI build proves only that artifact's recorded scope.
