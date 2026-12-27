# Scoped static review · December 23, 2026

Reviewer: Plato, a fresh native read-only reviewer of this two-name source-test
slice. No file edits, Go/build/test/formatter/validator, network/provider/DB,
service/credential actions or subagents were performed. This is not the formal
Kenny/Buffey/Napoleon/TroyHunt post-handback whole-tree review or readiness
acceptance. Parent integrated this result before freezing/running validation.

**Disposition: no important concrete correctness finding.**

- The direct control compares zero-initialized output to an independently
  written literal object and requires origin=1, destination=0, total=1
  (`internal/source/http_origin_contract_test.go:15–58`). Expectations are not
  decoded from the fixture response by a second call to the same mechanism.
- Every transport entry is recorded before URL matching. The redirect case
  additionally requires the exact unavailable/HTTP 302 error and typed wrapping;
  URL, pacing, missing-header, transport or unexpected-URL failures cannot
  satisfy that combination (`:79–115`; `internal/source/http.go:57–101`).
- Fresh real `NewAPIClient` construction replaces only Transport. Its actual
  CheckRedirect callback remains unchanged; the fixture supplies 302, a valid
  absolute cross-host HTTPS Location and a non-nil body (`:30–48,78–102`;
  `internal/source/http.go:29–38`). Malformed metadata is not the refusal oracle.
- Synthetic markers are in URLs, request authorization, response header and
  valid JSON body. The exact marker-free error and pre-seeded unchanged output
  separately observe sanitization and absence of observable decoding/mutation
  (`:63–74,86–96,104–119`).
- Calls are synchronous with per-test local state, no goroutines or parallel
  subtests; no ordinary/race compatibility or lifecycle defect is apparent.
  The helper directly invokes its injected function and never delegates
  (`internal/source/http_test.go:19–23`). This is inspection, not execution.

## Claim ceiling

The non-delegating fixtures use no sockets and count logical RoundTrip entries,
not wire requests, DNS/TLS behavior, provider receipt or billing. Only one 302
GET redirect path is selected; other status, method and Location variants are
not demonstrated. Body closure is visible in production but **not asserted** by
these tests. The one-second constructor timeouts and suite/parent watchdogs
retain scheduler/resource dependence. This review supplies no ordinary/race
PASS or sandbox attestation; actual receipts and independent saved-file audit
must establish their own narrower observations. Task 14 remains partial.
