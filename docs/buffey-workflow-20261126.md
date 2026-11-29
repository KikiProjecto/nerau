# Buffey analysis and Telegram workflow

## Runtime boundaries

`nerau research` runs an authenticated research bot with real Solana public
data. It does not construct an executor, read the persistent position ledger,
start a KOL listener, invoke an AI provider, or connect to Redis or Postgres.
It forces trading off, dry-run on, and clears the wallet/private-key fields
from the runtime configuration even when the process environment arms them.

Only the configured operator's private Telegram chat can request research.
Supply a positive `TELEGRAM_ADMIN_CHAT_ID`; a group/channel ID is not accepted.
The bot must also verify the sender, private-chat type, and non-bot user.
The bot token remains in the operator's OpenBot Vault and must never be pasted
into a command, report, model request, or source file. The local launcher reads
it into the process environment and checks its fingerprint against the verified
private-chat pairing before starting the fixed `research` command. It strips
inherited trading credentials/settings and runs outside the project directory
so the project `.env` is not loaded.

```
go run ./cmd/nerau research
go run ./cmd/nerau inspect <exact-Solana-mint>
```

Use `/analyze <exact-Solana-mint>` in the private bot chat. Symbols and names
are display context, not identifiers. A manual request supplies zero KOL
confluence, so it cannot create an approved trading signal. Explicit `--mock`
commands are development fixtures and must remain visibly synthetic.

## Selection evidence

The pipeline reads market, contract, holder and attention evidence in parallel.
Each signal records the KOL check and all four pillar outcomes as passed,
failed or unavailable, plus an inventory of missing evidence. All hard gates
still precede scoring. The existing four score weights are unchanged, and a
score is not a probability of profit.

Market context includes exact mint, sanitized name/ticker, selected pair,
price, selected-pool liquidity, five-minute volume and transaction counts,
five-minute price change, provider-reported market cap and separate FDV when
the source supplies them. No circulating supply is inferred from either cap.
Absent or invalid optional values remain unknown.

The `retrieved_at` timestamp is the local fetch time, not the provider's
observation time. Upstream freshness is unverified. Missing, future or locally
stale retrieval timestamps reject the market gate; freshness is evaluated
after the slowest pillar finishes. Cache hits retain their original timestamp.
Returned optional values cannot mutate the shared cache.

`created_at` uses the oldest valid exact-mint pool timestamp returned by the
provider. This prevents selecting a newer liquid pool from hiding an older
returned pool. It remains only a lower bound on token age, not proof of mint
creation or exhaustive pool history. `pair_created_at` separately identifies
the selected pool's age. Liquidity is neither aggregate token liquidity nor
executable depth at a proposed order size.

Holder analysis preserves total raw supply as an exact decimal string, mint
decimals and RPC slot before attempting a complete holder scan. If that scan
fails or cannot reconcile, the supply observation can remain visible while
holder count and top-ten concentration stay unavailable. A successful holder
count measures token-account owners, including pool/vault owners, not people.
Ownership alone never establishes insiders or linked clusters.

Public sources still do not establish verified clean sellability, buy/sell tax,
insider/cluster attribution, or independent fifteen-minute mentions in all
cases. Those missing required fields reject candidates. Paid boosts are
advertising, not independent demand. No gate was lowered to obtain approvals.

## Execution protections

The full pipeline separates simulated positions and simulated PnL into an
in-memory ledger even when Postgres is configured for settings. Simulations do
not write persistent trades or reconcile persistent positions. A live pipeline
rejects a simulated receipt before it can close a live position.
Switching the full pipeline to simulation while the operator has persistent
positions refuses startup, rather than silently hiding those holdings from
the exit monitor. A failed ledger read also refuses simulation startup. Unknown zero-valued cluster
counts are omitted from JSON rather than exported as a measured zero.

A confirmed but unrecorded buy reserves an unresolved-holding block before an
emergency sell. An ordinary failure, unknown result, invalid receipt or mode
mismatch retains the block and prevents new buys. Repeated flatten attempts
do not resubmit the same unresolved holding. Only a valid disposition matching
the buy's execution mode clears it.

Jito bundle submissions explicitly declare base64 encoding. Jupiter impact
validation rejects non-finite, negative and overflowing values before applying
the configured percentage cap.

These changes do not migrate legacy mixed live/simulated history, introduce a
wallet-scoped persistent ledger, persist unresolved recovery across crashes,
or verify pre-sign transaction intent. Funded execution remains outside this
upgrade's activation scope.

## Verification and activation

Run the offline build, test suite, vet and race detector. Regression coverage
must include metadata/identity and cache ownership, separate caps, old/new pool
age, partial supply with unknown holders, missing/stale evidence, private-chat
authorization, bounded analysis, safe rendering, ledger isolation, unresolved
holdings, Jito encoding and malformed price impact.

Check the supplied token with Telegram `getMe` and `getWebhookInfo` without
sending a message or dropping updates. The operator has completed an exact
one-time deep-link challenge in a private chat with `@nerau_buffey_bot`. The
pairing requires matching private-chat and non-bot sender IDs and a message
inside the challenge validity window. A successful API credential check alone
is not a running bot; service activation and its checks are recorded below.
No unsolicited startup test message is needed.

Source contracts checked against the official DEX Screener API reference:
<https://docs.dexscreener.com/api/reference>. Public provider failures and rate
limits must remain explicit in live reports. This upgrade adds observability
and safeguards; it does not establish a profitable selection strategy.


## Local operation

The paired research deployment uses these local paths. None contains a private
key in source or a bot token on a command line.

- Service: `nerau-buffey-research.service` in the operator's user systemd manager.
- Runtime: `/home/kiki/.local/lib/nerau/buffey/` (binary and launcher).
- Private pairing: `/home/kiki/.config/nerau/buffey-telegram-binding.json`.
- Bot credential: existing OpenBot Vault, read only at launch.
- Research RPC: the documented public endpoint
  `https://solana-rpc.publicnode.com`, scoped to this research launcher.

The service restarts on failure and is configured to start with the user
manager. This is a running bot service, not a scheduled trading job. Host power,
network and user-manager availability still govern uptime.

```sh
systemctl --user status nerau-buffey-research.service
systemctl --user stop nerau-buffey-research.service
systemctl --user start nerau-buffey-research.service
journalctl --user -u nerau-buffey-research.service --since today
```

Send `/start`, `/help`, `/status`, or `/analyze <exact Solana mint>` in the paired
private chat. The operator can inspect Wrapped SOL with:

```text
/analyze So11111111111111111111111111111111111111112
```

This is an identity/data-path example, not a trade recommendation. The full
mint is retained in reports. Reports escape untrusted metadata, split at closed
HTML line boundaries into at most four messages, and label unavailable fields.
Two concurrent analyses are allowed, each with a twenty-second timeout.

## Live data checks on November 26, 2026

Read-only inspections retrieved Wrapped SOL identity, symbol, price,
selected-pool liquidity, five-minute volume and transaction counts. Missing
provider market cap and FDV stayed unknown. A USDC inspection through the
research RPC retrieved exact raw supply, decimals and RPC slot. A complete
USDC holder scan returned HTTP 403; holder population/concentration and linkage
remain unavailable. The default public mainnet RPC also returned HTTP 403 in a
separate check. One RugCheck request timed out. These restrictions were
reported without guessing values, lowering gates or purchasing access.

Neither mature-token example was approved. Manual KOL confluence is zero;
required sellability/tax, linkage and independent attention evidence also
remain unavailable. These checks validate the data path and fail-closed
reporting, not trading performance or comprehensive provider coverage.


## Checked activation result

At 2026-11-26 08:11 UTC (15:11 Asia/Jakarta), the paired research service was
`active/running` and `enabled`, with zero restarts and a stable process. It
completed a 36-second idle polling check without error logs. Telegram reported
no webhook and zero pending updates after the user's pairing command was
processed. Process inspection confirmed the fixed `research` command, real
sources, trading disabled/dry-run enabled, no wallet/signing credentials, and
no project `.env` loaded. No unsolicited test message was sent.

Full offline tests and race checks passed all eleven packages; vet, build and
`git diff --check` passed. A final Telegram timeout regression was also rerun
under the race detector. Telegram's 30-second long poll has an explicit
35-second request budget, and bot-library logging redacts the credential while
retaining actionable errors.

Verification artifacts are kept in Buffey's agent workspace:
`artifacts/buffey-verification-20261126.json`, its companion `.log`, and
`artifacts/buffey-telegram-activation-20261126.json`. These describe this checked
local deployment, not a hosted uptime guarantee or funded trading readiness.
