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

## Status — December 15, 2026

**Ready for bounded offline testing.** The [compiled self-test](docs/evidence/application-20261215/README.md)
completed one simulated trade and ended with zero open positions. The
[paper CLI](docs/evidence/paper-cli-20261215/README.md) matched nine journal
scenarios. The [wallet study](docs/evidence/wallet-study-20261215/README.md)
classified seven synthetic candidates and refused an altered input digest.
The [timing and cost checks](docs/evidence/study-edges-20261215/README.md)
show why a historical qualification cannot establish what was known at a
decision cutoff. In one case the decisive sale arrived a microsecond late.
The [observation and replay review](docs/test-readiness-20261215/wp11/README.md)
connects 75 historical requirements to the available evidence and includes
offline checks for timing, journal recovery and fee corrections.
The [portfolio review](docs/test-readiness-20261215/portfolio/README.md)
traces the entry and exit writers and provides independent accounting examples
for the proposed restart rehearsal.
Full-project testing, persistent application recovery and real provider
coverage remain open.

The [detection replay](docs/test-readiness-20261215/detection/README.md)
shows how a delayed confirmation can leave the wallet count unknown even
after all records arrive. Its 20 checks exercise synthetic history only.

Across December 14–15, **411 of 601 top-level Go tests have both ordinary
and race passes** across several source snapshots. The [latest results](docs/evidence/units-20261215/README.md)
include two raw-amount tests in both modes and 14 race results paired with
December 14 ordinary passes. Those 14 tests used identical test files, but
some implementation files changed. The [190 remaining tests](docs/evidence/units-20261215/gaps.tsv)
have neither result in the reviewed December records. The [evidence register](docs/test-readiness-20261215/research.md#december-15-selections)
separates the results by date, package and mode.

The [simulation cases](docs/test-readiness-20261215/simulation/README.md),
[inventory calculations](docs/test-readiness-20261215/inventory/README.md)
and [restart examples](docs/test-readiness-20261215/restart/README.md)
model expected behavior. All 17 application recovery schedules remain unrun.
Use the [assessment](docs/test-readiness-20261215/README.md)
and [checklist](docs/test-readiness-20261215/tasks/todo.md) to find the next
decisions and the tests still needed for each mode.

Defaults are `USE_MOCK_SOURCES=true`, `TRADE_ENABLED=false` and
`TRADE_DRY_RUN=true`. The service can still simulate trades in memory.
Only `self-test` runs the fixed scenario without starting the service. The
Jupiter V1 signer refuses assembled transactions. There is no accepted live
buy or sell route. Journal-backed recovery, trusted intent validation and
atomic accounting remain open.

Read [ROADMAP.md](ROADMAP.md) for current gate status, dependencies and next
steps. The specialist plans cover [technical mechanisms](docs/technical-completion-plan-20261129.md),
[security](docs/security-completion-plan-20261129.md), and
[operations and the final goal](docs/final-goal-and-operations-20261129.md).
G01 retains its original bounded acceptance and its validation allowance is
exhausted. G02–G14 retain their recorded states. The [CLI handoff](docs/cli-agent-roadmap-handoff-20261129.md)
describes the required four-owner review, which is still outstanding.
See [current progress](PROGRESS.md) for the earlier snapshots.
The [journal integration inventory](docs/journal-integration-20261127.md)
remains a supporting acceptance reference.

## Modules

| Module | Package | Job |
| --- | --- | --- |
| 1 — Ingestion & KOL tracking | `internal/source` (`listener.go`), `internal/store` | Match each socket acknowledgment to its wallet, require transaction balance evidence, then infer candidate buys. Redis records signature and wallet activity. Gap recovery and duplicate history remain open. |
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

The legacy sell builder reads the associated token account balance. Receipt
validation compares the requested quantity. The two can differ, and a single
account cannot establish the wallet's holdings or the position generation.
[Inventory reconciliation](docs/test-readiness-20261215/scenarios.md#portfolio-and-exits)
remains open. Accounting requires the verified SOL delta for proceeds.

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

The monitor can request a security or max-hold exit during a price outage.
The live request path allows a missing USD conversion, but Jupiter V1 signing
is still refused. In simulation the original exit reason stays pending until
both a fresh matching token price and a fresh SOL/USD quote are available.
No proceeds or PnL are booked while waiting. Telegram cards show `N/A` for
missing USD marks and calculate return from net SOL PnL over SOL cost.
Simulated cards remain labelled `SIMULATED`.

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

## Quick start — offline

To verify the saved December results from the repository root without running
Go or starting Nerau, use the [read-only checker](docs/test-readiness-20261215/report.py)
with Python 3.11 or newer. Append `--gaps` to list the 190 tests without a
December result. The [verification guide](docs/test-readiness-20261215/README.md#verify-the-saved-evidence)
also covers the original ledgers and November records.

```sh
python3 -B docs/test-readiness-20261215/report.py
```

Use a binary built from this checkout. The [offline build instructions](docs/offline-self-test-20261214.md#run)
use the local toolchain and cached modules. From the binary's directory, run

```sh
env -i ./nerau self-test
```

Expect exit code 0 and a JSON object with `status` set to `passed`. The test
rejects missing sell tax, ignores a duplicate, buys once in simulation, blocks
a second buy while paused and closes the first position at take profit. It
skips `.env`, Redis, Postgres, Telegram, AI, providers and signing.

### Other runtime modes

The following service and public-data examples are outside the self-test.
They require separately approved targets and access. The normal service
loads configuration and may open connections or run schema DDL at startup.

Inspect a synthetic mint without Redis, wallet credentials or AI using
`./nerau inspect --mock So11111111111111111111111111111111111111112`.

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
# Use only a separately configured, isolated development service.
SEED_KOL_WALLETS='kol1,kol2,kol3,kol4' ./nerau
```

Copy `.env.example` to `.env` to change anything. `config.Load()` reads `.env`
when present; real environment variables win. Every external source sits behind
an interface (`source.Set`) with a deterministic mock and an HTTP
implementation, selected by `USE_MOCK_SOURCES`.

Postgres is optional for research and dry-run runs. Live trading requires
`POSTGRES_ENABLED=true` and a configured `POSTGRES_DSN`; startup fails closed
without them. With Postgres disabled, the pipeline uses read-only configured
settings. The application validates buy size `(0,10]` SOL, slippage `(0,50]`
percent and tip `[0,0.1]` SOL before opening Redis in this mode. Simulations
use a separate in-memory trade and position ledger. If Postgres is
enabled, simulation refuses startup when the operator's persistent positions
cannot be read or any are open. Only live configuration attempts on-chain
balance reconciliation before starting the listener.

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
| `/status` | mode, uptime, wallets, store pings, events, signals, buy admissions, valid receipts, recorded entries and exits, pending exits, unresolved tokens and accounting hold |
| `/settings` | effective values and source. The inline keyboard appears only when settings are available and writable. |
| `/positions` | operator's open positions with entry price, quantity and cost, from the active ledger |
| `/pnl` | in simulation, counts and realized SOL from positions closed in this process. In live configuration, persisted buy/sell counts and net cash flow |
| `/pause`, `/resume` | change the new-buy setting when Postgres is enabled. Exits keep running and reconciliation holds remain in force |
| `/kol_manage` | list, `add <wallet>`, `remove <wallet>` (shape check only; restart to resubscribe) |

`/start`, `/status` and `/settings` read the effective settings without creating
a row. A missing or unreadable stored row shows unavailable and hides edit
controls. The regular pipeline can still initialize a missing row. A failed
read pauses new buys. A running engine setting cannot clear an accounting hold.

Simulated views are labelled `SIMULATED` and scoped to the operator's chat.
An unreadable snapshot shows unavailable. Exit notifications can include a
PNG PnL card. Delivery uses a separate `HTTP_TIMEOUT` deadline. Check
`/status` if an alert is missing. A warning about a pending exit means there
is no recorded successful fill. A reconciliation alert requires review before
any retry. Never restart or use `/resume` to clear an uncertain outcome.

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
- A position write error or conflict blocks new buys and requires review. The
  write may have succeeded, so the pipeline avoids an automatic sell. Only a
  verified non-simulated buy with unusable basis **before any position write**
  can enter the emergency sell path. That path checks cancellation and guards
  against a second confirmed sale for the same buy signature.
- Provider responses are size-bounded. Missing safety fields fail the gate
  closed, including absent taxes, honeypot status, holder links and mentions.
- Exits run on their own timer, independently of the engine pause state:
  stop-loss, take-profit, trailing stop, max hold, stale price.
- The escape monitor compares security changes with the entry snapshot. A new
  honeypot reaches the exit threshold alone. Loss of mint revocation and a
  top-10 rise above 15 percentage points contribute to the combined score.
- A failed peak write keeps the highest verified mark in the current watch
  and blocks new buys. A missing or conflicting row also blocks sales for
  that token. Independent holdings retain their exit path. These holds still
  need durable recovery.
- Startup reconciliation can remove a position on a zero associated-account
  balance without recording a sale. An RPC error leaves the row alone.
  Wallet-wide reconciliation remains open.
- Filled sells are remembered in-process so a failed ledger close cannot
  submit the sell again. Durable recovery across a process crash remains open.
  There is no averaging down.
- Keep secrets in the environment. Never commit or log them.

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
