# Raw amounts and the 14 missing race results

[Assessment](../../test-readiness-20261215/README.md) · [All event references](added.tsv) · [Remaining gaps](gaps.tsv)

On December 15, 2026, two conversion tests passed in both ordinary and race modes. Fourteen other tests passed under the race detector. Their ordinary results come from December 14. This closes 16 entries in the [previous list of 206](../offline-boundaries-20261215/gaps.tsv). The remaining 190 declarations have neither result in the reviewed December selections.

## What ran

| December 15 mode | UTC start–end | Declarations | Names including children | JSON events | Package passes | Exit and streams |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| Ordinary | 08:45:26–08:52:32 | 2 | 16 | 68 | 1 | [0](ordinary-result.json) · [stdout](ordinary.stdout) · [empty stderr](ordinary.stderr) |
| Race | 08:54:18–09:03:39 | 16 | 51 | 222 | 4 | [0](race-result.json) · [stdout](race.stdout) · [empty stderr](race.stderr) |

Neither stream contains a skip or failure. The [scope](scope.json) fixes the [expected names](expected.json), toolchain hashes, selectors and [100 source inputs](source.sha256) before either run. Both launches measured more than 3 GiB available memory and more than 3 GiB free disk. The pair used a fresh disk-backed cache in `/var/tmp`. Go 1.27.5 ran with one build slot, two processors, a 512 MiB soft memory limit per Go process and a 120-second test timeout inside a 1,500-second limit. The source and modules were read-only. The network namespace was isolated, the environment cleared and downloads and telemetry disabled.

## How to trace a result

Each [row](added.tsv) names the current file, the one-based declaration line, the full test or child name, the ordinary date and the two sets of one-based run and pass lines. All race references point into [race.stdout](race.stdout). The ordinary stream is either [ordinary.stdout](ordinary.stdout) or `receipts/<stream>.stdout` in the [December 14 archive](../offline-20261214/receipts.tar.gz). The [old run records](../offline-20261214/runs.json) supply that stream's dates, digest and source identity. Match children by package and full name even when their event order changes.

| Ordinary stream | Declarations | Names | Source and result |
| --- | ---: | ---: | --- |
| `ordinary.stdout` | 2 | 16 | [Raw conversions](../../../internal/exec/solana_test.go) at lines 437 and 460. The ordinary events span lines 2–65 and the race events 56–119. |
| `final-parsers` | 6 | 17 | [Advisor](../../../internal/ai/xingchi_test.go) and [HTTP](../../../internal/source/http_test.go). Malformed, ambiguous or action-bearing responses fail. Repeating a key in two separate JSON objects succeeds. Disabled advice stays off and the listed fallback endpoints fail initialization. |
| `final-pricing` | 7 | 15 | [Price and valuation](../../../internal/model/pricing_test.go) and [field presence](../../../internal/model/validation_test.go). A quote exactly 30 seconds old passes the fixture's freshness check. One nanosecond older fails. Missing observations remain distinct from measured zero or false. |
| `final-simulation` | 1 | 3 | [Simulated accounting](../../../internal/exec/accounting_test.go) at line 395. The `false` branch uses `MockExecutor` and the `true` branch uses the executor in dry run. Both keep the results simulated and unverified. Both refuse the sale when conversion is missing. |

The five test files in the archived rows match the [December 14 manifest](../offline-20261214/source.sha256) and [December 15 snapshot](../application-20261215/source.sha256). Of the 100 inputs in this selection, 87 match the earlier manifest, nine changed and four are new. Changes include the model and configuration. The 35 archived names provide ordinary evidence for their original snapshot only. The 16 other names have both results on the December 15 selection.

## What the amount tests establish

[The converter](../../../internal/exec/solana.go) at line 334 scales a floating-point amount, rounds it and checks its range before converting to an unsigned integer. `TestToRaw` has five inline examples. `TestToRawRejectsUnrepresentableAmounts` has 14 named children. At zero decimals 0.49 is refused and 0.5 produces one unit. The tests reject nonfinite values, a scaled overflow, invalid decimals and the exclusive upper bound of 2⁶⁴. The nearest representable input below that bound produces 2⁶⁴ − 2,048.

Rounding alone cannot recover a unit already lost in a display value. The [C16 calculation](../../test-readiness-20261215/inventory/README.md#checks-beyond-the-39-examples) distinguishes adjacent raw quantities at 2⁵³. [C16](../../test-readiness-20261215/scenarios.md#portfolio-and-exits) still needs evidence for the exact lot, generation and quantity across the application.

## Verification boundary

The [read-only report](../../test-readiness-20261215/report.py) checks the [manifest](SHA256SUMS), reconstructs both tables and verifies the earlier reports. Follow the [verification procedure](../../test-readiness-20261215/README.md#verify-the-saved-evidence) to choose the local index, ledger files or historical streams. No stored command is executed.

This selection used no store tests. Two embedded SQL files were compiler inputs only. The scope excluded G01, vet, the full suite, key generation, signing, submission, real providers, database operations, migrations and service restarts. All 205 acceptance decisions retain their prior status.
