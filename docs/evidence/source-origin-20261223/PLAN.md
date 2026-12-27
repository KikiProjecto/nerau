# Source HTTP reached-origin contract — December 23, 2026

## Authority and exact assignment

The user has requested “CONTINUE ALL!!!!” after completion of the bounded
advisor-budget packet. This is a new, independent Task14a/C08 assertion slice,
not a replay of G01, an extension of the spent Task15b allowance, a production
fix, or a readiness grant. The December 23 follow-up plan's candidate 1 is now
assigned here. Baseline HEAD: `0bba35fd0ce5e6fb019bd18133571147cb2f71eb`, dirty `main`; preserve the complete
intake inventory in `baseline-status.txt`, 169 source/module/SQL entries in
`source-before.sha256`, and every file of the sealed advisor packet listed in
`preserved-advisor-packet.sha256`. The pre-existing `nerau research` PID 1803
is unrelated and must remain untouched.

## File ownership and finite work

- One implementation worker owns only
  `internal/source/http_origin_contract_test.go`, a new file. Existing helpers,
  production adapters, risk/trading code, old tests and dependencies are read
  only. Two exact top-level functions, no subtests:
  `TestFollowup20261223SourceHTTPDirectControl` and
  `TestFollowup20261223SourceHTTPReachedRedirect`.
- One reference worker owns only `references.md` in this new packet. Read the
  installed Go 1.27.5 source and, if useful, public official Go documentation;
  no Context7 retry, runtime provider, credentials, downloads or other edits.
- A fresh scoped reviewer is read only after implementation settles. It is not
  Kenny/Buffey/Napoleon/TroyHunt's formal post-handback whole-tree acceptance.
- A later independent auditor may own only `audit.py` in this packet and read
  saved artifacts. It must run no Go, formatter, runner, provider or DB action.
- The parent owns all other files in this packet and additive dated pointers in
  `docs/test-readiness-20261215/{README,research}.md` and
  `docs/test-readiness-20261215/tasks/{plan,todo}.md`.

All other files, previous packets, specialist plans, G01–G14, the 205-row ledger
and unresolved G02/G03/G05/G06 decisions are outside the write scope. Tasks 14,
15 and all wider readiness claims remain partial. No external CLI handback or
formal four-owner review is invented or substituted by these workers.

## Assertion contract

Exercise `NewAPIClient` and `getJSON`; replace only the HTTP transport with a
non-delegating in-memory recorder, using the existing `cooldownRoundTripper`.
Keep the actual constructor redirect callback and a fresh client for each test.
Use HTTPS `.invalid` origins, dummy values only and no sockets/loopback servers.
A direct 200 control must decode the independent literal expected object,
reach the exact origin once and reach the destination zero times. The 302
fault must reach the origin once, reach the different destination zero times,
return `errors.Is(err, model.ErrUnavailable)` and exactly the sentinel text
plus `: HTTP 302`, without echoing the synthetic URL/header/body marker. A
pre-response URL/pacing/transport failure must not satisfy the fault oracle.
The recorder rejects all other URLs without real-network fallback. Count total
transport entries too so unmatched requests cannot hide behind zero destination
calls. Optionally observe response closure; no wire-level or billing claim.
No production policy change is authorized if an assertion fails: preserve the
first failure and separately scope the fix.

## New explicit validation allowance — two Go invocations, no retries

Exactly one ordinary invocation followed, only on success, by one race
invocation in `./internal/source`, using this exact selector:

```text
^(TestFollowup20261223SourceHTTPDirectControl|TestFollowup20261223SourceHTTPReachedRedirect)$
```

Expected per mode: two distinct named RUN/PASS pairs and one package PASS;
zero failures, skips, duplicate/extra/missing names, or stderr. No old test or
spent selector is selected. These assertions add reached-origin/status and
independent positive-control evidence, rather than renaming an older negative.
The exact argv, tool/input/source/snapshot hashes, expected names, limits and
allowed environment are frozen in `scope.json` before either invocation.
No failed phase can be retried, rewrapped, cache-result-reused or subdivided.
Static saved-file hashing/auditing is not a third Go allowance.

Formatting: one `gofmt -w` and one `gofmt -l` on the single assigned new file.
One final `git diff --check`. Full project build/test/vet and old packet
validators/runners are not authorized by this plan. No manufactured RED run.

## Isolation, resources and stop conditions

Use installed tools and cached modules only; no provisioning. Fresh disk-backed
source snapshot/cache at `/var/tmp/nerau-source-origin-20261223.scratch`, never
RAM-backed `/tmp`; never delete or reuse another scope's caches. Bubblewrap
unshares network, user, PID, IPC and UTS namespaces, drops capabilities, clears
the inherited environment and mounts the frozen source and module cache read
only. No host HOME, ignored config or credentials are mounted. Proxy, checksum
network, toolchain auto-download, telemetry, GOENV and workspaces are disabled.
All tested HTTP uses the injected transport with no sockets.

Before each build require 2 GiB available RAM and disk; use `-p=1`,
`GOMAXPROCS=2`, soft `GOMEMLIMIT=512MiB`, `-mod=readonly -buildvcs=false
-vet=off -json -count=1 -timeout=60s`; the second mode adds `-race`.
Parent deadline 600 seconds plus five seconds to force termination. Save the
one-shot start, actual argv, resources, stdout/stderr, exit and name multiset
for each mode. Stop on drift, missing dependencies/tools/isolation, resource
floor, unexpected effects/names/skips, a timeout or any failed check.

No runtime provider calls, keys, signing, transactions, funded wallets,
credentials/.env access, database operations, service changes, provisioning,
deployment, gate changes or trading. Public official documentation retrieval
by the reference worker is research only, never a runtime/provider test.
Rollback is a later explicit path-bounded change, never shared-tree cleanup.

## Completion and next boundary

Bind only this new test file to its new receipts. Preserve December 14–16
counts and prior source/experiment cutoffs, and the sealed December 23 advisor
packet. This slice can complete only the missing source redirect assertion;
paced throttling, source-field contracts, paper partial-capture and startup
cleanup branches remain distinct work. Frozen owner decisions, actual provider
or DB evidence, full-project validation and the required external handback/
four-owner review are not supplied by a passing injected-transport fixture.
