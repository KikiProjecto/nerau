# WP11 offline review · December 15, 2026

[Assessment](../README.md) · [Assignments](../tasks/plan.md#wp11-evaluation) · [Historical index](../../next-phases-20261215/acceptance.json)

The [observation review](observation.md) and [control map](controls.md) trace 75 of the original 205 rows to existing code and receipts. The [decision-time examples](replay.md) use the synthetic wallet evidence to distinguish a historical reconstruction from the data available at an earlier decision. All existing gate decisions stand.

## Check the saved evidence

From the repository root, use Python 3.11 or newer with assertions enabled. These checks read local files. They never run the original commands, create a journal, look up credentials or contact a service.

```sh
(cd docs/test-readiness-20261215/wp11 && sha256sum -c SHA256SUMS)
python3 -B docs/test-readiness-20261215/wp11/check.py
python3 -B docs/test-readiness-20261215/wp11/replay.py
python3 -B docs/test-readiness-20261215/wp11/test_wp11.py -v
```

The portable [table check](check.py) pins the original index, checks the order and status of the 21 observation and 54 control rows, resolves references to 39 distinct Go test names and checks the first-failure distribution of the 54 V2 negative fixtures. It checks a digest of the original selector lists by row, so swapping two rows' selectors fails even if the total stays the same. Missing historical files earn no credit.

The [reference calculations](replay.py) check the fixture and report hashes, display the two event views, compare both fee calculations with their saved reports and compute a hypothetical position. All 13 [regression tests](test_wp11.py) passed. They include altered dispositions, a parent pass with a child skip, out-of-order or incomplete logs, changed prefix evidence, delayed evidence, an unseen price change, fee conflicts, equality at expiry and incomplete depth.

With an authorized copy of the original artifacts, the optional argument is the directory `B` in the [historical register](../../security-completion-plan-20261129.md#immutable-reference-register). For the existing local records the following comparison passed.

```sh
python3 -B docs/test-readiness-20261215/wp11/check.py \
  /home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts
```

| Saved evidence | Comparison |
| --- | --- |
| November 28 V1 | All 135 manifest entries matched. Each original selector and named extra record maps to its row. Both streams retain the same foreign UID skip. Each of 1,360 retained lengths matched the corresponding journal prefix digest, reason, state availability, exit and absence of action or durable acknowledgment. The 403 readback records one attempt and a consumed grant. |
| November 29 policy and V2 implementation | All 85 policy entries and 109 candidate entries matched. Every frozen negative case matched its embedded fixture and passed in both recorded modes. The three recovery pairs preserve heads, states and normalized observations. |
| December 15 checkout | Five reviewed files still match. The changed CLI test is identified in the [source delta](../../evidence/verification-20261215/source-delta.tsv). Use the [existing verifier](../../evidence/verification-20261215/README.md) for the full application manifest and 46 results. |

The optional check uses the original V1 and V2 offline packets and the V1 refusal metadata. It does not open the raw response from the actual request. The historical security and engineering conclusions were read separately from the two [review reports](observation.md#evidence-register). The local [checksums](SHA256SUMS) cover the review files only. The previous evidence remains unchanged.

## Decisions still required

* **28.** The account owner and Kenny establish permitted access, no-spend limits and retention. Secure provision and a new one-attempt grant remain separate. No provider probe is needed to review the code.
* **29.** A future permitted actual V2 journal needs fresh keyless recovery evidence. Foreign ownership, Darwin compatibility, power loss and application recovery remain distinct.
* **30.** The admitted real population, basis, attribution and wallet links are outstanding. The historical reports cannot activate a wallet.
* **31.** The data owner and Kenny need a revision clock, independently reviewed universe, causal cost rules and an untouched evaluation period. The Python examples provide expected outcomes for a future implementation. The prospective evaluation has not run.
