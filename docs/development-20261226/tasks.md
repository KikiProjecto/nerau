# New offline assertions · December 26, 2026

**First new candidate: test whether a refund can borrow another account’s rent.**
The wallet total and both final account balances can be right even when a refund
was impossible at the time. A single-account over-refund does not distinguish
those checks.

This queue covers [WP11 tasks 30–31](../test-readiness-20261215/tasks/plan.md#wp11-evaluation),
not the [review of already written tests](plan.md#two-separate-next-actions).
It proposes no change to Task 15b. At `main` / `0bba35fd0ce5` plus the existing
working-tree edits, [the study package](../../internal/walletstudy/) contained
`study.go` and `study_test.go`; neither proposed test below existed. These are
missing **assertions**, not findings that the evaluator is broken. No code,
execution, or validation is authorized here.

| Priority | Existing task | Proposed responsibility and next decision |
| --- | --- | --- |
| 1 | 30 · rent attribution | Buffey checks the account balances below; Kenny selects one test author and freezes the inputs; Napoleon independently checks the expected report. |
| 2 | 30 · inventory attribution | Separate alternative, not an extra case under priority 1. Same roles; freeze both mint identities and per-mint balances before assignment. |
| Hold | 30 · actual history → 31 · causal replay | Data owner and Buffey return population, linked-wallet exclusions, coverage and decision-time evidence; TroyHunt reviews provenance and retention. Kenny records unresolved inputs. No implementation path assigned. |

## 1. Reject a temporary overdraft on one rent account

**Only proposed write:** `internal/walletstudy/rent_prefix_contract_test.go` ·
`TestWalletStudyRentPrefixByReference`. The [v1 profile](../wallet-study-v1-profile-20261127.md#computation-and-decision)
separates principal from expenses. [Evaluate](../../internal/walletstudy/study.go#L848)
checks each reference on refund, then [checks the closing total](../../internal/walletstudy/study.go#L1065).
The [existing rent test](../../internal/walletstudy/study_test.go#L150) changes
a refund from 5 to 6 against one deposit of 5. The [allocation test](../../internal/walletstudy/study_test.go#L390)
changes the **episode** reference, not the account that funded the refund.

Use the [synthetic helpers](../../internal/walletstudy/study_test.go#L30) with
minimum resolved 1, rate 7/10, zero opening and closing rent, and zero closing
tokens. Buy one token for 10 in slot 1 (ID `b`), then sell it for 17 in slot 7,
both cost-free. Link **all** events to episode `b`. Each intervening rent event
costs 1 lamport. The fault swaps only the two refund `RentRef` values. Both
inputs must be admitted against their own bytes.

| Slot | Event | Native delta | Control balances (A, B) | Fault balances (A, B) |
| --- | --- | ---: | --- | --- |
| 2 | Lock 5 on A | −6 | (5, 0) | (5, 0) |
| 3 | Lock 2 on B | −3 | (5, 2) | (5, 2) |
| 4 | Refund 5 on A / fault B | +4 | (0, 2) | (5, −3) |
| 5 | Lock 3 on B | −4 | (0, 5) | (5, 0) |
| 6 | Refund 5 on B / fault A | +4 | (0, 0) | (0, 0) |

- **Control:** wallet costs `5`, locked rent `0`, one closed win with net `2`
  (17 − 10 − 5), period `2/1`, closed rate `1/1`, complete counts, all five
  criteria pass, `qualified`, no reasons.
- **Fault:** slot 4 exceeds B’s deposit by 3. The later lock cannot repair that
  history. Require exactly `unmatched_rent_refund`, wallet costs still `5`,
  locked rent and episode net empty, episode status `unknown`, one start, zero
  resolved and zero wins. Period and closed rate are empty fractions, counts
  incomplete (`observed_records_only`), overall `unknown`. An aggregate-only
  check **or** a check of just the final keyed balances would miss this fault.

## 2. Reject closing inventory assigned to the wrong mint

**Only proposed write:** `internal/walletstudy/interleaved_mint_contract_test.go` ·
`TestWalletStudyInterleavedMintBalances`. [Existing partial-sale cases](../../internal/walletstudy/study_test.go#L89)
and the [December FIFO examples](../evidence/study-edges-20261215/README.md#independent-arithmetic)
exercise lot arithmetic. Here the [closing check](../../internal/walletstudy/study.go#L1045)
must distinguish equal raw totals across two distinct synthetic nonquote mints.

Use the same synthetic policy, zero fees and rent, zero decimals, distinct
opening IDs and matching episode references. In slot order buy 3 A for 10,
buy 2 B for 20, sell 2 B for 25, sell 1 A for 6. Use the corresponding signed
native deltas −10, −20, +25, +6. Admit each closing snapshot separately.

- **Control A=2, B=0:** A stays open with disposed basis `10/3`, remaining
  basis `20/3` and no net sign. B closes at `+5` (net string `5`). Period
  `(25 − 20) + (6 − 10/3) = 23/3`; two starts, one open, one resolved win,
  closed rate `1/1`, wins to date `1/2`, complete counts and `qualified`.
- **Fault A=0, B=2:** change only the closing quantities. Require exactly
  `closing_inventory_mismatch`, incomplete counts, both episode statuses
  `unknown`, both nets empty, zero resolved and zero wins, empty period and
  rates, wallet costs still `0`, overall `unknown`. A scalar inventory sum
  would incorrectly retain B’s win.

## Acceptance and stops

For either proposal, retain the fixture’s active finalized times, unique IDs
and signatures. Require successful decoding and evaluation, the synthetic
review reference, `Synthetic=true`, and authentication, activation and paper
review eligibility **false** in both reports. Compare literal outcomes by
episode ID, not against another evaluator run. An input error, missing admission
or generic unknown is not the intended fault. These are in-memory report checks,
not CLI capture authentication, executable prices or evidence of real returns.

Follow the [one-card protocol](../development-contracts-20261223/implementation-cards.md#1-selection-and-ownership-protocol)
and a fresh [scope record](../test-readiness-20261215/tasks/plan.md#scope-record).
Before any work, bind the dirty baseline, exact single path and selector,
reviewer, permitted effects, finite command budget and new receipt location.
Stop on changed inputs, occupied path, oracle disagreement, missing authority,
skip, timeout, failure or unexpected effect. Preserve the discrepancy; no
production fix, helper edit, retry, archived runner, or borrowed validation
allowance. No provider, database, credentials, provisioning or runtime access.

The [open checklist](../test-readiness-20261215/tasks/todo.md) stays open.
Actual WP11 conclusions still depend on WP02, WP03 and WP07, G02/G09/G11
evidence and [predeclared replay decisions](../test-readiness-20261215/wp11/replay.md).
Neither candidate clears a gate or changes the [roadmap](../../ROADMAP.md).
