# Solana wallet study: qualification and upgrade contract

November 27, 2026, Asia/Jakarta. Research scope only. The target is 50–100
candidate memecoin trader wallets with reported win rates of at least 70%,
followed by independent reconstruction where free source coverage permits.
The target is not a quota that can override evidence requirements.

## Fixed study scope

The study cutoff and exact UTC window are frozen in Buffey's
`artifacts/buffey-wallet-study-20261127/study-cutoff.json`. Use the half-open
30-day interval ending at that cutoff. Report active trading separately over
the final seven days. Activity requires a finalized decoded economic swap;
a transfer or spam receipt is insufficient.

The primary entry cohort contains funded episodes opened in `[T−30d,T)`.
Only those cohort episodes fully closed before `T` enter the resolved-episode
denominator. Retain their open/unresolved episodes in started/exposure counts.
Report episodes opened before the window separately while retaining their
required wallet-period accounting effects. Missing cohort membership evidence
means unknown; recently closed old winners cannot inflate the primary rate.

Solana is the only ingestion and execution chain in Nerau. Public information
on another chain may be contextual research, but must not become a new trading
path. Use verified free resources only. Do not create accounts or keys, buy
access, pay activation fees, use paid trials, call undocumented website APIs,
bypass 403/429/authentication/TLS restrictions, or rotate accounts/IPs.

Candidate inclusion requires an exact case-preserved 32-byte public address,
source URL, retrieval time and discovery reason. Program/token/pool addresses
must not be silently treated as trader wallets. On-curve/System Program account
status establishes an account property, not a human identity, investment edge
or trustworthy actor. Provider labels remain attributed labels.

## Evidence and output levels

Keep these distinct:

1. `candidate`: address discovered from a named source.
2. `provider_reported`: the source reports a percentage/PnL; period, denominator,
   sample count and fee definition may be unknown.
3. `offline_dataset_reconstruction`: exact calculations from admitted local
   evidence; the program does not authenticate the source merely by parsing it.
4. `meets_reconstructed_screen`: sufficient reconstructed inputs meet the
   explicitly versioned sample screen below. This is not global top-trader
   status or permission to copy.
5. `paper_review_eligible`: a separate causal, cost/depth/independence and risk
   review supports a future paper experiment. This is never implicit from a
   high leader win rate.

Incomplete history, unknown basis/conversion/costs, ambiguous classification,
unresolved ownership/account scope or contradictory evidence produces
`unknown` with reasons. A completed export or caller-supplied `complete=true`
cannot certify full coverage. A matching SHA-256 proves byte identity only.

Every result records the policy/decoder versions, source references, requested
versus actually covered time/slots, pagination boundaries, missing reasons,
opening/closing reconciliation and verification level. Source URLs are metadata
in an offline evaluator; local input must never trigger a network request.

## Exact economic accounting

- Reconstruct raw quantities across every covered owned token account,
  including closed/non-associated accounts. Wallet-address signature history
  alone is not proof of complete token-account activity.
- Separate swaps from transfers, airdrops/spam, liquidity operations, wrapping,
  rent and failed transactions. Preserve exact integer units and decimals.
- An economic episode starts with a funded acquisition from zero tracked
  inventory and ends only when attributable trading disposes of the entire
  inventory. Multiple buys and partial sells belong to the same episode.
  The initial dust-close policy is exactly zero; no invented dust write-off.
- FIFO basis allocation uses exact rational/integer arithmetic without
  intermediate rounding that could turn a loss into a win. Unknown opening
  inventory never receives zero cost basis.
- Transfers are external flows. Outgoing transfers do not erase a losing
  episode or count as sales; unresolved external disposal stays visible.
  Airdrop income is not a paid-entry trading win.
- Normalize SOL/wSOL wrapping without manufacturing profit or turnover.
  Stablecoin/token conversions require historical source-linked conversion
  evidence; do not assume a stablecoin peg or today's SOL/USD price.
- Charge the studied wallet's actual fees exactly once. Retain base/priority
  fees, tips, failed-transaction fees and unallocated period trading expenses.
  Do not subtract AMM/transfer fees again when already included in net flows.
  Fee sponsorship must be disclosed; a follower incurs its own costs.
- Initially, ambiguous multi-episode fee allocation makes affected episode
  results unknown. Any later allocation policy needs versioning and tests.
- Rent deposits are restricted capital, not automatic losses; matched refunds
  are not sale proceeds. Expense unrecoverable rent only with evidence.
- Reconcile opening inventory plus buys/inflows minus sells/outflows against
  closing inventory independently. Report unexplained residuals.

Closed episode win means strictly positive net PnL after allocated costs.
Losses and breakevens remain in the denominator:

The predeclared comparison currency is native SOL. Direct lamport cash flows
are exact; any non-native leg requires its own historical source-linked SOL
conversion under the frozen reporting policy. Unsupported/missing conversion
means unknown. Compute USD results separately, disclose classifications that
disagree with SOL and never select whichever currency produces a win. The
positive wallet-period PnL screen also uses SOL under this same convention.

```text
resolved = wins + losses + breakevens
requested rate passes iff resolved > 0 and 10*wins >= 7*resolved
```

Do not round 69.96% into a passing 70%. The initial research screening default
requires at least 30 resolved episodes, configurable and clearly labelled as
a screening policy rather than statistical sufficiency. It also requires
positive wallet-period trading PnL after known trading expenses, complete
required reconstruction evidence and a decoded swap in the active interval.

Always show started/resolved/open/external-disposition counts, wins divided by
all started episodes as a separately named wins-to-date measure, open/rugged
cost basis and unknown realizable value. Do not silently add an anti-censoring
threshold or relabel that measure as closed-trade win rate. An attractive
closed-trade result with unresolved or impaired open exposure is not automatically
eligible for paper copying.

## What can be learned about their workflow

Transactions can establish observed mints, decoded routes, size, timing,
inventory, partial exits, holding-time distributions and paid costs to their
actual resolution/coverage. Entry-time token snapshots can establish what
liquidity, mint/freeze/extension or risk information was available then.

Breakout selection, launch sniping, scaling out, shared control, deployer
coordination, MEV/private access and scam filters are hypotheses unless supported
by suitable evidence and counterexamples. A shared funder is a link, not proof
of common control. Related wallets cannot automatically supply independent
confluence.

The chain cannot show why an unbought token was rejected, all privately
controlled accounts, off-chain hedges, future liquidity or immunity to every
rug/honeypot. A later rug label does not prove the trader knew it at entry.
Successful historical selling cannot guarantee future sellability.

## Reproducibility and follower evaluation

Freeze the discovery cohort, exclusions and source dates before ranking. A
cohort selected from today's winners cannot retrospectively claim the last week
as untouched holdout. Use a genuine historical as-of cohort if available;
otherwise freeze a future evaluation interval and state it has not run.

Follower simulation starts when the signal was observable to the follower plus
indexing/confirmation/decision/submission delay. It cannot buy at the leader's
earlier fill. Require historical executable depth at follower size and model
fees/tips/slippage, failed/unfilled/expired attempts and independent exits.
Missing depth produces an unpriced scenario. Test delays, sizes and adverse
cost assumptions. Deployer/MEV/wash/privileged results may be real yet not
copyable by ordinary participants.

Report net expectancy, gain/loss magnitude, equity drawdown with external-flow
treatment, open exposure, tail losses, missingness and uncertainty. Record all
tested variants. A high observed win rate or zero sampled failures is not a
probability of future success.

## First connected bot upgrade

Plan a keyless `nerau wallet-study --manifest <local-study.json>` command routed
before application configuration, `.env`, Redis, Telegram, wallet, signer or
executor construction. It must consume bounded local evidence, recompute
metrics, expose unknown/fail reasons and never write a runtime tracked-wallet
list. An isolated model with no consumer does not complete this deliverable.

The exact input schema and narrow supported reconstruction subset must be
reviewed before implementation. The initial implementation may reject
unsupported transaction/asset types rather than invent cost or fill semantics.
Dataset reconstruction is not fresh independent chain authentication. All
existing execution refusals and safety gates remain in force.

Mandatory adversarial cases include partial wins with unsold bags; transferred
losers; airdrops; unknown basis; duplicate/ambiguous same-slot events; truncated
account history; 90% wins with net loss; failed-fee erosion; rent/wrapping and
embedded fee double counting; missing/depegged conversion; substituted source
files/provider verification tags; related-wallet confluence; hindsight/depth
leakage; malformed/duplicate JSON fields; price-outage unknown exits; and an
actual CLI with network/signer/client-constructor traps. A shortfall below 50
qualifying wallets must be reported, never padded.

This contract incorporates the independent native qualification review. It is
an evidence standard and implementation plan, not evidence that any wallet
already meets the screen. No trade, subscription, live following or recurring
watcher is authorized by it.
