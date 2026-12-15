# Synthetic wallet study · WP11, task 30

[Evidence index](../verification-20261215/README.md) · [Application build](../application-20261215/app-build-result.json) · [Frozen expectations](wallet-study-scope.json) · [Checksums](SHA256SUMS)

The compiled `wallet-study` command read an isolated [manifest](fixtures/manifest.json), [policy](fixtures/policy.json) and [synthetic capture](fixtures/capture.json). The [screen exited 0](screen-result.json). The [report](screen.stdout) returned seven sorted candidates, one qualified, four unqualified and two unknown. Every candidate and the aggregate retained `synthetic=true` and false authentication, activation and paper-review eligibility.

| Candidate | Wins / resolved | Period net, lamports | Disposition |
| --- | ---: | ---: | --- |
| [Threshold](fixtures/threshold.json) | 21 / 30 | +33 | Qualified under the fixture. Meets both minimum count and 70% rate. |
| [Rate](fixtures/rate.json) | 20 / 30 | +30 | Unqualified on rate. |
| [Sample](fixtures/sample.json) | 21 / 29 | +34 | Unqualified on sample size. |
| [Partial](fixtures/partial.json) | 0 / 0 | +7 | Unqualified. Two units remain with gross basis 60. The open episode has no final net amount. |
| [Flat](fixtures/flat.json) | 0 / 1 | −5 | Unqualified. One closed loss. |
| [Gap](fixtures/gap.json) | Incomplete | Unknown | Missing history partition. Costs unavailable. |
| [Unadmitted](fixtures/unadmitted.json) | Incomplete | Unknown | No independent policy admission. |

The first three use +2 per win and −1 per loss. The partial sale realizes 40 less 30 of basis and 3 in expenses. Closing the remaining two brings gross proceeds to 90 against basis 90 and expenses 5. For the [second manifest](fixtures/wrong-digest.json) only the expected capture digest changed. The [command exited 1](changed-result.json) with [empty stdout](changed.stdout) and the [expected diagnostic](changed.stderr). Both receipts retain the same eleven input digests.

Real wallet history, source completeness, cost attribution across multiple lots, causal holdout and activation remain outside the experiment. See [C19](../../test-readiness-20261215/scenarios.md#evaluation-and-delivery).
