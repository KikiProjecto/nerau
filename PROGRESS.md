# nerau — current progress

Snapshot: 2026-11-02. Solana-only autonomous memecoin agent in Go 1.27.
This file records verified state, not intentions. Anything listed as missing is
not implemented, even if the playbook describes it.

## Verified now

```
go build ./...   ok
go vet ./internal/exec ./internal/config ./cmd/nerau   clean
go test ./...    ok — internal/engine, internal/exec, internal/pipeline,
                 internal/source
```

The test suite runs fully offline: Jupiter, Jito, and Solana RPC are replaced
by `httptest` servers and generated keypairs. No mainnet call has been made.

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
  fallback), security (RugCheck), bubbles (BubbleMaps), virality (X API v2 +
  DexScreener boosts).
- Deterministic hard gates run before scoring; a failed gate cannot be rescued
  by score.
- Weights: KOL 30, volume 20, bubbles 30, virality 20. Threshold default 85.
- Missing safety data fails closed.

### Module 4 — execution (new)
- `internal/exec/solana.go` — `SolanaBuilder`:
  - Jupiter `/swap/v1/quote`, price-impact ceiling from
    `JUPITER_MAX_PRICE_IMPACT_PCT`; quote body forwarded verbatim to
    `/swap/v1/swap` so `routePlan` survives.
  - Jito tip injected as `prioritizationFeeLamports.jitoTipLamports`.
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
  are derived from chain values.
- Offline tests: quote forwarding, tip, signing, foreign payer refusal, price
  impact refusal, on-chain sell sizing, balance-delta verification, failed-tx
  refusal, token-total math.

### Risk and exits
- Buy-time caps: `MaxOpenPositions`, `MaxExposureSOL`, `MaxPositionSOL`,
  `MaxDailyLossSOL`, one open position per token.
- Exit loop, independent of engine pause: stop-loss, take-profit, trailing
  stop, max hold, stale price.
- Position ledger with peak-price update and idempotent close. Sells are not
  retried blindly.

### Module 5 — Telegram
- Long polling, `DropPendingUpdates`, handler error isolation.
- Fail-closed authorization through `TELEGRAM_ADMIN_CHAT_ID`; with ID 0 every
  command is refused.
- Commands: `/start`, `/status`, `/settings`, `/kol_manage`.
- Inline settings keyboard (`set:` callbacks) with server-side bounds on every
  value; the keyboard is not trusted.
- Trade, exit, and error notifications to the admin chat.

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
- Escape monitor: honeypot +60, mint renouncement loss +55, top-10 rise >15pp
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
   staged run with tiny size.
2. **Recovery/reconciliation after restart.** Open positions exist in Postgres,
   but startup does not reconcile them against on-chain token accounts, and
   in-flight bundles are not re-checked. A crash can leave the ledger out of
   step with the wallet.
3. **Holder, dev, and rug fields in the model.** The playbook gates them, but
   `internal/model` does not carry them yet. Each needs model + mock + real
   mapping + gate + test before it counts as an existing check.
4. **Security-deterioration exit.** No entry snapshot is stored, so the escape
   monitor has nothing to compare against. Honeypot, renouncement, and top-10
   deltas are not wired into the exit loop.
5. **Token scanner / discovery.** KOL trigger is the only discovery path. No
   trending-pair, heat, or search adapter (`DiscoverySource`).
6. **Smart-money and wallet-quality scoring.** No `WalletSource` and no Nansen
   adapter; KOLs are not scored, promoted, demoted, or reviewed.
7. **Dev and narrative adapters.** No `DevSource` or `NarrativeSource`; the dev
   score formula and narrative modifier have no data path.
8. **Telegram control gaps.** No `/positions`, `/pnl`, `/pause`, and no
   risk-management buttons. Engine state is still changed through `/settings`.
9. **Deployment artifacts.** No Dockerfile, Compose file, systemd unit, CI
   workflow, or health endpoint.
10. **HTTP mappings unverified live.** `internal/source/http.go` follows
    documented vendor shapes but has not been exercised with real API keys.
11. **Single-instance state.** Cooldown and trigger window are in-process. More
    than one bot on the same Redis needs a `SETNX` lock.
12. **One WebSocket for all wallets.** Large wallet sets want sharding or a
    Yellowstone gRPC stream.
13. **No live-run telemetry or alerting beyond Telegram.** No metrics endpoint,
    no dashboards, no alert dedupe.

## Chain boundary

Solana only in this repo. MetaMask Agent Wallet is EVM-only (`eip155`,
Hyperliquid, Polymarket) with no Solana signing path, so it must never receive
`TRADE_PRIVATE_KEY`, Solana mints, or Solana wallet addresses. Any EVM work gets
a separate executor, wallet, and USD risk ledger; it does not share this one.
