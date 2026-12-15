# Detection at a fixed cutoff · December 15, 2026

[Assessment](../README.md) · [Tasks 11–13](../tasks/plan.md#wp02-and-wp03-detection-branch) · [Scenarios C05–C07](../scenarios.md#detection-and-history) · [Original WP02 sequence](../../next-phases-20261215/foundation.md#wp02)

**A listener can receive three records while only the first is safe to use.** The [independent replay](replay.py) separates receipt from completeness, then counts distinct eligible identities using only evidence visible at the decision cutoff. The [20 checks](tests.txt) and [ten literal views](trace.txt) passed. These examples supply expected results for a future application test. They use no network, real wallet, database, Redis instance or trading process. G09 policy and the WP02 implementation remain open.

## Which count was knowable

The [timeline](timeline.json) fixes one synthetic mint, an illustrative cohort and a closed 30,000 ms window. `at` is the example occurrence time. `known` is when that revision becomes usable. The query has two clocks. `end` selects the event interval and `cutoff` limits the information available. All values below use integer milliseconds. The first eight views hold `end` at 120,000, so only events between 90,000 and 120,000 inclusive are eligible.

| Cutoff | Independently known identities | Complete count under the fixture | Reason |
| ---: | --- | ---: | --- |
| 120,000 and 129,999 | A | Unknown | The interval 109,000–111,000 has a known gap. B is pending. A second delivery of A has no effect. |
| 130,000 | A, B | 2 | The gap is repaired and B resolves. Either fact alone would leave a hold. |
| 131,000 | A, B, C | 3 | A second path in the same transaction becomes independently attributable to C. |
| 132,000 | A, B, C | 3 | A-linked belongs to A. |
| 133,000 | A, B, C | 3 | A's first occurrence is invalidated. Its linked occurrence still qualifies. |
| 134,000 and 201,000 | B, C | 2 | The linked occurrence is also invalidated. Later activity lies outside the event interval. |
| 201,000 with `end` 200,000 | A, B | 2 | Moving the event interval includes the later occurrences. |
| 900,000 with `end` 120,000 | B, C | 2 | Retained records reproduce the earlier interval after the cache's nominal lifetime. |

The fixture assumes its coverage bounds and cohort were supplied independently. A complete count refers to the evidence usable at that cutoff. A later disclosure may change a later view. The example makes no claim that a feed will disclose all gaps. Each decision must retain its original input revision and clocks. Unknown coverage, pending evidence, an intersecting unresolved gap, conflicting history or missing membership prevents a complete count. A supplied empty cohort with no occurrences and full coverage yields zero. An unknown cohort with no occurrences still yields an unavailable count.

`(tx, path)` distinguishes occurrences **only within this fixture**. Wallet, amount and event time are immutable for a given occurrence. Repeated delivery of identical facts preserves the earliest knowledge time. Visible revisions must begin at one, have no holes and advance in knowledge time. A later revision cannot revive an invalidated occurrence. A conflict blocks the affected interval in both delivery orders. The synthetic `buy` label assumes exchange attribution has already been established. No example derives it from a balance change.

## Receiving history and resolving it

The [C06 checks](test_replay.py) independently enumerate three expected records in one partition, `first/0`, `joint/1`, `joint/2`. The numbers below are positions in that supplied order. Real Solana slots need not be consecutive. The experiment cannot infer history completeness from slots, a short response, or the last received ID.

| Inputs visible to the reader | Received through | Resolved through | Outstanding work |
| --- | ---: | ---: | --- |
| Newest page has 3 and pending 2 | 0 | 0 | Find 1 and resolve 2. |
| An overlapping page adds 2 and 1 | 3 | 1 | Resolve 2. Repeated or reversed deliveries give the same result. |
| Confirmation becomes usable at 132,000 in this variant | 3 | 3 | All three have dispositions. At 131,999 the second was still pending. |
| Separate case with a conflicting amount learned after all three resolved | 3 | 1 | Preserve the original view and reconcile 2 before trusting the newer view. |
| Only 1 and 3 arrive | 1 | 1 | Recover 2. Receiving its revision 2 without revision 1 changes the reason to conflict. |

`progress` measures the contiguous received prefix and the contiguous resolved prefix for a synthetic list. `view` separately applies window, gap and membership checks. The examples deliberately isolate these questions. A future listener must combine both contracts before publishing a complete count. An in-memory duplicate models an overlapping delivery after a lost reply. It gives no evidence about a commit, writer failure, process restart or rollback.

## Why changing one bound fails

The [separate three-event example](replay.py) has A at 100 and 200 seconds and B at 180. For the historical interval `[90,120]` with knowledge through 201 the correct count is one. After processing all three events, the latest wallet scores are A=200 and B=180. The Redis lower-bound query counts **two**. Adding the upper bound counts **zero**. A's occurrence at 100 is already gone. Retained occurrence history returns **one**. If A's first delivery becomes usable only at 130, the earlier decision at 120 sees nobody in this example. An unresolved gap would still prevent a complete count.

There is a second failure mode. Suppose a fresh token key starts at 100 and its only signature is redelivered at 119. Under the [queued operations](../../../internal/store/store.go) and successful execution, a newly assigned `At` of 119 replaces the wallet score and moves the nominal key expiry from 700 to 719. At 140, a window starting at 110 would then include that wallet. Even reusing the original score can refresh the expiry. This is a source-based prediction for a future controlled test. The [self-test](../../../internal/pipeline/selftest.go) returns before the duplicate reaches either mutation.

## Source boundaries

All locations refer to the [application snapshot](../../evidence/application-20261215/source.sha256). The [December 3 review](../../detection-causality-review-20261203.md) records the earlier implementation. The [public sources](../../next-phases-20261215/research.md#detection) describe history pagination and sorted-set behavior. Target configuration and actual delivery remain unknown.

| Boundary | Current source | Next discriminating observation |
| --- | --- | --- |
| 11a and 11b | [Subscription](../../../internal/source/listener_subscription.go) lines 56–81 and 142–167 binds a processed notice to a wallet. [Listener](../../../internal/source/listener.go) lines 124–136, 194–203 and 299–325 requests confirmed data and skips unresolved or mismatched results. It uses the notification slot and local time after resolution. [BuyEvent](../../../internal/model/model.go) lines 14–23 carries one `At`. | Compare subscription slot, resolved slot, first arrival, first usable time, commitment and exchange evidence independently. The [socket checks](../../evidence/listener-20261215/README.md) cover identity. The [balance checks](../../evidence/resolution-20261215/README.md) cover incomplete inputs. Neither establishes exchange attribution or completeness. |
| 12a | [Resolution](../../../internal/source/listener.go) lines 390–410 picks a single largest positive raw delta with deterministic tie-breaking. | Retain a null lookup as pending. Supply a second independently proven movement and a transfer-only control. Require separate identities, reasons and a retained gap until every obligation has a disposition. |
| 12b | [Telegram](../../../internal/telegram/bot.go) lines 819–861 edits the stored set. [Pipeline](../../../internal/pipeline/pipeline.go) lines 182–216 and 550–568 loads a list once and seeds any empty result. [Listener](../../../internal/source/listener.go) lines 58–78 reuses its list on reconnect and refuses zero wallets. [Mock](../../../internal/source/mock.go) lines 115–135 starts its signature counter at zero. | Track requested and acknowledged membership versions. Remove the final wallet under configured seeds, including across restart. Verify no resubscription and continued independent position monitoring. Separate mock sessions and namespaces. |
| 13a and 13b | [Redis](../../../internal/store/store.go) lines 53–90 queues signature `SetNX`, wallet `ZAdd` and expiry together. `KOLCount` trims older members and counts through positive infinity. [HandleBuy](../../../internal/engine/engine.go) lines 80–104 checks freshness after the write. [Synthetic state](../../../internal/pipeline/selftest.go) lines 147–169 returns early on a duplicate and checks both endpoints. | Compare scores, absolute expiries, distinct identities, analysis calls and cooldown before and after a duplicate. Interleave a future write between record and count. Preserve evidence through eviction and verify the rebuilt view. |

## Decisions before production changes

1. Buffey and the data owner specify occurrence, delivery and revision keys for split movements, multiple subscriptions, linked accounts and competing sources. Supply accepted and refused attribution examples.
2. Freeze clock precision, tie order, commitment, invalidation, lateness, coverage proof and retention. State how an already issued decision is reconciled if a later revision changes a fact.
3. Define membership initialization, removal, desired versus acknowledged epoch and the empty-cohort behavior that preserves exits. Review how a restart distinguishes an empty set from missing or corrupt state.
4. Specify the transaction that records observations, unresolved work and cursor movement. Test interrupted writes, ambiguous acknowledgment and independent readback against an authorized G07 target. Keep the single-process cooldown until a replacement has an approved ownership protocol.
5. Compare the application with the frozen examples at both clocks. Stop cutover on a missing boundary, duplicate effect, unexplained rewrite or unsupported positive count. Actual recovery and store work remain subject to G07/G08.

## Checking the examples

The [initial negative run](before.txt) targeted three new checks with `-k test_cohort -k test_conflict_cannot -k test_unknown_containers`. It exited 1. The draft reader could treat a missing cohort as empty, stop validation at the first conflict and accept empty maps in place of history lists. It now checks each visible row, distinguishes invalid structure from a held decision and enforces coverage order. The [final run](tests.txt) and [trace](trace.txt) exited 0. Reversed and triplicated input produced the same ten views. The [fixture](timeline.json) retained SHA-256 `ca2a7e4f66033209bbb83dfc641bd71b8eb381dcdeb6ef159ea3acf16c03d7aa`.

From the repository root, these local checks use only Python and saved files.

```sh
(cd docs/test-readiness-20261215/detection && sha256sum -c SHA256SUMS)
python3 -B docs/test-readiness-20261215/detection/replay.py
python3 -B docs/test-readiness-20261215/detection/test_replay.py -v
```
