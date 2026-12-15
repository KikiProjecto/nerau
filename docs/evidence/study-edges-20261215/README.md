# Wallet study timing, FIFO and fee corrections

[WP11 task 30](../../test-readiness-20261215/tasks/plan.md#wp11-evaluation) · [C19](../../test-readiness-20261215/scenarios.md#evaluation-and-delivery) · [Frozen expectations and commands](study-edges-scope.json) · [Checksums](SHA256SUMS)

**A qualifying historical report used a sale that became available one microsecond after the evaluation cutoff.** At the cutoff the records showed 29 sales and one unit still open. The sale brought the reconstructed history to 30 resolved episodes and 21 wins. The [v1 profile](../../wallet-study-v1-profile-20261127.md#scope-and-authority) permits this later reconstruction. A replay of a decision made at the cutoff must exclude the late evidence.

## Two distinct inputs

| Manifest | Exit and output | Result |
| --- | --- | --- |
| [Ten synthetic candidates](fixtures/edges-manifest.json) | [Exit 0](edges-result.json) · [Report](edges.stdout) | Four qualified under the fixture policy, three unqualified, three unknown. |
| [Correction for the same fee candidate](fixtures/correction-manifest.json) | [Exit 0](correction-result.json) · [Report](correction.stdout) | One unqualified. The correction supplies a missing cost for one of the original ten candidates. |

Each manifest ran once with the [application build](../application-20261215/README.md). The [initial policy](fixtures/edges-policy.json) and [corrected policy](fixtures/correction-policy.json) bind their own files and synthetic review references. The process had a cleared environment, a separate network namespace and read-only access to the executable and fixture directory. All 17 input hashes were unchanged after each run. Both diagnostics were empty. Every report and the two summaries kept authentication, activation and paper-review eligibility false.

The [verifier](../verification-20261215/verify.py) checks the recorded scope digest, input identities, executable, sorted wallet list, all five criteria, exact quantities, duplicates, charges, exclusions and final episode of each case. These runs use different manifests from the [first study](../wallet-study-20261215/README.md). None of the results describes real wallets or grants activation.

## Which events could a decision use?

The seven timing cases have identical economics. The first 29 pairs contain 20 wins and nine losses. All 29 pairs and the last purchase happened before the activity window. The last sale would add a win. The [fixture policy](fixtures/edges-policy.json) fixes activity start at November 20, 2026 00:33:55.773903 UTC and the exclusive event cutoff at November 27, 2026 00:33:55.773903 UTC. Capture follows at 01:00 UTC on November 27. The synthetic freeze is later still.

| Final sale | First availability | Historical result |
| --- | --- | --- |
| [One microsecond before activity](fixtures/before.json) | At activity start | Unqualified. Arrival during the window cannot move an earlier swap into it. |
| [At activity start](fixtures/at.json) | Same instant | Qualified. The activity interval includes its start. |
| [One microsecond after activity start](fixtures/after.json) | Same instant | Qualified. |
| [At activity start, late arrival](fixtures/backfilled.json) | One microsecond after cutoff | Qualified at reconstruction. The cutoff view lacks that sale. |
| [At activity start, after capture](fixtures/after-capture.json) | One microsecond after capture | Unknown. The capture cannot substantiate that sale. |
| [One microsecond before cutoff](fixtures/inside.json) | At cutoff | Qualified. |
| [At cutoff](fixtures/at-cutoff.json) | At cutoff | Unknown. The sale lies outside the declared interval. |

For the late arrival, the independent check keeps events strictly before the cutoff whose evidence was available by the cutoff. This leaves 59 records, 30 purchases and 29 sales. Even the visible 20 wins out of 29 sales fall short of 70%. The feed could still be incomplete. Preserve the gap and withhold qualification. The check only filters this fixture. It does not establish that a review, a complete population or a tradable price was available then.

## Independent arithmetic

- [Two lots](fixtures/fifo.json) cost 20 for two units and 40 for two more. Selling three for 54 consumes 20 from each lot. Four in expenses leaves a period result of 10. One unit remains with gross basis 20.
- [Fractional allocation](fixtures/fraction.json) starts with three units for 10 and one for 7. Selling two for 9 consumes 20/3 of basis. The two units left carry 31/3. Three in expenses gives a period result of −2/3. Both lot cases stayed open with zero resolved episodes and an unknown closed rate.
- [Unknown cost](fixtures/fee-unknown.json) links a failed attempt to a closed episode and repeats the identical record. There is one failed attempt and one duplicate. Its cost, the period result and the episode sign remain unknown. The [correction](fixtures/fee-corrected.json) supplies the cost of 3. Proceeds of 12 less basis 10 and one charge of 3 produce a loss of 1. The original report remains available.

Task 31 still requires an approved historical population, a decision-time replay policy, a cost model and a prospective holdout. The fixture freeze is synthetic. No actual performance evaluation, application recovery, provider observation or change to the 205 decisions follows from these experiments.
