# nerau — current progress

Snapshot: 2026-11-20. Solana-only autonomous memecoin agent in Go 1.27.
This file records verified state, not intentions. Anything listed as missing is
not implemented, even if the playbook describes it.

## Verified now

```
gofmt -l .       no output
go build ./...   ok
go vet ./...     clean
go test ./...    ok — internal/engine, internal/exec, internal/pipeline,
                 internal/render, internal/source
```

The test suite runs fully offline: Jupiter, Jito, and Solana RPC are replaced
by `httptest` servers and generated keypairs. No mainnet call has been made.

The current uncommitted RPC-authority change is verified with `go build ./...`,
`go vet ./...`, `go test ./...`, `gofmt`, and `git diff --check` using Go 1.27.4.

## Shipped

### Runtime and wiring
- `cmd/nerau/main.go` — config load, Redis connect, optional Postgres, source
  set selection, engine, executor, notifier, pipeline, Telegram, graceful
  shutdown. Live startup builds `SolanaBuilder` + `RPCVerifier`; dry-run keeps
  the executor inert.
- `internal/config` — `godotenv.Load()` (missing `.env` is fine, real env wins),
  hard defaults, `Validate()` with startup refusals. Every bound used by the
  engine, execution, and risk layers lives here.
- `internal/pipeline` — listener goroutine, buffered event channel (4096),
  `ANALYSIS_WORKERS` consumers (default 16), position ledger, independent exit
  loop, persistence, notification.
- `internal/store` — Redis (KOL sorted sets, signature dedupe, signal cache,
  wallet set, ping) and Postgres (settings, trades, positions, realized PnL,
  ping). Schema applied on connect; `trades.verified` is persisted.

### Module 1 — ingestion
- Solana `logsSubscribe` WebSocket listener with reconnect backoff.
- Dedupe per signature; distinct-wallet counting in a Redis sorted set with a
  sliding trigger window.
- Real-source `Listener` resolves qualifying transactions through
  `getTransaction` (jsonParsed) to identify the buying wallet and token.

### Module 2/3 — analysis, gates, score
- Four pillars in parallel under one `errgroup`: market (Birdeye, DexScreener
  fallback), security (RugCheck plus direct Solana JSON-RPC mint-account
  verification), bubbles (BubbleMaps), virality (X API v2 + DexScreener
  boosts).
- Live security analysis verifies mint and freeze authority from `getAccountInfo`
  (`jsonParsed`) against legacy SPL Token and Token-2022 mint accounts. Missing,
  malformed, unsupported, or unavailable chain data rejects analysis. The
  public RPC path needs no additional provider key.
- Deterministic hard gates run before scoring; a failed gate cannot be rescued
  by score.
- Weights: KOL 30, volume 20, bubbles 30, virality 20. Threshold default 85.
- Missing safety data fails closed.

### Module 4 — execution (new)
- `internal/exec/solana.go` — `SolanaBuilder`:
  - Jupiter `/swap/v1/quote`, price-impact ceiling from
    `JUPITER_MAX_PRICE_IMPACT_PCT`; quote body forwarded verbatim to
    `/swap/v1/swap` so `routePlan` survives.
  - Jito tip comes from the public tip-floor oracle, bounded by
    `TRADE_JITO_TIP_SOL` and a hard 5,000,000-lamport cap; an oracle failure
    falls back to the configured tip. Injected as
    `prioritizationFeeLamports.jitoTipLamports`.
  - Rejects `simulationError`, empty `swapTransaction`, foreign fee payer, and
    multi-signer transactions before ed25519 signing.
  - Buy minimum out from `otherAmountThreshold`; sell size from the on-chain
    associated token account balance, never the local ledger.
- `internal/exec/verify.go` — `RPCVerifier`:
  - `getTransaction` (JSON, confirmed, version 0), requires a landed
    transaction and non-nil meta, fee payer equal to the configured wallet,
    one required signature, no `meta.err`.
  - Sums the wallet's token balances for the mint pre/post; requires the delta
    to move in the order's direction and be non-zero.
  - SOL delta from fee-payer lamports; returns slot.
- `internal/exec/exec.go` — `JitoExecutor` wires builder → `sendBundle` →
  `getBundleStatuses` → verifier. Buy fill must meet `MinOutRaw`; sell fill must
  debit the requested amount. Only then `Verified=true` and the UI amount/price
  are derived from chain values. Sell proceeds are booked from the verified
  on-chain SOL delta, never from the quote, so a sell that nets nothing cannot
  book an estimated gain.
- Offline tests: quote forwarding, tip, signing, foreign payer refusal, price
  impact refusal, on-chain sell sizing, balance-delta verification, failed-tx
  refusal, token-total math.

### Risk and exits
- Buy-time caps: `MaxOpenPositions`, `MaxExposureSOL`, `MaxPositionSOL`,
  `MaxDailyLossSOL`, one open position per token. The risk check, buy, and
  position write run under one mutex, so concurrent workers cannot both pass
  the caps on the same stale snapshot.
- A fill whose position row cannot be written is sold back immediately instead
  of being held with no exit rule watching it.
- If Postgres rejects a PnL row, the amount is kept in memory and still counts
  against the daily loss cap until it can be persisted.
- Exit loop, independent of engine pause: stop-loss, take-profit, trailing
  stop, max hold, stale price.
- Escape monitor: each position stores its entry security snapshot. A new
  honeypot adds 70, loss of a revoked mint authority adds 55, and a top-10
  concentration rise above 15pp adds 22; 70 triggers the escape. Burn ratio is
  excluded.
- Startup reconciliation compares open rows with on-chain token balances: zero
  balance removes the row without inventing a sale, non-zero adjusts the
  quantity, and an RPC failure leaves the row untouched.
- Position ledger with peak-price update and idempotent close. Sells are not
  retried blindly.

### Module 5 — Telegram
- Long polling, `DropPendingUpdates`, handler error isolation.
- Fail-closed authorization through `TELEGRAM_ADMIN_CHAT_ID`; with ID 0 every
  command is refused. Control commands are accepted only in a private chat:
  in a group every member shares the chat ID, so a group match would let any
  member spend or reconfigure.
- Commands: `/start`, `/status`, `/settings`, `/positions`, `/pnl`, `/pause`,
  `/resume`, `/kol_manage`.
- Inline settings keyboard (`set:` callbacks) with server-side bounds on every
  value; the keyboard is not trusted.
- Trade, exit, and error notifications to the admin chat.
- Exits render a PNG PnL card (`internal/render`, standard-library raster) with
  entry/exit price and net SOL; token symbols are HTML-escaped in links.

### Deployment
- `Dockerfile` (Go 1.27 alpine builder, alpine runtime) and
  `docker-compose.yml` with Redis, Postgres, health checks, and the bot service.
- The image has not been built or run locally; only the Go build is verified.

### Docs and rules
- `AGENTS.md` — 12 hard rules, definition of done. Rule 7 now states the real
  position: `UnimplementedBuilder` is the fallback; live requires
  `SolanaBuilder` + `RPCVerifier`.
- `.agents/skills/nerau/SKILL.md` — combined playbook, all 19 GMGN skills
  mapped to method, nerau home, and runtime use. Linked for Claude via
  `.claude/skills/nerau`.
- `README.md` — rewritten to current state.
- `.env.example` — every setting, including Jupiter, with safe defaults.

## GMGN merge — done

All GMGN skills were reconciled into one playbook. No GMGN API key is required
and `gmgn-cli` is never on the runtime path. Corrected during reconciliation
against the actual GMGN demo source:

- `rug_ratio` is a 0–1 score and is not multiplied by 100; other `*_rate` and
  `*_percentage` fields are fractions and are. Gate at or below 0.30 (GMGN safe
  preset), while the demo uses 0.60.
- Dev score uses the demo's exact formula and serial-launch fallback.
- `reskin_strength` uses creator-owned logo reuse (`own_img_reuse`), never the
  global image duplicate count.
- Holder thresholds and data-quality rules: ten simultaneous zeros mean an
  unpopulated block, `"0"` strings mean absent, `rug_ratio` 0 is not a safety
  claim.
- Sizing is risk-based and always capped by the risk config.
- Escape monitor: honeypot +70, mint renouncement loss +55, top-10 rise >15pp
  +22, review at 70. Burn ratio is explicitly excluded.

## Credentials

`.env` is untracked and git-ignored (`.env`, not `.env/`). It currently holds
`NANSEN_API_KEY` and `TELEGRAM_BOT_TOKEN` for local use. Values are never
printed in docs, logs, tests, or commits. Nansen has no adapter yet, so the key
is unused at runtime.

## Safety defaults

| Setting | Default | Meaning |
| --- | --- | --- |
| `USE_MOCK_SOURCES` | `true` | no vendor calls, no keys needed |
| `TRADE_ENABLED` | `false` | nothing is executed |
| `TRADE_DRY_RUN` | `true` | even enabled, no signing or broadcast |
| `POSTGRES_ENABLED` | `false` | in-memory ledger, read-only settings |
| Price impact cap | `15%` | quote rejected above `JUPITER_MAX_PRICE_IMPACT_PCT` |

`Validate()` refuses to start on: live trading with mock sources, trading
enabled without key/wallet, out-of-range score/tax/slippage/impact/stop bounds,
non-positive sizes, position greater than exposure, or inverted limits.

## Not implemented / open gaps

Ordered by what blocks a hardened live run.

1. **Mainnet shakeout.** The live path passes offline tests but has not landed
   a real transaction. Needs a funded test wallet, a real RPC endpoint, and a
   staged run with tiny size. An in-flight bundle is not re-checked after a
   crash; startup reconciliation sees only tokens that actually landed.
2. **Jupiter transaction content is trusted.** The swap transaction is signed
   as returned; only fee payer, signer count, and the HTTPS endpoint are
   validated. A compromised or malicious Jupiter response could contain
   arbitrary instructions. Closing this needs a DEX program/instruction
   whitelist or pre-sign simulation with balance-delta checks. Not fixed; the
   HTTPS-only endpoint validation is the current mitigation.
3. **Holder, dev, and rug fields in the model.** The playbook gates them, but
   `internal/model` does not carry them yet. Each needs model + mock + real
   mapping + gate + test before it counts as an existing check.
4. **Token scanner / discovery.** KOL trigger is the only discovery path. No
   trending-pair, heat, or search adapter (`DiscoverySource`).
5. **Smart-money and wallet-quality scoring.** No `WalletSource` and no Nansen
   adapter; KOLs are not scored, promoted, demoted, or reviewed.
6. **Dev and narrative adapters.** No `DevSource` or `NarrativeSource`; the dev
   score formula and narrative modifier have no data path.
7. **Priority fee.** `HELIUS_API_KEY` is read but unused: there is no verified
   Jupiter payload field wired for a dynamic priority fee. The Jito tip is the
   only priority mechanism. No field was invented to fill the gap.
8. **HTTP mappings unverified live.** `internal/source/http.go` follows
   documented vendor shapes but has not been exercised with real API keys.
9. **Public RPC capacity.** The new authority check depends on the configured
   `SOLANA_RPC_URL` rate limits; use a suitable endpoint for production and
   monitor RPC failures. No paid provider is required by this code path.
10. **Single-instance state.** Cooldown and trigger window are in-process. More
   than one bot on the same Redis needs a `SETNX` lock.
11. **One WebSocket for all wallets.** Large wallet sets want sharding or a
    Yellowstone gRPC stream.
12. **No live-run telemetry or alerting beyond Telegram.** No metrics endpoint,
    no dashboards, no alert dedupe.

## Chain boundary

Solana only in this repo. MetaMask Agent Wallet is EVM-only (`eip155`,
Hyperliquid, Polymarket) with no Solana signing path, so it must never receive
`TRADE_PRIVATE_KEY`, Solana mints, or Solana wallet addresses. Any EVM work gets
a separate executor, wallet, and USD risk ledger; it does not share this one.
