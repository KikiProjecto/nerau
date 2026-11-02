Concurrent Solana meme-coin sniper. Watches a set of KOL wallets, triggers when
several of them buy the same token inside a short window, scores that token
against four independent pillars, and only then trades.

```
KOL wallet buys ──► Redis sliding window ──► trigger (N distinct KOLs / window)
                                                    │
                     ┌──────────────┬───────────────┼───────────────┬──────────────┐
                     ▼              ▼               ▼               ▼              │
                  market        security         bubbles        virality           │  (errgroup,
                 (Birdeye)     (RugCheck)      (Bubblemaps)      (X/Dex)           │  first failure
                     └──────────────┴───────────────┼───────────────┴──────────────┘  cancels rest)
                                                    ▼
                                            score = Σ weights
                                 KOL 30 · Volume 20 · Bubbles 30 · Virality 20
                                                    ▼
                             gate: score ≥ LIMIT_MIN_SCORE and every pillar clean
                                                    ▼
                                    Jito bundle ──► Postgres ──► Telegram
```

## Modules

| Module | Package | Job |
| --- | --- | --- |
| 1 — Ingestion & KOL tracking | `internal/source` (`listener.go`), `internal/store` | `logsSubscribe` over WebSocket per tracked wallet, resolve via `getTransaction`, dedupe by signature, count distinct KOLs in a Redis sorted set |
| 2 — Parallel analysis | `internal/engine` (`Analyze`) | four pillars in parallel goroutines under one `errgroup` context |
| 3 — Decision & scoring | `internal/engine` (`Score`, gate methods) | deterministic 0–100 score plus hard safety gates |
| 4 — Execution | `internal/exec` | Jito bundle submission behind a `TxBuilder` interface |
| 5 — Telegram | `internal/telegram` | `/start`, `/status`, `/settings` (inline keyboard), `/kol_manage` |

`internal/pipeline` wires them: one listener goroutine feeding a buffered
channel, `ANALYSIS_WORKERS` consumers, Postgres persistence, Telegram notify.

## Quick start

```sh
docker run -d --name nerau-redis -p 6379:6379 redis:7-alpine
go build ./... && go test ./...

# mock sources, trading disarmed — no API keys, no funds at risk
SEED_KOL_WALLETS='kol1,kol2,kol3,kol4' ./nerau
```

Defaults are already the safe ones: `USE_MOCK_SOURCES=true`, `TRADE_ENABLED=false`.
Copy `.env.example` to `.env` to change anything. Every external data source sits
behind an interface (`source.Set`) with a deterministic mock and a real HTTP
implementation, selected by `USE_MOCK_SOURCES`.

## Safety

- `config.Validate()` refuses to start when `TRADE_ENABLED=true` and
  `TRADE_PRIVATE_KEY`/`TRADE_WALLET` are missing.
- Live trading (`TRADE_ENABLED=true` with `TRADE_DRY_RUN=false`) is refused while
  `USE_MOCK_SOURCES=true` — synthetic signals can never spend real SOL.
- `exec.UnimplementedBuilder` returns an error instead of faking a signature.
  Swap it for a real signer before going live; until then a build never
  broadcasts.
- Per-token cooldown (30s) stops one signal from being re-bought on every
  subsequent KOL event.

## Skills and rules

Project rules live in `AGENTS.md`. The combined GMGN-derived playbook is
`.agents/skills/nerau/SKILL.md`, also linked as `.claude/skills/nerau`. It needs
no GMGN API key: the original `gmgn-*` skills are method reference only, and
`gmgn-cli` is never on nerau's runtime path.

## Chain boundary

Solana is the only ingestion and execution chain in this repo. MetaMask Agent
Wallet (`mm`) is EVM-only (`eip155`, Hyperliquid, Polymarket) and has no Solana
signing path, so it must never receive `TRADE_PRIVATE_KEY`, Solana mints, or
Solana wallet addresses. Any EVM trading added later gets a separate executor,
wallet, and USD-denominated risk ledger.

## Not production-ready yet

- The HTTP field mappings in `internal/source/http.go` follow the vendors'
  documented response shapes but have not been exercised against live keys.
  Verify each one before setting `USE_MOCK_SOURCES=false`.
- The cooldown map and the trigger window are single-instance. Running more than
  one bot against the same Redis needs a Redis `SETNX` lock instead.
- One WebSocket carries every tracked wallet; large wallet sets want sharding or
  a Yellowstone gRPC stream.
- `exec.UnimplementedBuilder` is the default: no transaction signing or
  serialization is implemented.
