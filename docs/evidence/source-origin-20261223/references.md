# Source redirect assertion boundary — references, December 23, 2026

## Scope and evidence status

Research only, under `AGENTS.md` and `PLAN.md:15–55`. This worker writes only
`docs/evidence/source-origin-20261223/references.md`; production code, tests,
runner configuration, receipts and earlier reference packets are not modified.
The conclusions below are static source analysis and an assertion contract,
**not a claim that either new test has run or passed**. No Go invocation, build,
formatter, runner, subagent, runtime/provider request, DB/service action or
credential/`.env` read was performed. Public official documentation was read
through `web.run`; Context7 was not retried. Parent-owned execution and its
separately bounded receipts remain outside this research assignment.

## Exact installed inputs, not an assumed latest Go release

`/usr/lib/go/VERSION:1–2` reads `go1.27.5` and
`time 2026-12-04T21:51:27Z`. The module specifies `go 1.27` at `go.mod:3`.
These are disk observations, not output from `go version`. SHA-256 hashes
computed by static file reads:

| Input | SHA-256 |
| --- | --- |
| `/usr/lib/go/VERSION` | `f520d48b54f58847b062873044811fb9711b45a4b1f2f77902e57b7dfff7d5d9` |
| `/usr/lib/go/src/net/http/client.go` | `ced3428a85206de8de79c10de38d34951e0b9823c0ccb68ff51329d048a1f7b9` |
| `internal/source/http.go` | `7cc73d48125316bab33aea6673e4a77d2bbac92b092c876eb4de550fe5726587` |
| `internal/source/http_test.go` | `4b657704c4d55d1e0ba8bfe16f83ec56c881197a76cbd1c0771901c5f8ab6a77` |
| `internal/source/rpc.go` | `ddacdf48b7aefc1da5556549fbe8d86ea2dd9ff2fcaf313e46d8c23646da5aca` |
| `internal/model/validation.go` | `12df069f6675005b59c04e313c482f8666d7017151c57d27b80f26a570b0dbe9` |
| `go.mod` | `1b400c5eee8d3499390322e31de480eb28891188be8f1b37725b8e50cf650965` |

These hashes identify the local files inspected; they do not authenticate an
upstream distribution or establish which executable the parent's later runner
uses. All installed HTTP line references below mean the hashed
`/usr/lib/go/src/net/http/client.go`, not a moving online source viewer.

### Public official Go documentation

Two distinct documentation pages were consulted on the task's local date,
December 23, 2026. Section anchors are not additional independent sources.

- Version-labelled page: <https://pkg.go.dev/net/http@go1.27.5>.
  Precise sections:
  [Client / CheckRedirect](https://pkg.go.dev/net/http@go1.27.5#Client),
  [Client.Do](https://pkg.go.dev/net/http@go1.27.5#Client.Do),
  [ErrUseLastResponse](https://pkg.go.dev/net/http@go1.27.5#ErrUseLastResponse),
  [RoundTripper](https://pkg.go.dev/net/http@go1.27.5#RoundTripper), and
  [Response / Body](https://pkg.go.dev/net/http@go1.27.5#Response).
  These describe client-level redirect policy above the transport, the sentinel's
  open-body/nil-error result, status codes not independently causing `Do` errors,
  and caller responsibility for a successful response's body.
- Moving page: <https://pkg.go.dev/net/http>. Its version header displayed
  `go1.27.5` when consulted. That URL can change; it is not a pinned source hash
  or proof of the installed bytes. Use the version-labelled links for API
  context and the local hashes/lines for this installed implementation.

No assertion here depends on an unverified latest-release claim or on a
byte-for-byte match between online documentation and the installed tree.

## Why replacing only RoundTripper preserves the redirect boundary

The installed `Client` places redirect policy above the single-transaction
transport (`client.go:39–41,60–79,113–143`). Its `Do` calls `do`
(`603–605`), which sends through `c.send` (`742–755`); `c.send` selects
`c.Transport` when non-nil (`176–187,206–210`), and the lower send function
calls its `RoundTrip` (`264–266`). Therefore a non-delegating in-memory
`cooldownRoundTripper` can synthesize a response while the real `Client.Do`
redirect loop still executes. The existing adapter for that function type is
`internal/source/http_test.go:19–23`.

Keep `NewAPIClient`'s actual callback, which returns the exact
`http.ErrUseLastResponse` sentinel (`internal/source/http.go:29–38`). Do not
replace `Do`, call the recorder directly, install a different redirect policy,
or make the recorder itself follow redirects. The recorder must return a
non-nil response and nil transport error for the intended 302: HTTP status is
not a transport failure (`client.go:119–128,266–283,556–580`). Provide an
explicit non-nil response body rather than relying on the empty-body repair
cases at `285–300`.

For an initial GET with status 302, the installed redirect classifier selects
a further GET without a body (`client.go:514–527`). A **nonempty, parseable
absolute `Location` pointing to the different fixture destination** makes that
redirect actionable. The client parses it and constructs the upcoming request
(`654–685`), copies headers and sets the referer (`696–710`), then invokes
`CheckRedirect` (`711`). It checks the sentinel by direct equality, not by
`errors.Is` (`716–718`): the exact sentinel returns the prior response with a
nil error before another `c.send` (`742–745`). A wrapped sentinel is not the
same branch.

This location requirement matters: a 302 without `Location` returns the
response without consulting the callback (`client.go:655–660`), while an
unparseable location takes an error path (`662–665`). Merely observing status
302 and zero destination calls would not distinguish those cases. Header
construction before the callback also is **not** evidence of a transmitted
redirect request.

## Response-body ownership and Nerau's status-derived error

There are two different body responsibilities:

- The transport owns consuming/closing the **request** body, including on
  errors; a conforming recorder must honor that contract for any non-nil request
  body (`client.go:130–140,574–576`). This is not ownership of the response.
- With exact `ErrUseLastResponse`, the client returns the **response** body
  without closing it (`client.go:65–75,496–500,711–718`). With an ordinary
  redirect-policy error, it instead closes the previous response body and
  returns a `url.Error` (`720–738`). The sentinel is not itself a `Do` error.

Nerau calls `c.HTTP.Do`, distinguishes transport/context errors, and defers
`res.Body.Close` only after a nil `Do` error (`internal/source/http.go:82–89`).
For 302, its non-2xx branch returns a wrapped unavailable error before JSON
decoding (`100–105`). The sentinel text is defined at
`internal/model/validation.go:10–12`, so the required result is exactly:

```text
required data unavailable: HTTP 302
```

Thus the 302 body must be closed by `getJSON`'s defer, not by the sentinel
branch in `Client.Do`. An optional close-count observation after `getJSON`
returns can check fixture cleanup. It does not separately measure whether the
body was open at the exact instant `Do` returned; that ownership conclusion
comes from the cited installed source. If a client timeout wraps the returned
body, `cancelTimerBody.Close` forwards to the underlying closer and stops its
timer (`client.go:301–306,1011–1014`). Neither closure observation nor source
inspection establishes real persistent-connection draining/reuse.

## What the new reached-origin oracle must distinguish

The existing `TestHTTPDoesNotFollowRedirectOrEchoCredentials`
(`internal/source/http_test.go:261–272`) creates two loopback servers and
checks only non-nil error, absence of its dummy marker, and zero destination
calls. It does not count origin entries or require unavailable identity plus
an exact 302-derived message. Consequently its assertions could also accept
a pre-response failure. This is a structural gap identified by reading the
test, **not evidence that such a failure actually occurred**.

The two new top-level assertions specified in `PLAN.md:17–22,39–55` close that
particular gap only if all these observations are required together:

| Assertion | Required observations | Distinguishing value |
| --- | --- | --- |
| `TestFollowup20261223SourceHTTPDirectControl` | Fresh constructor client, `getJSON`, direct 200 fixture, decoded object equals an independent, nonzero literal expectation; total entries = 1, exact origin entries = 1, destination entries = 0. | Demonstrates that the admitted fixture can actually traverse transport and decode, rather than declaring every request unavailable. |
| `TestFollowup20261223SourceHTTPReachedRedirect` | Separate fresh constructor client; exact origin returns 302 with the valid different-destination `Location`; total entries = 1, exact origin entries = 1, destination entries = 0; `errors.Is(err, model.ErrUnavailable)` and exact text above; no dummy URL/header/body marker in the error. | Ties refusal to an obtained origin response and Nerau's status branch, not simply to an absent destination call. |

Count **every** transport entry before routing it. Match the entire intended
URL, not just a hostname. Reject all unmatched requests without delegation to
`http.DefaultTransport` or another dialer. Total entries prevent an unexpected
third URL from escaping destination-only accounting. All values remain dummy
and all URLs HTTPS `.invalid`; those names alone are not network isolation.
The safety property is the recorder's non-delegation, with execution isolation
belonging to the parent's separately scoped validation (`PLAN.md:41–53,79–101`).

A fresh `NewAPIClient` has fresh pacing maps (`internal/source/http.go:29–38`).
HTTPS with a hostname passes the scheme predicate
(`internal/source/http.go:57–60`; `internal/source/rpc.go:157–168`), but URL,
context, admission, and request-construction failures still precede transport
(`http.go:53–82,111–152`). Many of those return the same unavailable sentinel.
They cannot meet **both** origin-once and the exact `: HTTP 302` suffix. A
`Do`/transport error after an entry maps to `: HTTP transport failed` when
the context is still active, or returns the context error when it is not
(`82–88`). An ordinary redirect callback error likewise takes an error path,
not the required status branch. This discrimination follows from source; no
mutation run or manufactured failing test was performed.

## Explicit limits and counts

Even a future passing pair would establish only the constructor/getJSON
contract for this injected direct-200 and cross-destination GET-302 fixture.
It would **not** establish:

- Real-network retry behavior, DNS resolution, TCP connectivity, TLS handshake
  or certificate validation, proxies, HTTP/2, or transport connection reuse:
  the injected transport replaces those mechanisms.
- Credential propagation or non-propagation on an actual wire. Dummy headers
  seen by the recorder are in-memory observations; destination-zero is no
  destination transport entry for this fixture, not a universal wire claim.
- Unknown redirect variants: 301/303/307/308, POST/body replay, relative,
  same-host/subdomain, scheme-changing, missing/malformed locations, chains or
  loops. Installed source contains additional branches (`client.go:514–541,
  654–710`), but this 302 fixture is not executed coverage of them.
- Paced throttling correctness, other source-field contracts, real provider
  availability/rate limits/billing, paper capture, startup cleanup, whole-tree
  validation, trading readiness or formal acceptance (`PLAN.md:104–112`).

Count observations are deliberately narrow: `source-before.sha256` has **169
rows**, the plan's source/module/SQL inventory, not 169 tests, Go files, or
passed checks. The inspected existing `internal/source/http_test.go` has **nine
top-level `func Test` declarations** (`40,105,156,204,217,234,241,261,274`);
it also has subtests. Neither number is a repository-wide test count or an
execution result. The plan names **two new top-level tests**, not two observed
passes. This worker ran **zero tests/builds** and does not add its observations
to historical source/pass counts or attest to the parent's later receipts.
