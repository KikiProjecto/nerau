# Model, wallet study and rendering checks · December 15, 2026

**All 138 selected top-level tests passed in ordinary and race modes.** None had appeared in the two December test packets. Each mode produced 1,100 structured RUN/PASS pairs including subtests, one additional child visible in text and three package passes. Both commands exited 0 with empty stderr and no skips. The [combined index](declarations.tsv) points to the exact lines for every new top-level result.

| Package | Top-level | Structured names per mode | Child in text only | Evidence boundary |
| --- | ---: | ---: | ---: | --- |
| [Model](../../../internal/model) | 117 | 1,044 | 1 | Records, revisions, canonical encoding, time, order transitions, accounting and rejection cases |
| [Wallet study](../../../internal/walletstudy/study_test.go) | 19 | 54 | 0 | Synthetic lots, partial sales, rent, contradictory costs, history, strict decoding and cutoffs |
| [Rendering](../../../internal/render/pnl_test.go) | 2 | 2 | 0 | PNG dimensions, repeatability, gain/loss distinction and unavailable USD versus known zero |

## What changes for the roadmap

* The [pause and resume test](../../../internal/model/admission_revision_test.go) at line 50 rejects an old candidate after both revision and pause epoch reach 2 with the original settings restored. Task 10 still needs that protection at the application admission boundary. The [current comparison](../../../internal/pipeline/admission.go) checks values.
* [Simulation tests](../../../internal/model/simulation_test.go) establish the parent record's syntax, field binding and integer boundaries. The [G03 decision](../../g03-simulation-coverage-decisions-20261215.md) still governs the missing coverage record. The [reserve tests](../../../internal/model/order_semantics_test.go) check a one-way revision. They cannot resolve a real lot's ownership, applied fees or the G05 loss window.
* The wallet tests complement the [compiled study](../study-edges-20261215/README.md). An episode that qualifies in the reconstructed history may still have had only 29 visible sales at decision time. No eligibility, send, database, delivery or performance claim follows from these tests.

## Scope and receipts

The [scope](scope.json) was frozen before either invocation. It records the exact arguments, both mode settings, tool digests, exclusions, permitted writes and resource checks. Its SHA-256 is `53936671087bb83779030669e454f3c4d42848f3d22f191cb2de71311f32e57d`. The [52 inputs](source.sha256) are the three package directories and two module files copied from the [168-input application snapshot](../application-20261215/source.sha256). The checkout, private configuration and store package were outside the mounted source. The seven already exercised model tests in [pricing](../../../internal/model/pricing_test.go) and [validation](../../../internal/model/validation_test.go) were excluded by name.

The preflight inspected all December 14 and 15 test streams and the two historical G01 name sets. The latter contained the same 2,885 names in `nerau/internal/store`. None of the five frozen G01 paths were included. No previous command or cache was reused. The [expected names](expected.json) came from the 138 declarations and 70 selected `t.Run` sites, including generated numeric cases and duplicate-name suffixes.

The local Go 1.27.5 commands used Linux/amd64, a separate network namespace, an initially empty environment, read-only source and modules, downloads disabled and a fresh private scratch directory shared only by this pair. Each checked for more than 3 GiB available memory and 2 GiB free scratch space. `-p=2`, `GOMAXPROCS=3`, `GOMEMLIMIT=768MiB` per Go process (soft), a 120-second package timeout and a 1,500-second outer deadline bounded the work. Vet was disabled. Compilation time is included in the intervals below.

| Mode | UTC on December 15 | Receipt | Streams |
| --- | --- | --- | --- |
| Ordinary | 04:45:47–04:47:42 | [Exit, resources and hashes](ordinary-result.json) | [stdout](ordinary.stdout) · [stderr](ordinary.stderr) |
| Race | 04:50:17–04:53:06 | [Exit, resources and hashes](race-result.json) | [stdout](race.stdout) · [stderr](race.stderr) |

## One oversized subtest

The initial count check stopped after the ordinary command. The [origin fixture](../../../internal/model/semantic_trust_test.go) at line 228 uses a 4,097-character host. Its 4,150-byte subtest name exceeded the [Go converter's input buffer](https://github.com/golang/go/blob/go1.27.5/src/cmd/internal/test2json/test2json.go#L76-L98). The converter emits [partial lines](https://github.com/golang/go/blob/go1.27.5/src/cmd/internal/test2json/test2json.go#L534-L606). In these receipts the exact framed RUN and PASS appeared as ten output fragments on the active parent, at ordinary lines 3721–3730 and race lines 3667–3676. No individual JSON action pair exists for this child.

The [framing record](framing.json) binds the local converter hash, original ordinary result, child name and [reader](framing.py) before the race run. The reader requires the exact parent, child name, both control markers, order, labels and elapsed-time syntax. It keeps that child outside the structured totals. The original scope and expected names stayed unchanged. The ordinary selection ran once. Five [verifier tests](test_check.py) passed, including corrupted fragments with recomputed stream digests, a skipped test, lost package pass and substitution of excluded tests.

## Read the combined index

The [601 rows](declarations.tsv) join by package and test. The file and line locate the current declaration. `dec14` records paired, ordinary-only or blank from the [intake CSV](../../test-readiness-20261215/test-evidence.csv). `dec15_original` carries the [original index](../verification-20261215/test-index.tsv) classification of matching test-file bytes (`current`), an earlier version (`earlier`) or no pair (`unmatched`). `dec15_contracts` marks only this supplement. The four `run` and `pass` columns are one-based line numbers in this packet's raw streams. Empty columns add no credit. Filter `december` for the combined result of either day (`paired`, `ordinary` or `unmatched`).

* **December 15** has 273 top-level pairs across snapshots, including 270 with matching test-file bytes. Its 1,676 distinct structured names in each mode comprise the prior 576 and the additional 1,100. The text-only child stays separate.
* **December 14 and 15 together** have 374 paired declarations, 14 with an ordinary pass only and 213 without a match in either packet. The two dates overlap on 63 ordinary and 58 paired declarations. These counts describe historical evidence. A matching test file alone cannot establish identical dependencies or line coverage.

## Verify from the repository root

Use Python 3.11 or newer with assertions enabled. These checks read files and test altered in-memory copies. They never run Go, a recorded command or a service.

```sh
python3 -B docs/evidence/contracts-20261215/check.py
python3 -B docs/evidence/contracts-20261215/test_check.py -v
```

The [checker](check.py) verifies the [local checksums](SHA256SUMS), calls the [original verifier](../verification-20261215/README.md) and reconstructs the table. It accepts the same optional pair of original and joined ledger paths. It checks the G01 exclusion against recorded hashes and the disjoint package list. It requires no access to the original G01 streams. These checks establish internal consistency. The original 46 results and gate decisions remain separate. The [assessment](../../test-readiness-20261215/README.md) describes remaining work.
