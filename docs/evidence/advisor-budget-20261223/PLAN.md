# Advisor request-budget slice — December 23, 2026

## Assignment and preserved boundaries

Task **15b**, WP03 optional advisory HTTP request budget only. The latest user
request, “CONTINUE OTHER PARTS AND EVERY UNFINISHED PARTS”, authorizes this
independent bounded local continuation. Implementer: the current Codex session.
No named specialist approval or external CLI handback is asserted. Baseline:
`0bba35fd0ce5e6fb019bd18133571147cb2f71eb`, clean `main`; the preceding commit
changes only documents and saved evidence. Source identities are preserved in
`source-before.sha256`. The existing `nerau research` process is not this test
and will not be touched.

The current adapter reserves a slot before encoding or HTTP transport, with
one attempt per minute **per Xingchi instance**, including failed attempts.
Keep that policy. At the exact stored deadline a new attempt is eligible;
refusals and completion must neither refund nor slide that deadline. Invalid
chain/mint is refused before reservation; encoding/endpoint failures follow
reservation. This is an attempt-rate limit, not a persisted/global quota, a
provider-eligibility decision, or a one-request-in-flight semaphore.

## Exact write ownership and implementation

Only this session writes:
- `internal/ai/xingchi.go`: a private immutable clock seam; use one sample while
  holding the existing mutex for both comparison and the new deadline. Real
  construction uses `time.Now`; preserve the nil-clock fallback for existing
  same-package fixtures. No config, payload, endpoint, parser or risk change.
- `internal/ai/xingchi_budget_test.go`: new deterministic, socketless tests for
  exact expiry, failures, invalid identity, cancellation and concurrent callers.
- `docs/evidence/advisor-budget-20261223/*`: this scope and immutable receipts.
- `docs/test-readiness-20261215/{README,research}.md` and
  `docs/test-readiness-20261215/tasks/{plan,todo}.md`: additive dated pointers,
  with task 15 remaining partial and earlier counts kept at their old cutoff.

The user subsequently explicitly requested parallel specialist work. Dalton owns only
`references.md` in this packet; Faraday owns only
`docs/test-readiness-20261215/tasks/independent-followups-20261223.md`; a later
independent evidence-audit worker may own only `audit.py` in this packet.
The parent owns the Go files, scope, runner, results and readiness-index edits.
Boole performs a read-only scoped code review, not the formal four-owner review.
No shared files are delegated for writes. The graph tools are not exposed in
this session's available MCP resources/tools, so implementation and consumers
were inspected directly. Prior completed reviewers are not restarted.

## New finite validation budget (not G01)

Exactly **two new Go test invocations**, ordinary then race, selected by these
five previously absent top-level names in `./internal/ai` only:

1. `TestXingchiBudgetExactMinuteBoundary`
2. `TestXingchiBudgetFailureRetainsAttempt`
3. `TestXingchiBudgetInvalidIdentityDoesNotReserve`
4. `TestXingchiBudgetCancellationRetainsAttempt`
5. `TestXingchiBudgetConcurrentSingleAttempt`

Freeze their full subtest name multiset and source/tool/runner identities in
`scope.json` **before either invocation**. The wrapper records the exact argv,
creates a per-mode one-shot start record, preserves stdout/stderr and exit even
on failure, verifies the expected name multiset, and stops on the first failure.
No failed invocation can be retried under this budget. These new test effects
are independent of the exhausted G01 strict-model selection. No old test is
selected, and no prior result, wrapper or cache is reused as test evidence.

Formatting allowance: one `gofmt -w` and one `gofmt -l`, restricted to the two
assigned Go files. One final `git diff --check`. Static receipt/hash inspection
is not permission to execute another Go test. This is added regression coverage,
not a claim of a pre-existing functional defect: no manufactured RED result or
full-suite run is included. A fresh scoped read-only reviewer may inspect the
diff but must run no command and edit no file.

Use the installed Go 1.27.5 toolchain and cached modules without provisioning.
Both invocations run in a fresh Bubblewrap network/PID/user/IPC/UTS namespace,
read-only source snapshot, read-only module cache and empty environment. Test
HTTP clients use only injected RoundTrippers; no sockets, credentials, keys,
signing, providers, DB, service control, paper capture or live trading.
Go proxy, checksum network, toolchain download, workspace, telemetry and GOENV
are disabled. Source snapshot and caches live on disk under
`/var/tmp/nerau-advisor-budget-20261223.scratch`, **never RAM-backed /tmp**.

Before each build require at least 2 GiB available RAM and 2 GiB disk space.
Limit compilation to `-p=1`, `GOMAXPROCS=2`, `GOMEMLIMIT=512MiB` (soft runtime
memory target, not an OS cap), test timeout 60 s, parent timeout 600 s plus
5 s forced termination. Record observed resources. Do not delete another
scope's cache. Stop on drift, missing dependency/toolchain, isolation failure,
unexpected skip/name/effect, timeout or a failed check; retain the first result.

## Expected observations and remaining work

Fixed injected time, not sleeps, establishes t=0, minute−1 ns, exact minute,
immediate repeat, second-minute−1 ns and exact second minute. Failure variants
cover invalid encoding and endpoint, transport error, HTTP 429/503, unreadable
and oversized bodies, and malformed response; each consumes its slot, returns
no advice, makes no retry and becomes eligible only at the next deadline.
Invalid identity makes no request and does not consume the clock/slot. A
canceled in-flight request retains the reservation. Among 32 simultaneous
callers, 31 refuse while one injected transport is held; exactly one attempt
is made and completion does not refund it. Body closure is observed separately.

Task 15's full pillar integration, deterministic decision independence and
post-delay evidence/settings/risk revalidation remain unfinished. Production
constructor/provider behavior, global/persisted spend control, restarts and
whole-project correctness are not demonstrated. G01–G14 and all 205 historical
rows retain their prior dispositions. The external CLI return and formal
four-owner whole-tree review are still missing. No readiness is promoted.

Rollback is a later path-bounded change to this diff, never a reset/cleanup of
the shared checkout. Receipts and failed attempts must remain preserved.
