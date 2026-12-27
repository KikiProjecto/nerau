# Scoped static review — December 23, 2026

Reviewer: Boole, native read-only Codex reviewer. This is not Kenny, Buffey,
Napoleon or TroyHunt's required post-handback whole-tree review, nor readiness
approval. The reviewer edited nothing and spent zero Go-test invocations.
The parent inspected the result before starting the frozen ordinary phase.

**Disposition: no important correctness finding in the two-file source slice.**

The mutex covers the single clock sample, comparison and reservation; encoding,
transport and response handling occur after reservation and do not refund or
slide it. Invalid chain/mint is refused before the reservation. Production
construction selects `time.Now`; a nil clock falls back locally. The engine
consumer retains its deterministic verdict on advisor failure by inspection;
this review is not an end-to-end decision-independence test.

The five tests reach six time checkpoints, eight failure variants and four
invalid-identity variants through injected transports. Fake time is serialized
in sequential subtests, cancellation receives its result before moving the
clock, and the concurrent test uses a constant clock and atomic counters.
Release/cancellation, buffered results and deferred joins cover cleanup.

## Limits retained from review

- Five-second wall-clock watchdogs bound asynchronous orchestration. The rate
  assertions use injected time; severe scheduling delay can still fail a
  watchdog. No claim of unconditional scheduling independence is made.
- Two instances' independent budgets are not tested together.
- Expiry while an earlier request remains in flight, followed by late completion
  without changing a newer reservation, is not tested.
- Already-canceled contexts, cancellation while waiting for the mutex, changing
  clocks under contention and clock jumps are not tested.
- Production constructor and nil-clock fallback are inspected but not executed
  by the selected five tests. Actual transport, provider, retention and global
  quota behavior are outside this packet.
- Sandbox and raw result guarantees require the parent's actual receipts and
  independent saved-evidence audit, not this static review.

No finding required another source change before validation. The packet does
not close task 15, any G gate or any historical acceptance row.
