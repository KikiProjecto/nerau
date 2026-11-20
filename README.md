# nerau

Autonomous Solana memecoin agent. Watches a set of KOL wallets, triggers when
several of them buy the same token inside a short window, runs deterministic
safety gates and a four-pillar score, then buys, monitors, and sells through a
verified execution path.

Solana only. No EVM, no MetaMask wallet, no cross-chain path in this repo.

```
KOL wallet buys ──► Redis sliding window ──► trigger (N distinct KOLs / window)
                                                    │
                     ┌──────────────┬───────────────┼───────────────┬──────────────┐
                     ▼              ▼               ▼               ▼              │
                  market        security         bubbles        virality           │  (parallel,
                 (Birdeye)  (RugCheck + RPC)  (Bubblemaps)      (X/Dex)           │  one slow
                     └──────────────┴───────────────┼───────────────┴──────────────┘  source only
                                                    ▼                              blocks its
                                          deterministic hard gates                 own worker)
                                                    ▼
                                            score = Σ weights
                                 KOL 30 · Volume 20 · Bubbles 30 · Virality 20
                                                    ▼
                                          min score + risk caps + fresh price
                                                    ▼
                 Jupiter quote ──► swap + Jito tip ──► ed25519 sign ──► Jito bundle
                                                    ▼
                              RPC getTransaction ──► balance-delta fill check
                                                    ▼
                                   Postgres + Telegram ──► position monitor + exits
```

## Status

Pipeline and execution are built and tested offline. Defaults keep it inert:
`USE_MOCK_SOURCES=true`, `TRADE_ENABLED=false`, `TRADE_DRY_RUN=true`.

The live path now exists end to end (`internal/exec/solana.go`,
`internal/exec/verify.go`) but has not been exercised against mainnet. It arms
only with `TRADE_ENABLED=true`, `TRADE_DRY_RUN=false`, `USE_MOCK_SOURCES=false`,
plus `TRADE_WALLET`, `TRADE_PRIVATE_KEY`, and a real `SOLANA_RPC_URL`. Startup
refuses any partial combination. Full inventory: [`PROGRESS.md`](PROGRESS.md).

## Modules

| Module | Package | Job |
| --- | --- | --- |
| 1 — Ingestion & KOL tracking | `internal/source` (`listener.go`), `internal/store` | `logsSubscribe` per tracked wallet over WebSocket, resolve via `getTransaction` jsonParsed, dedupe by signature, count distinct KOLs in a Redis sorted set |
| 2 — Parallel analysis | `internal/engine` (`Analyze`) | four pillars in parallel goroutines under one `errgroup` context; live security cross-checks mint and freeze authority through public Solana RPC |
| 3 — Decision & scoring | `internal/engine` (`Score`, gate methods) | deterministic 0–100 score; hard gates reject before the score is read |
| 4 — Execution | `internal/exec` | Jupiter quote + swap, Jito tip, ed25519 signing, Jito `sendBundle`, `getBundleStatuses`, RPC fill verification |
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

This is one no-cost on-chain source improvement, not yet a complete migration
to a free-only data stack: the existing BubbleMaps and X integrations remain
configured analysis pillars and may require provider credentials or paid
access. That migration is not complete. No Xingchi/Codex model call is made by
the bot; Xingchi Codex is for development work only.

## Execution path

A live order runs in this order; any failure stops it:

1. **Quote** — Jupiter `/swap/v1/quote` for the exact size. `priceImpactPct`
   is rejected above `JUPITER_MAX_PRICE_IMPACT_PCT`.
2. **Swap** — Jupiter `/swap/v1/swap` with the quote forwarded verbatim
   (`routePlan` preserved), `wrapAndUnwrapSol`, dynamic compute limit, and the
   Jito tip in `prioritizationFeeLamports.jitoTipLamports`. The tip comes from
   the Jito tip-floor oracle, bounded by `TRADE_JITO_TIP_SOL` and a hard
   5,000,000-lamport cap. A non-empty `simulationError` or empty
   `swapTransaction` aborts.
3. **Sign** — the returned transaction must have the configured wallet as fee
   payer and exactly one required signature. Any other shape is refused, so a
   manipulated swap response cannot make the bot sign for a foreign account.
4. **Bundle** — `sendBundle`, then poll `getBundleStatuses` up to 30 s. A bundle
   ID is not a signature and is never reported as proof of a fill.
5. **Verify** — `getTransaction` on the returned signature: confirmed, no
   error, fee payer matches, token delta present and in the expected direction.
   Buys must credit at least the quote's `otherAmountThreshold`; sells must
   debit the requested amount. Only then is the result marked `verified`.
6. **Persist** — the trade row (including `verified`) and the position ledger.

Sell size comes from the on-chain token account balance, not the ledger, so a
stale position cannot request tokens that are not there. Sell proceeds are
booked from the verified on-chain SOL delta, never from the quote.

Jupiter and Jito endpoints must be `https`; startup refuses a plaintext URL,
because the swap transaction is signed as returned.

## Quick start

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

Postgres is optional (`POSTGRES_ENABLED=false`). Without it, settings are
read-only defaults and the position ledger is in memory. With Postgres,
startup reconciles open ledger rows against on-chain token balances.

`docker compose up -d` runs Redis, Postgres, and the bot from the included
`Dockerfile`; it requires `POSTGRES_PASSWORD` in `.env`. The image has not been
built locally.

## Telegram control

Set `TELEGRAM_BOT_TOKEN` and `TELEGRAM_ADMIN_CHAT_ID`. Control is fail-closed:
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
- Residual risk: the Jupiter swap transaction is signed as returned, so its
  instruction content is trusted. Only the HTTPS endpoint, fee payer, and
  signer count are enforced; a DEX instruction whitelist is not implemented.
- Risk caps are enforced before every buy: max open positions, total exposure,
  per-position size, daily loss headroom, one position per token. The check,
  the buy, and the position write are serialised, so concurrent workers cannot
  both pass on the same stale snapshot.
- A buy whose position row cannot be written is sold back immediately.
- Provider responses are size-bounded. Missing RugCheck authority fields and
  empty Bubblemaps holder data fail the gate closed instead of reading as safe.
- Exits run on their own timer, independently of the engine pause state:
  stop-loss, take-profit, trailing stop, max hold, stale price.
- Each position stores its entry security snapshot; a new honeypot, live mint
  authority, or a >15pp top-10 rise can force an escape exit.
- Startup reconciliation compares the ledger with on-chain balances without
  inventing a sale, and leaves rows alone when RPC fails.
- Exits are idempotent: no second sell after a ledger close failure, no
  averaging down.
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
