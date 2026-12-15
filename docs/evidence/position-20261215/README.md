# Peak continuity and position writes · WP09

[Evidence index](../verification-20261215/README.md) · [Portfolio scenarios](../../test-readiness-20261215/scenarios.md#portfolio-and-exits) · [Checksums](SHA256SUMS)

With an entry at 1.00, a verified high of 1.40 and a 25% trailing stop, 1.04 crosses the 1.05 threshold. Losing the high and substituting 1.30 misses that exit. The [original scope](peak-before-scope.json) on the [fault snapshot](peak-before.sha256) recorded [one failure](before-peak.stdout) with one lot still open, zero sales and no warning.

The [corrected scope](position-scope.json) on the [position snapshot](position.sha256) passed 20 top-level tests and 33 names in [ordinary](position-ordinary.stdout) and [race](position-race.stdout) runs. [Peak fixtures](../../../internal/pipeline/peak_test.go) verify one simulated trailing exit while buys are paused, retry of the highest value, preserved warnings and independent exits. [Store fixtures](../../../internal/store/position_write_test.go) verify exact `UPDATE 1` or `DELETE 1` completion and malformed inputs. The [SQL](../../../internal/store/store.go) uses `GREATEST` for peak updates.

**Behavior for review.** An uncertain peak write triggers an accounting hold on all new buys. A missing or conflicting row also blocks selling that token. Other positions keep their exit path. Neither a later peak repair nor a successful exit clears the hold. These controls depend on the current process. The tests used memory and command-tag fixtures. Actual rows, identity, generation, commit outcome and restart behavior require separate evidence under [R14](../../test-readiness-20261215/recovery.md#interruption-matrix).
