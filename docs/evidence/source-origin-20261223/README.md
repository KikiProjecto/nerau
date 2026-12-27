# Source HTTP reached-origin evidence · December 23, 2026

**STOPPED: ordinary command exited 124 at its 600-second deadline, before any
JSON test event. Race and independent saved-evidence audit were NOT RUN.**
The new test file is formatted and statically reviewed, but its build/test
success is **not established**. No readiness or assertion-gap closure follows.

## Assignment and implementation

The [assignment](PLAN.md) is a new Task14a/C08 test-only continuation, not reuse
of G01 or Task15b's exhausted grants. The existing dirty checkout and completed
advisor packet are preserved. No production source, redirect policy, gate,
threshold, provider permission or readiness disposition changed.

`internal/source/http_origin_contract_test.go` adds exactly two names:

- `TestFollowup20261223SourceHTTPDirectControl`: actual constructor/getJSON
  path, direct 200 fixture and an independently written literal decoded value;
  requires origin=1, destination=0 and total transport entries=1.
- `TestFollowup20261223SourceHTTPReachedRedirect`: valid cross-origin 302
  reached at the origin once, no destination/extra entries, typed and exact
  unavailable/HTTP 302 error, no synthetic marker disclosure and unchanged
  pre-seeded output.

Only Transport is replaced by a non-delegating in-memory recorder; the real
constructor CheckRedirect stays in effect. These are intended assertions, not
observed test outcomes. The [static review](review.md) found no important
concrete defect. [Primary references](references.md) explain the installed Go
boundary and its limits. Body closure is not asserted. A single GET/302 fixture
would not establish all redirect variants or real wire/DNS/TLS/billing behavior.

## Frozen command and first failure

The [scope](scope.json) freezes exact argv, two expected names, fifteen input
hashes and the [170-entry source manifest](source.sha256). Relative to the
[169-entry baseline](source-before.sha256), only the new test file is added;
no existing source, SQL or module input changed. See [its diff](change.diff).

The sole actual Go invocation was the ordinary phase. Its [start](ordinary-started.json),
[result](ordinary-result.json), [stdout](ordinary.stdout) and
[stderr](ordinary.stderr) are retained without retry or overwrite:

- Command start: December 23, 2026, **02:41:09 WIB**; end **02:51:10 WIB**.
  Raw receipts use December 22 UTC timestamps for those same instants.
- Exit **124**; **0 JSON events, 0 actual named RUNs, 0 named PASSes and 0
  package PASSes**. Both streams are empty. The receipt's `named_test_count=2`
  is the expected selector cardinality, not two executed or failed test cases.
- The receipt records 4,713,540 KiB available RAM and 5,425,397,760 bytes free
  disk before execution, satisfying both 2 GiB floors. Empty streams do not
  identify compilation, launcher/setup or another pre-event step as the cause.
- **Race NOT RUN** because ordinary success is its prerequisite. **Independent
  auditor NOT RUN** because it requires both successful mode packets. Its
  authored [code](audit.py) and [pre-execution compatibility notes](audit-integration.md)
  are not an audit PASS.
- **1 of 2 planned Go invocations started; the scope stopped on first failure.**
  The unused conditional race invocation is not transferable. No retry,
  rewrap, larger deadline, old test selection or cache-result reuse occurred.
  [stop.json](stop.json) records this disposition and the stopped launcher.

Both [single-file formatting operations](format-result.json) passed. Formatting
and static review do not substitute for compilation or execution. The new
source redirect assertion gap therefore remains **unproven**, not closed.

## Isolation and preservation

The runner used fresh disk-backed scratch under
`/var/tmp/nerau-source-origin-20261223.scratch`, not RAM-backed `/tmp` or the
previous packet's cache. Frozen argv request network/user/PID/IPC/UTS isolation,
dropped capabilities, clear allowlisted environment, read-only source/module
mounts, `-p=1`, `GOMAXPROCS=2` and soft `GOMEMLIMIT=512MiB`. Downloads, proxy/
checksum network, telemetry, GOENV and workspaces are disabled. This is the
recorded configuration, not independently attested sandbox execution. No
credential/config/HOME, signing, provider, DB, service or trading action was
part of the assignment. Tests were designed to use no sockets.

[preserved-advisor-packet.sha256](preserved-advisor-packet.sha256) individually
binds all 26 files of the prior successful packet, including its checksum seal.
No old runner or validator was executed. The [final housekeeping receipt](finish.json)
and [packet checksums](packet.sha256) record saved-file integrity and ownership
only; they cannot turn this timeout into passing test evidence. The checksum
manifest covers every other regular file in this packet and excludes itself.
The single Git diff check covers tracked unstaged changes; the separately
recorded formatting check covers the new untracked Go test file.

## Remaining work

Task 14 stays partial, including the now-written but unvalidated origin/status
assertions, paced throttling and full source-field paths. Task 15's earlier
successful advisor-budget result is separate; its broader integration is still
partial. Historical December 14–16 report counts and original receipts are not
refreshed or rebound. G01–G14 and all 205 rows retain their dispositions.

The missing external CLI handback, formal four-owner whole-tree review,
G02/G03/G05/G06 owner inputs and full-project Definition of Done remain open.
Any future attempt requires a genuinely new explicit validation/diagnostic
assignment and budget; this packet grants no retry. The independent
[parallel knowledge expansion](../../research-expansion-20261223/REQUEST.md)
continues as research only, with no permission to modify this frozen experiment.
