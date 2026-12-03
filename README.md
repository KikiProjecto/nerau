# nerau

Autonomous Solana memecoin agent. Watches a set of KOL wallets, triggers when
several of them buy the same token inside a short window, and runs deterministic
safety gates and a four-pillar score. The repository contains monitoring and
execution scaffolding, but its Jupiter V1 transaction builder currently refuses
assembled transactions before signing; it is **not ready for live trading**.

Solana only. No EVM, no MetaMask wallet, no cross-chain path in this repo.

```
KOL wallet buys ──► Redis sliding window ──► trigger (N distinct KOLs / window)
                                                    │
                     ┌──────────────┬───────────────┼───────────────┬──────────────┐
                     ▼              ▼               ▼               ▼              │
                  market        security         bubbles        virality           │  (parallel,
             (DexScreener) (RugCheck + RPC)   (our RPC scan) (public evidence)     │
                     └──────────────┴───────────────┼───────────────┴──────────────┘  source only
                                                    ▼                              blocks its
                                          deterministic hard gates                 own worker)
                                                    ▼
                                            score = Σ weights
                                 KOL 30 · Volume 20 · Bubbles 30 · Virality 20
                                                    ▼
                                  deterministic min-score approval
                                                    ▼
                         optional Xingchi explanation (approved only)
                                                    ▼
                                  final price/risk execution preflight
                                                    ▼
                                     dry-run or live execution path
                                                    ▼
                 Jupiter V1 assembled transaction ──► intent-verification refusal
                                                    ▼
                     no signing / no bundle submission / no verified fill
                                                    ▼
                          monitoring and exit scaffolding (separate readiness gate)
```

## Status

The bounded G01 offline acceptance completed all five authorized phases. This
does not establish full-system, live-market, funded, or live-trading readiness.
Defaults keep the bot inert: `USE_MOCK_SOURCES=true`, `TRADE_ENABLED=false`,
and `TRADE_DRY_RUN=true`.

As of December 3, 2026, application-task joining, strict AI/provider JSON
decoding, and Telegram polling shutdown have local changes and deterministic
tests added, but formatting, compilation, and tests for those changes have not
been run. The shared HTTP decoder rejects ambiguous object keys; this does not
verify provider data. The Telegram dispatcher consumer loop is not proven fully
joined. See the [December 3 change and evidence record](docs/status-and-changes-20261203.md)
for the exact file list, current validation boundary, and remaining blockers.

Legacy execution and verification plumbing exists, but every assembled Jupiter
V1 transaction is deliberately refused before signing. There is no accepted
live route. Journal-backed runtime recovery, trusted semantic validation and
atomic buy/sell accounting are unfinished. G02–G14 remain open in the roadmap.
Live configuration prerequisites are not evidence of funded readiness or
permission to trade.

Read [ROADMAP.md](ROADMAP.md) for current gate status, dependencies and next
steps. The specialist plans cover [technical mechanisms](docs/technical-completion-plan-20261129.md),
[security](docs/security-completion-plan-20261129.md), and
[operations and the final goal](docs/final-goal-and-operations-20261129.md).
The [CLI handoff](docs/cli-agent-roadmap-handoff-20261129.md) remains the staged
whole-roadmap procedure and evidence contract; no returned CLI diff/evidence or
four-owner review is recorded as of December 3. The December 3 lifecycle,
AI/source-parser, and Telegram changes are not accepted project validation or
a readiness decision. See [current progress](PROGRESS.md) for historical-versus-
current validation status.
The [journal integration inventory](docs/journal-integration-20261127.md)
remains a supporting acceptance reference.

## Modules

| Module | Package | Job |
| --- | --- | --- |
| 1 — Ingestion & KOL tracking | `internal/source` (`listener.go`), `internal/store` | `logsSubscribe` per tracked wallet over WebSocket, resolve via `getTransaction` jsonParsed, dedupe by signature, count distinct KOLs in a Redis sorted set |
| 2 — Parallel analysis | `internal/engine` (`Analyze`) | four pillars in parallel goroutines under one `errgroup` context; live security cross-checks mint and freeze authority through public Solana RPC |
| 3 — Decision & scoring | `internal/engine` (`Score`, gate methods) | deterministic 0–100 score; hard gates reject before the score is read |
| 4 — Execution | `internal/exec` | legacy Jupiter quote/swap assembly and Jito/RPC scaffolding; signing currently refuses V1 assembled transactions until deterministic intent validation exists |
| 5 — Telegram | `internal/telegram`, `internal/render` | long polling; `/start`, `/status`, `/settings` (inline keyboard), `/positions`, `/pnl`, `/pause`, `/resume`, `/kol_manage`; PNG PnL cards for exits |
| Wiring | `internal/pipeline` | one listener goroutine, buffered channel, `ANALYSIS_WORKERS` consumers, position ledger, exit loop, persistence, notification |

Gate policy: missing safety data fails closed. A failed gate cannot be rescued
by a high score.

Live contract checks now require both RugCheck's risk report and a direct
`getAccountInfo` read from `SOLANA_RPC_URL`. The RPC read verifies the mint
account is owned by SPL Token or Token-2022 and reads explicit mint/freeze
authority values; an RPC error, missing field, unsupported owner, or malformed
mint response rejects analysis. This cross-check uses the configured Solana
RPC and requires no additional provider key. Production RPC URLs must use
HTTPS; HTTP is accepted only for loopback development/tests. Public RPC
capacity is rate limited, so production operators should monitor their chosen
endpoint.

The runtime data path now uses only keyless DexScreener, public RugCheck and
Solana RPC. Birdeye, X, BubbleMaps, Helius and Nansen keys are ignored. There
is no GMGN CLI or paid data fallback. Inspecting a token incurs no transaction
fees; actual trading would still spend SOL on fees, tips and swaps.

Required evidence is incomplete: the public report does not prove sellability
or zero tax, a holder scan does not establish insider/cluster links, and a
DexScreener boost is not an independent mention. These fields stay `null` and
their existing gates reject. Real-source auto-buying is therefore currently
blocked. Completing evidence collection, rather than lowering gates, is the
next milestone. See [ROADMAP.md](ROADMAP.md).

Our holder mechanism uses a mint-filtered `getProgramAccounts` scan, aggregates
token accounts by owner and reconciles raw integer balances exactly to supply.
An incomplete/oversized/unsupported scan is unavailable. Pool/vault addresses
are included unless an exclusion can be proved. Token-2022 authority/account
parsing does not establish that its transfer extensions are safe.

Required boolean and percentage readings distinguish `null` from explicit
`false`/`0`. Adapters and gates reject invalid ranges, non-finite numbers and
future timestamps. DexScreener market selection requires the exact Solana base
mint. The previous-volume baseline comes from this process's observations of
the same pool five to six minutes apart; an hourly average is never used.
Baselines reset on restart. Pair creation time remains a pool-age proxy, not
verified token creation history.

The shared data client bounds bodies to 1 MiB, disables redirects, paces remote
calls to two per second per origin and honors 429 cooldowns without retrying.
Market/boost reads share a five-second cache. Provider capacity and coverage
are limitations, not reasons to turn unknown fields into passing values.

### Xingchi AI

`internal/ai` reuses the installed Xingchi-Codex launcher's upstream and model
defaults through its Responses-compatible HTTP interface. It does not run a
CLI agent. Enable with `XINGCHI_AI_ENABLED=true` and an environment-provided
`XINGCHI_API_KEY` only after verifying your existing account's free access.
The default is disabled; no AI request has been made during this upgrade.

Only already-approved candidates can receive an explanation. The model gets
copies of numeric/boolean evidence and the mint, with no metadata, provider
descriptions, wallet credentials or settings. Requests have no tools, request
`store=false`, use a strict explanation schema and allow at most one attempt
per minute with an eight-second default timeout. These request options are
protocol controls; they do not assert a third-party provider's retention policy.
Malformed responses and tool/action items are rejected. An AI failure leaves
the deterministic verdict unchanged. Advice is attached to the signal and
cached; it cannot change a score, gate, size, signature, stop or exit.

## Execution status: signing refusal remains active

The following is the intended execution contract, **not an active end-to-end
live path**. `SolanaBuilder` can request a Jupiter quote and assembled swap,
then `sign` performs basic structure checks and deliberately returns
`intent validation unavailable`. It does not return a signed transaction, so
the builder does not produce a bundle payload for submission. A bundle ID or
synthetic test result cannot close this boundary. `UnimplementedBuilder` also
remains the safe fallback whenever no builder is wired.

The intended sequence after a separately reviewed deterministic intent
verifier exists is:

1. **Quote** — Jupiter `/swap/v1/quote` for the exact size. `priceImpactPct`
   is rejected above `JUPITER_MAX_PRICE_IMPACT_PCT`.
2. **Swap** — Jupiter `/swap/v1/swap` with the quote forwarded verbatim
   (`routePlan` preserved), `wrapAndUnwrapSol`, dynamic compute limit, and the
   Jito tip in `prioritizationFeeLamports.jitoTipLamports`. The tip comes from
   the Jito tip-floor oracle, bounded by `TRADE_JITO_TIP_SOL` and a hard
   5,000,000-lamport cap. A non-empty `simulationError` or empty
   `swapTransaction` aborts.
3. **Sign (currently refused)** — basic payer, signer-count, blockhash, and
   address-lookup checks are not proof of instruction intent. The current
   builder refuses the assembled Jupiter V1 transaction before signing.
4. **Bundle** — `sendBundle`, then poll `getBundleStatuses` up to 30 s. A bundle
   ID is not a signature and is never reported as proof of a fill.
5. **Verify** — `getTransaction` on the returned signature: confirmed, no
   error, fee payer matches, token delta present and in the expected direction.
   Buys must credit at least the quote's `otherAmountThreshold`; sells must
   debit the requested amount. Only then is the result marked `verified`.
6. **Account and persist** — native amounts come from verified wallet balance
   changes. Store effective SOL/token separately from USD/token, together with
   the timestamped SOL/USD observation used for conversion.

Sell size comes from the on-chain token account balance, not the ledger, so a
stale position cannot request tokens that are not there. Sell proceeds are
booked from the verified on-chain SOL delta, never from the quote.

Jupiter and Jito endpoints must be `https`. URL validation is not proof that a
route is safe or enabled. A future signing path must verify transaction intent,
including route mints, authorities, debit/output bounds, fees, lookup-table
contents, and blockhash freshness before any signature is produced.

### Accounting and unavailable prices

New buys require a SOL/USD observation no older than 30 seconds, checked again
before live submission. The shared keyless DexScreener adapter reads the exact
wrapped-SOL base mint and retains the observation's acquisition time through
its five-second cache. This is a locally acquired provider price, not proof of
the provider's underlying update time. Mock sources use a synthetic $150/SOL.

For example, a simulated 0.1 SOL buy at $150/SOL and $0.01/token acquires 1,500
tokens. If SOL later trades at $100 and the token stays at $0.01, selling those
tokens estimates 0.15 SOL, rather than reusing the entry conversion. Simulations
are labelled and exclude fees, slippage and account rent.

Live accounting uses the wallet's net lamport changes, including fees, tips
and account creation/closure effects. These effective entry/exit marks are not
DEX spot prices. A sell with zero or negative net SOL proceeds retains that
value, so fees cannot disappear from realized PnL. `tip_sol` retains the
requested tip ceiling; exact tip/fee/rent attribution remains separate work.

Live risk sells still work without the USD conversion. Their `usd_quote` is
`null` and USD values are unavailable; no request or entry price is substituted.
Telegram cards show `N/A` for missing USD marks and calculate return from net
SOL PnL over SOL cost. Simulated cards remain labelled `SIMULATED`.

Startup migrations add native prices and nullable conversion snapshots without
rewriting historical prices. Legacy positions with ambiguous units alert once
and require review; they cannot trigger USD stop/profit/trailing comparisons.
Security and max-hold checks remain active, including when buying is paused or
the price feed is down. Restore a price basis only from verified historical
evidence, never by assuming that a positive legacy number was USD.

An attempted submission with an unverified outcome blocks new buys and further
sells of that token in this process. Other positions' exits continue. The
operator must reconcile the transaction; restarting is not reconciliation.
Persisting this state and recovering it across crashes remains an open task.

## Quick start

Inspect offline, without Redis, wallet credentials or AI:

```sh
go run ./cmd/nerau inspect --mock So11111111111111111111111111111111111111112
```

Read public evidence for an exact mint (no signing or broadcast):

```sh
go run ./cmd/nerau inspect So11111111111111111111111111111111111111112
```

The JSON contains partial observations, `null` readings and every failing
pillar. Inspection supplies zero KOLs and always rejects without confluence.
It forces trading and AI off even when an existing `.env` enables them.
RPC restrictions or large account scans are reported as unavailable.

Run the mock stream with Redis:

```sh
docker run -d --name nerau-redis -p 6379:6379 redis:7-alpine
go build ./... && go test ./...

# mock sources, trading disarmed — no API keys, no funds at risk
SEED_KOL_WALLETS='kol1,kol2,kol3,kol4' go run ./cmd/nerau
```

Copy `.env.example` to `.env` to change anything. `config.Load()` reads `.env`
when present; real environment variables win. Every external source sits behind
an interface (`source.Set`) with a deterministic mock and an HTTP
implementation, selected by `USE_MOCK_SOURCES`.

Postgres is optional for research and dry-run runs. Live trading requires
`POSTGRES_ENABLED=true` and a configured `POSTGRES_DSN`; startup fails closed
without them. Without Postgres, settings are read-only defaults and the
position ledger is in memory. With Postgres, startup reconciles open ledger
rows against on-chain token balances.

`docker compose up -d` runs Redis, Postgres, and the bot from the included
`Dockerfile`; it requires `POSTGRES_PASSWORD` in `.env`. The image has not been
built locally.

## Telegram control

For the analysis-only Buffey bot, run `go run ./cmd/nerau research` after setting
`TELEGRAM_BOT_TOKEN` and the operator's positive private-chat ID in
`TELEGRAM_ADMIN_CHAT_ID`. This mode starts no Redis, Postgres, wallet listener,
position monitor, AI advisor, or trading executor. It uses real public data by
default, regardless of `USE_MOCK_SOURCES`; `research --mock` is an explicitly
labelled offline-data development mode. `/analyze <exact Solana mint>` runs the
same deterministic gates, retains missing evidence, and cannot authorize a
trade. See [Buffey workflow and verification](docs/buffey-workflow-20261126.md).

For the full pipeline, set `TELEGRAM_BOT_TOKEN` and `TELEGRAM_ADMIN_CHAT_ID`. Control is fail-closed:
with no admin chat ID, every command is refused, and control commands are
accepted only in a private chat with the bot. In a group every member shares the
chat ID, so a group match would let any member spend or reconfigure.

| Command | Effect |
| --- | --- |
| `/start` | engine state, tracked wallets, auto-buy size, min score |
| `/status` | uptime, wallet count, Redis/Postgres ping, events, signals, approvals, trades |
| `/settings` | inline keyboard: buy size, slippage, Jito tip, min score, engine on/off |
| `/positions` | open positions with entry price, quantity, and cost |
| `/pnl` | persisted buy/sell counts and net SOL (needs Postgres) |
| `/pause`, `/resume` | start or stop new buys; exits keep running |
| `/kol_manage` | list, `add <wallet>`, `remove <wallet>` (shape check only; restart to resubscribe) |

Every trade and error is pushed to the admin chat. Simulated trades are labelled
`SIMULATED`. Exits attach a rendered PNG PnL card.

## Safety

- `config.Validate()` refuses to start when `TRADE_ENABLED=true` and
  `TRADE_PRIVATE_KEY`/`TRADE_WALLET` are missing, when live trading is combined
  with `USE_MOCK_SOURCES=true`, or when price impact, slippage, tax, score,
  and risk bounds are out of range.
- A submitted transaction is not a fill. Success requires confirmed or
  finalized status, no error, a matching fee payer, and the expected balance
  delta.
- The Jupiter V1 assembled transaction is currently refused before signing
  because deterministic intent validation is unavailable. Fee-payer and
  signer-count checks alone would not be sufficient authorization to sign it.
- Risk caps are enforced before every buy: max open positions, total exposure,
  per-position size, daily loss headroom, one position per token. The check,
  the buy, and the position write are serialised, so concurrent workers cannot
  both pass on the same stale snapshot.
- A buy whose position row cannot be written is sold back immediately.
- Provider responses are size-bounded. Missing safety fields fail the gate
  closed, including absent taxes, honeypot status, holder links and mentions.
- Exits run on their own timer, independently of the engine pause state:
  stop-loss, take-profit, trailing stop, max hold, stale price.
- Each position stores its entry security snapshot; a new honeypot, live mint
  authority, or a >15pp top-10 rise can force an escape exit.
- Startup reconciliation compares the ledger with on-chain balances without
  inventing a sale, and leaves rows alone when RPC fails.
- Filled sells are remembered in-process so a failed ledger close cannot
  submit the sell again. Durable recovery across a process crash remains open.
  There is no averaging down.
- Secrets (`TRADE_PRIVATE_KEY`, API keys, Telegram token) live only in `.env`,
  which is git-ignored. Never commit or log them.

## Skills and rules

- `AGENTS.md` — repo rules and definition of done.
- `.agents/skills/nerau/SKILL.md` — the combined trading playbook, also linked
  as `.claude/skills/nerau`. Read it before changing discovery, scoring, gates,
  timing, sizing, execution, or exits.
- The playbook merges all 19 GMGN skills into deterministic rules that use
  nerau's own sources. No `GMGN_API_KEY` and no `gmgn-cli` on the runtime path.
  The original `gmgn-*` skills stay as method reference only.
- Hard gates, score weights, sizing, and exit rules come from that playbook;
  `config.Validate()` is the source of truth for every bound.

## Chain boundary

Solana is the only ingestion and execution chain here. MetaMask Agent Wallet
(`mm`) is EVM-only (`eip155`, Hyperliquid, Polymarket) and has no Solana signing
path. It must never receive `TRADE_PRIVATE_KEY`, Solana mints, or Solana wallet
addresses. Any EVM trading added later gets a separate executor, wallet, and
USD-denominated risk ledger.
