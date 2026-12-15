# Operator settings and startup · WP01

[Evidence index](../verification-20261215/README.md) · [Operator scenarios](../../test-readiness-20261215/scenarios.md#operator-controls) · [Checksums](SHA256SUMS)

The [display fixture](../../../internal/telegram/operator_settings_test.go) configured 0.01234 SOL, 1.75% slippage and a 0.00001 SOL tip. Before the correction, `/start` showed 0.100, 5.0% and 0.0050. The [startup fixture](../../../cmd/nerau/startup_test.go) also reached the Redis constructor with unusable settings. Both regressions have subsequent passing results.

| Snapshot and scope | Recorded result |
| --- | --- |
| [Baseline](baseline.sha256) · [scope](baseline-scope.json) | [Exit 124](before-result.json) after the 480-second limit. Both streams were empty. No test outcome. |
| [Retry](retry.sha256) · [scope](retry-scope.json) | Same input hashes. [Four failures](before-retry.stdout) including the parent and three displays. |
| [Corrected](corrected.sha256) · [scope](corrected-scope.json) | [Format](format-result.json) clean. 56 top-level tests, 265 names in [ordinary](ordinary.stdout) and [race](race.stdout). **No build receipt for this scope.** |
| [Bounds before](bounds-before.sha256) · [scope](bounds-before-scope.json) | [Five failures](before-bounds.stdout) including the parent, amount, zero and high slippage, and tip. |
| [Integrated](integrated.sha256) · [scope](integrated-scope.json) | [Format](integrated-format-result.json) clean. 65 top-level tests, 306 names in [ordinary](integrated-ordinary.stdout) and [race](integrated-race.stdout). The [build receipt](build-result.json) explicitly identifies `integrated-scope.json`. |
| [Compiled scenario](compiled-scope.json) | [Exit 0](compiled-result.json) with the [expected synthetic result](compiled.stdout). |

`corrected` proposed a `-trimpath` build. Only the integrated build has evidence. Its 306-name selection contains all 265 earlier names. The earlier race command overlapped later work on separate source snapshots. The numbered receipts carry their own UTC times.

[OperatorSettings](../../../internal/pipeline/pipeline.go) uses a [read-only lookup](../../../internal/store/settings.go) for display. An unreadable or wrong row leaves the view unavailable. Accounting holds remain visible when the view recovers. The separate pipeline settings path can still initialize a missing row. [Application validation](../../../internal/config/config.go) checks config-backed amount `(0,10]` SOL, slippage `(0,50]` percent and tip `[0,0.1]` SOL before Redis acquisition. Database-backed admission checks the stored row. No real database or Telegram connection was tested. A committed pause followed by resume can still escape value comparison. Tasks 10 and 19 remain open.
