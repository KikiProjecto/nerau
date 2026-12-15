# Account evidence and preflight checks · December 15, 2026

**All 18 selected Go tests passed in ordinary and race modes.** Each stream contains 71 named run and pass pairs, including subtests, and two package passes. No test was skipped. Both commands exited 0 with empty stderr. The [18-row index](added.tsv) gives the declaration, source line and one-based event lines in each stream.

| Package | Top-level tests | Names per mode | Tested boundary |
| --- | ---: | ---: | --- |
| [Source](../../../internal/source) | 11 | 34 | Authority requests, partial security data, holder totals, missing observations and malformed accounts |
| [Execution](../../../internal/exec) | 7 | 37 | Raw and display amounts, ambiguous balances, tip ceilings, unusable conversion and absent verification |

## What passed

* The [mint requests](../../../internal/source/rpc_test.go) use confirmed parsed responses in the fixtures. Missing or malformed authorities are unavailable. When the chain lookup fails, the composite source withholds the third-party authority verdict. The construction check named `TestLiveSourcesUseOnlyKeylessAdapters` inspects types only. No provider was contacted.
* The [holder fixture](../../../internal/source/holders_test.go) has 12 token accounts and 11 owners. The largest ten owners together hold 1,100 of the 1,200 raw units. The supply is observed at slot 100 and the scan at 101. Reconciliation alone cannot prove that both reads saw the same state. Neither a cluster observation nor an insider percentage follows from these totals. The [security cases](../../../internal/source/security_test.go) preserve unavailable fields and withhold partial liquidity lock data.
* The [balance example](../../../internal/exec/balance_test.go) preserves raw `9007199254740993` while the nearest display float is `9007199254740992`. The [aggregate checks](../../../internal/exec/verify_test.go) reject seven ambiguous inputs in each order, including a repeated account and conflicting decimals for a different owner of the same mint. Neither test establishes that an actual sale covers the whole lot.
* The [tip cases](../../../internal/exec/fees_test.go) exercise the configured ceiling and the 5,000,000 lamport hard cap against local responses. The [two preflight cases](../../../internal/exec/accounting_test.go) observe zero builder calls with unusable conversion or a missing verifier. They never enter the signing or sending path.

## How to verify the result

Run `python3 -B docs/test-readiness-20261215/check_readiness.py` from the repository root with Python 3.11 or newer. The [checker](../../test-readiness-20261215/check_readiness.py) validates the saved streams and [checksums](SHA256SUMS) and joins this table to the [preceding 601 declarations](../contracts-20261215/declarations.tsv). It never launches a recorded command. Pass `--gaps` for the remaining file, line and test names. The [research register](../../test-readiness-20261215/research.md#remaining-december-evidence) distinguishes historical coverage from same-revision verification.

| Mode | UTC on December 15 | Receipt | Streams |
| --- | --- | --- | --- |
| Ordinary | 05:25:51–05:30:38 | [Result](ordinary-result.json) | [stdout](ordinary.stdout) · [stderr](ordinary.stderr) |
| Race | 05:31:18–05:38:36 | [Result](race-result.json) | [stdout](race.stdout) · [stderr](race.stderr) |

The [scope](scope.json) and [expected names](expected.json) preceded both commands. The scope SHA-256 is `192706a02f0a6179723204f7b0542338f12d7224484593cc4cc8c5c09bc62d14`. All selected declarations had `unmatched` in the preceding December index. The [74 read-only inputs](source.sha256) match the [application snapshot](../application-20261215/source.sha256). The source and execution packages include their test files. Model, configuration and store provide compilation dependencies only. The two embedded SQL files are compiler inputs. No store test, G01 selection, database operation or migration ran.

Each isolated Go 1.27.5 process used a private network namespace, synthetic in-process or loopback fixtures, an empty initial environment, read-only modules and disabled downloads. The pair shared a new private cache. Both preflights exceeded 3 GiB available memory and 3 GiB free scratch space. Each had one build slot, two Go processors, a soft memory limit of 512 MiB per Go process, a 120-second package timeout and a 1,500-second outer deadline. The intervals include compilation. Vet and the full suite remain outside this selection.
