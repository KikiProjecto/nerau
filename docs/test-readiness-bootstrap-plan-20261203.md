# Offline test-readiness bootstrap plan — December 3, 2026

This plan is a proposal only. The cumulative current status is maintained in
[`status-and-changes-20261203.md`](status-and-changes-20261203.md).

## Objective and current state

Prepare a reproducible, offline-only path to format and test the current Nerau
source without changing system-wide tools, accessing secrets, contacting
providers/databases, enabling signing, or weakening gates. This plan is not an
install authorization, validation receipt, or readiness claim.

Observed on this checkout:

- Repository: `C:\Users\libra\Downloads\nerau`, Windows `AMD64`.
- `go` and `gofmt`: not found in `PATH` or conventional checked Windows install
  locations.
- Conventional Go module cache `C:\Users\libra\go\pkg\mod`: absent.
- Repository module directive: `go 1.27`; dependencies and checksums are pinned
  in `go.mod` and `go.sum`.
- Modified Go sources needing formatting/compilation include
  `cmd/nerau/main.go`, `cmd/nerau/app.go`, `cmd/nerau/app_test.go`,
  `internal/ai/xingchi.go`, `internal/ai/xingchi_test.go`,
  `internal/source/http.go`, `internal/source/http_test.go`,
  `internal/telegram/bot.go`, and `internal/telegram/lifecycle_test.go`. None
  has been run through Go tooling in this environment.
- A later static review of `internal/source/http.go` found and corrected a
  missing `strings` standard-library import used by the JSON-key scanner. This
  did not change the nine-file inventory and remains uncompiled/unverified.
- Go 1.27.4 is the latest stable patch listed by the official Go download page
  at research time (December 3, 2026), and the official release history dates
  it November 10, 2026. Its Windows x86-64 archive is 75 MB with SHA-256
  `178ab98950ac69ab25069307dc6ade79f3816e414cce95b4da166a115cde1e7e`.
  The official 63 MB MSI is intentionally not selected because this plan avoids
  machine-wide installation. Sources: `go.dev/dl` and `go.dev/doc/devel/release`.

## Explicitly bounded future provisioning proposal

After an explicit user grant for this exact provisioning scope:

1. Reconfirm `PROCESSOR_ARCHITECTURE`, current repository status, and target
   paths. Do not read or print `.env` or credential values.
2. Download only the official `go1.27.4.windows-amd64.zip` to a fresh temporary
   directory outside the repository. Verify the exact SHA-256 above before
   extracting. On mismatch, delete only that newly created temporary archive
   and stop; never replace an existing toolchain.
3. Extract to a fresh user-local temporary tool directory (not `Program Files`,
   not the repository, and not the system `PATH`). Invoke `go.exe` and `gofmt.exe`
   by absolute path. Confirm `go version` is exactly 1.27.4 and platform is
   `windows/amd64`; stop on any mismatch.
4. First run `go env`/module-cache preflight with `GOTOOLCHAIN=local`,
   `GOENV=off`, `GOPROXY=off`, `GOSUMDB=off`, and `-mod=readonly`. Since no
   conventional module cache was found, a cache miss must stop without an
   automatic dependency fetch.
5. If pinned modules are missing, request a **separate, exact network
   provisioning grant** identifying the immutable `go.mod`/`go.sum` hashes,
   module list, proxy, cache destination, allowed egress, checksum policy, and
   cleanup/retention. Preserve all module versions and sums; do not upgrade,
   regenerate `go.sum`, or enable a fallback. Do not put credentials into
   module paths, logs, or output.
6. After a separately approved offline-validation scope and full baseline
   comparison, format only the listed changed Go files. Capture toolchain
   identity and source hashes before/after formatting; stop if formatting
   touches any unrelated or frozen file.

The provisioning grant is not permission for any test or build command. The
validation grant must separately set the exact selector/commands, timeout,
process-tree cleanup, environment allowlist, output receipt location and
expected side effects. Do not use the previous exhausted G01 command allowance.

## Candidate validation sequence (proposed, NOT RUN)

1. `gofmt -d` over the nine changed Go files listed above; inspect the proposed
   diff before applying formatting.
2. `git diff --check` and source/hash/status capture.
3. Focused offline tests for AI response parsing, HTTP JSON validation and app
   lifecycle, with no inherited approval/DB/provider fixture variables and no
   `.env` loading:
   - `go test ./internal/ai -run '^(TestXingchiRequestIsToollessAndBounded|TestAdvisorRejectsMalformedIncompleteAndActionOutputs|TestAdvisorRejectsAmbiguousResponseEnvelopeKeys|TestAdvisorDisabledAndNoPaidFallbackHost)$' -count=1`
   - `go test ./internal/source -run '^(TestJSONBodyRejectsIncompleteTrailingAndOversizedResponses|TestJSONBodyRejectsDuplicateObjectKeysAtEveryDepth|TestJSONBodyAllowsSameObjectKeyInSeparateObjects)$' -count=1`
   - `go test ./cmd/nerau -run '^TestRunApplication' -count=1`
   - `go test ./internal/telegram -run '^TestRunPollingLifecycle' -count=1`
4. Targeted package build and tests for `./internal/ai`, `./internal/source`,
   `./internal/telegram`, and `./cmd/nerau`.
5. Full `go build ./...` and `go test ./...` only after the exact command and
   selector set is compared against the historical consumed receipt. The
   referenced receipts are outside this checkout, so overlap is currently
   **UNKNOWN**. Do not replay an equivalent consumed selector/command through
   another wrapper or partition.
6. Race and vet are separate proposed scopes; do not infer approval from a
   successful package test or from G01's historic receipts.

Tests that require PostgreSQL, Redis, Helius, other providers, credentials,
services, containers, filesystem platform assumptions, or a live signing path
must remain skipped/blocked unless their own exact target, identity and grant
are separately supplied. A skip is not a pass. Do not set test approval flags
or DSNs to force such tests to run.

## Stop rules

Stop before download if the user does not explicitly authorize this exact
temporary toolchain acquisition. Stop before dependency fetch if the exact
module-proxy access/cache scope is not granted. Stop before validation if the
new exact command set is not approved, the consumed G01 receipt cannot be
compared for overlap, relevant environment cannot be scrubbed without reading
secret values, or a test can reach a database/provider/service. Never use
`docker`, WSL installation, system installers, production targets, secret
values, paid APIs, signing, trading, or deployment as a workaround.

## Completion criteria for this bootstrap phase

The bootstrap phase is complete only when the selected toolchain's hash and
`go version` are recorded, dependency hashes are locally available and unchanged,
the exact source delta is reviewed, and an independently approved validation
phase captures real command outputs and exit statuses. Until then the current
checkout remains **not verified ready to test**. Even after offline build/test,
G02–G14, the four-owner review, G14 evidence join and every separate live/DB/
provider/credential gate keep their existing state.
