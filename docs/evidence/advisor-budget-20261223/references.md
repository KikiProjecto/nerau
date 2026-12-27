# Advisor-budget primary references — December 23, 2026

## Scope and source identity

Research only for the finite slice in `PLAN.md`; no application code or test
review. Read `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, and `PLAN.md`.
Pre-existing status was recorded before research: modified
`internal/ai/xingchi.go`, untracked `internal/ai/xingchi_budget_test.go`, and
untracked evidence directory. Those files/artifacts were preserved. This
worker creates only this file; no builds, formatters, tests, provisioning,
credentials, provider calls, network probes, service changes, or delegation.
Public official API documentation was supplementary, not version authority.

Installed `/usr/lib/go/VERSION:1-2` reads:

```text
go1.27.5
time 2026-12-04T21:51:27Z
```

This identifies the installed source consulted, not a verified release
provenance, executed test toolchain, or latest upstream Go. All abbreviated
source references below are relative to **`/usr/lib/go/src/`** and have exact
local line numbers. `PLAN.md` supplies policy, not execution evidence.

## A. Strict expiry and monotonic time

- **Equality is not before.** `time/time.go:280-287` uses strict `<` for
  both monotonic and wall-time comparison; `time/time.go:311-320` defines
  instant equality. Consequently, a refusal predicate `now.Before(deadline)`
  excludes equality: at the stored deadline it is false. Requiring
  `now.After(deadline)` instead would exclude equality from eligibility.
  Go struct `==` is not instant equality: it includes location and monotonic
  representation (`time/time.go:74-77`).
- **Know which clock is compared.** Both operands containing monotonic
  readings means monotonic-only comparison; otherwise wall time is used
  (`time/time.go:39-52`). `Add` preserves/advances the monotonic component,
  subject to representational overflow (`time/time.go:1169-1191`). `Now`
  has wall-only fallback paths (`time/time.go:1346-1360`). Date/Unix/parsed
  and deserialized values have no monotonic component; UTC/In/rounding can
  strip it (`time/time.go:42-68`). Thus fixed wall-only fixtures establish
  boundary arithmetic, not actual monotonic-runtime or wall-clock-jump behavior.
- **Finite-scope implication:** one captured `now`, compared and used for
  `now.Add(time.Minute)` under the application's mutex, gives a common sample
  for the deadline decision. Atomic reservation, no refund, and no deadline
  sliding remain application properties for the parent/reviewer to establish;
  stdlib semantics alone do not prove them. Suspend behavior is also not
  universal (`time/time.go:54-59`).

## B. Context propagation and injected transport responsibilities

| Primary reference | Finding and bounded implication |
| --- | --- |
| `net/http/request.go:346-380,879-928` | `NewRequestWithContext` stores the supplied non-nil context; `WithContext` returns a shallow copy with the replacement context. The outgoing context covers connection acquisition, sending, and reading headers/body. `NewRequest` instead starts with Background (`:874-877`). Propagation must be observed at `req.Context()`, not inferred from an error string. |
| `net/http/client.go:92-106,261-280,358-421` | Client timeout requests cancellation; new transports should honor the request context. `send` calls the supplied `RoundTrip` synchronously. Cancellation is not a forced interruption of arbitrary custom code: a held fixture must cooperate with `req.Context().Done()`/`Err()`. A fixture that does so only demonstrates that cooperative path, not production network interruption. |
| `net/http/client.go:113-143`; `net/http/request.go:175-188` | A custom RoundTripper must be concurrency-safe, avoid modifying the request except consuming/closing its body, and close the **request** body even on errors (possibly asynchronously). Obtained HTTP responses, including 429/503, use nil transport error; redirects/auth/cookies are client-level concerns. Shared fixture counters/synchronization have the same concurrency obligation. |
| `net/http/client.go:285-306,997-1014` | Client can fill an allowed empty nil response body and wrap a body for timeout bookkeeping. The wrapper delegates `Read`/`Close` to the underlying body; it cannot force an uncooperative injected reader to unblock. Cancellation testing at RoundTrip entry does not establish cancellation during response-body reading. |

## C. Count the layer actually observed

- **Logical `Explain` calls:** every application invocation, including invalid
  identity and cooldown refusals. Per `PLAN.md`, the budget unit is an admitted
  reservation, including later encoding/endpoint failures; it is not every
  logical call and not a wire-request counter. Reservation is application
  policy, not an HTTP API property.
- **Client `Do` calls:** explicit application invocations of `Client.Do`
  (`net/http/client.go:603-605`). Pre-Do encoding/request-construction failure
  can consume a reserved slot while producing zero Do/RoundTrip calls.
- **RoundTrip calls:** invocations of the selected client transport; dispatch
  is `net/http/client.go:176-187,206-210,264-266`. A counter in the injected
  transport measures these entries, not Do or Explain calls. One Do may have
  zero entries after client-side rejection (`net/http/client.go:218-234`), or
  multiple entries for redirects (`net/http/client.go:651-685,742-765`).
  Internal transport retries are below this counter. No count here by itself
  measures successful sends, provider processing, billing, or token usage.

### Retries and redirects

- **No blanket “POST never retries” conclusion.** The transport documentation
  describes reused connections, replayability and idempotency
  (`net/http/transport.go:90-97`; `net/http/request.go:1568-1581`). The actual
  retry loop is inside one transport invocation
  (`net/http/transport.go:694-768`). Its `nothingWrittenError` branch checks
  body replayability *before* the idempotency check
  (`net/http/transport.go:858-888`); GetBody alone does not generally make a
  POST idempotent. HTTP/2 separately retries selected pre-header connection/
  stream errors with replay handling (`net/http/http2.go:437-445`;
  `net/http/internal/http2/transport.go:407-444,501-543`). A non-delegating
  custom transport bypasses these mechanisms, even if its counter is one.
- **Client transport errors and status responses differ.** `send` returns
  a RoundTrip error without retrying it; the Do loop returns a send error
  (`net/http/client.go:266-280,742-757`). 429/503 are obtained responses, not
  Do errors (`net/http/client.go:560-576`), and are not redirect statuses
  (`net/http/client.go:514-541`). Those statuses alone do not trigger a
  standard-client retry. A one-entry failure fixture supports no additional
  adapter retry only for that exercised path/configuration.
- **Redirects remain active with a custom transport.** 301/302/303 can change
  the method/drop the body; 307/308 can replay the original body via GetBody
  (`net/http/client.go:514-541,584-592`). Common bytes/string readers acquire
  GetBody automatically (`net/http/request.go:897-901,936-958`). The redirect
  request retains the initial context (`net/http/client.go:676-694`). Default
  policy rejects a next hop when ten requests already appear in `via`
  (`net/http/client.go:845-849`), not after one request. Non-redirect fixtures
  cannot establish a one-hop production guarantee. `ErrUseLastResponse`
  suppresses the next hop while returning the body still open; an ordinary
  redirect-policy error returns it closed (`net/http/client.go:711-738`).

### Response-body boundary

The caller owns closing the **response** body after a successful Do, including
non-2xx responses (`net/http/client.go:560-580`;
`net/http/response.go:59-76`). Header/Do success is not successful body reading
or parsing. A subsequent read error, oversized-body rejection, or parse failure
does not itself re-enter the standard-client send loop
(`net/http/client.go:754-757,997-1014`); any adapter-level retry is separate.
Go does not supply the adapter's size/JSON policy. Redirect intermediates have
distinct bounded-drain/close handling (`net/http/client.go:720-729`).

A Close counter proves invocation of the fixture's Close only, not EOF,
connection reuse, or leak freedom. This installed version documents a
conservative asynchronous drain on Transport body close; neither complete
drain nor TCP reuse is guaranteed (`net/http/client.go:565-572`;
`net/http/response.go:60-68`). Do not turn failure/oversize coverage into a
requirement to drain an unbounded response.

## Claim ceiling for this packet

If the parent's exact finite tests pass, their counters can establish the
exercised per-instance reservation/deadline rules, behavior under the selected
failures and cooperative cancellation, concurrent admissions, and separately
observed body closure. This research neither ran those tests nor certifies
those outcomes.

A socketless, non-delegating custom-transport test does **not** establish:

- production constructor/default-transport behavior, real DNS/TCP/TLS/HTTP/2,
  network retry/replay or redirect destinations/credentials behavior;
- actual network cancellation, response-stream interruption, socket cleanup,
  complete draining, keep-alive reuse, or provider acceptance/billing;
- real clock/suspend behavior, restart persistence, a cross-instance/process
  quota, or a one-request-in-flight semaphore across expiry;
- full-pillar integration, delayed-result revalidation, trading decision
  independence, whole-project correctness, or readiness/G01-G14 promotion.

These exclusions preserve `PLAN.md`'s existing finite scope; they authorize no
new validation, implementation, network exercise, or safety-policy change.
