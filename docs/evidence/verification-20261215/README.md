# Nerau offline evidence · December 15, 2026

**The compiled synthetic pipeline, nine paper journal runs and four wallet-study runs matched their respective fixtures.** The application keeps dry-run positions in memory. No result here establishes application recovery after restart. See the [readiness assessment](../../test-readiness-20261215/README.md) for the next decisions and the [checklist](../../test-readiness-20261215/tasks/todo.md) for remaining work.

## Verify the saved records

From the repository root, use Python 3.11 or newer with assertions enabled. The [verifier](verify.py) uses the standard library. It reads the checkout and evidence without executing any recorded command, extracting files, starting services or contacting a provider.

```sh
python3 -B docs/evidence/verification-20261215/verify.py
```

The default check validates the [index](../../next-phases-20261215/acceptance.json), all 205 ordered keys and the technical plan hash. To reproduce the full comparison where both original files are available, append the original and joined ledger paths in that order. The [roadmap](../../../ROADMAP.md#accepted-evidence-versus-readiness) identifies the join. Its `parent_ledger.path` identifies the original. Neither external file is bundled or opened by default.

```sh
python3 -B docs/evidence/verification-20261215/verify.py "$original_ledger" "$joined_ledger"
```

The full comparison matched the original status, ordinal, key and canonical row hash for every entry, including nested history. The indexed case expectations and effects matched the corresponding source fields. All 23 stages, 29 named records, 78 mandatory cases, 54 local controls and 21 `auth_r2` entries retain their original decisions. The join records zero additions, deletions, changes of owner or effect, and new verdicts. The [G01–G14 decisions](../../next-phases-20261215/README.md#decisions-to-collect-in-order) remain in force.

The [outer checksum list](SHA256SUMS) binds the files here, the eleven packet checksum lists, the previous offline checksum list and both planning indexes used by the verifier. Each packet covers its own files. A mismatch or a changed source tree stops verification. Check the original snapshot before drawing conclusions about newer code. These are checks for internal consistency. The hashes have no independent signature.

### Test the verifier

The [regression tests](test_verify.py) change copies in memory. They check duplicate JSON fields, nonfinite numbers, missing or misplaced Go events, swapped recovery reports, absent counters, changed build associations, journal digests, cash and eligibility. The report checks also alter the recorded stream digest to match the altered report. No application command runs.

```sh
python3 -B docs/evidence/verification-20261215/test_verify.py -v
```

An initial check accepted an early package pass, an output event with an unknown test name and a nonfinite JSON value when tested independently of file checksums. The verifier now rejects all three. The full ledger comparison also checks that no indexed expectation or effect was dropped. The original streams remain intact.

## Follow one result

1. Find the experiment in the [46-run index](run-index.tsv), ordered by UTC start time. Paths are relative to this directory. Row names are local to their packet. Compare the actual exit with the expected exit and the exact arguments in the linked scope. The first run started December 14 at 22:42 UTC and the last ended December 15 at 01:47 UTC, both December 15 in Jakarta.
2. Check the result's time interval and stream hashes. A selector must account for every test and subtest, one run and the corresponding terminal action, plus the package result. Each output event belongs to an active package or test. Child reports must appear in the expected test and order. Empty streams for format, vet and build are recorded separately.
3. Find the source digest in the scope and compare its manifest. A single-command scenario has a `manifest` field. The build batches have `source_sha256`. The named test scopes have `input_manifest_sha256`. The build receipt supplies the digest of the executable used by the later experiment.
4. Use the [test index](test-index.tsv) to locate any of the 601 top-level declarations. `at_intake` refers to the earlier [573-row CSV](../../test-readiness-20261215/test-evidence.csv). `current` means at least one paired selection has identical test-file bytes. Production files or other inputs may have changed in the meantime. `earlier` means the paired selection used older test-file bytes. `unmatched` means no corresponding December 15 paired selection.

## Source and selection history

The work began from `main` at `be4582d3589692989b5e17496e05db65007d41fb` plus 24 modified tracked and 21 untracked files. The [intake manifest](../offline-20261214/source.sha256) has 161 inputs. The [application manifest](../application-20261215/source.sha256) has 168, including two SQL files and the two module files. The [28-path delta](source-delta.tsv) covers 21 modified and seven added Go files. No intake path was deleted.

The [review archive](review.tar.gz) contains 38 regular files. `intake/` holds the original status, diffstat, 283 file hashes, 21 link destinations and both original root documentation files. `prior/<sha256>/<path>` holds the 30 earlier Go file versions needed to reconstruct every source manifest from this checkout. `review/source.patch` describes the changes from the already modified intake. The verifier reconstructs the patch in memory and checks every byte. The archive includes its own checksums. The patch is for inspection only. It does not capture changes made before intake. The [previous report](../../offline-verification-20261215.md) links the earlier archive.

There are 14 distinct source manifests including intake. The timeout and retry used the same source. The combined build reused the market snapshot, and the last application build reused the resolver snapshot. Each row below counts the same set once per mode.

| Evidence and exact scopes | Passing source | Top-level | Ordinary names | Race names | Earlier result |
| --- | --- | ---: | ---: | ---: | --- |
| [Settings display](../operator-settings-20261215/README.md) | [corrected](../operator-settings-20261215/corrected.sha256) | 56 | 265 | 265 | [Timeout](../operator-settings-20261215/before-result.json), then [four failures](../operator-settings-20261215/before-retry.stdout) |
| [Settings and startup](../operator-settings-20261215/integrated-scope.json) | [integrated](../operator-settings-20261215/integrated.sha256) | 65 | 306 | 306 | [Five failures](../operator-settings-20261215/before-bounds.stdout) |
| [Paper output loss](../paper-recovery-20261215/README.md) | [paper](../paper-recovery-20261215/paper.sha256) | 8 | 21 | 21 | Additional fault coverage |
| [Subscription identity](../listener-20261215/README.md) | [listener](../listener-20261215/listener.sha256) | 12 | 47 | 47 | [Five failures](../listener-20261215/before-listener.stdout) |
| [Market cancellation](../market-20261215/README.md) | [market](../market-20261215/market.sha256) | 16 | 33 | 33 | [Six failures](../market-20261215/before-market.stdout) |
| [Peak continuity](../position-20261215/README.md) | [position](../position-20261215/position.sha256) | 20 | 33 | 33 | [One failure](../position-20261215/before-peak.stdout) |
| [Balance evidence](../resolution-20261215/README.md) | [resolution](../resolution-20261215/resolution.sha256) | 14 | 136 | 136 | [Twelve failures](../resolution-20261215/before-resolution.stdout) |
| **Distinct package/name pairs** | Across the seven selections | **135** | **576** | **576** | All 33 failing names subsequently passed in both modes |

Every `corrected` name also occurs in `integrated`. The December 14 totals describe a different source and selection. The 28 new declarations all have a December 15 pair against current test-file bytes. Of the 135 matched declarations, 132 match their current test files. The following three only match the earlier listener selection. The other 466 declarations have no match in this series.

- `TestListenerSessionReleasesCancellationOnEveryDisconnect`
- `TestListenerSessionMessageLimitIncludesFragments`
- `TestListenerSessionCancellationClosesQuietRead`

## Attempts and artifacts

The 22 scopes contain 47 planned entries. The [corrected settings build](../operator-settings-20261215/corrected-scope.json) is **NOT RUN** for evidence purposes. Its proposed output name also appears in the integrated scope. The sole [build result](../operator-settings-20261215/build-result.json) names the latter explicitly. Of 46 recorded exits, 33 were zero. Six exits of 1 reproduced regressions and one rejected the altered capture digest. Three exits of 20 and two of 30 were expected paper holds and refusals. Exit 124 was the original timeout. It missed its expected outcome and earns no test credit.

| Build | Executable SHA-256 | Post-build evidence |
| --- | --- | --- |
| Integrated `nerau` | `0d73a495dfb9e25191e48665b449d37b0328ab7e90e41244694b7e46594476b1` | [First compiled self-test](../operator-settings-20261215/compiled-result.json) |
| [Combined](../combined-20261215/README.md) `nerau` | `b836555f944907d5bd1f7d07ccd67b5a7e47519e840723841fd3eae9f15568f4` | [Intermediate self-test](../combined-20261215/scenario-result.json) |
| Combined `nerau-paper` | `932dfc47983be0f61bf7aae47afca75b041c9b2b6887085b52cfc1457221604a` | [Nine V1 paper runs](../paper-cli-20261215/README.md) on tmpfs |
| [Application](../application-20261215/README.md) `nerau` | `f2bc33f08aa446327eebab94712c30445aff19261c2c0a52344ab5060de4ecb4` | [Last self-test](../application-20261215/scenario-result.json) and four study runs covering [the initial screen and refusal](../wallet-study-20261215/README.md) and [timing, FIFO and cost corrections](../study-edges-20261215/README.md) |

All four local binary hashes matched the receipts during reconciliation. Binaries and caches are outside this packet. The portable verifier checks the links between build and consumption receipts. Each compiled self-test produced the same bytes as the [historical fixture](../offline-20261214/self-test.json). The V2 child tests ran separately from the V1 executable experiments. Twelve V2 child reports per mode include eight recoveries with no new loader, collector or observed default HTTP calls.

## Limits and review

The launch records specify a separate network namespace, an empty initial environment and read-only source and modules for Go commands. Tests use local fixtures, including loopback sockets. Named scopes record the excluded 2,885 G01 names, stream digests and zero overlap. The selected store cases concern settings and position command tags. The verifier checks the recorded exclusions without fetching or replaying G01. The [earlier scope incident](../../offline-verification-20261215.md#earlier-scope-error) remains excluded. Full-project build and test validation is outstanding.

The [peak-write decision](../position-20261215/README.md) warrants explicit review. The process holds new buys on uncertain writes. A missing or conflicting row also prevents selling the affected token. Persistence of that hold and the highest mark remains unproved. None of the 17 [application recovery schedules](../../test-readiness-20261215/recovery.md) ran. Real observation, credentials, databases, workload qualification, delivery, signing and trading remain outside the demonstrated boundary. [Four-owner review](../../test-readiness-20261215/tasks/plan.md#wp14-independent-reviews) follows the external handback.
