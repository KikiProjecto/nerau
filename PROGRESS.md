# nerau — current progress

## Current status — December 15, 2026

The [test-readiness assessment](docs/test-readiness-20261215/README.md)
organizes [67 engineering assignments under 40 task IDs](docs/test-readiness-20261215/tasks/plan.md),
20 [scenarios](docs/test-readiness-20261215/scenarios.md) and 17 proposed
[recovery schedules](docs/test-readiness-20261215/recovery.md). Use the
[checklist](docs/test-readiness-20261215/tasks/todo.md) with the existing
[WP00–WP14 plan](docs/next-phases-20261215/README.md). All 205 original rows
matched the [acceptance index](docs/next-phases-20261215/acceptance.json)
by order, key, status and full-row hash. No gate changed.

The [first December 15 packet](docs/evidence/verification-20261215/README.md)
contains 46 recorded results and a [28-path Go delta](docs/evidence/verification-20261215/source-delta.tsv)
from the modified intake. Across several source snapshots, 576 distinct
names passed in both ordinary and race selections. They include 135 of 601
top-level tests. All 28 new tests match the current test files. Three older
listener tests used earlier file versions. The original timeout, six failing
selections and an unrun build entry remain visible in the evidence.

The [three-package supplement](docs/evidence/contracts-20261215/README.md)
adds 138 previously unmatched declarations. Both runs passed. Each had 1,100
structured names and one oversized child visible only in the parent's output.
The [account and preflight supplement](docs/evidence/boundaries-20261215/README.md)
adds another 18 declarations and 71 structured names per mode with no skips.
The [three request and capture fixtures](docs/evidence/offline-boundaries-20261215/README.md)
passed in both modes. A paper capture error withheld state and acknowledgment.
The redirect target received zero requests. The advisor sent one tool-free
request and rejected the immediate second call.

The [fourth supplement](docs/evidence/units-20261215/README.md) adds two
raw-amount tests in both modes and the missing race results for 14 tests.
Those 14 use ordinary passes from December 14. The [51 event pairs](docs/evidence/units-20261215/added.tsv)
include the children and retain the ordinary date for each result.

On December 15, 296 declarations passed in both modes across snapshots.
Of those, 293 match current test-file bytes. The structured events include
1,766 distinct ordinary names and 1,801 race names. Across both December
dates the [read-only checker](docs/test-readiness-20261215/report.py)
finds 411 paired declarations of 601. Full-project validation remains open.

All [11 report tests](docs/test-readiness-20261215/report-checks/results.txt)
passed. All three [verification modes](docs/test-readiness-20261215/report-checks/receipt.json)
returned the same [190 gaps](docs/evidence/units-20261215/gaps.tsv).
The earlier [209-row](docs/test-readiness-20261215/checks/gaps.tsv) and
[206-row](docs/evidence/offline-boundaries-20261215/gaps.tsv) lists remain intact.
The [November comparison](docs/test-readiness-20261215/history/README.md)
accounts for 54 historical pairs among the 190 unmatched tests. Only 18 used
the same test-file bytes. All 54 still lack a December result.

- The [simulation study](docs/test-readiness-20261215/simulation/README.md)
  found six examples where the proposed G03 policies disagree. Neither
  policy has been selected.
- The [restart examples](docs/test-readiness-20261215/restart/README.md)
  distinguish zero sender calls from a lost reply. The replacement process
  must preserve the same hold in both cases. All 17 actual application
  recovery schedules remain unrun.

- [Settings and startup](docs/evidence/operator-settings-20261215/README.md)
  now validate configuration before opening Redis and show effective values
  or unavailable status. Pause history and update acknowledgment remain open.
- [Subscription identity](docs/evidence/listener-20261215/README.md) and
  [balance checks](docs/evidence/resolution-20261215/README.md) reject
  unmatched notifications and incomplete transaction evidence. The listener
  still lacks durable backfill and independent exchange attribution.
- The [detection replay](docs/test-readiness-20261215/detection/README.md)
  passed 20 independent checks and ten cutoff views. With three observations
  received and the second pending, only the first was resolved in sequence.
  A later conflicting amount reopened the gap. Actual cursor writes,
  membership changes and Redis expiry behavior remain unverified.
- [Market waiters](docs/evidence/market-20261215/README.md) can cancel
  independently. Shared requests have finite deadlines and mutable cached
  values are copied for callers.
- [Peak recovery](docs/evidence/position-20261215/README.md) keeps a failed
  write from losing a trailing stop in the current watch. New buys stay held.
  A conflicting row also holds the affected sale. Actual PostgreSQL effects,
  generation and restart behavior remain unverified.
- The [portfolio review](docs/test-readiness-20261215/portfolio/README.md)
  traces eight JSONB writes and 65 selected calls. Ten inventory checks and
  seven independent accounting examples passed. All 31 related original
  cases remain open. G06 still needs actual dispatch and principal evidence.
- The [C16 study](docs/test-readiness-20261215/inventory/README.md) passed
  nine checks on 39 synthetic sales. Two matched. The other 37 preserved the
  disputed obligation and withheld credit. A deposit replacing ten sold units
  restored the balance without establishing ownership of the original lot.
  Application accounting and recovery still need independent verification.
- The [application build](docs/evidence/application-20261215/README.md)
  passed its simulated round trip. The [paper command](docs/evidence/paper-cli-20261215/README.md)
  matched nine synthetic cases on tmpfs. [Observation recovery](docs/evidence/paper-recovery-20261215/README.md)
  after lost output required no further collection. The [wallet study](docs/evidence/wallet-study-20261215/README.md)
  classified seven fixtures and refused a changed digest. A [second study](docs/evidence/study-edges-20261215/README.md)
  checked ten candidates and one fee correction. The historical screen could
  see a 30th sale that the cutoff view lacked. No wallet was activated.
- The [WP11 review](docs/test-readiness-20261215/wp11/README.md) maps 21
  observation requirements and 54 paper controls. The 13 independent checks
  passed. All seven timing fixtures had reviews after the decision cutoff.
  The fee correction lacks a distinct revision time. Actual capture and
  prospective evaluation remain open.

The next integration milestone is recovery of an open position in a fresh,
disarmed application process. Current dry runs keep positions in memory.
Kenny and the contract owner must settle [simulation coverage](docs/g03-simulation-coverage-decisions-20261215.md)
before implementing the WP04 record. Writer identity, historical data,
accounting decisions and the isolated G07/G08 target are still outstanding.

## Earlier Linux checks — December 14, 2026

Nerau is ready to exercise the [offline synthetic pipeline](docs/offline-self-test-20261214.md).
The [December 14 checks and source diff](docs/offline-verification-20261215.md)
cover a bounded Linux development build. The [saved result](docs/evidence/offline-20261214/self-test.json)
shows ten events, three signals, one simulated entry, one take-profit exit
and zero remaining positions. The mock result measures fixture arithmetic.
It provides no evidence of profitability.

- The ordinary checks passed 540 tests and subtests across nine packages.
  The race detector passed the same 478 names selected across four of those
  packages. Scoped vet, both Linux CLI builds and the compiled self-test
  passed. That packet only compiled the paper CLI. Full-project validation
  remains outstanding.
- Startup validates configuration and operator identity before acquiring
  stores. Tests cover partial initialization, sibling cancellation, Telegram
  dispatcher shutdown and cleanup after owned work finishes.
- Analysis completion includes scoring and advice time. Buy admission
  rechecks the retained evidence, current settings and risk after quoting.
  It rejects changes detected during the final risk read.
- The monitor can check another position while one dependency stalls. A
  simulated exit keeps its reason across a price outage and requires fresh
  observations before recording a sale. Failed accounting and uncertain
  outcomes block new buys. Pending exits and duplicate-sell guards are local
  to the process. Durable recovery remains open.
- Telegram distinguishes admissions, receipts, recorded entries and exits,
  pending exits and reconciliation holds. In simulation, `/positions` and
  `/pnl` read the operator's in-memory ledger. `/resume` cannot clear a hold.

The [roadmap](ROADMAP.md) and all 205 acceptance rows retain their existing
decisions. G01's nine-command allowance remains exhausted. G02–G06 still need
owner inputs. The [G03 decision note](docs/g03-simulation-coverage-decisions-20261215.md)
lists the account coverage rules Kenny needs to settle before implementation.
G07/G08 require separately approved persistence and restart
targets. The four-owner review remains outstanding. Jupiter V1 signing is
refused and live trading remains blocked.

## Historical status — December 3, 2026

The statements below describe the [December 3 checkout](docs/status-and-changes-20261203.md)
before the Linux checks above.

- Local changes add top-level task cancellation/join behavior, strict AI
  response parsing, duplicate/case-fold-equivalent key rejection in shared
  HTTP JSON decoding, and synchronous Telegram updater shutdown. Regression
  tests were added for each slice but have **NOT RUN**.
- A missing `strings` import in the new HTTP JSON scanner was corrected during
  static review; no Go compiler has confirmed the correction or the files.
- `go`, `gofmt`, focused tests, `go build ./...`, `go test ./...`, race and vet
  are **NOT RUN** for the current changes. Earlier November 22 success receipts
  apply only to that historical source state.
- Current Jupiter V1 assembled transactions are refused before signing. No
  accepted live execution route exists; do not follow the historical shakeout
  language below as authorization or a current next step.
- G01–G14 and the 205-row ledger remain at their recorded status. G01's
  nine-command validation allowance is exhausted; the December 3 changes did
  not reuse it or advance a gate.
- The project is **not verified ready to test and not ready for live trading**.

## Historical verification snapshot — November 22, 2026 (not current evidence)

```
gofmt -l .       no output
go build ./...   ok
go vet ./...     clean
go test ./...    ok — cmd/nerau, internal/ai, internal/config, internal/engine,
                 internal/exec, internal/model, internal/pipeline,
                 internal/render, internal/source, internal/store,
                 internal/telegram
```

The test suite runs fully offline: Jupiter, Jito, and Solana RPC are replaced
by `httptest` servers and generated keypairs. No mainnet call has been made.

At that snapshot, build, test and vet checks were reported passing for the
then-current mechanism upgrade. Earlier
foundation race checks passed for source, engine, AI and pipeline. The current
model race check passed. The remaining accounting race checks could not finish
under severe host storage load; both full and reduced-concurrency runs were
interrupted during linking. They are not recorded as passing. The inspector's
offline tests return a labelled simulated report, zero KOLs and an explicit
rejection. A repeated manual `go run` smoke check was also interrupted during
linking; no application/network action started from that attempt.

## November 21 mechanism upgrade

- Required security booleans/percentages, holder percentages and mention
  counts are presence-aware. Missing is `null`; explicit false/zero is distinct.
  Validation rejects non-finite values, bad percentages and future timestamps.
- Removed credentialed data adapters from runtime wiring and configuration.
  Market data uses keyless DexScreener; security combines public RugCheck and
  direct RPC; holder concentration is calculated by our own RPC scan.
- Full holder scans aggregate balances by owner, use exact raw integer math,
  and must reconcile against mint supply. Missing/incomplete/oversized scans
  are unavailable. Insider and linked-cluster percentages remain unknown.
- DexScreener requires the exact Solana base mint. A bounded observation history
  supplies previous-window volume only for the same pool, five to six minutes
  earlier. The old hourly-average substitute is removed. Pool age still stands
  in for token age and needs an independent mint-history implementation.
- Free virality observations expose boost status only. No X call is made and
  no mention count is invented. The mention gate retains its threshold.
- Public RugCheck absence of risk text no longer means zero tax or no honeypot.
  Positive honeypot warnings still feed the escape monitor. LP lock uses the
  worst reported market; a missing lock in any reported market is unavailable.
- Bounded HTTP client, per-origin request pacing, 429 cooldown, no redirects,
  no automatic retries and no request URL/response body in transport errors.
- `nerau inspect [--mock] <mint>` prints partial evidence and failed gates
  without Redis, AI or any executor. It supplies zero KOLs, never arms trading,
  and validates the exact mint address.
- Optional Xingchi Responses advisor uses the local launcher's default upstream
  and model. It sees isolated numeric evidence only after deterministic
  approval, has no tools or action fields, and never affects safety decisions.
  Default disabled. Vendor compatibility/auth/quota have not been tested live.
- The pipeline explicitly requires `Signal.Approved`, including when minimum
  score is zero. Missing KOL confluence cannot approve an inspection.
- Filled sells are remembered in-process before attempting the ledger close,
  preventing repeated sells after a close failure. Restart recovery is open.
- Malformed numeric/boolean environment settings fail instead of silently
  falling back to a possibly wider default.

### Accounting correction — November 22

- Removed SOL/token values incorrectly labelled as USD/token. Receipts now
  carry `price_sol`, explicit USD marks and a nullable, timestamped `usd_quote`.
  Positions retain the corresponding native entry and conversion snapshot.
- Exact-mint keyless SOL/USD uses the shared market cache without restamping
  cached observations. New buys require a rate acquired within 30 seconds,
  checked before building and again before live submission. Acquisition time
  does not guarantee the provider's underlying update time.
- Quantity estimates and simulated fills now convert both units explicitly.
  At $150/SOL, 0.1 SOL at $0.01/token estimates 1,500 tokens. Simulations remain
  labelled and exclude fees, slippage and rent.
- Verified native cost/proceeds include wallet-net lamport changes. Zero or
  negative sell proceeds remain signed, preserving fee losses. The request
  model permits an unavailable USD conversion. Live sales remain blocked by
  the signing refusal.
- New position rows require a complete accounted buy receipt. No requested
  price or quantity is substituted for a missing fill value. Postgres stores
  native prices, nullable JSONB observations and the receipt completion time.
  Legacy rows retain unknown units; migrations do not reinterpret them.
- Legacy USD bases alert once; USD comparisons remain unavailable until
  reviewed. Security and max-hold checks still run. Fixed max-hold handling so
  it no longer depends on a working price feed or the buy/pause state.
- Telegram displays unavailable USD marks as `N/A`. Percentage returns use
  realized net SOL divided by SOL cost. PNGs preserve the simulated label.
- Attempted submissions with incomplete verification return a typed uncertain
  outcome. In-process state blocks new buys and another sell of that token;
  other positions' exits continue. Invalid receipts cannot close a ledger row.
- Added offline unit regressions for native/USD arithmetic, conversion age,
  wrong mint/chain, missing/malformed/non-finite values, negative proceeds,
  emergency exits, legacy basis, retry suppression, and pgx JSONB round trips.
  A PostgreSQL server and Docker daemon are unavailable here, so applying the
  migrations against a running database has not been verified.

**Real-source approval is blocked intentionally by incomplete evidence**:
sellability/taxes, independent mentions and insider/cluster links are still
unavailable. There is no complete free-data trading strategy yet. The old
fallbacks must not be reintroduced to make this path buy tokens.

## Historical implementation inventory — November 22 snapshot

The following inventory describes the earlier snapshot. Where it conflicts
with the December 15 status above, the current status and linked roadmap
take precedence.

### Runtime and wiring
- `cmd/nerau/main.go` — config load, Redis connect, optional Postgres, source
  set selection, engine, executor, notifier, pipeline and Telegram. A local
  December 3 change routes the two top-level tasks through a cancellation/join
  runner. The December 14 CLI tests exercise that runner with controlled tasks
  and fake store constructors.
- `internal/config` — `godotenv.Load()` (missing `.env` is fine, real env wins),
  hard defaults, `Validate()` with startup refusals. Every bound used by the
  engine, execution, and risk layers lives here.
- `internal/pipeline` — listener goroutine, buffered event channel (4096),
  `ANALYSIS_WORKERS` consumers (default 16), position ledger, independent exit
  loop, persistence, notification.
- `internal/store` — Redis (KOL sorted sets, signature dedupe, signal cache,
  wallet set, ping) and Postgres (settings, trades, positions, realized PnL,
  ping). Schema applied on connect; verification, native price and nullable
  conversion observations are persisted. New accounting migrations are tested
  at the codec/validation level; a running-database migration test is pending.

### Module 1 — ingestion
- Solana `logsSubscribe` WebSocket listener with reconnect backoff.
- Dedupe per signature; distinct-wallet counting in a Redis sorted set with a
  sliding trigger window.
- Real-source `Listener` resolves qualifying transactions through
  `getTransaction` (jsonParsed) to identify the buying wallet and token.

### Module 2/3 — analysis, gates, score
- Four pillars in parallel: market (DexScreener), security (public RugCheck plus
  Solana RPC mint-account verification), holders (our supply-reconciled RPC
  account scan), virality (public boost observation; mentions unavailable).
- Each pillar retains partial evidence and a deterministic rejection reason.
- Live security analysis verifies mint and freeze authority from `getAccountInfo`
  (`jsonParsed`) against legacy SPL Token and Token-2022 mint accounts. Missing,
  malformed, unsupported, or unavailable chain data rejects analysis. The
  public RPC path needs no additional provider key.
- Deterministic hard gates run before scoring; a failed gate cannot be rescued
  by score.
- Weights: KOL 30, volume 20, bubbles 30, virality 20. Threshold default 85.
- Missing safety data fails closed, with nullable model fields and validation.

### Module 4 — execution (new)
- `internal/exec/solana.go` — `SolanaBuilder`:
  - Jupiter `/swap/v1/quote`, price-impact ceiling from
    `JUPITER_MAX_PRICE_IMPACT_PCT`; quote body forwarded verbatim to
    `/swap/v1/swap` so `routePlan` survives.
  - Jito tip comes from the public tip-floor oracle, bounded by
    `TRADE_JITO_TIP_SOL` and a hard 5,000,000-lamport cap; an oracle failure
    falls back to the configured tip. Injected as
    `prioritizationFeeLamports.jitoTipLamports`.
  - Rejects malformed quote/swap responses and performs structural checks, but
    current Jupiter V1 signing stops before producing a signature because
    deterministic transaction-intent validation is unavailable.
  - Buy minimum out from `otherAmountThreshold`; sell size from the on-chain
    associated token account balance, never the local ledger.
- `internal/exec/verify.go` — `RPCVerifier`:
  - `getTransaction` (JSON, confirmed, version 0), requires a landed
    transaction and non-nil meta, fee payer equal to the configured wallet,
    one required signature, no `meta.err`.
  - Sums the wallet's token balances for the mint pre/post; requires the delta
    to move in the order's direction and be non-zero.
  - SOL delta from fee-payer lamports; returns slot.
- `internal/exec/exec.go` contains builder, bundle, and verifier scaffolding.
  Because the current Jupiter V1 builder refuses before signing, the described
  send/verify sequence is not an accepted reachable live route. Historical
  offline test reports do not override that refusal or validate the current
  working tree.

### Risk and exits
- Buy-time caps: `MaxOpenPositions`, `MaxExposureSOL`, `MaxPositionSOL`,
  `MaxDailyLossSOL`, one open position per token. The risk check, buy, and
  position write run under one mutex, so concurrent workers cannot both pass
  the caps on the same stale snapshot.
- December 14 correction — a failed or conflicting position write requires
  reconciliation and blocks new buys. An automatic emergency sell is eligible
  only for a verified non-simulated buy with unusable basis before attempting
  the position write. Failed or uncertain cleanup preserves the hold.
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

`.env` is git-ignored. No credential values were displayed or sent to a model
during this upgrade. The application still loads its normal environment.
The data adapters require no provider keys. Legacy provider keys in `.env` are
ignored. Xingchi is opt-in, uses only its environment credential, and has no
paid-provider fallback. Its account billing/free quota is not assumed.

## Safety defaults

| Setting | Default | Meaning |
| --- | --- | --- |
| `USE_MOCK_SOURCES` | `true` | no vendor calls, no keys needed |
| `TRADE_ENABLED` | `false` | the mock executor may record simulated trades in memory |
| `TRADE_DRY_RUN` | `true` | even enabled, no signing or broadcast |
| `POSTGRES_ENABLED` | `false` | in-memory ledger, read-only settings |
| Price impact cap | `15%` | quote rejected above `JUPITER_MAX_PRICE_IMPACT_PCT` |

`Validate()` refuses to start on: live trading with mock sources, trading
enabled without key/wallet, out-of-range score/tax/slippage/impact/stop bounds,
non-positive sizes, position greater than exposure, or inverted limits.

## Not implemented / open gaps

Ordered by what blocks a hardened live run.

0. **Complete required free evidence.** Current real-source adapters cannot
   establish sellability/tax safety, social mention counts or wallet linkage.
   These remain `null`; candidates reject. Free/public access does not imply
   sufficient coverage. See `ROADMAP.md` for the evidence-first work order.
   The price-unit bug is fixed with explicit SOL/USD conversion and unit
   regressions. Historical rows retain unknown USD units and need verified
   reconstruction before their USD price exits are available. Exact fee,
   tip and rent attribution still needs its own breakdown; native cost and
   proceeds already include their net wallet effects.

1. **No live shakeout is currently eligible.** The current Jupiter V1 builder
   refuses assembled transactions before signing. No funded test or mainnet
   action is authorized by this progress file. Intent validation, project
   gates, and separate explicit approval must precede any future live-path
   consideration. In-flight durable recovery also remains open.
2. **Jupiter intent validation remains missing.** The current signer refusal
   is the safety boundary; basic payer/signer/HTTPS checks alone do not prove
   instruction intent. Any future route needs reviewed deterministic intent
   validation and all applicable trust, simulation, verification, and readiness
   evidence before it may sign.
3. **Advanced holder, dev, and rug fields.** Bundler/sniper/fresh-wallet share,
   creator-history dev score and rug ratio still lack integrated evidence.
   Existing owner concentration is not a substitute. Each needs model + mock
   + real mapping + gate/score + test before it counts as implemented.
4. **Token scanner / discovery.** KOL trigger is the only discovery path. No
   trending-pair, heat, or search adapter (`DiscoverySource`).
5. **Smart-money and wallet-quality scoring.** No `WalletSource`; KOLs are not
   scored, promoted, demoted, or reviewed. Build from free on-chain observations.
6. **Dev and narrative adapters.** No `DevSource` or `NarrativeSource`; the dev
   score formula and narrative modifier have no data path.
7. **Priority fee.** No dynamic priority-fee mechanism is wired. The Jito tip
   is the only priority mechanism. Helius credentials are no longer loaded.
8. **Public adapters unverified live.** Contracts were checked against official
   public docs and fixtures. RPC restrictions, provider coverage and the
   current Jupiter endpoint must be verified before any live deployment.
9. **Public RPC capacity.** The new authority check depends on the configured
   `SOLANA_RPC_URL` rate limits; use a suitable endpoint for production and
   monitor RPC failures. No paid provider is required by this code path.
10. **Single-instance state.** Cooldown and filled-sell suppression are
   in-process. The trigger window is in Redis. More than one bot on the same
   ledger needs a distributed lock; restart recovery needs durable fill state.
11. **One WebSocket for all wallets.** Large wallet sets want sharding or a
    Yellowstone gRPC stream.
12. **No live-run telemetry or alerting beyond Telegram.** No metrics endpoint,
    no dashboards, no alert dedupe.

## Chain boundary

Solana only in this repo. MetaMask Agent Wallet is EVM-only (`eip155`,
Hyperliquid, Polymarket) with no Solana signing path, so it must never receive
`TRADE_PRIVATE_KEY`, Solana mints, or Solana wallet addresses. Any EVM work gets
a separate executor, wallet, and USD risk ledger; it does not share this one.
