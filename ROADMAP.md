# nerau mechanism roadmap

Updated December 3, 2026. All ingestion/execution stays on Solana. No paid
data or automatic paid fallback is part of this plan. Missing safety evidence
rejects a token. The AI has no authority over safety or execution.

For the complete inventory of December 3 source/doc changes, evidence limits,
and exact next steps, see
[`docs/status-and-changes-20261203.md`](docs/status-and-changes-20261203.md).
Implementation details are recorded in the
[`application lifecycle slice`](docs/application-lifecycle-slice-20261203.md)
and [`advanced development slice`](docs/advanced-development-slice-20261203.md).
The G01–G14 table below remains the November 29 accepted gate baseline; no gate
or ledger row advanced in the December 3 work.

## Local follow-up — December 3, 2026

The user has explicitly requested continued bounded local development toward
test readiness. The older CLI handoff remains useful for its whole-tree review
and evidence contract, but its earlier paused-implementation status does not
cancel this later local request. Separate provider, DB, credential, signing,
trading, deployment, and missing-toolchain/dependency provisioning boundaries
remain in force.

- `cmd/nerau` has an application-level cancellation/join runner and focused
  deterministic tests in the current working tree. It is unformatted and
  uncompiled/unrun because Go and `gofmt` are unavailable in this environment.
- `internal/ai` now has a local change to reject duplicate/case-aliased
  recognized response keys and unknown advice JSON keys, while retaining
  unrelated provider metadata. Regression cases were added but **not run**. The README now accurately states that the
  current Jupiter V1 signer refuses assembled transactions before signing.
- `git diff --check` passed; this is not a Go syntax/build/test result.
- Ten Cavecrew work cards were prepared and ten exact `gpt-6.1-sol`/`max`
  dispatch attempts were made. All reported the requested target unavailable
  before repository review. No fallback was used; see
  `docs/cavecrew-dispatch-plan-20261203.md` and
  `docs/cavecrew-dispatch-receipt-20261203.md`.
- G01–G14 and all 205 ledger rows remain unchanged. This work neither closes a
  gate nor establishes “ready to test” or live readiness. A distinct exact
  toolchain/dependency provisioning and validation scope is needed before
  `gofmt`, `go build ./...`, and `go test ./...` can be evidenced; do not replay
  the exhausted G01 command set.
- `docs/test-readiness-bootstrap-plan-20261203.md` records an official
  checksum-bound Go 1.27.4 Windows/AMD64 temporary-toolchain proposal, the
  absent local module-cache finding, an offline validation sequence, and
  explicit stop conditions. It is a plan only: no compiler or dependency was
  downloaded and no Go command was run.
- `docs/detection-causality-review-20261203.md` traces the current Solana event
  through listener, model, Redis hot state and engine. It records the concrete
  signature-vs-wallet dedupe mismatch and missing clock/commitment/gap policy as
  WP02 contract decisions, without changing runtime behavior. Its pinned
  go-redis v9.22.0 transaction/retry notes were checked against the tagged
  upstream source; this is source inspection, not deployed Redis evidence.
- Follow-up parser review found an unknown-field acceptance defect in
  `internal/ai`; model-generated advice now uses exact-field parsing while
  unrelated provider response metadata remains accepted. Regression fixtures
  cover unknown advice fields and nested provider metadata. These Go tests and
  formatting remain **NOT RUN**; no G-gate or ledger row advanced.
- `internal/source` now rejects duplicate, escaped-equivalent, and
  case-aliased JSON object keys before typed provider decoding, including
  nested/array objects. Local malformed/valid fixtures were added but are
  **NOT RUN**. A static review also found and corrected the missing `strings`
  standard-library import used by the scanner; this correction is not compiled.
  This prevents ambiguous JSON mapping; it does not validate a provider's truth
  or completeness.
- Pinned gotgbot `v2.0.0-rc.36` source review found a Telegram
  `Updater.Stop`/`Idle` lost-wakeup race. `Bot.Run` now starts, waits for
  cancellation, and stops synchronously, fixing that race. Its dispatcher
  still exposes no completion handle for its consumer loop, and a narrow
  receive/WaitGroup-Add interleaving remains unproven; WP01 is not closed.
  Callback-only lifecycle tests were added but are **NOT RUN**; Telegram was
  not contacted. The toolchain/bootstrap plan now lists all nine modified Go
  files and focused selectors.

## Gate baseline and authoritative acceptance — November 29, unchanged at December 3

**Overall: not ready for live use or trading.** This roadmap records code and
bounded offline evidence, not a guarantee of correct operation, complete
on-chain coverage, profitability, or absence of defects. Trading remains
disarmed by default. Only Solana is in scope; no live transaction, signing,
funded trial, paid provider, database migration, or production restart is
authorized by this plan.

### Accepted evidence versus readiness

- G01's bounded five-phase offline packet is accepted by Buffey's result
  receipts, Napoleon engineering review, TroyHunt security review, and Kenny's
  join. Cycle 3's format-write, format-check, ordinary, race, and vet phases
  exited successfully. The ordinary and race receipts each match the exact
  selected 2,885 named RUN/PASS pairs plus one package PASS. This is scoped
  offline validation, not full-project production readiness.
- The bounded validation allowance is exhausted: 4 earlier commands plus the
  last 5-command cycle = 9; no fourth cycle, retry, or reuse of that grant.
  Do not replay its frozen command through another wrapper or claim a new
  authorization from the successful receipts.
- G06's pre-JSONB producer/dispatcher/principal inventory exists, but G06 is
  **OPEN**. TroyHunt's completed review records three required design
  constraints: preserve the controlled typed-only closure option rather than
  making original-raw capture a blanket veto; include the W7 `exitPosition`
  dispatcher; distinguish D2 JSON payload bytes from D3 encoded JSONB
  parameter bytes. The security plan includes these corrections. Actual
  target/database/schema, admitted actors, principal/ACL/ownership and dispatch
  evidence remain unprovided. Do not run DB or JSONB actions.
- The joined ledger preserves all 205 ordered rows and G02–G14 exactly as
  existing records; it does not promote unresolved gates. See the joined
  ledger at `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/fixed-provider-auth-integration-r2-20261128/acceptance-ledger-r2-g01-joined-20261129.json`
  (SHA-256 `28b1f43e54756e33431ac01c1a2a4991a2c30b72d5a90ed0f543ee0621c85b02`).
- The current supported final-goal boundary is **Solana spot**. Buffey's
  in-repository operations plan explicitly records Solana perps as unsupported
  at this checkpoint; margin, funding, liquidation and venue-reconciliation
  work would require a separate user-scoped plan. No EVM expansion is included.
- Napoleon's completed technical plan flagged documentation/package conflicts
  for reconciliation: the README signing implication has now been corrected on
  December 3 and states the current pre-sign refusal. Other recorded questions
  remain: a historical semantic plan proposes migration `0002` although
  `0002_buy_admission.sql` already exists; the Docker package may omit the
  distinct `cmd/nerau-paper` binary; and `NewPostgres` executes base schema DDL
  at startup. These were not runtime-validated or changed in this slice; resolve
  them in bounded owner-reviewed work.
- Specialist documents are comprehensive planning inputs, not operational
  evidence bundles. Some original receipts and the 205-row frozen ledger remain
  outside this checkout. The external CLI must receive any separately required,
  hash-verified evidence bundle; these plans must not be cited as substitutes
  for missing raw receipts, target attestations or runtime proof.
- The current checkout is already broadly modified/untracked. Preserve every
  pre-existing change and evidence artifact; never run `git clean`, `git reset`,
  destructive checkout, mass formatting, or overwrite unreviewed files.

### Gate-by-gate closure map

The complete row-level acceptance/effect ledger remains the authority for its
205 records. This concise map is an index and must not be used to rewrite,
reorder, collapse, or re-score those rows.

| Gate | Current status | Required next input / owner |
| --- | --- | --- |
| G01 | **Accepted — bounded offline only** | Preserve exact receipts and selected oracles; no repeat cycle. Buffey owns integration; Napoleon receipt engineering; Troy security; Kenny final join. |
| G02 | **Open — historical lineage dataset** | Kenny/data owner supplies exact bounded immutable export path/hash, cutoff, identity, completeness, fee/rent provenance; Troy interprets; Buffey only integrates in an exact scope. No DB lookup is authorized. |
| G03 | **Open — typed-record contract** | Kenny freezes `SimulationCoverageV2` empty-list and multiplicity rules, declared fields, source ownership and exact implementation slice. Buffey is the implementation owner; Napoleon/Troy review that slice. |
| G04 | **Open — trust closure and simulation** | Freeze source/runtime/ABI/policy/closure/simulation inputs and exact trusted boundary before any route is activated; no live signing. |
| G05 | **Open — finalized accounting components** | Kenny freezes component/reserve/fee/rent semantics and allowed evidence slice; preserve prior F1-A acceptance; Buffey implements only after scope; Troy reviews. |
| G06 | **Open — pre-JSONB writer provenance** | Apply Troy's three documentary corrections, then obtain actual target identity, producer/dispatcher/principal/ACL boundary and claim-specific provenance. Typed-only and raw/import options must remain explicit alternatives until the owner chooses. Buffey maps; Kenny/authorized target owner supplies facts; Troy accepts. |
| G07 | **Open — isolated DB restart/restore** | Requires exact isolated DB/role/schema/session/fault/cleanup plan plus separately scoped fresh-process/server restart and restore authorization. No current DB mutation/test grant. |
| G08 | **Open — positive persisted application path** | Prove listener → deterministic gates → admission → journal/ledger, cancellation and persisted recovery beyond refusal-only mocks under an exact approved scope. |
| G09 | **Open — causal replay/paper evidence** | Freeze event/arrival/gap/data/cost/retention/holdout semantics and a distinct bounded paper evidence slice; no trading design or live trade. |
| G10 | **Open — load/observability scope** | Kenny/workload owner defines the exact workload and acceptance bars before any new probe/benchmark. |
| G11 | **Open — actual provider observation** | Requires lawful free/quota/no-spend eligibility, secure credential provisioning by the owner, and a new exact binary/input/WSOL/attempt scope. Prior 403/R2 scope is consumed; no credential or provider call now. |
| G12 | **Open — platform/physical applicability** | Kenny/original scope owner identifies applicable platforms and explicitly handles foreign-UID, Darwin and power-loss limits; no silent skip promotion. |
| G13 | **Existing automation retained, not a readiness pass** | Keep existing observer/local scripts; any exact workflow graph/revision acceptance is separately scoped. Do not add a duplicate loop. |
| G14 | **Open — final joined receipts** | Buffey supplies source/binary/input/operator evidence and every applicable original oracle; Napoleon accepts engineering, Troy security, Kenny joins. No partial test result upgrades readiness. |

### Ordered remaining work

1. **Freeze contracts before code:** G03 (`SimulationCoverageV2` semantics and exact source slice), G05 accounting components, G06 typed-only versus raw/import boundary, and G02 history cutoffs/lineage. Preserve explicit `UNKNOWN` wherever owners cannot supply evidence; never replace it with zero or absence-as-pass.
2. **Close trust and evidence semantics:** G04 binds trusted source/program/ABI/policy and point-in-time simulation; G06 gets real actor/ACL/dispatch evidence; G02/G05 bind historical byte, unit, fee/rent and timing lineage. Do not infer original bytes from a typed value or a post-JSONB row.
3. **Complete durable mechanisms:** implement and test the agreed typed records and path; integrate journal/admission, durable fencing, accounting, outcome reconciliation, cancellation and restart-safe holds. G07 isolated migration/restart/restore proof precedes claiming DB durability; G08 positive persisted application proof precedes claiming the real path works.
4. **Establish observation and paper evidence:** complete a bounded Solana observation index with cursors, provenance, coverage/gap accounting and replay; G09 freezes causal replay/paper semantics; G10 freezes measurable load/health/latency/alert requirements. Keep public-market discovery as a hint, never a safety gate by itself.
5. **Prove provider and platform boundaries:** G11 lawful provider eligibility plus secure setup only after exact owner scope; G12 resolves actual deployment/platform constraints. Missing or unavailable data continues to fail closed.
6. **Release gate:** complete the reviewed source/test/mechanism matrix, applicable build/format/vet/unit/race/isolated-DB/persistence/recovery evidence, operator/backup/restore/alert procedures and G14 independent receipts. Then start a separate read-only operational period and paper-only stage. Funded/live trading is a further explicit user approval after all applicable gates; documentation or test success never arms trading.

Each implementation unit must specify paths, owner, dependencies, bounded diff, positive and negative/fault cases, exact acceptance command and raw result evidence, and rollback/stop conditions. Never claim a test was run unless its actual command and receipt are captured. Do not bypass the exhausted cycle-3 command boundary by renaming a command, changing wrappers, reusing scratch/cache, or splitting equivalent execution across a second CLI.

### Required documentation and handoff set

These are the in-repository deliverables and source of truth; chat attachments
or agent-private copies do not substitute. The November 29 record states that
Kenny checked the final repository bytes and hashes for the three specialist
plans. On December 3, line-ending-normalized content in this checkout matched
the three indexed hashes; the plans were not edited. The user subsequently
requested bounded local work, which is recorded above and in
[`docs/status-and-changes-20261203.md`](docs/status-and-changes-20261203.md).
The external CLI handoff remains staged; no returned CLI diff/evidence or
four-owner whole-project review is recorded here. This local request does not
authorize provider, database, credential, signing, trading, or deployment
actions.

| Repository document | Owner / state | Current evidence |
| --- | --- | --- |
| `docs/technical-completion-plan-20261129.md` | Napoleon — completed historical plan | Indexed SHA-256 `fade73f88617d4fa004bb4cded885ab7bd514ba46d9cef3c2d7d23608dd2e025`; 801 lines in the November 29 record; verification there reports 18 documentation checks, no source changes, and no project validation. |
| `docs/security-completion-plan-20261129.md` | TroyHunt — completed historical plan | Indexed SHA-256 `b6ebc35c6279e5944adf0a19a8ef88b1627500813e9fad9845d74130c75e58d7`; this is a security plan, not a new runtime audit verdict. |
| `docs/final-goal-and-operations-20261129.md` | Buffey — completed historical plan | Indexed SHA-256 `6a48c4b6ec87c67374b5cc10724f06793a852100a8c3949000f37149b04a12c1`; 393 lines in the November 29 record; documents Solana scope and readiness/open-gate limits. |
| `docs/cli-agent-roadmap-handoff-20261129.md` | Kenny — staged handoff | Lists the specialist plans/hashes; it grants no runtime or external-action authority. No CLI return is recorded as of December 3. |
| `ROADMAP.md`, `AGENTS.md`, `README.md`, `PROGRESS.md` | Project-level status, guardrails, and reader entry points | Current December 3 status is indexed from `ROADMAP.md` and `docs/status-and-changes-20261203.md`; historical claims are labeled as such. |

The specialist plans and CLI handoff are preserved as historical, hash-indexed
planning documents; the CLI handoff remains available for the user's separate
process. It does not authorize runtime actions. After a CLI return is supplied,
Kenny, Buffey, Napoleon and TroyHunt must review the changed project and plan
the next steps before any readiness promotion.

When the external CLI agent finishes, it must return an immutable-enough diff/file manifest, command receipts and explicitly unresolved rows. **Only then** Kenny, Buffey, Napoleon and TroyHunt perform the requested whole-project deep review and plan the next bounded implementation steps. Do not start that final review before the CLI handback arrives.

## Delivered foundation

- Nullable safety observations, validated units and finite numbers.
- Exact-mint keyless market selection and our own volume observation history.
- Public RPC mint verification and full supply-reconciled holder aggregation.
- Bounded/paced data HTTP, no redirects, rate-limit cooldowns, no blind retries.
- Read-only inspection with explicit missing evidence and deterministic gates.
- Opt-in Xingchi numeric explanations with strict output validation and no tools.
- Regression coverage for missing/malformed data, AI isolation and sell/ledger
  failure. Defaults remain mock sources with trading disabled.
- Separate native and USD fill accounting with timestamped, keyless SOL/USD
  observations. Signed net sell proceeds retain fee losses. Legacy USD bases
  alert instead of triggering comparisons with ambiguous units.
- Max-hold exits continue without prices and with new buys paused. Unknown
  submission outcomes suppress retries in-process; other exits keep running.
- PostgreSQL native-price/nullable-conversion schema additions and offline
  JSONB codec checks. A running-database migration test is still needed.

## 1. Collect the missing evidence (open; see G02/G06/G11 below)

This remains a major open workstream; the immediate contract and provenance
inputs are G03 and G06. A public provider is useful only if it can establish
the actual required fact. Neither an empty risk list nor no observed wallet
links proves safety. Never substitute zero for unavailable.

- Sellability: inspect token-program extensions and frozen account states;
  validate exit routing and pre-sign simulation/balance effects. Define
  precisely what evidence establishes each honeypot/tax field. Simulation is
  evidence at a point in time, not a guarantee of future liquidity.
  Official transfer-fee, transfer-hook and simulation references were checked
  on November 22 and recorded in `docs/resources.md`. Inspect effective fee
  epochs, fee/update authorities and unknown hooks before interpreting any
  simulated route. A transfer-fee configuration alone is not measured swap tax.
- Wallet links: persist confirmed transfer/funding observations with mint,
  slot, signature, owner and amount. Derive clusters only from defined,
  reproducible relationships. State collection coverage and lookback limits.
- Social mentions: verify a public feed that is actually accessible, then
  deduplicate exact-mint observations with timestamps and independent authors.
  Do not relabel a boost, transaction count or an unauthenticated search error
  as an independent mention. A public search trial returned 403 in this
  environment; it was not added as a purported working replacement.
- Age: resolve actual mint creation history; current market age is pool age.
- Scans: handle provider scan restrictions with persisted indexing and bounded
  catch-up. Largest-account samples cannot prove complete owner concentration.

Each addition must include model, mock, adapter, consumer and deterministic
tests for absent/malformed/partial data. Retain current thresholds.

## 2. Own a persistent observation index

Build a bounded Solana transaction collector alongside the existing KOL
listener. Store confirmed observations, cursors and provenance in Postgres;
deduplicate by signature/instruction/account rather than metadata or names.
Reconcile after disconnects and report gaps. Use provider budgets and caching;
never claim complete history after a partial backfill.

Consumers: holder changes, funding clusters, early-slot buyers, bundler/sniper
shares, creator outcomes and independent wallet confluence. Resolve at least
10 outcomes before promoting a wallet or creator on performance. Implement
the playbook's dev score only after its inputs exist.

## 3. Broaden discovery

Use verified public new-pair/profile/heat endpoints to queue candidates. These
are discovery hints, not safety or demand evidence. Every candidate still
needs KOL confluence and the same hard gates. Persist rejection reasons and
measure coverage before optimizing score or throughput.

## 4. Validate and surface Xingchi advice

The Responses adapter is implemented and fixture-tested; no live model call
has been made. Verify compatibility using the existing free Xingchi account,
never another provider or a paid fallback. Keep credentials in environment
variables and keep the feature disabled until quota/access are verified.
Show explanations as clearly labelled advisory text with evidence provenance;
they cannot change gates, score weights, sizing, stops or exits. Keep the exit
monitor independent of AI latency and availability.

## 5. Harden execution and recovery

- Local checkpoint, not release acceptance: `internal/model/order.go` and the
  explicit store/migration draft implement an order-state contract, ownership,
  reservations, a durable submission-fence design and atomic outcome-accounting
  code. They have no production executor or pipeline consumers. The approved
  isolated PostgreSQL rehearsal now passes migration, constraints, ownership,
  concurrency, rollback, lost-commit-response and process/server-crash tests.
  This is scoped synthetic database proof, not runtime or release acceptance.
- The local `RecoveryInventory` readback now enumerates scoped attempts,
  reservations and sticky holds with bounded keyset pages and exact raw units.
  It rejects missing wallet admission/review holds across the whole scope.
  Writers must remain paused and admission must revalidate; enumeration alone
  clears nothing and is not connected to startup recovery.
- PnL queries now tolerate the legacy schema without auto-migrating, preserve
  integer-lamport journal aggregation and reject missing canonical values on
  journal-linked rows. Empty/populated legacy, migrated, mixed and fee-only
  database acceptance now passes, including populated-before-migration fixtures
  and exact one-lamport net/realized PnL above floating-point precision.
- New private `internal/exec/journal_stage.go` scaffolds staged dependencies
  without production callers. Semantic-route validation and live signing remain
  unavailable. The signature and minimum-slot defects found in review are fixed:
  Ed25519 verification rejects wrong-key/tampered signatures, and a newly observed
  outcome cannot predate its approved simulation. Independent re-review and three
  focused race-enabled test repetitions pass. This is offline orchestration proof,
  not an accepted semantic adapter, authenticated outcome reader or live path.
- A verified-buy trade-write failure now latches a process-local admission hold
  while retaining holding/exit visibility. It is not restart-safe recovery.
  The full dependency and acceptance inventory is in
  `docs/journal-integration-20261127.md`; no partial result closes those gates.
- Reconstruct legacy USD cost bases only from verified historical evidence.
  Add a separate breakdown of fees/tips/account rent beyond wallet-net cost
  and proceeds. Simulations currently exclude those costs.
- Semantic-route design is now complete for its reviewed document scope in
  `docs/semantic-route-contract-20261127.md`: 22 retained source bodies,
  21 pinned registry entries and 78 planned adversarial cases. The complete
  matrix remains unaccepted; foundation tests cover encoding/identity subcases
  only. Endpoint access, deployed route/ABI
  identity, durable approval and trusted adapters remain unverified.
- The released two-file v2 canonical-codec/`CoreIdentityV2` foundation is now
  independently reviewed and accepted for offline syntax/identity only.
  Fresh focused/race, full offline/race, vet, build and formatting checks pass;
  each full run records 21 database/helper skips. All 80 preexisting source
  files remain unchanged. Other typed v2 records, trusted references and
  administrative acceptance remain unimplemented; a content hash grants no
  runtime permission.
- The released `semantic_trust.go` and `_test.go` root descriptor passed
  Buffey's hash checks, two fresh independent reviews and full offline checks.
  It is accepted for syntax only; all 82 older source files are unchanged and
  each full run retained 21 database/helper skips. A delegated generic external
  discovery request is disclosed in the bounded trace audit. This acceptance
  grants no provider activation, permission policy or reference resolution.
  The descriptor's offline value choices are documented in
  `docs/semantic-trust-root-profile-20261127.md`.
- `ExecutionTimeFactsV2` is independently accepted for offline value validation,
  canonical encoding and parsing under the reviewed time profile and six
  preimplementation golden fixtures. Source authentication, evidence resolution
  and append-only time attachment remain separate work. The whole-agent
  readiness audit and test plan are in `docs/readiness-audit-20261127.md`;
  component acceptance does not establish end-to-end or funded readiness.
- Validate instructions, programs, destinations, spending and fees before
  signing. Add pre-sign simulation and adversarial transaction fixtures.
  Current local checkpoint: every Jupiter V1 assembled transaction is refused
  before signing, including buy and sell routes. Basic malformed-message,
  payer, signer, zero-blockhash and unresolved-lookup checks are tested; no
  accepted route or instruction-level intent verifier exists yet. This safety
  boundary is not deployed and does not establish funded-mode readiness.
- Persist order intent, submitted signature and verified fill before ledger
  transitions. Recover ambiguous bundles without blind resubmission.
- Persist and reconcile the new uncertain-outcome guard across crashes. It
  currently blocks new buys and repeated sells for an unresolved token only
  within the running process; restarting must not be used to clear it.
- Persist filled-sell suppression across crashes and reconcile PnL/quantities.
- Enforce one process per ledger with a reviewed ownership/fencing contract.
  The current PostgreSQL draft uses a pinned-session advisory lock and owner
  generation checks; connection loss, stale owners and uncertain commits now
  have synthetic database coverage. Runtime ownership cancellation and startup
  recovery still need integration. The earlier renewable Redis lease is an
  alternative proposal, not a second proven ownership mechanism; retain the
  local cooldown until the authoritative journal contract is integrated.
- Require durable accounting and handle failures without fabricated prices,
  signatures or PnL. Keep exposure, daily-loss and duplicate guards active.

## 6. Operate and validate

Add health/coverage/latency metrics, alert deduplication, controlled database
migrations/backups and an offline replay corpus. Validate Docker and Compose,
then run a sustained read-only observation period. Add CI for formatting,
build, tests, vet and the relevant race checks.

A funded/live trial is a separate explicit operational step after these
blockers close. The upgrade never enables trading or signs a transaction.
Transaction fees/tips and swaps still cost SOL even when data access is free.
