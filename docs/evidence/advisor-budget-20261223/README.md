# Advisor request-budget evidence · December 23, 2026

**Bounded local Task 15b supplement. Ordinary PASS; race PASS; independent
saved-evidence audit PASS. The 2/2 Go-invocation allowance is consumed.**
No project-wide readiness, provider permission, gate freeze or post-handback
four-owner acceptance is implied. See the [assignment](PLAN.md), frozen
[scope and exact argument vectors](scope.json), [source diff](change.diff),
[scoped static review](review.md) and [primary references](references.md).

## Implementation and exact experiment

`internal/ai/xingchi.go` now has a private immutable clock seam. Production
still uses `time.Now`; comparison and reservation use one sample under the
existing instance mutex. No config, endpoint, request schema, parser, trading
gate, score, position sizing or exit rule changed. This is one reserved attempt
per minute **per adapter instance**, not a global/persisted or provider-billing
quota and not a one-request-in-flight semaphore.

The five new functions in `internal/ai/xingchi_budget_test.go` exercise:

- Six time points: first call, minute−1 ns, exact minute, immediate repeat,
  second-minute−1 ns and exact second minute. Three attempts are eligible;
  three refuse, and each call samples the injected clock once.
- Eight failure variants: encoding, endpoint construction, transport error,
  HTTP 429, HTTP 503, body read, oversized body and malformed response. Each
  reserves its slot, returns no advice and makes no automatic extra call
  through the injected transport. Encoding/endpoint failures have zero initial
  transport entries. A repaired input becomes eligible at the next deadline.
- Four absent/malformed identity cases: missing/unsupported chain and
  missing/malformed mint; each refuses before sampling or reservation.
- Cooperative in-flight cancellation without refund, then a new eligible
  attempt at the next deadline.
- 32 simultaneous callers: one transport held behind a release barrier and
  31 budget refusals, followed by completion without refunding the slot.

Response-body `Close` calls are checked for returned HTTP/read/parse failures.
The custom transports count `RoundTrip` entries, not wire sends or billing.
They do not establish production transport retry behavior, request-body
lifecycle, actual socket cancellation, full draining or connection reuse.
Five-second watchdogs bound asynchronous orchestration; fixed policy time
removes minute-long sleeps, not every scheduling dependence.

## Command and result record

The new finite allowance is exactly two Go invocations: ordinary, then race.
Only the five exact new names are selected, yielding **23 named results**
including parents/subtests, not 23 independent reliability trials. Each phase
requires one RUN and PASS per name and one package PASS, with no fail, skip,
missing, repeated or additional name. `-count=1` prevents cached test-result
reuse. Old tests, including the earlier two-call advisor fixture, are not run.
No G01 command is selected or replayed.

| Phase | Exit | Named RUN/PASS pairs | Package PASS | Receipt |
| --- | --- | --- | --- | --- |
| Ordinary | 0 | 23 / 23 | 1 | [result](ordinary-result.json), [stdout](ordinary.stdout), [stderr](ordinary.stderr) |
| Race | 0 | 23 / 23 | 1 | [result](race-result.json), [stdout](race.stdout), [stderr](race.stderr) |

Both commands use `-mod=readonly -buildvcs=false -vet=off -json -count=1 -p=1
-timeout=60s` in `./internal/ai`; the second adds `-race`. Full commands and
all environment values are saved in `scope.json`. They are records, **not a
fresh authorization to repeat the consumed phases**. Formatting was limited
to the two assigned Go files; [both format receipts](format-result.json) passed.
The independent [saved-evidence auditor](audit.py) completed successfully: its
[verdict](audit.json) verifies 11 frozen input hashes, both source manifests
(168 baseline entries; 169 current entries), and both 96-event JSON streams.
Each mode has 23 distinct named RUN/PASS pairs and one final package PASS,
with no failures, skips, missing names or extra names. Both stderr files are
empty. The [auditor invocation](audit-command.json) records exit 0 and an
[empty stderr](audit.stderr); it launched no Go or project command. This is
saved-file consistency, not authenticated execution provenance or independent
sandbox attestation.

The ordinary phase ran December 23, 2026, 01:53:49–01:59:29 WIB; the race
phase ran 02:01:07–02:08:17 WIB. Raw receipts use December 22 UTC timestamps,
which identify the same instants, not another test day. **Both of the two
permitted Go invocations have been consumed; no retry or rerun is authorized.**
No source, formatter, runner, scope or result file was changed after validation.

## Isolation and integrity

The installed Go tool and VERSION hashes are pinned in the scope. Source is
copied from the frozen 169-entry [manifest](source.sha256); the
[168-entry baseline](source-before.sha256) binds the original tree. Bubblewrap
mounts that source snapshot and cached modules read-only; it does not mount
the host home, ignored configuration or credential files. All test HTTP uses
non-delegating injected transports. User/PID/IPC/UTS/network namespaces and an
empty allowlisted environment deny external access. No keys, signing, provider,
DB, service control, live trading, secret reads or dependency provisioning.

Scratch/build caches are disk-backed under
`/var/tmp/nerau-advisor-budget-20261223.scratch`, not `/tmp`. Before each build
the runner requires 2 GiB available RAM and disk, uses `GOMAXPROCS=2`, `-p=1`
and a soft `GOMEMLIMIT=512MiB`, with a 600-second parent deadline. Resource
observations and exact exits are in the per-mode receipts. The runner creates
one-shot start files and preserves first failures; it never retries a mode.

## Final housekeeping and packet seal

The [final housekeeping receipt](finish.json) records the single remaining
`git diff --check`, final changed-path inventory and static source/input hash
comparison. That Git check concerns tracked unstaged changes; the separately
recorded two-file formatting check also covered the new Go test file. No Go
command or independent-auditor rerun is part of final housekeeping. The
[packet checksums](packet.sha256) cover every other regular file in this
packet, including the finish receipt, and exclude only the checksum file
itself. These are local integrity records, not signatures or an acceptance
verdict. Frozen source/scope/results and all earlier evidence stay intact.

## Remaining work and interpretation

Task 15 stays **partial**. Full-pillar capability, copied evidence/decision
independence, and post-delay evidence/settings/risk revalidation remain open.
Production constructor/nil-clock fallback behavior, independent instances,
expiry during an earlier in-flight call and late completion, already-canceled
contexts, response-stream cancellation and actual clock jumps are not covered
by the five selected functions. Source inspection is not deployed evidence.

The historical 601-declaration/188-gap counts retain their December 14–16
cutoff. These five new declarations and this changed implementation are a
separate supplement, **not** a refresh of `check_report.py` or those archived
counts/source receipts. No historical result is rebound to new source bytes.

G01–G14 and all 205 original rows retain their dispositions. G02/G03/G05/G06
owner inputs, the external CLI handback and the formal same-tree four-owner
review remain missing. Full `go build ./...`, `go test ./...` and vet were not
run here; the repository-wide Definition of Done is not satisfied by this
packet. The [independent follow-up plan](../../test-readiness-20261215/tasks/independent-followups-20261223.md)
ranks three distinct next slices with proposed selectors only.
