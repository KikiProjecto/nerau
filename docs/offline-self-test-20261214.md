# Offline synthetic pipeline self-test — December 14, 2026

## Purpose

`nerau self-test` runs the Solana spot pipeline once with a fixed listener,
synthetic data, the normal analysis and exit loops, and an in-memory ledger.
The [CLI](../cmd/nerau/main.go) handles this command before loading `.env`
or constructing the service. It needs no credentials, wallets, databases or
network access. The compiled command [passed on December 14](offline-verification-20261215.md).

## Scope

The [fixture](../internal/pipeline/selftest.go) submits nine distinct events
from three synthetic wallets across three mints, followed by one duplicate.

1. Missing sell tax rejects the first mint before scoring.
2. The second mint scores 100. The simulator buys 15 units for 0.1 SOL and
   the entry notification pauses new buys.
3. The third mint also scores 100. The pause blocks its buy. The duplicate
   produces no fourth signal.
4. A fresh synthetic mark triggers take profit while buying is still paused.
   The simulator sells all 15 units for 0.2 SOL. The scenario checks a realized
   0.1 SOL gain in memory and zero remaining positions. This fixture excludes
   fees, slippage and rent.

The test also requires two SOL/USD quotes, two notifications, one recorded
entry and exit, joined shutdown, and no pending exits or reconciliation holds.

## Run

If you already have a binary built from this checkout, run `env -i ./nerau self-test`
in its directory. Keep the `self-test` argument. Running the binary without a
subcommand starts the normal service.

To build locally, start in the repository root on Linux with Go 1.27 installed
and the pinned modules already cached. Set `GOMODCACHE` to the existing cache
if it differs from `$HOME/go/pkg/mod`. The following example builds in a new
temporary directory and runs only on a successful build.

```sh
(
  set -eu
  work=$(mktemp -d)
  printf 'Temporary build directory %s\n' "$work" >&2
  env -i PATH=/usr/bin:/bin HOME="$work" TMPDIR="$work" \
    GOMODCACHE="${GOMODCACHE:-$HOME/go/pkg/mod}" GOCACHE="$work/cache" \
    GOENV=off GOTELEMETRY=off GOTOOLCHAIN=local GOWORK=off \
    GOPROXY=off GOSUMDB=off CGO_ENABLED=0 \
    go build -mod=readonly -buildvcs=false -o "$work/nerau" ./cmd/nerau
  env -i "$work/nerau" self-test
)
```

The build leaves its binary and build cache in the printed directory. Missing
tools or dependencies stop the example. Keep downloads disabled and resolve
any provisioning separately. This example does not reproduce the recorded
network namespace or its filesystem mounts.

## Check the result

Require exit code 0 and one JSON object on stdout matching the
[recorded result](evidence/offline-20261214/self-test.json). The startup log
goes to stderr. `status` must be `passed`, `mode` must be
`offline_synthetic_pipeline`, and `execution_mode` must be `simulated`.
Both `missing_tax_held` and `paused_buy_held` must be true. The `approved`
count refers to buy admission and `trades` counts valid buy receipts. The
separate `sell_requests` field counts the exit request.

On a timeout, nonzero exit or mismatched output, retain the exit status and
both streams for review. The fixture has a ten-second deadline. No manual
sell, restart, database cleanup or change to trading settings is needed.

## Evidence boundary

The [socketless harness](../internal/pipeline/harness_test.go) also blocks
and counts requests through the default HTTP transport. The CLI uses the
same synthetic scenario. Neither validates real data, persistence, restart
recovery, signing, trading or profitability. The wider package checks include
isolated loopback HTTP fixtures. No G01–G14 decision changes.
