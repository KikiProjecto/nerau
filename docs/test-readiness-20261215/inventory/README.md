# C16 · Which units belong to the position?

[Assessment](../README.md) · [Scenario](../scenarios.md#portfolio-and-exits) · [Tasks 26a and 26b](../tasks/plan.md#wp09-and-wp10-application-rehearsal)

**A wallet can still show ten units after the original ten have left.** A matching balance alone cannot identify the purchase, its basis or which generation an exit belongs to. In `replacement-deposit` the amount still agrees at every stage. Removing attribution withholds the entire sale. In `empty-associated` the first account is empty and the second holds ten. Neither case justifies closing the position.

## Results on December 15

All [nine checks](results.txt) passed against the independent [reference calculation](probe.py). The [39 named examples](examples.json) replace fields in one invented lot and state the expected first reason. The [tests](test_probe.py) compare that reason and the resulting position, reserve, claim and monetary effect. The four categories describe the calculation only. No Go application, wallet, sender or store ran.

| First result | Cases | Effect in the example |
| --- | ---: | --- |
| Matched | 2 | Gross proceeds equal or exceed the floor. Clear the lot, retain the order claim and leave the reserve locked. |
| Reject | 17 | Contradictory account, amount, generation, movement, floor or payment evidence prevents ordinary accounting. |
| Hold | 11 | Preserve an unsupported inventory, legacy generation or unsettled outcome for review. |
| Unknown | 9 | A required fact is unavailable. No automatic adjustment or credit follows. |

Both matches use ten raw units of one classic token at zero decimals. The only attributed account is `A`. The order is `order-7` against `lot-7`. Subtracting a fee of 5 and tip of 2 from gross proceeds of 140 gives **133 lamports net**. Removing basis of 107 gives **26 realized**. The 11 locked in `asset-3` remain separate. The [independent cash examples](../portfolio/README.md#independent-accounting-examples) also cover a valid negative net sale. These two C16 matches both have positive net proceeds. The [restart example](../restart/README.md) uses a different quantity and fixture.

All 37 other cases retain the input claim, lot fields, reserve and selected disputed observations. The calculation produces no monetary result. A real disputed fill would still require the actual debit, evidence and hold to be recorded. The returned fields alone cannot recover it.

## Checks beyond the 39 examples

- For all eleven splits of ten across A and B, both row orders hold. This includes a zero balance in B. Relabeling both rows A rejects a duplicate in either order. This deliberately narrow example has no attribution rule for a second account.
- Remove each required field in turn. Change the account identity on either side of the sale. Change order, generation, account and quantity independently at intent, construction, verification and accounting. Even agreement between the last three stages cannot repair the wrong input at construction.
- With one million units requested, both 999,999 and 1,000,001 fall within the receipt's relative tolerance. At zero decimals, 9,007,199,254,740,992 and the next integer share a floating-point display. The raw comparisons distinguish every pair. The tests include a matching maximum uint64 quantity and reject overflow.
- Vary the post-sale observation from missing to empty, unchanged and zero. A fenced, pending or unknown claim stays unsettled in all four cases. Change the reserve account, generation or principal and withhold the result. A payer change of 144 would silently add the 11 reserved lamports to the sale.

## Where the Go paths diverge

| Boundary | Current source | Evidence the application still needs |
| --- | --- | --- |
| Startup | [Balance](../../../internal/exec/balance.go) reads the associated account. [Reconcile](../../../internal/pipeline/reconcile.go) can remove a row on zero or replace its quantity from the display amount. | Compare a complete inventory with independently attributed movements and outstanding claims before changing a lot. Distinguish account absence from an observed zero. |
| Construction | [BuildSell](../../../internal/exec/solana.go) requests the associated balance. [Execution](../../../internal/exec/exec.go) checks the sold raw amount against that builder input. Jupiter V1 still refuses signing. | Compare the builder input with the frozen order and position generation before any simulated send. A larger deposit cannot increase the order. |
| Verification | [tokenTotal](../../../internal/exec/verify.go) sums the wallet's rows for the mint in the transaction. [receiptMatches](../../../internal/pipeline/accounting.go) compares token quantities with a relative tolerance of `1e-6`. | Bind actual accounts, raw units, generation, finalized outcome and separate native flows. A transaction can omit an untouched account. A net payer difference alone cannot prove the gross floor. |

## What would establish the original requirements?

The [scope](scope.json) pins the six source files, [semantic contract](../../semantic-route-contract-20261127.md), [durability plan](../../next-phases-20261215/durability.md) and six [original rows](../../next-phases-20261215/acceptance.json). All six remain open.

| Ordinal and case | Next distinguishing observation |
| --- | --- |
| 75 · I06 | Supply an external deposit, split balances and a same-sized replacement. Show which accounts were covered at which slot and how the lot was attributed. Observe zero unauthorized quantity changes or sends. |
| 94 · D06 and 95 · D07 | Use [R05 and R06](../recovery.md#interruption-matrix) to distinguish a stop after fencing but before a call from one lost reply. Independently count zero versus one initial sale calls. Require no second call and retain the original signature claim. |
| 105 · E09 | Inject a finalized wrong quantity, stale generation or below-floor result. Preserve actual evidence and the wallet hold. Verify zero ordinary accounting and no second liquidation. |
| 113 · A06 | Read the closed lot and still-owned reserve in a fresh session. Prove separate identities, exact cash and one accounting effect. |
| 123 · C07 | Enumerate a legacy open generation after restart. Keep it visible with its review owner and monitoring obligations. No automatic adoption or deletion. |

Completeness, attribution, finality and fee components here are supplied facts. The probe has no independent source, slot consistency check, dispatch counter, atomic commit or restart. For the application, retain those observations separately and keep unrelated exits running. The [receipt](receipt.json) binds exit 0, empty stdout, the named results and unchanged inputs. Verify the [manifest](SHA256SUMS) from this directory with `sha256sum -c SHA256SUMS` or use the [combined checker](../README.md#verify-the-saved-evidence) from the repository root.
