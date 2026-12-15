# Shared market request cancellation · WP03

[Evidence index](../verification-20261215/README.md) · [Scenario C10](../../test-readiness-20261215/scenarios.md#decision-inputs-and-execution) · [Checksums](SHA256SUMS)

The [earlier scope](market-before-scope.json) and [source](market-before.sha256) produced [six failing names](before-market.stdout). Canceling the first caller could cancel the monitor's shared request. A waiting caller could remain blocked. A canceled cache hit and mutable fields also violated the expected isolation.

The [new scope](market-scope.json) on the [market snapshot](market.sha256) passed 16 top-level tests and 33 names under [ordinary](market-ordinary.stdout) and [race](market-race.stdout) execution. [HTTPMarket](../../../internal/source/market.go) starts one finite request budget per shared fetch. Each caller can stop waiting. The last departing caller cancels and joins the abandoned fetch. The [fixtures](../../../internal/source/market_shared_test.go) exercise both cancellation orders, late responses, finite provider deadlines, the five-second cache boundary and independent copies. [Promotion reads](../../../internal/source/virality.go) share that cache.

The [combined build](../combined-20261215/README.md) used the same manifest. Real pacing, quotas and monitor latency under saturation remain unmeasured. G10 still needs the workload owner's objectives.
