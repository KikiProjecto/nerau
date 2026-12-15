# Application build and simulated round trip

[Evidence index](../verification-20261215/README.md) · [Source](source.sha256) · [Build scope](application-scope.json) · [Checksums](SHA256SUMS)

The 168 inputs match the [resolver snapshot](../resolution-20261215/resolution.sha256). The [format check](format-result.json) covered the seven paths changed since the [combined build](../combined-20261215/README.md). [Vet](pipeline-source-vet-result.json) covered `internal/pipeline` and `internal/source`. The [build](app-build-result.json) targeted `cmd/nerau`. All three exited 0 with empty streams.

| Identity | SHA-256 |
| --- | --- |
| Source manifest | `4d45660174a478f1f121d34aca61ed33cc9c329942993904cfc182974ede5700` |
| Linux `nerau` | `f2bc33f08aa446327eebab94712c30445aff19261c2c0a52344ab5060de4ecb4` |

The [self-test scope](scenario-scope.json) used the compiled binary with a cleared environment and separate network namespace. [Exit 0](scenario-result.json) produced the [same JSON](scenario.stdout) as the [December 14 fixture](../offline-20261214/self-test.json). Ten events yielded three signals, one approval, one simulated buy, a take-profit exit, zero open positions and both expected refusals. The [startup line](scenario.stderr) identifies three wallets and one worker. The 0.1 SOL result is synthetic arithmetic.

The [wallet study](../wallet-study-20261215/README.md) used this executable separately. There was no full-project suite, normal service startup, persistent application recovery, provider test or trading authorization.
