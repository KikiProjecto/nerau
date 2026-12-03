# Application lifecycle slice — December 3, 2026

## Scope and baseline

This is a bounded offline implementation slice of WP01 from
`technical-completion-plan-20261129.md`. It addresses ownership of the two
long-lived top-level tasks in `cmd/nerau/main.go`. It does not implement the
rest of WP01, change trading behavior, or claim G08 acceptance.

Correction to the original baseline note: the assertion that the checkout was
clean on `main` at `origin/main` is unsupported by a preserved pre-slice status
receipt and is withdrawn. The recorded working tree contains pre-existing
modified and untracked paths. Preserve all such work; do not infer a clean
baseline, ownership, or remote-tracking identity from the branch name. The
four specialist/index documents were present and were not edited by this slice.

## Change

`runApplication` starts named tasks with one child context. When the first task
returns, it cancels the sibling and waits for every task before returning. Parent
cancellation follows the same join path. A normal unexpected task return is an
error. A non-cancellation error from a task is retained, and a sibling's
context-cancellation result caused by shutdown does not hide that cause.

The production assembly now uses the same runner for Telegram and the pipeline.
Existing deferred PostgreSQL and Redis closes therefore occur after both tasks
have returned, rather than immediately after the first task's failure.

The focused tests cover first-task failure and sibling join, parent cancellation
and join, an unexpected normal return, an unexpected child cancellation, and
invalid task definitions. They use local functions and synchronization only;
they do not instantiate clients, access a database/provider, or construct an
executor.

## Changed paths

- `cmd/nerau/main.go`
- `cmd/nerau/app.go` (new)
- `cmd/nerau/app_test.go` (new)
- `docs/application-lifecycle-slice-20261203.md` (new)

No files were deleted. No dependencies or external fields were added. Signing,
trade policy, risk gates, schemas, migrations, and provider configuration are
unchanged.

## Validation and evidence

- `git diff --check`: **PASS** for whitespace at the time of the recorded check.
- `go test ./cmd/nerau -run '^TestRunApplication' -count=1`: **NOT RUN**; no Go
  executable was available in `PATH` or the checked conventional local install
  locations.
- `go test ./...`: **NOT RUN**.
- `go build ./...`: **NOT RUN**.
- `gofmt`: **NOT RUN**; `gofmt` was also unavailable.
- Race, vet, database, provider, and runtime checks: **NOT RUN**.

The existing nine-command cycle-3 allowance was not reused. For this lifecycle
slice, no toolchain, dependency, credential, provider runtime call, service,
database, or external resource was installed or invoked. The Cavecrew skill
installation and later public upstream-source research belong to separate
December 3 coordination/research activity; neither validates this lifecycle
code. A Go-enabled, separately authorized validation pass is still required
before this code can be accepted.

## Gate disposition and follow-up

G01 remains accepted only for its prior bounded offline packet. This slice does
not advance G02–G14 or any of the original 205 ledger rows. In particular, G08
positive persisted application acceptance remains open, and the full project
remains not ready for live trading. The four-owner whole-project review remains
required after the separate CLI handback.

Next bounded work should first obtain a finite validation scope/toolchain and
review this change. Further WP01 assembly tests still need to demonstrate the
production construction path, forbidden-constructor and outbound-effect
absence, and resource-close ordering with controlled dependencies. No service,
provider, database, signing, trading, or deployment action is authorized by this
slice.

The join is intentionally unbounded: returning on a timer and closing shared
Redis/Postgres clients while a task may still be using them would violate the
resource-ownership guarantee. If bounded shutdown becomes a requirement, first
define component-level cancellation deadlines and a safe force-stop/resource
ownership policy, then test it; do not add a timeout that merely abandons live
goroutines. This is a design follow-up, not a confirmed defect in either
current task runner.

## Telegram updater follow-up — December 3, 2026

Source review against the pinned `gotgbot/v2 v2.0.0-rc.36` found a concrete
lost-wakeup race in the previous `Bot.Run` sequence. Its cancellation goroutine
could call `Updater.Stop` before `Updater.Idle` created `stopIdling`; `Stop`
only closes that channel when already non-nil, while `Idle` subsequently
replaced it and blocked forever. `Bot.Run` now starts polling, waits for its
run context to end, then calls `Stop` synchronously without entering `Idle`.
The pinned `Stop` closes the polling update channel and waits for handlers that
have already registered with the dispatcher. Long-poll shutdown may still wait
for the configured request timeout; this slice does not introduce an unsafe
forced timeout.

Pinned source references: `gotgbot/ext/updater.go:231–263` and
`gotgbot/ext/dispatcher.go:177–182,212–218` at `v2.0.0-rc.36`.

Residual boundary: the pinned dispatcher exposes no completion handle for its
outer update-consumer goroutine. Its `Stop` waits on a `WaitGroup` incremented
after an update is received, leaving a narrow receive/`Add` interleaving that
this wrapper cannot independently join. The synchronous stop fixes the
`Idle` lost-wakeup race and joins handlers already counted, but **does not prove
complete dispatcher-loop quiescence**. Keep Telegram-internal goroutine join as
an open WP01 review item; do not overstate resource-close safety based on this
slice alone.

`internal/telegram/lifecycle_test.go` uses local callbacks to cover cancellation
during polling startup, pre-canceled context, startup failure, and updater stop
failure. The tests do not start a Telegram client or perform network I/O.
Formatting and Go tests remain **NOT RUN** because `gofmt`/Go are unavailable.
No readiness gate advanced. The Telegram source and callback-test change is
part of the cumulative status in
[`status-and-changes-20261203.md`](status-and-changes-20261203.md); it does not
prove the dispatcher's outer consumer loop has quiesced before dependent
resources close.
