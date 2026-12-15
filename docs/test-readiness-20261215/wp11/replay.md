# Decision-time replay for C19

[Task 31](../tasks/plan.md#wp11-evaluation) · [Historical results](../../evidence/study-edges-20261215/README.md) · [Evaluation plan](../../next-phases-20261215/operations.md#d-model-execution-without-hindsight)

**Which facts could have changed the decision at the cutoff?** The [v1 study](../../../internal/walletstudy/study.go) at lines 653–681 and 784–791 checks occurrence against the study window and availability against capture and freeze. This permits evidence received after the historical cutoff. In the backfilled fixture, the final sale arrived one microsecond late. It is absent from the cutoff view and present in the reconstructed history.

## Scope of the independent check

The [reference calculations](replay.py) use the existing synthetic [study inputs](../../evidence/study-edges-20261215/SHA256SUMS) and saved reports plus an illustrative execution timeline. The [initial policy](../../evidence/study-edges-20261215/fixtures/edges-policy.json) and [correction policy](../../evidence/study-edges-20261215/fixtures/correction-policy.json) are synthetic fixtures under the [reviewed v1 profile](../../wallet-study-v1-profile-20261127.md#scope-and-authority). Their review times are fixture values. No Nerau process runs. This check neither changes the historical CLI nor chooses a runtime policy. The [regression tests](test_wp11.py) exercise the evidence checks and proposed replay boundaries without a live feed, store, wallet or signing path.

The examples below fix the intended outcomes for a narrow reference. They were designed after the wallet fixtures were studied. Treat them as regression checks. A real prospective evaluation still requires an untouched population and an actual policy freeze.

## Seven timing examples

Use UTC. Let `A` be November 27, 2026 at 00:33:55.773903 and `H` be November 20, 2026 at 00:33:55.773903. The fixture timeline has four distinct boundaries.

1. Include an occurrence in `[A − 30 days, A)`. A swap is active when it also lies in `[H, A)`.
2. For the event view at decision time `D`, require `time ≤ available_at ≤ D` and the fixture's finalized label. Use `D = A` for the cutoff check. Evidence arriving exactly at `D` counts in this example. A real tie needs a proven arrival order or a conservative hold. The historical event view instead allows arrival through capture, November 27 at 01:00 UTC.
3. A complete admitted **dataset** additionally needs capture, independent review and policy freeze available by the decision, plus verified coverage. Both fixture policies use November 27 at 01:10:21.115288 UTC for review and freeze. **Zero of these seven datasets was admitted at A.** A count from visible events cannot establish eligibility. A totals row from the later file must never close the earlier inventory.
4. Keep occurrence, arrival and review separate. In a future feed also bind source publication, finality first known, local receipt, processing completion and revision availability. A finalized flag in a later export does not establish when finality became known.

The expected counts below assume the fixtures' single-unit alternating trades, one mint, known zero costs and no opening inventory. A visible sale closes one lot. In the general case a sale may dispose of only part of a lot.

| Fixture | Visible sales at A | Active swaps at A | Open units at A | Visible sales through capture | Saved historical screen |
| --- | ---: | ---: | ---: | ---: | --- |
| `before` | 30 | 0 | 0 | 30 | unqualified |
| `at` | 30 | 1 | 0 | 30 | qualified |
| `after` | 30 | 1 | 0 | 30 | qualified |
| `backfilled` | 29 | 0 | 1 | 30 | qualified |
| `after-capture` | 29 | 0 | 1 | 29 | unknown |
| `inside` | 30 | 1 | 0 | 30 | qualified |
| `at-cutoff` | 29 | 0 | 1 | 29 | unknown |

The first 20 wins earn two lamports each. Nine losses cost one each. The 29 closed lots therefore contribute **31 lamports** to this synthetic subtotal, with 10 lamports of gross basis still open. The last sale contributes two more when visible. The subtotal excludes valuation of the open unit and cannot be reported as a complete wallet return. For the backfill, move only the knowledge boundary by one microsecond. The event view changes from 29 sales to 30. The admission decision stays held. Changing or deleting the previously unseen sale must leave the earlier visible history byte-for-byte unchanged.

## Fee correction and version identity

The [original fee record](../../evidence/study-edges-20261215/fixtures/fee-unknown.json) and [corrected record](../../evidence/study-edges-20261215/fixtures/fee-corrected.json) name the same wallet, failed event, occurrence and availability. Both repeat the event identically. Their capture digests differ, but their capture, review and freeze clocks are equal. The original cost is unknown and the corrected cost is 3. With proceeds 12 and gross basis 10, the two independent outcomes are **unknown** and **−1**.

This pair cannot establish when the correction became knowable. File order, command order, lexical digest order and a later analysis date cannot establish that time. Treat the two manifests as independent historical alternatives. Mixing conflicting records without a separately timed revision leaves the cost unresolved. A future version needs a stable event identity, prior revision digest, immutable new digest, first usable time, source and reason. An identical delivery is a no-op. Preserve the prior view through the last instant before the correction. At equal time with no ordering proof, keep the conflict open.

## Proposed execution timeline

This second example uses integer milliseconds, a request for ten units and a full-size policy. An event occurs at 100 and reaches the observer at 150. Required facts are ready at 180. Queueing takes 20 and analysis takes 30. Decision time is 230. A quote takes 10 and preparation plus delivery take 40. Earliest arrival is 280. An earlier price at 240 cannot support an execution at 280. Keep the original decision and later outcome as distinct records.

For this example only, use a half-open quote lifetime. All amounts in the table are hypothetical lamports except the unit count. Opening cash is 1,000. Gross spend is 100 for ten units at the specified size, network fee 5 already includes priority 2, tip 2 and recoverable lock 11. The [G05 example](../../next-phases-20261215/durability.md#money-and-reserve-oracles) supplies this arithmetic. A modeled acquisition leaves cash 882, economic basis 107 and reserve 11. No real order, realized exit or liquidation value follows. This is separate from the [V1 reducer](../../../internal/paperjournal/journal_linux.go), which holds on nonzero rent.

| Single change | Expected result | Accounting effect |
| --- | --- | --- |
| Required safety evidence unavailable at 180 | Held before quote | Zero attempts and unchanged cash |
| Expiry 270 or exactly 280 | Expired | One attempted route, zero fills, no fee assumption for an unsubmitted route |
| Only the price at 240 exists | Unknown at arrival | No execution proof, keep the uncertainty visible |
| Six units at the floor with complete depth | Proven nonfill | No partial entry |
| Six units with incomplete depth | Unknown | No asserted nonfill |
| Ten units with a missing fee or sell-tax measurement | Held at the missing input | No invented zero or modeled position |
| Ten executable units, complete costs, missing exit mark | Modeled entry with an unresolved exit | Keep ten units, 107 basis, 11 reserve and no realized exit |
| A revised depth fact becomes available at 320 | Earlier result unchanged | Preserve the original record and bind any later analysis to its new knowledge time |

## Decisions required for a real test

1. **Population.** Kenny and the data owner supply the lawful G02 population, acquisition period, clock quality, eligibility, exclusions, absent partitions, linked wallets, finality history, raw-data restrictions and revision rights. Record the number of observed missing fields separately from opportunities missed in a gap. An unknown opportunity count stays unknown.
2. **Trial registry.** Before observing evaluation outcomes, record a stable trial ID, parent, input digests, rejected variants, policy, objective, baseline, horizon, amount, arrival model, fee sources, mark rules, stop conditions and reviewers. Distinguish observed inputs from assumptions. Include withdrawn and failed trials. Track access to each holdout.
3. **Time split.** Partition on elapsed time. Keep linked participants together. Exclude a training label spanning the evaluation boundary until its entire horizon is known. Record actual publication and review times. Reserve prospective observations beginning at or after the actual freeze. Once an outcome influences tuning, designate that period as used and reserve a new one.
4. **Costs and inventory.** Buffey and the contract owner decide expiry equality, partial depth, fees on failed attempts, tax, tip, refunds, lot matching and exposure under unresolved delivery. Charge each component once. Keep original and corrected views. Napoleon independently reconciles every movement against cash, open lots and reserves. TroyHunt reviews source provenance and retention.
5. **Acceptance.** Compare an implementation with an independent timeline and literal outcomes. Change only future records and compare the earlier decisions, quantities and digests. Report eligible, refused, unknown, attempted, expired, pending, nonfilled, failed and filled counts with explicit denominators. Separate realized net results from estimated marks and unknown equity intervals. Include unresolved holdings, cost sensitivity, tails and coverage. Leave economic conclusions open when coverage, sample size or uncertainty is inadequate.

The [research register](../research.md#decision-time-evidence) explains why the clock and split choices matter. G09 remains open. These checks do not change the wallet-study eligibility flags or any of the 205 decisions.
