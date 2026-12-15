# Intermediate build of both Linux commands

[Evidence index](../verification-20261215/README.md) · [Source](source.sha256) · [Build scope](combined-scope.json) · [Checksums](SHA256SUMS)

The 165-file source manifest matches the [market snapshot](../market-20261215/market.sha256). The [format check](format-result.json) covered the 23 changed Go paths at that point. [Vet](adapters-vet-result.json) covered `internal/source` and `cmd/nerau-paper`. The [build](cli-builds-result.json) produced two binaries. Each command exited 0 with empty streams.

| Executable | SHA-256 | Subsequent evidence |
| --- | --- | --- |
| `nerau` | `b836555f944907d5bd1f7d07ccd67b5a7e47519e840723841fd3eae9f15568f4` | [Scenario scope](scenario-scope.json), [exit 0](scenario-result.json), [synthetic result](scenario.stdout) |
| `nerau-paper` | `932dfc47983be0f61bf7aae47afca75b041c9b2b6887085b52cfc1457221604a` | [Nine V1 runs](../paper-cli-20261215/README.md) |

The [later application build](../application-20261215/README.md) includes peak and resolver changes on seven paths. The paper command has no later build receipt in this series. No delivery image or deployed executable was verified.
