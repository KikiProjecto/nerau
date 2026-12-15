# November paper tests and December evidence

[Readiness assessment](../README.md) · [Control map](../wp11/controls.md) · [Comparison](overlap.tsv)

Of the 195 current Go declarations without a December result, **54 have a matching package and name in both modes of an earlier paper selection**. Only 18 of those 54 match the current test file byte for byte. The other 36 have earlier test files. Even an identical test file leaves dependencies, environment and the rest of the application unverified. Keep all 209 December gaps, including the 14 ordinary-only declarations.

## How to read the comparison

The [comparison code](overlap.py) joins the [December declaration index](../../evidence/contracts-20261215/declarations.tsv) after its [18 additions](../../evidence/boundaries-20261215/added.tsv) with two [November selections](../wp11/observation.md#evidence-register). It uses the full package path and top-level test name. Each mode must have a matching run and pass within the same stream. Children never contribute a top-level match.

| Top-level names | V1 only | V2 only | Both | Neither | Total |
| --- | ---: | ---: | ---: | ---: | ---: |
| No December result | 35 | 12 | 7 | 2 | 56 |
| December pair | 2 | 4 | 1 | 1 | 8 |
| Absent from current source | 1 | 0 | 0 | 0 | 1 |

The 46 V1 and 24 V2 names share eight entries. Their union has 62 names. The three current files contain 64 declarations. Adding the retired name yields the 65 rows in [overlap.tsv](overlap.tsv). The 54 historical matches among the gaps cover 27 journal, 21 source and six CLI declarations. Of these, 37 map to original test selectors. The [54 control rows](../wp11/controls.md) and the 54 V2 negative fixtures have different denominators.

- `file` and `line` locate the current declaration. `controls` lists the original PJ and OB identifiers using that selector. A dash means no corresponding entry.
- `stream:run-pass` gives the zero-based stream number and one-based JSON event lines for the two endpoints. Other tests can run between them. V1 stream 0 is `final-{ordinary,race}.log`. V2 uses `logs/{ordinary,race}-candidate-v1-{0,1,2}.stdout.jsonl` for source, journal and CLI respectively.
- `same` and `changed` compare the whole test file with the [recorded SHA-256 values](sources.json). All six V1 files differ today. Five V2 files match, including all three implementation files. The CLI test file differs.
- Both V1 logs show `TestPaperJournalPJ29FilesystemRefusal/foreign-uid` skipped at line 1776. The parent passed. Its result cannot establish the foreign-UID behavior.

## What still needs a separate check

The V1 partial-capture test expected exit 20 and a recorded `UNKNOWN_HOLD` frame. The [current test at line 215](../../../cmd/nerau-paper/main_linux_test.go) requires exit 30, no available state, no durable acknowledgment and only the initial journal line. The older result cannot cover that change. The [V2 child at line 538](../../../cmd/nerau-paper/main_linux_test.go) returns immediately outside its child context. For task 29, trace the invoking parent, child mode, actual exit and journal bytes before crediting a process exercise. Both declarations lack direct top-level matches in the reviewed November and December selections.

## Verify saved records

Run the [integrated checker](../check_readiness.py) from the repository root with Python 3.11 or newer and assertions enabled. The first command checks the pinned files, source differences, selector assignments and joined table locally. It relies on saved event references. The second requires an authorized local copy of the [original artifact directory](../../security-completion-plan-20261129.md#immutable-reference-register).

```sh
python3 -B docs/test-readiness-20261215/check_readiness.py
python3 -B docs/test-readiness-20261215/check_readiness.py --history /path/to/artifacts
```

`--history` verifies the original and joined ledgers, both November packet manifests, the six source pairs and archived receipts. It rebuilds the event references in memory and compares them with the table. It checks 529 V1 and 132 V2 named passes per mode including children. Neither mode launches Go, contacts a service or changes an acceptance decision. The [six saved regression results](results.txt) cover [altered in-memory examples](test_overlap.py). Their scope excludes the original application experiments.
