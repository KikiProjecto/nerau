# Independent checks for the restart observer

[Recovery rehearsal](../recovery.md) · [Task 27](../tasks/plan.md#wp09-and-wp10-application-rehearsal) · [Approved scope still required for WP10](../../technical-completion-plan-20261129.md#wp10--connected-positive-and-faulted-whole-application-proof)

**B needs the same hold in R05 and R06.** A may have stopped between the fence and the sender call, or immediately after calling the sender. The independent observer can distinguish these histories. B cannot infer which one occurred from a missing reply. Either history consumes A's opportunity to dispatch.

The [invented event lists](examples.json) describe one branch of four proposed schedules. Each begins with a completed purchase. R05, R06 and R09 interrupt a sale. The [six checks](results.txt) exercise the expected evidence for the observer. No application process, database connection, real order or restart was involved. All 17 integration schedules remain unrun.

| Example | A's simulated calls | B's simulated calls | Expected recovery | Expected end |
| --- | ---: | ---: | --- | --- |
| R00 | 1 | 1 | Same open lot. B blocks another purchase, monitors it and sees a fresh exit trigger. | Exactly one sale applied. |
| R05 | 1 | 0 | Sale fenced. A never invoked the sender for that sale. | Lot and pending sale retained. |
| R06 | 2 | 0 | Same sale fenced. A called the sender and has no terminal result. | Same lot and pending sale retained. |
| R09 | 2 | 0 | Sale already accounted for. A lost the reply. | B reads the committed result once. No new accounting or dispatch. |

The [observer examples](test_examples.py) compare the ordered events and three images independently. They derive cash, basis and reserve from the [proposed G05 arithmetic](../../next-phases-20261215/durability.md#money-and-reserve-oracles). Starting at 1,000 lamports, the purchase leaves 882 in cash, 107 in basis and 11 in reserve. The example holds 250 raw units of `lot-7`. The sale adds 133 in cash, clears the lot and leaves the reserve intact. Cash of 1,015 plus reserve of 11 reconciles with the realized gain of 26. A separate reserve release is outside these examples.

Three counterexamples explain why the future observer needs separate evidence channels.

* Replacing the lot identity while preserving every number must fail at recovery.
* Releasing rent with the sale can leave the total at 1,026 and still put the 11 in the wrong account.
* Repeating a call after a lost reply can leave the observed monetary image unchanged. The sender's independent record must expose the extra call.

The checks omit, repeat and reassign each checkpoint, remove each image and substitute a floating-point value for each integer. These are fixed sequences. The labels A and B are placeholders. The future observer must independently establish process exit, session release, ownership generation, ordered checkpoints, complete inventory and effect counts under [G07 and G08](../../../ROADMAP.md#gate-by-gate-closure-map). These examples neither authenticate input nor exercise those mechanisms.

The [scope](scope.json) records the isolated command, input hashes and relevant original rows. The [receipt](receipt.json) records exit 0, unchanged inputs, empty stdout and the verbose [stderr](results.txt). Verify the saved [checksums](SHA256SUMS) with `sha256sum -c SHA256SUMS` in this directory.
