# WP02 detection-causality source review — December 3, 2026

## Scope and status

This is a coordinator-authored, read-only source review of the current KOL buy
detection path, prepared after requested Cavecrew reviewers reported the target
model unavailable. It does not resolve WP02's owner decisions, change code,
prove Redis transaction behavior, or close G02/G08/G09. Paths below are for the
current Windows checkout; planning documents may use the older Linux path.

## Current path from subscription to analysis

1. `internal/source/listener.go:58–75` connects and reconnects the Solana
   listener; tracked wallets are resubscribed after reconnect.
2. `internal/source/listener.go:146–153` sends `logsSubscribe` with
   `commitment: processed`.
3. `internal/source/listener.go:118–129` resolves a notification into one
   `model.BuyEvent`. Its `At` is assigned `time.Now().UTC()` when this process
   handles the resolved transaction; the event retains the notification slot
   and transaction signature.
4. `internal/model/model.go:15–23` carries `Wallet`, `Token`, `Chain`,
   `Signature`, `AmountUSD`, `Slot`, and `At`, but has no separately named
   source block time, WebSocket arrival time, confirmation/finality state, or
   gap/replay identity.
5. `internal/engine/engine.go:71–103` calls `RecordBuy`; when it returns
   `fresh == false`, it stops before calling `KOLCount` or analysis. Otherwise,
   it counts using `ev.At`, checks the minimum, claims the per-token cooldown,
   and analyzes.
6. `internal/store/store.go:62–73` uses `SETNX(seen:<signature>)`, then
   unconditionally `ZADD`s `ev.Wallet` to `kol_buy:<token>` at `ev.At` and
   refreshes that sorted-set TTL. It returns only the signature `SETNX` result.
7. `internal/store/store.go:78–88` trims expired sorted-set members and counts
   the current window. That hot Redis set is a sliding decision cache, not a
   retained event ledger for replay or historical reconstruction.

## Concrete behavior gaps to freeze before changing code

### A. Event identity has two different meanings today

The Redis seen-key is transaction-signature-wide, while the confluence sorted
set is token-plus-wallet-wide. `RecordBuy` still performs the sorted-set update
when `SETNX` says the signature was already seen, but `Engine.HandleBuy` returns
immediately on that false result. Therefore a single signature observed for a
second tracked wallet can update the sorted-set count while skipping the
`KOLCount`/analysis step for that second wallet. Conversely, a replay for the
same wallet/signature can update its sorted-set score even though analysis is
skipped. Whether such observations should count independently is a contract
decision, not a safe inference from the current implementation.

### B. The time field is local processing time, not chain event time

`BuyEvent.At` is populated at local handling time, and the current KOL window is
evaluated against that same value. Reconnect catch-up, delayed RPC resolution,
duplicate notifications, processed-slot rollback, and wall-clock skew can
therefore affect the window differently from a chain-time replay. No source
block-time/arrival-time pair or explicit “as of” completeness accompanies the
event. Do not relabel `At` as chain time or use a missing block time as zero.

### C. Transaction commitment/fork/gap policy is not in the event contract

Subscription notifications are at `processed`, while `resolve` requests
`confirmed` transaction data (`listener.go:248–250`). That does not, by itself,
define whether a later fork/revision invalidates an earlier trigger, what
reconnect gaps mean, or which commitment level is sufficient for historical
confluence. A transaction signature proves transaction identity, not event
finality or a complete observation stream.

### D. Redis transaction isolation is not rollback or caller-level certainty

The pinned go-redis v9.22.0 `TxPipeline` wraps queued commands in `MULTI`/`EXEC`.
Redis serializes the transaction, but does not roll it back when a command
returns a runtime error during `EXEC`; other queued commands still run. Thus a
wrong-type `ZADD` can coexist with an applied signature `SETNX`, and `Exec` can
return an error after state changed.

The pinned client source adds a second important distinction. In go-redis
v9.22.0, `TxPipeline` wraps commands in `MULTI`/`EXEC` (`redis.go:2309–2318`)
and delegates to the shared retry loop (`1598–1603`, `1627–1674`). A transaction
write-path error is returned with retry enabled (`1807–1817`); the client may
therefore retry even though the error alone does not prove how many request
bytes reached Redis. Once it reaches the response-reader path, transport/read
errors are returned with retry disabled (`1819–1846`). A command-level Redis
error is also returned from the transaction processing path and is not
automatically retried there. In all cases the caller may lack a definitive
outcome if the connection fails after Redis has applied work. These are pinned
client-code observations, not proof of the deployed client/server/config or
exact socket failure position; a memory fake cannot prove the runtime boundary.

### E. Trimming is intentionally destructive to replay history

`KOLCount` removes old set members before counting. This is reasonable for a
bounded hot trigger but means Redis state cannot serve as the canonical causal
corpus, cannot reconstruct prior “as-of” decisions after trim, and cannot
explain missed events without a separately retained sequence and coverage/gap
record.

## Required owner decisions (WP02 entry criteria)

Before editing `model.go`, `listener.go`, or `store.go`, freeze:

1. **Observation identity:** alternatives include transaction signature once
   globally; `(signature, wallet, mint, side)` as distinct wallet observations;
   or a finer instruction/account identity. Specify how multi-wallet,
   multi-mint, aggregator and split-fill transactions are handled.
2. **Duplicate/conflict:** exact replay behavior; same identity with changed
   wallet/mint/slot/amount; partial persistence and retry behavior; whether
   conflict becomes a sticky error, a rejected observation, or an explicit
   revision.
3. **Clock model:** transaction block time when present; WebSocket notification
   arrival; successful resolution; and decision/evaluation “as of” time must be
   distinct or explicitly selected. Define unknown/future/stale values and
   tie-breaking.
4. **Commitment/reorg:** allowed notification and resolved transaction
   commitment, later revision invalidation, gap/catch-up accounting, and what
   state is required before an observation may count toward a trigger.
5. **Window semantics:** interval endpoints, exact cutoff inclusivity, future
   event handling, dedupe retention, max lag, and late-event effect on past
   decisions.
6. **Persistence boundary:** exact atomic Redis operation/fault model and
   separately retained replay record. Keep Redis as hot state unless a reviewed
   owner design changes that authority.

## Acceptance matrix for a future bounded implementation

| Case | Required deterministic behavior to specify | Required evidence |
| --- | --- | --- |
| Same exact observation replayed | Does not increase distinct-wallet confluence or refresh an event time unless contract explicitly says so | Event-identity literal/unit test and real Redis fault/transaction scope if Redis behavior is claimed |
| Same signature, different tracked wallet | Counts as a second independent observation only if owner-frozen identity and wallet attribution prove it | Listener fixture plus exact Redis behavior, followed by engine threshold-trigger test |
| Same identity, conflicting mint/slot/side | Cannot silently overwrite or be treated as a new clean observation | Conflict fixture; missing/contradictory status stays rejected/unknown |
| Delayed notification after reconnect | Uses frozen event-vs-arrival clock policy; cannot rewrite an earlier as-of decision without explicit revision semantics | Fixed-clock ordered event sequence and gap/catch-up literal |
| Processed transaction later invalidated | Previously counted decision is held/reconciled according to contract; no false claim of finality | Fork/revision scenario and an explicit unknown/hold outcome |
| Window exact boundary/future timestamp | Inclusive/exclusive behavior and unknown/future handling are fixed, tested at integer millisecond edges | Deterministic boundary table; Redis integration only under separately scoped target |
| Redis batch partially applies or response is lost | Replay is safe and no stale dedupe marker or count mutation is silently promoted | Controlled Redis fault/server evidence; a memory fake is supplementary only |
| Retention trim then restart/replay | Coverage loss is explicit; missing history never becomes zero prior events | Persisted-cursor/gap test and restart evidence under an authorized fixture |

No code was changed by this review. The next eligible step is owner-frozen
identity/time/commitment semantics and a disjoint path owner for each of the
three WP02 slices. Do not “fix” only `RecordBuy` using guessed identity rules;
the model, listener and engine must agree on the event represented.

## External technical references

- Redis, “Transactions”: runtime command errors do not roll back other queued
  commands; Redis transactions do not support rollback:
  <https://redis.io/docs/latest/develop/using-commands/transactions/>.
- Pinned `github.com/redis/go-redis/v9` v9.22.0 `TxPipeline` and retry paths:
  <https://github.com/redis/go-redis/blob/v9.22.0/redis.go>.
