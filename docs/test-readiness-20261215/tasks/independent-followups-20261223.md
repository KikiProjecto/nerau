# Independent local follow-ups · December 23, 2026

**Planning only; no implementation or validation authorization.** This is a
parallel follow-up plan, not a dependency or blocker for the parent's Task15b
advisor-budget work. No source, test, formatter, build, archived runner or
receipt verifier was executed or changed for this document. Source inspection
and input hashing are not test results. No graph tools are exposed in this
session; evidence below comes from narrow local source/test inspection.

## Boundary and intake

- Read `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, `ROADMAP.md`,
  `docs/test-readiness-20261215/tasks/{todo,plan}.md` and relevant WP00/WP01/WP03
  sections of `docs/next-phases-20261215/foundation.md`.
  `ROADMAP.md:16–23,38–42` supplies the later bounded-local-work authority;
  `AGENTS.md:102–108` and `ROADMAP.md:84–107` retain the exhausted G01 boundary.
- Observed revision: `main`, HEAD `0bba35fd0ce5`. Intake already had modified
  `internal/ai/xingchi.go`, untracked `internal/ai/xingchi_budget_test.go` and
  untracked `docs/evidence/advisor-budget-20261223/`. Preserve all of these and
  any concurrent parent changes. This is not a request for a clean checkout.
- Only this planning file is written. No advisor/admission changes, Go-reference
  research, external-handback search, repeated four-role preflight, other
  agents, credential files, external services, downloads or runtime operations
  were used. Existing receipt descriptions were read, not independently
  revalidated. Their historical results are not new December 23 results.
- All three candidates below are **unfinished assertion contracts**, not
  claims that their production mechanisms are missing or broken. Each can be
  implemented as a new test file only; a production defect, if exposed, needs
  a separately bounded fix. None changes gates, thresholds or trading policy.

| Rank | Independent slice | Proposed sole write path for a future assignment | Why unfinished / value |
| --- | --- | --- | --- |
| **1 — next** | Task14a/C08: reached-origin redirect refusal | `internal/source/http_origin_contract_test.go` | Distinguishes an actual HTTP 302 refusal from an earlier transport failure; no production edit, socket, journal or Task15b path needed. |
| 2 | Task29/C18: partial capture retains exactly the opening frame | `cmd/nerau-paper/partial_capture_contract_linux_test.go` | Replaces newline-count and missing-or-null ambiguity with literal byte and explicit-presence oracles. |
| 3 | Task09a: cleanup callback returned alongside constructor failure | `cmd/nerau/startup_partial_resource_test.go` | Pins a supported but unexercised partial-acquisition branch without real stores or recovery integration. |

These proposed files and the six proposed top-level test names below were
absent at inspection. Each file has one future writer; existing source/test
files are read-only inputs. The candidates are mutually path-disjoint and
outside Task15b. `cmd/nerau` nevertheless compiles AI dependencies: any future
receipt must bind the settled parent snapshot rather than claim dependency
independence from an in-progress edit.

`tasks/plan.md` and `tasks/todo.md` below are shorthand for the files under
`docs/test-readiness-20261215/tasks/`; all source references are repository-relative.

## 1. Source redirect: prove the refusal reached its intended boundary

**Exact current evidence.**

- `internal/source/http.go:29–38` installs the no-follow redirect policy;
  `:53–88` performs URL/pacing/request/transport work first; `:100–106` returns
  the status-specific unavailable error or decodes a successful body.
- `internal/source/http_test.go:261–271` asserts a nonnil error, absence of a
  synthetic marker in that error, and zero destination calls. It neither
  counts origin calls nor requires the HTTP 302 error. A pre-response failure
  could therefore satisfy its negative assertions.
- `docs/evidence/offline-boundaries-20261215/README.md:7–13` explicitly records
  that limited C08 result and the missing origin/status check. The December 16
  packet covers **builder**, not source-client, tests
  (`docs/evidence/redirects-20261216/README.md:3–9,34–36`).
  `tasks/plan.md:118` and `tasks/todo.md:27` retain the source-client gap.

**Smallest change.** Add only the proposed source test file, using the existing
`cooldownRoundTripper` helper (`internal/source/http_test.go:19–23`). Exercise
`NewAPIClient` and `getJSON`, replacing only the transport with an in-memory
recorder. Keep the constructor's actual redirect policy. Do not copy the
request/redirect implementation into the test or edit builder tests.

**Independent positive oracle.** A direct 200 response from a synthetic origin
contains a fixed literal object. Require successful decode to the exact
expected value, exactly one origin transport entry and zero destination
entries. Use a fresh client per case so pacing history cannot cause an early
refusal. The recorder must reject every unlisted URL without network fallback.

**Independent fault oracle.** The recorder returns 302 and a Location pointing
to a different synthetic origin. Require exactly one original request, zero
redirected requests, `errors.Is(err, model.ErrUnavailable)`, and exact error
text `model.ErrUnavailable.Error() + ": HTTP 302"`. Require the synthetic
request marker absent from the error. A transport error or URL/pacing rejection
must fail this oracle, not count as a redirect pass. The literal status and
call trace, not the production error classification alone, establish reach.

**Dependencies / stops.** No new policy, clock seam, provider, signing key or
DB. Use only dummy request data and an injected transport; no loopback server
is necessary. Stop if satisfying the case needs a changed URL/redirect policy,
a real transport, a shared helper edit or another owner's path. This closes
only the source redirect assertion gap; paced-throttling proof and all field
contracts remain separate unfinished work.

**Proposed finite selectors — NOT RUN / NOT APPROVED.** Package
`./internal/source`; two top-level tests, no new `t.Run` sites:

```text
^(TestFollowup20261223SourceHTTPDirectControl|TestFollowup20261223SourceHTTPReachedRedirect)$
```

## 2. Partial paper capture: exact open-only bytes and explicit unknown state

**Exact current evidence.**

- `cmd/nerau-paper/main_linux.go:150–165` opens and closes the journal;
  `:166–189` calls the collector and returns on its error **before** recording
  the supplied observation. `internal/paperjournal/journal_linux.go:738–748`
  writes the opening frame when the journal is created.
- `cmd/nerau-paper/main_linux_test.go:215–229` returns a populated fixture plus
  an error and checks exit 30, false acknowledgment/state and a nil cash
  lookup. It has no collector counter and checks only one newline. Missing
  `cash_lamports` also satisfies that map lookup; arbitrary non-newline bytes
  after the opening frame also satisfy the newline count.
- `internal/paperjournal/journal_linux.go:58–84` defines explicit null financial
  fields and the V2 refusal envelope. The independent literal valid V2 input
  and journal are already retained at
  `cmd/nerau-paper/main_linux_test.go:442`; the mutable-input helper at `:68–81`
  changes the run/mint, so its output must not be compared to an unmodified
  golden journal.
- `docs/evidence/offline-boundaries-20261215/README.md:9,13` states exactly the
  missing full-frame and call-count checks. `tasks/plan.md:183` and
  `tasks/todo.md:51` retain them. Completed lost-output/recovery examples are
  not this collector-error boundary and are not proposed for rerun.

**Smallest change.** Add only the proposed Linux test file. Use a fresh copy of
an unchanged literal V2 fixture, its matching run-ID directory and the existing
in-process `runWith`/report helpers. Freeze the expected opening line, including
its final newline, from the literal journal independently of the runtime
journal encoder. Do not call `paperjournal.New` or its digest implementation
to manufacture the expected bytes. No journal or CLI production edits.

**Independent positive oracle.** Within the new test, one control invocation
returns the populated synthetic capture with nil error. Require one injected
collector call, exit 20/HOLD, true durable acknowledgment and the exact complete
three-frame literal journal. This proves collection and persistence were
reachable; it is a control, not a new claim about provider observation.

**Independent fault oracle.** In a second private temporary namespace, return
the same populated capture with a synthetic error. Require one collector call,
exit 30/FAIL, false `action_allowed`, `durable_ack` and `state_available`, and
`receipt_scope=NO_DURABLE_RECEIPT`. Require each of `state_digest`,
`cash_lamports`, `position`, `network_fees_lamports` and
`realized_paper_pnl_lamports` to be **present and JSON null**, not absent or
zero. Require full journal bytes equal to exactly the one golden opening line:
no observation, close frame, partial suffix or extra bytes. Require
`contract_version=2`, `evidence_policy=NORMALIZED_ONLY`,
`source_bytes_retained=false` and `source_bytes_verified=false`.
The existing report helper's one-JSON-value assertion is retained
(`cmd/nerau-paper/main_linux_test.go:84–109`).

**Dependencies / stops.** Linux fixture-file semantics only; no provider
collector, real credential loader, child process, resume or reconcile call.
Inject only the existing dummy test loader and capture. Two collector calls
maximum across the control/fault pair; no HTTP calls. Temporary files belong
only to the proposed test. Stop on platform mismatch, fixture mutation/identity
drift, any actual acquisition, or need to alter report/journal semantics.
Actual V2 recovery and platform applicability stay outside this slice.

**Proposed finite selector — NOT RUN / NOT APPROVED.** Package
`./cmd/nerau-paper`; one top-level test, two fixture invocations and no new
`t.Run` sites:

```text
^TestFollowup20261223PaperPartialCaptureContract$
```

## 3. Startup: retain cleanup ownership when acquisition returns an error

**Exact current evidence.**

- `cmd/nerau/main.go:105–114,119–130` registers each nonnil cleanup callback
  **before** checking the constructor error. This already supports cleanup
  returned alongside failure. `:137–141` must not assemble tasks after such a
  failure. `cmd/nerau/app.go:54–77` joins tasks and preserves parent cancellation.
- `cmd/nerau/startup_test.go:103–145` has a seven-case owned-resource matrix,
  but its Redis and PostgreSQL failure branches return `nil, nil, failure`.
  Their expected traces at `:108–113` do not exercise cleanup-plus-error.
  `:155–179` already covers a worker join and reverse cleanup; do not present
  that completed behavior as newly missing production code.
- `docs/evidence/verification-20261215/test-index.tsv:21` indexes the current
  constructor test as integrated; `docs/test-readiness-20261215/test-evidence.csv:20`
  records the earlier seven-subtest ordinary/race evidence with its older
  source line. Neither adds the absent constructor-return variant.
  `docs/next-phases-20261215/foundation.md:29–32` explicitly requires cleanup
  returned with an error; `tasks/plan.md:97` / `tasks/todo.md:22` leave Task09
  partial. This proposal does **not** implement the recovery barrier.

**Smallest change.** Add only the proposed startup test file. Reuse the
in-memory `startupConfig` (`cmd/nerau/startup_test.go:17–27`) and injected
`applicationConstructors`. Fake store pointers are inert handles; their only
operations are counting cleanup callbacks. No `productionConstructors`,
`assembleTasks`, store constructor, real store method or environment loading.

**Independent positive oracle.** Construct both fake resources and two
barrier-held workers. Observe both starts, cancel the parent, then release
the workers in a controlled order after each has observed cancellation.
Require no cleanup/return before release, then exact trace
`redis → postgres → assemble → controller-started → pipeline-started →
controller-joined → pipeline-joined → close-postgres → close-redis`, each
close once. The current runner returns parent
`context.Canceled`, **not nil success**. This control checks that the recorder
can observe the real startup/runner path rather than only early refusals.

**Independent fault oracles.**

1. Redis returns an inert handle, a counting cleanup and a unique error.
   Require exactly `redis → close-redis`, the original error identity,
   and zero PostgreSQL factory, task assembly or worker calls.
2. Redis succeeds; PostgreSQL returns its inert handle, cleanup and another
   error. Require exactly `redis → postgres → close-postgres → close-redis`,
   the original PostgreSQL error identity and zero task/worker calls.

Use independent literal traces and barrier synchronization, not wall-clock
sleeps or traces derived from the implementation. Preserve the existing
successful/failure test declarations and their historical evidence.

**Dependencies / stops.** No schema, real target, principal, recovery inventory
or G02/G03/G05/G06 decision is needed for these fake callback contracts.
Compilation depends on the final parent tree, so rebind its snapshot before
any future validation. Stop on a needed shared-path edit, real store access,
new startup/recovery policy, cleanup failure or unmatched event. A failed
oracle is evidence for a separately assigned fix, not permission to expand
into durable startup or runtime ownership.

**Finite selectors — NOT RUN / NOT APPROVED.** Package `./cmd/nerau`;
three top-level tests, no new `t.Run` sites:

```text
^(TestFollowup20261223StartupCleanupPositive|TestFollowup20261223StartupRedisErrorCleanup|TestFollowup20261223StartupPostgresErrorCleanup)$
```

## Decision boundary and future receipt contract

**Recommend candidate 1 next:** it eliminates a security-relevant vacuous
negative using one test-only path, in-memory effects and two finite names. It
has the smallest fixture surface and no semantic dependency on advisor budget,
startup policy or observation persistence. Candidate 2 is next for stronger
unknown-state/persistence evidence; candidate 3 completes a narrowly missing
constructor-fault branch. Do not dispatch any of them from this plan alone.

Locally implementable after a path assignment: the three test files and their
independent expected values. **Owner-input-only extensions are not substitutes
for these local edits:** G02's historical population/export, G03's simulation
coverage contract, G05's accounting policy and G06's actual writers/principals
remain frozen outside scope. Only their responsible owners can supply the
missing decisions/evidence. Likewise a durable recovery barrier needs its
separate approved protocol/target scope; source-field semantics need their
accepted field contract; actual provider or DB evidence needs explicit grants.
No local golden fixture supplies those facts or advances readiness.

## Follow-up: synctest wait behavior

The positive test's blocking channel operations are all on channels created
inside `synctest.Test`; the startup goroutine and both task goroutines are
started from inside that bubble. Both workers now explicitly observe
`ctx.Done()` before waiting on their separate release channels. The test
records both starts and joins, checks that cancellation alone does not return
or close either resource, then releases controller before pipeline and checks
reverse cleanup. Go's [`testing/synctest` documentation](https://pkg.go.dev/testing/synctest)
defines a receive on a bubble-created channel as durably blocking. When all
bubble goroutines are durably blocked and no timer can advance them,
`synctest.Test` reports a deadlock by panicking. It also waits for bubble
goroutines to exit before returning. The official [Go 1.25 release notes](https://go.dev/doc/go1.25)
confirm `testing/synctest` is generally available in that release.

Applied to the current fixture, missing a worker start leaves the test waiting
on a bubble channel; that should reach the synctest deadlock diagnostic rather
than an ordinary real-time hang. After cancellation, the two explicit release
channels hold task completion until the test opens them, and the buffered
result channel lets the startup goroutine publish its return. This source
research supports the fixture's deterministic synchronization design; it does
not prove compilation or runtime behavior for this checkout. The earlier
unbounded-wait concern is narrowed to diagnostic quality: no local timeout
message is provided for a missing start, but the bubble itself has a deadlock
failure path. No code or validation was run for this note.

The source-origin, paper-capture and startup follow-up files are now present in
the shared checkout. This changes their status from proposed edits to
unvalidated local edits; it does not create test authorization. Candidate 1's
separate first ordinary attempt is already recorded as a timeout in
`docs/evidence/source-origin-20261223/README.md`; do not replay it under this
note. The other five declarations have no execution evidence here.

This note's rank 1 is the source redirect assertion. The later
[development-contract implementation cards](/home/kiki/Developments/nerau/docs/development-contracts-20261223/implementation-cards.md)
recommend the paper partial-capture assertion as a separate candidate. These
are local rankings in separate planning packets, not a shared selection or
ordering decision; neither authorizes either candidate. A future coordinator
must select one exact path and freeze its own fresh finite budget before work.

Before any future run, the parent must assign the exact tool/binary and settled
source identities, environment, receipt directory, expanded expected names,
ordinary/race disposition, resource/time ceiling and allowed temporary writes.
The six top-level names are present but unexecuted by this follow-up work.
Freeze finite selectors without a broad prefix; reject unexpected names, skips,
actual network/DB activity or unapproved child processes. Compare **effects as
well as names** against spent G01 and other receipts; renaming alone never
creates a new grant. No retry, cache reuse or archived runner is authorized here.
Keep the first failure and stop rather than widening the selection. Any
required repository-wide build/test obligation remains open and separately
scoped. These results would establish only the listed local assertions, not
whole-project, provider, persistence, platform or trading readiness.

### Inspected source identities

SHA-256 observations bind the line references above; they are not validation
receipts. Rebind references if these inputs change before assignment.

| Input | SHA-256 |
| --- | --- |
| `internal/source/http.go` | `7cc73d48125316bab33aea6673e4a77d2bbac92b092c876eb4de550fe5726587` |
| `internal/source/http_test.go` | `4b657704c4d55d1e0ba8bfe16f83ec56c881197a76cbd1c0771901c5f8ab6a77` |
| `cmd/nerau-paper/main_linux.go` | `c1277118fcb64684636f71cd05fe56eb4e368381dfcd31b1878f455fefa53666` |
| `cmd/nerau-paper/main_linux_test.go` | `8570d9a6cdc4eb00704e0e16ac1a3df0d06e1f94af2841f7370f84e36d4cf02f` |
| `internal/paperjournal/journal_linux.go` | `b3c12db42e9b984fb6db67f20bd7e8f39f96f350e469d76a4ae3f6675755d411` |
| `cmd/nerau/main.go` | `9e38a9f37483e206f0a13dd7a8d26716bc24de3402f3767c8eaadd14c1e33ab5` |
| `cmd/nerau/startup_test.go` | `5d916a70510ce325e6756c0152b4eebb1735e708d759afeef55964a4ce6c8640` |
| `cmd/nerau/app.go` | `b8bf46ef7ab9cb9c63baf0b4f593daf5b0d5ba36621bff894bba14e93d90da57` |
