# Wallet study v1: frozen offline implementation profile

Prepared November 27, 2026 from 01:10:21.115288 UTC; final reviewed revision
is hash-bound in acceptance evidence. This narrows the reviewed
wallet-study protocol to a usable first implementation. It does not certify
any real wallet or complete the trading runtime. Buffey owns this profile.

## Scope and authority

Implement a real `nerau wallet-study --manifest FILE` command before ordinary
configuration. The manifest selects a separate policy file and candidate files;
the policy independently binds exact candidate/capture hashes and review
references. Candidate claims cannot create policy admission. Hashes establish
identity, not source truth. Even a qualified result is conditional on the
operator's admitted local dataset: `live_chain_authenticated=false`,
`activation_eligible=false`, and `paper_review_eligible=false` always.

Real study A is 2026-11-27T00:33:55.773903Z, start A−30d, activity A−7d.
The policy explicitly supplies these three timestamps, actual freeze F, and
sample/rate decisions. Initial real policy: minimum 30 resolved episodes,
win numerator 7, denominator 10. These are screening choices, not statistical
or profit guarantees. Require F >= all used capture/review/availability times.
No holdout has run. Prospective evaluation must begin at/after actual F, never
at the historical seven-day activity interval. Preserve synthetic labels.

Supported economics: exactly classified finalized native SOL/wSOL versus one
non-quote mint per transaction, zero opening inventory, exact FIFO gross basis,
partial disposals, repeated flat-to-flat episodes, known wallet-paid costs,
linked failed-attempt costs, and matched rent capital. SOL/wSOL normalization
is an upstream reviewed input, not an arbitrary raw-chain decoder. Token-token,
non-native FX, carry-in basis, extension effects, ambiguous order, transfers and
unexplained flows remain visible **unknown**, never invented profitable fills.
This is a deliberate smaller first scope than the plan's eventual carry-in
support. Nonzero opening inventory therefore cannot qualify v1. No mark-to-market
or executable liquidation estimator exists; open exposure is reported, and paper
eligibility is always false. A reconstructed closed-episode screen is separate
from following, token safety, identity, independence or future returns.

## Source ownership and platform

Main owns this profile, input artifacts and main.go integration. Two-file
builders may own package study.go/study_test.go, CLI wallet_study.go/tests, or
safe-opener files exclusively. Scope expands the proposed five files by two
platform files: `cmd/nerau/wallet_study_files_linux.go` and
`wallet_study_files_other.go` (`//go:build !linux`). This is necessary because
Linux-only syscall.Openat cannot be hidden behind a runtime guard. Other hosts
refuse this command; their existing commands still compile.

Linux reader opens the explicitly selected containing directory as an fd, then
uses descriptor-relative `openat` with O_RDONLY|O_CLOEXEC|O_NOFOLLOW|O_NONBLOCK.
Only flat ASCII basenames `[A-Za-z0-9][A-Za-z0-9._-]{0,95}` are accepted; no
slashes, dot/dotdot, URLs or stdin. All references use the same pinned root fd.
Final symlinks, nonregular files, FIFO/devices/directories/sockets are refused.
Use fstat before reading, bounded reads, then fstat and compare identity, size
and modification metadata. No background goroutine for reads; reject FIFO
without hanging. An expected hash is still required for every referenced file.
The containing directory is an explicit operator-selected authority; no attempt
is made to open arbitrary paths mentioned inside candidates. Do not print raw
inputs, file paths, URLs or OS errors in failures. No files written by command.

The linked executable has existing transitive initializers that read logging
environment/terminal properties. Claim no configuration/provider/store/signer
construction on the command path, not literally no environment reads anywhere.
Tests use poisoned synthetic unrelated config plus fresh-process early dispatch.

## Strict normalized JSON and public API

Package `internal/walletstudy` exports:

```
DecodeManifest([]byte) (Manifest, error)
DecodePolicy([]byte) (Policy, error)
DecodeCandidate([]byte) (Candidate, error)
Evaluate(Policy, []byte, map[string]bool) (Report, error)
```

The capture map contains hashes of actually read/verified capture files. Evaluate
computes the candidate hash itself; policy admission compares that exact digest,
wallet and capture digest. CLI must never populate capture presence from a claim
inside candidate JSON. An offline caller may supply data; this API cannot prove
that the caller, policy reviewer or upstream classifier is honest.

All struct fields below are required, non-null, exact case-sensitive JSON keys.
No JSON numeric tokens: quantities, slots, indexes, counts and rates are canonical
integer strings. Reject unknown/duplicate/case-aliased fields, trailing data,
invalid UTF-8, malformed schemas and resource excess. `[]` is distinct from null.
Only the documented empty strings represent unknowns. Errors are fixed/redacted.
No caller-provided PnL or win counts are accepted.

Limits: each file <=8 MiB; total file bytes read <=64 MiB; manifest <=100
candidates, <=200 captures; candidate <=10,000 events and <=1,000 snapshot mints;
policy <=100 admissions; nesting <=16; JSON values <=500,000 per file; integer
quantities <=uint64, aggregate arithmetic unbounded big.Int/big.Rat; output
<=16 MiB. Individual signed native deltas are bounded to ±(2×MaxUint64),
at most 20 magnitude digits before big.Int parsing; aggregates remain unbounded.
IDs/references are 1–96 ASCII letters/digits or `_.:-`, with no other characters;
hashes exactly 64 lowercase hex. Wallet/mints are canonical nonzero 32-byte
base58; signatures canonical nonzero 64-byte base58. Do not depend on signer
packages: reuse an already installed base58 encoder or a tiny pure validator.

Manifest fields:

```
schema: "nerau-wallet-study-manifest-v1"
study_id: string
policy: FileRef
captures: []FileRef
candidates: []FileRef
FileRef: {path: basename, sha256: lowercase hex}
```

Manifest references must be unique paths, no candidate wallet duplicates in final
output, stable wallet sorting. Policy/candidate study IDs must match manifest.

Policy fields:

```
schema: "nerau-wallet-study-policy-v1"
study_id, policy_id, genesis, window_start, cutoff, active_start, frozen_at: string
minimum_resolved, win_numerator, win_denominator: canonical positive integer string
synthetic: bool
admissions: []Admission
Admission: {wallet, evidence_sha256, capture_sha256, review_reference, reviewed_at}
```

All times use RFC3339Nano with UTC offset Z or +00:00, known and nonzero.
Require start=cutoff−30d, active=cutoff−7d, start<active<cutoff<=F;
rate 0<numerator<=denominator and minimum>0, each <=1,000,000. Genesis is the
exact canonical Solana genesis identity (mainnet genesis need not be 32 bytes).
Use nonempty bounded base58 text with actual matching against admitted data.
Reject duplicate/conflicting wallet or evidence admissions. A synthetic policy
admits only synthetic candidates and vice versa. Review timestamp <=F and no
earlier than candidate capture time. No admissions are initially granted to the
77 real candidates: their complete economic reconstruction is absent.

Candidate fields:

```
schema: "nerau-wallet-study-candidate-v1"
study_id, wallet, genesis, captured_at, capture_sha256: string
synthetic: bool
coverage: {from, to, history, opening, closing, costs, semantics, universe: string, gaps: []string}
opening, closing: []Balance
opening_rent_lamports, closing_rent_lamports: canonical uint64 string, or "" unknown
events: []Event
Balance: {mint, decimals, quantity: canonical uint64 strings except mint is base58}
Event: {
  id, signature, slot, index, time, available_at, finality, kind, mint, decimals,
  token_raw, gross_lamports, cost_lamports, cost_state, native_delta_lamports,
  episode_ref, rent_ref: string
}
```

Coverage dimensions are `complete` or `unknown`, except universe is `memecoin`
or `unknown`; gaps are bounded reason IDs. They are necessary consistency claims,
never sufficient for policy admission. Unadmitted/incomplete data stays unknown;
zero observed episodes in an incomplete dataset is not a sample-size failure.
Coverage from/to must equal the exact policy start/cutoff. Opening and closing
snapshots refer to those endpoints. Each snapshot has unique mint entries;
duplicates are rejected, never summed or overwritten. Full screening requires
captured_at>=cutoff, so a premature capture cannot certify the final interval.
Empty balance/event arrays are valid for an unknown candidate, not evidence of
absence. Decimals <=255 and constant per mint; snapshots aggregate all owned token
accounts. Zero initial snapshot entries are allowed. Nonzero opening quantities
produce carry-in-basis-unsupported; don't manufacture a zero-cost lot.

Kinds: buy, sell, failed, transfer_in, transfer_out, rent_lock, rent_refund,
unsupported. `time=""`/`available_at=""` and finality `unknown` retain uncertainty;
otherwise finalized and time in [start,cutoff), available>=time, available<=F.
Capture time>=event availability and <=F. Slot/index are exact uint64 strings;
sort by (slot,index), flag different events tied at that ordering position.
Time must not decrease across sorted known order. Equality for duplicate events
means equality of every decoded Event field, independent of JSON whitespace or
escape spelling. An identical repetition deduplicates. Reuse of either ID or
signature with any differing field, or multiple distinct events sharing one
signature, makes reconstruction unknown; never double-charge or count as wins.
This first subset is deliberately one normalized event per transaction. An
unsupported event may use empty economic quantities rather than invented zeros.

Known cost: cost_state=known, cost_lamports canonical uint64 including measured
zero. Unknown: cost_state=unknown, cost_lamports=""; never count affected episode
signs as known. Separate tips embedded in the wallet cost need not be subtracted
again. Upstream evidence/review must substantiate their actual scope. Gross is
before the explicitly separate wallet cost; input `native_delta_lamports` is a
signed canonical integer (no -0) and must reconcile:

- buy: −gross−cost; sell: gross−cost;
- failed or token transfer: −cost, gross zero;
- rent_lock: −gross−cost; rent_refund: gross−cost.

Buy/sell require positive token/gross and a nonquote mint, decimals fixed; other
quote currencies or implicit rent/wrapping are unsupported rather than guessed.
Buy/sell `episode_ref` must equal the ID of the actual funded opening buy found
by the evaluator; it cannot invent boundaries. Failed-attempt costs with a
reviewed episode_ref are charged to that real episode even if recorded before
entry or after closure. An invalid ref or a positive unallocated trading cost
makes affected qualification unknown. Failure itself creates no fill/episode.

Rent events have zero token quantity, empty mint/decimals, and a
nonempty rent_ref identifying the lock/refund account evidence. Matched refunds
cannot exceed attributable deposits (opening rent is unsupported without keyed
attribution and makes that rent reconstruction unknown). Rent principal is not
trading PnL; costs still are. A reviewed episode_ref can allocate the separate
wallet cost to a real funded episode, including before entry or after closure.
Positive rent cost without such allocation makes episode signs/rate unknown;
it must not leave a potentially affected episode counted as a win. Known total
period costs/PnL remain calculable when only allocation is missing. Keep locked
capital and rent mismatch visible.
Transfers cannot complete a winning episode; flag external disposal/inbound basis
unknown and retain all fees/movements. Unsupported semantics prevents full scope
qualification, even if supported records look profitable.

## Computation and decision

First reconstruct independent inventory, FIFO lots and funded flat-to-flat
episodes per mint. FIFO allocations use big.Rat with no intermediate rounding.
Episode complete net=sum(sell gross)−sum(buy gross)−all linked known wallet costs.
Partial profitable sells are never separate winning episodes. Exact zero alone
closes inventory. Re-entry after flat is a new episode. Primary population is
funded episodes opened in [start,cutoff), only fully sold before cutoff resolve.
Transfer dispositions are not sales. Nonzero opening/carry-in means full result
unknown in v1 and no claim of a reconstructed carry-in PnL.

Report total current-window wallet costs and failed attempts/costs independently.
The v1 period metric is explicitly **realized gross-basis disposal result minus
all current-window wallet trading expenses**, including expenses of still-open
buys/failed attempts exactly once. It includes supported partial realized gains;
it excludes open principal and rent principal, and is not total-equity return.
Formula: Σ(sell gross−FIFO disposed gross acquisition basis)−Σ(current costs).
Unknown basis/costs/semantics makes this period metric unknown (empty exact
fraction), never zero. Closed episode totals and this period metric differ in
the presence of open inventory. Emit exact rational numerator/denominator,
closed episode PnL, open raw quantity/gross basis, failed expense and rent capital.
Never call locked/rugged inventory valueless or measured liquidatable profit.

Each criterion is pass/fail/unknown: admitted complete reconstruction; minimum
primary resolved sample; exact closed rate; positive period metric; finalized
economic swap in active interval. Sample/rate become unknown with incomplete
boundaries/costs/order/semantics. Require known resolved>0; compare integers
denominator*wins >= numerator*(wins+losses+breakevens). The separately labelled
wins-to-date ratio is wins/all-started only with complete disjoint start counts.
Open episodes stay in started/open counts, no new implicit censoring threshold.
Actual transfers, gaps, conflicted evidence or unknowns never vanish from reports.
Conflicting identities/order or contradictory economic fields also suppress
affected episode net/sign/resolved results; an overall unknown label must not
coexist with a purported known win derived from those contradictions. Aggregate
observed counts may remain visible with explicit counts-completeness/scope;
unknown whole-period expense coverage emits empty total-cost values, not zero.
Rate with zero resolved denominator is unknown even with complete coverage.
The sample criterion fails only for a known complete count below the minimum;
it is unknown if completeness is missing. Activity passes for a supported
finalized decoded swap in the active interval; absent activity fails only with
complete active-window reconstruction, otherwise it is unknown.

All criteria pass -> qualified and level meets_reconstructed_screen. Any known
criterion failure -> unqualified, retaining every unknown criterion. Otherwise
unknown. Conditional qualification means only accepted supplied economics, never
real-world authentication, safety, independence, copyability or an execution gate.
Synthetic reports explicitly remain synthetic. Output no raw paths/source URLs.

## Literal independent economic fixtures

These expected numbers are frozen before evaluator implementation:

- Buy 3 units for 10 lamports, buy 3 for 20; sell 2 for 15/cost1, sell 1 for
  1/cost1, sell 3 for 10/cost1. FIFO disposed gross bases 20/3, 10/3, 20.
  Exactly one closed loss, net −7, period −7, no open quantity. Entry costs zero.
- Buy 3 for 10/cost2; sell 1 for 6/cost1. Remaining gross basis20/3,
  partial gross gain8/3, costs3, period −1/3; episode open, no resolved win.
- Buy1 for10/cost0, linked failed attempt cost3, sell1 for12/cost0: one loss−1.
- Buy1 for10 then transfer_out1: external disposition, no resolved win,
  full period unknown. A following clean funded re-entry does not erase this.
- Rent lock5/cost1 then refund5/cost1: principal result0, costs2, period−2.
  Without an episode cost allocation, episode-rate criteria remain unknown.
  Appending that unallocated pair to the 21/30 winner fixture cannot qualify;
  allocating both costs to a +2 episode makes it breakeven, rate20/30 fails.
- Seven wins/ten resolved passes exactly70%; 69,999/100,000 fails even when a
  display rounds to70.0%. Policy sample30 is separate from this ratio oracle.
- Thirty complete episodes, 21 wins(+2 each), nine losses(−1 each), no fees,
  correct complete admitted evidence and active swap: qualified synthetic,
  net33. Thirty episodes,21wins(+1),9losses(−10): unqualified net−69.
- Same fixture with missing policy admission or any required gap: unknown,
  never a real qualified wallet. Repeated identical events do not change metrics.

Required tests include all these, unknown costs, rent mismatch, bad cashflow,
carry-in, unknown times/future availability, wrong hashes/genesis/policy/study,
snapshot mismatch, duplicate/conflicting events/order, decimals/uint64 overflow,
strict JSON/missing/null/aliased fields, every resource boundary, and actual CLI
dispatch/local file safety. Two independent reviews and fresh focused/full
offline test/race/vet/build/gofmt/whitespace checks follow a frozen source snapshot.
Existing database/helper skips remain skips, and no services, DB, provider calls,
new signing, live following or trades are authorized by this implementation.
