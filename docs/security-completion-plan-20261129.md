# Nerau security completion plan for the next CLI agent

**Date:** November 29, 2026, Asia/Jakarta. **Stage:** checked documentation handoff; implementation and validation are paused. **Owner:** TroyHunt security; Kenny coordinates; Buffey owns implementation/integration; Napoleon owns engineering acceptance. This document is a source-grounded completion plan, not a new whole-project audit verdict, permission to execute, or a claim of security or profitability.

## 1. Read this boundary before doing work

The original user requested project documentation for another CLI agent and paused implementation/validation. Reading this plan or being asked to finish Nerau does **not** authorize running the bot, tests, builds, formatters, controllers, dependency downloads, database migrations, provider requests, credential lookups, signing, trading, deployment, cleanup, or changing permissions. Obtain the exact next implementation/validation scope through Kenny first. Do not repeat already accepted suites to manufacture progress.

The latest accepted F2-B/C cycle is **bounded offline evidence only**. Its three cycle slots and **nine cumulative native commands are consumed; zero remain**. Preserve earlier failures, timeout, partial receipts, old scratch and final evidence. Do not reset a budget, invent a fourth cycle, rerun the old controller or enlarge a timeout. A future validation package must have a new explicit authorization, isolated inputs and finite commands. No live/provider/account/key or DB authority is inherited.

Keep these invariants while planning any change:

- Solana is the execution target. Other chain research/backlog is not authority to enable another chain or key path.
- Deterministic mandatory evidence and hard risk gates precede scores. A score, LLM answer, descriptor digest, bundle ID or green test cannot authorize a trade.
- Missing/unavailable, explicit false, measured zero, observed absence and unknown completeness are different states. Refuse required missing/contradictory evidence; never replace it with optimistic defaults or historical guesses.
- All current Jupiter V1 assembled transactions remain refused by `SolanaBuilder.sign`. Do not delete that refusal until its separately accepted deterministic semantic replacement and live gates exist.
- Preserve ambiguous external effects across restarts. No fresh signing or submission opportunity comes from replay, an error, a timeout, readback, an existing fence or a lost acknowledgment.
- Pause of new buys must not disable independent exits, risk alerts or recovery. Persisted pause/admission order is distinct from draining in-flight work.
- Never import secrets into prompts, fixtures, logs, shared evidence or this document. Do not read `.env`, actual DSNs, wallet keys, tokens or account state during this documentation work.
- Never lower safety gates, widen risk/resource limits, edit expected fixtures, silently normalize invalid history or weaken a sandbox to obtain a pass.

### Companion documents and precedence

Read current `AGENTS.md`, `.agents/skills/nerau/SKILL.md`, Kenny's integrated handoff/ROADMAP, Buffey's goal/runbook and Napoleon's technical handoff. This document owns security requirements; it does not take ownership of those files. Preserve the normative [semantic route contract](semantic-route-contract-20261127.md), [admission contract](admission-integration-contract-20261128.md), [journal integration record](journal-integration-20261127.md), [readiness audit](readiness-audit-20261127.md), [wallet-study protocol](wallet-study-protocol-20261127.md) and [V1 study profile](wallet-study-v1-profile-20261127.md).

Historical README/PROGRESS prose and ledger statuses are not current runtime acceptance. In particular, `PROGRESS.md` is dated November 22; descriptions of signing-as-returned or live plumbing do not override today's V1 refusal. `README.md`'s status section and source establish that refusal. Kenny should reconcile stale prose under the documentation workstream; this security plan does not edit it.

## 2. Evidence vocabulary and preserved checkpoint

Use these labels on **each claim**, not just the report as a whole:

| Evidence class | What it can establish | What it cannot establish |
| --- | --- | --- |
| Static source / test definition | A reachable control, caller, proposed invariant or defined oracle at exact bytes | That a test ran, a deployment uses those bytes, or an external dependency behaves accordingly |
| Offline synthetic / mock | The checked fixture and actual bounded effects under the recorded adapters | Provider truth, real DB semantics, production transport, economic attainability or universal socket absence |
| Isolated synthetic DB | Actual transactions/sessions/faults on the specifically authorized server/schema/role | Production ACLs/history, another server, process/server restart, restore or hardware durability unless separately exercised |
| Fresh process / server restart / restore | The particular recorded recovery boundary | Other boundaries: reopening a Go object is not process death; process death is not server restart; restart is not restore or power loss |
| Actual provider read | Point-in-time response and its accepted provenance/retention profile | Semantic truth, complete market coverage, account eligibility beyond supplied evidence, trade permission or fill |
| Actual authorized chain effect | Exact bound signed message, submission and independently accepted outcome | Future profitability or general route safety; acknowledgment alone is not execution/fill |

No new runtime, DB, network or provider evidence was collected for this document. Source reads and local file hashing are not new target tests. Existing test definitions below are future oracle locators, not instructions to run them now.

### Immutable reference register

Artifact paths outside this repository must be supplied to a CLI agent that lacks this workspace. Copy only an authorized, hash-bound evidence bundle; do not fetch secrets or assume a missing attachment is a pass. Let `B` mean `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts` and `T` mean `/home/kiki/OpenBot/Agents/agent-47f4a69e-3264-4d0e-92b2-95062ef947b9/artifacts`.

| Reference | Exact SHA-256 / limit to preserve |
| --- | --- |
| `B/fixed-provider-auth-integration-r2-20261128/acceptance-ledger-r2.json` | `5cdebcd6a43f4b29d102d9beabc2f35b36f88bc65049b27fb42e86deb2a2017a`; historical 205 rows, not a fresh verdict |
| Same directory, `acceptance-ledger-r2-g01-joined-20261129.json` | `28b1f43e54756e33431ac01c1a2a4991a2c30b72d5a90ed0f543ee0621c85b02`; append-only joined G01 scope, G02–G14 not closed |
| `T/f2a-final-policy-contract-20261129/contract.md` | `b41793a81e4ed25816ec2f0b7f925c840cbc0813f94c56a490b4194710097256`; **sections 1–7 adopted** as `F2A_ORDER_JSON_READ_V1`; original recommendation wording is historical |
| `B/f2bc-final-conditional-approval-20261129/future-run/cycle-3/result.md` | `89d631e3ba022f9be6edb0917e58338124ade41a6f03643b6a7647d0582ee7a4` |
| Same cycle, `final-status.json` / `evidence-index.json` | `5351cae4482537dc576ef2026d469fe3572687907f77ad6d01e1d7db76f74140` / `f8d3ea43d9a28c5bd2b695b2f685023e7be219d9a1e0a5349827c36940fbec7a` |
| Same cycle, `candidate-frozen.json` / `candidate.patch` / `candidate-five-sha256.json` | `c8030ca5a80ae4c016326c630c780af3cc775e1e3bb3fc93719608b4c197e34b` / `a420876e2ed479f29507a3fb15f84144d64538536af631ef29921350a83aa945` / `875b7626328da75cae773a13a9e4d50ac30ef117d0cd4dfccf112bd9715bcb35` |
| `T/f2bc-cycle3-actual-security-acceptance-20261129/security-disposition.md` | `c4d697dd74cf00d47d08ef249262d8b1cd4afcca3f9fc12b26e034f131aed6ca`; accepted only bounded offline security/result scope |
| `B/g06-pre-jsonb-writer-inventory-20261129/inventory.md` / `inventory.json` / `source-bindings.json` | `7044fa88f683e1ca3f80370e84775d040aa9d30a6ab59ca6e22ac14d6173ed04` / `1434714d838637cef1878cabea9dc36b60898095c34e678d0fe32a786da3cb66` / `b014c561ca5377835ef283cfb532a04fdba762634b7ae3c661464b2310cc67dd` |
| `T/g06-inventory-security-review-20261129/review.md` | **`62ac02d5c6a5e1bea9f295bb20ea36d723e775637831ea95ece58080c9c0e9d2`**; preserve unchanged; three corrections in section 7 below remain outstanding |
| `B/f2bc-stopped-continuation-20261129/continuation.md` | `199ba63fefff247ce469873ea4690fb972b8ba92bef57dc93d16647a9b2b2afb`; dependency map, earlier G01 paused status superseded by joined cycle 3 |

Cycle 3's ordinary and race receipts each report and received engineering acceptance for exactly 2,885 named RUN/PASS events plus package pass; all five offline phases passed. Counts are event accounting, not independent reliability trials. Five direct children joined normally. Timeout/group-kill/cleanup-wait/unjoined fault paths were **not exercised**; the accepted optimization-mode guard is not independent interpreter attestation, OS escape testing or network-absence proof. The approved 600-second race parent and 5-second cleanup wait were bounded ceilings, not guarantees of completion or total wall-clock duration. They do not create a reusable execution grant.

Other accepted narrow work stays accepted: F1-A new-nonzero-rent containment; Helius six-file NORMALIZED_ONLY offline collector/journal/CLI layers; refusal-only socketless harness; supporting canonical/value record slices; earlier isolated storage rehearsal under its exact receipts. None independently closes historical basis, actual provider validity, whole-application positive persistence, production recovery or a positive executable route.

## 3. System assets, attackers and trust boundaries

Protect: the wallet/signing capability; token and native balances; fee/rent principal; exact transaction intent; tenant/admin authority; settings and pause state; reservations and position generations; journal/fence/recovery history; provider/API secrets; causal observations/evaluation corpus; audit evidence; and availability of exits/recovery.

| Actor / entry surface | Attacker influence or failure | Enforced boundary / required completion |
| --- | --- | --- |
| Token issuer, pool/market/metadata publisher, observed wallet | Names, descriptions, symbols, links, quantities, pool choice, supply, social/holder claims, fake co-movement | Treat as data; exact identity/unit/presence checks; semantic attribution cannot be inferred from correlated balances |
| RPC, aggregator, security/market/social source, bundle relay, network intermediary | Missing/stale/inconsistent/partial data, false slot/finality/coverage, redirects, throttling, echoing secrets, acknowledgment ambiguity | Accepted origin and request policy, explicit coverage, independently bound message/outcome, safe errors, no fallback that broadens trust |
| LLM / its upstream / attempted attacker text in a prompt | Instruction injection, invented facts, malformed/action output, provider outage | Explanation only after deterministic approval; bounded parse; no score/settings/tools/key/DB/size/approval authority; metadata is excluded from the actual candidate projection |
| Telegram sender/callback replay or compromised operator | Wrong tenant/chat, forged/stale callback, out-of-range settings, toggles with unknown commit | Authenticate at every handler; atomically apply allowlisted bounded settings; retain revision/epoch and uncertain-write semantics |
| Concurrent/stale process, old owner, worker cancellation, retry | Duplicate sign/send/account, stale admission, split-brain ownership, stale exit quantity | Durable owner generation, reservations, fresh claim/fence, final-boundary revalidation and joined cancellation |
| Import/maintenance SQL writer or privileged DB actor | Bypass typed parser, mutate JSONB/history, spoof business marker, disable triggers | Actual producer/principal/ACL/DDL boundary; do not equate application marker/advisory lock with privilege isolation |
| Disk/server/host outage, backup restore | Lost ack, torn append, stale snapshot, resurrected position/fence, rollback skew | Exact durability boundary evidence, sticky uncertainty, coherent recovery/restore before new activity |
| Dependency/build/operator environment compromise | Malicious module/image/toolchain, substituted binary/profile/config, leaked environment, mutable deployment | Reviewed provenance, isolated authorized builds, exact release hashes/config/permissions, secure provisioning and rollback plan |

```mermaid
flowchart LR
  U[Untrusted chain and provider data] --> S[Source adapters and presence/unit checks]
  S --> E[Deterministic engine gates]
  E --> L[Optional explanation after deterministic approval]
  L --> Q[Explanation/report only: no approval or effect authority]
  O[Authenticated operator/settings] --> A[Durable admission: revision and owner]
  E --> A
  A --> V[Accepted semantic graph and exact-message simulation]
  V --> C[Fresh preparation claim and bounded signer]
  C --> F[Committed fresh fence before one send opportunity]
  F --> X[External chain effect]
  X --> R[Independent finalized outcome/components]
  R --> J[Atomic journal/reservation/trade/position accounting]
  J --> H[Recovery and review holds]
  H --> A
```

This is the **required target boundary**, not a diagram claiming today's pipeline is wired this way. Current `cmd/nerau/main.go:54–107,132–145` constructs legacy services and key-bearing builder before complete durable order recovery; `Pipeline.New` selects legacy or memory ledgers; private admission/journal stages are unwired. The active path and the dormant target path must not be confused.

## 4. Reachability map: what the next agent must inspect

Line numbers identify the November 29 source snapshot; resolve by symbol after any authorized change. The adjacent owned source manifest records exact file hashes. No Git-clean, commit-equivalence or deployed-binary claim is made.

| Surface | Current source anchors | Security significance |
| --- | --- | --- |
| Service and CLI dispatch | `cmd/nerau/main.go:30–41,46–145`; `cmd/nerau/inspect.go`; `cmd/nerau/research.go`; `cmd/nerau/wallet_study.go:56–117` | File-only study dispatch is separate from service configuration; service startup contacts Redis/optional PG, initializes sources/AI/Telegram and may construct keys |
| Config/defaults | `internal/config/config.go:144–202,270–378` | Mocks true, trades disabled, dry-run true by default; URL/risk validation exists but is not provider activation/secure provisioning |
| Detection and network | `internal/source/listener.go`; `http.go:27–35,51–179`; `rpc.go`; `security.go`; `market.go`; `holders.go`; `virality.go` | Arrival/event identity, gaps, request pacing, missing data, authority cross-check, completeness, secret/error handling |
| Decision/LLM | `internal/engine/engine.go`; `diagnostics.go`; `internal/ai/advisor.go`; `xingchi.go` | Deterministic vetoes, hard score bounds, model input/output isolation, denial of fabricated evidence |
| Active application | `internal/pipeline/pipeline.go:105–172,237–455`; `admission.go`; `positions.go:257–371`; `reconcile.go:30–77` | Final queued admission, shutdown/exit cancellation, legacy non-atomic accounting and process-local uncertainty |
| Durable target | `internal/store/orders.go:116–223,228–343,434–466,671–772,921–1112`; `admission.go:125–140,211,287`; migrations | Owner/claim/fence/read/recovery/atomic accounting exist as components; production cutover is separate |
| Private execution bridges | `internal/exec/admission_stage.go:19–106`; `journal_stage.go:70–74,130–147,184–395` | Default unavailable validator and unwired stage do not provide a positive executable adapter |
| Signing/outcome | `internal/exec/solana.go:44–79,237–285`; `exec.go:126–239`; `verify.go:35–169`; `receipt_components.go` | V1 refuses; generic injected executor is not complete route semantics; legacy verifier uses confirmed commitment |
| Admin/operator | `internal/telegram/bot.go:460–609,683–735`; `research.go`; `internal/store/settings.go:62–105` | Chat authorization, settings DB writes, tenant isolation, callback and uncertain toggle behavior |
| Separate local evidence product | `cmd/nerau-paper/main_linux.go:30–199,202–259`; `internal/paperjournal/journal_linux.go` | Capture-only key preflight, strict local input, locks/Sync/replay; not the service's application ledger |
| Offline study/reporting | `internal/walletstudy/study.go:626–676`; `internal/render/pnl.go`; study docs | File provenance, causal time/quantity/cost/holdout assumptions; rendering/report labels must preserve unknowns |
| Deployment/dependency | `go.mod`, `go.sum`, `Dockerfile:1–23`, `docker-compose.yml:1–45` | Build dependencies, mutable images, env/DB principals, volumes/restart/backup are separate release inputs |

## 5. Input, metadata, source and advisory-model completion

### 5.1 Metadata and LLM isolation

**Invariant:** no token metadata, external text or LLM result can introduce a new instruction, elevate a setting, create evidence, bypass a veto, size/sign/send an order or select a credential/destination.

Buffey should preserve the current separation in `engine`, `ai` and CLI/Telegram presentation. The actual `ai.Candidate` (`advisor.go:17–39`) copies validated numeric/boolean maps plus exact mint, chain and deterministic score **after approval**, excluding metadata, free-form provider reasons, settings and wallet material. `engine.go:212–227` retains the deterministic verdict on AI failure. `xingchi.go:63–143` requests no tools, sets `store=false`, bounds output and accepts only summary/risk-notes explanation; it supplies no score-adjustment interface. Preserve that narrower current behavior rather than adding a new adjustment or metadata channel under “advisory” wording. `store=false` is a request option, not proof of provider retention.

Freeze that projection and its actual output consumers: no credentials, hidden environment, full private histories, arbitrary URLs or executable instruction/tool channel. Label metadata as untrusted even when retrieved from a trusted API, keep it excluded from the current model projection, and review any future proposed inclusion as a separate scope change. A system prompt is not the authority boundary; inspect actual consumers rather than relying on the model's promise. Keep absence and required pillar failures authoritative; no LLM fallback may invent social, holder, authority or quote values.

**Future evidence:** a valid explanation cannot change the score/verdict; hostile names/descriptions such as fake system/tool instructions, URLs, Unicode/control text and forged provider messages stay outside the candidate projection and never affect settings/effects. Cover disabled model, timeout, wrong shape, duplicate/ambiguous/nested response fields, multiple JSON values, oversized output, action/score fields, invented PASS and deterministic rejection. Assert actual no-executor/no-signer/no-setting-write effects, copied-map isolation and failure preserving the verdict, not just safe-looking prose. Independently inspect Telegram Markdown/HTML/URL escaping, report/image content and terminal/log controls for the chosen presentation mode. Do not send test metadata to a real model service under an offline grant.

### 5.2 Units, identity, availability and coverage

Exact raw token units/decimals, lamports, SOL and USD have different domains. Keep canonical integer arithmetic for balances/accounting and checked overflow; public float projections cannot authorize exact debits. Share/tax/concentration percentages use 0–100 (`model/validation.go:45–72`); source adapters normalize only declared fraction units. A value of 1 cannot be guessed to mean 1% or 100%. **Rule/source discrepancy to reconcile through Kenny:** the project's broad “every `*Pct` field is 0–100” wording also covers the name `PriceChange5mPct`, but current `source/market.go:208–209` admits finite signed relative change at least -100 with no 100 upper cap, and `MarketMetrics.VolumeSurgePct` is relative growth (`model.go:55–62`). Preserve each metric's declared/source domain while the owner resolves that wording; do not silently clamp, reinterpret units, alter source or adopt a policy exception under this plan. USD quote presence/time must remain attached; no fabricated 1 USD/SOL rate or silent zero basis.

`balance.go:45–113` separates NotFound from malformed fields and cross-checks raw/decimal/display arithmetic. `verify.go:137–169` checks owner/amount/decimals/duplicate aggregation. These local checks do not prove a provider's truth or semantic swap attribution. Cross-check chain/network/genesis/mint/wallet/program owner, context/floor and exact quantities at the **consumer** that needs them. Foreign-network or wrong-owner facts must not become valid merely by acquiring a syntactically correct digest.

Specify completeness at every endpoint: returned subset, pagination exhausted, requested ordered accounts, absent vs null account, owner-filtered holder universe, rejected pairs, source outages and stale observations. A top holder subset is not complete top-ten concentration unless supply/coverage are established. A DEX pair address is not a pool/program/route trust root. A failed response cannot prove authority revoked; explicit on-chain `None` differs from unavailable.

Current source limits remain visible: `market.go:84–248` binds a Solana base mint, sanitizes display metadata and caches selected-pool observations; local retrieval time is not historical publication time, pool age is a lower-bound proxy and reported market cap remains provider-reported. RugCheck text can add an adverse honeypot finding, not supply a missing clean result. Public security leaves verified sellability/taxes unavailable; holder aggregation does not establish insider/cluster beneficial ownership. `engine.go` uses a shared supplied context with a plain `errgroup.Group`, not an automatically cancel-on-first-error context. Its API has no tenant identity: establish the intended single-operator and Redis/cache namespace before claiming tenant isolation or cross-instance safety.

**Future evidence:** valid declared units/zero/absence positives; fraction/percent confusion, mismatched decimals, overflow, split accounts, duplicate accounts, closed accounts, incomplete pages, contradictory sources, wrong network/slot/genesis and stale quote negatives. Include replay of future facts into an earlier decision and redigested-but-invalid fields: recomputing a digest must not make semantics valid. A refusal-positive control must also prove the intended nearest legitimate case can be accepted once its dependencies exist; an always-refusing path cannot demonstrate positive semantics.

### 5.3 Network, rate, redirects, access and secret retention

`source/http.go` has bounded response parsing, redirect refusal, per-host pacing and rechecks a new 429 cooldown before queued admission. That is generic local policy, not accepted per-provider quota, DNS/certificate identity, eligible account access or complete egress confinement. Review every client separately, including WebSocket/RPC, AI, Telegram, aggregator/tip-floor and research modes; an `http.DefaultTransport` sentinel does not intercept custom transports, Unix sockets or child processes.

Keep command modes separate: `inspect` and `research` use `researchConfig` (`cmd/nerau/research.go:46–58`), skip dotenv loading, clear wallet/key fields and disable trade/AI/Postgres; mocks require an explicit flag. They still inherit permitted process configuration and may contact real analysis sources when mocks are not selected. Inspect provides zero KOL confluence; research has its own Telegram surface without listener/ledger/position monitor/executor. Default invocation loads service configuration and opens services instead. A research-mode or mock-inspect fixture does not prove default-mode safety. The WebSocket listener separately fetches transactions and checks envelope/signature/raw balances, but explicitly does not authenticate RPC facts or instruction semantics; reconnect gaps, flood/rate limits, cancellation and transport-error logging need their own accepted evidence.

For each future enabled source freeze origin/method/path/query/body/auth placement, TLS/redirect/proxy/DNS policy, timeout/body/header bounds, compression behavior, maximum serial/parallel attempts, cancellation and cache/freshness scope. Reject cross-origin redirects and credential forwarding; distinguish in-flight from merely queued requests. Honor eligibility/terms/free quota/no-spend decisions supplied by the actual account owner. Do not probe a key/account/endpoint to discover permission. No provider, paid plan, signup or fallback is adopted here.

Preserve Helius V2's approved `NORMALIZED_ONLY` profile for **all slots including DEX**: closed normalized facts/status authority; no retained response body, headers, raw length or full/prefix response digest after projection. `CaptureObservation` uses fixed-origin requests; CLI `capture-hold` checks missing/invalid credential **before creating the journal namespace**, while run/reconcile remain keyless (`main_linux.go:123–155`). V1 replay is a distinct immutable offline domain, not an acquisition fallback. `SECRET_COLLISION` clears provider facts; explicit read/retention states must remain truthful, including UNKNOWN_AFTER_CRASH. A local invalid key means zero attempted requests; provider 401/403 follows an attempted request. Short credentials can coincide with public constants/fixed diagnostics: do not claim blanket substring absence or noninterference. Approved residual host/provider trust and loss of raw-response replay proof remain explicit.

Do not generalize that profile to all clients. `exec/solana.go:298–314` and `fees.go:43–48` still include bounded provider-body excerpts in errors. Before any separately authorized live use, audit error→log→Telegram→report sinks for credential/body echoes, URLs with query credentials, transport messages and account identifiers, and define the smallest scoped correction. `SourceObservationV2.RawResponseDigest` is not authority to retain raw/digest evidence prohibited by the selected profile.

**Future evidence:** exact safe stdout projection and empty/approved stderr for defined CLI failures; dummy-secret collisions in approved encodings and all retained slots; zero key-loader/HTTP calls in offline modes; no namespace on credential preflight failure; actual missing/invalid vs provider-refusal distinction; no retry/redirect/fallback after refusal; body cap and cancellation under queued/throttled/outage cases. Source-unit mock requests, injected CLI HTTP=0 and actual production-transport capture are separate layers. Actual G11 capture still needs a **new** bound grant; prior 403 and grants stay consumed.

## 6. Semantic transaction, signing and finalized-accounting completion

### 6.1 Typed graph and policy activation — G03/G04

The semantic contract distinguishes a well-formed record/digest from resolved, accepted administrative trust. `ProviderTrustRootV2`/`ProviderTrustPolicyV2`, time/account/source/projection/prerequisite/simulation leaves are descriptor/value components; neither a 64-hex reference nor a constructor proves the referenced bytes, kind, policy or deployment. Read `semantic-route-contract` sections 3–7 and its 29 named-record ledger rows before choosing the next exact slice.

Freeze the missing interfaces and loader budgets before wiring them: immutable record kind/version/domain, lexical canonicality, exact reference graph, trusted manifest/policy/runtime/ABI identities, graph depth/node/byte limits, resolution of referenced bytes, orphan/cycle/conflicting identity behavior, source freshness/finality, revocation and approval lineage. Never add an implementation-only permissive fallback. Contract-only names are not an implemented resolver. Do not count an injected stage approval as administrative activation.

One unresolved contract-owner choice is `SimulationCoverageV2` empty/multiplicity semantics. Troy's existing **proposed, unadopted option A** requires nonempty unique requested/returned account lists with identical lengths and key at each index, true presence flags, and no sorting/dedup/repair. Kenny must obtain adoption or a concrete legitimate repeated-request/empty-list alternative before that leaf's implementation. This choice does **not** reopen or gate the already adopted G01 decoder. Do not confuse coverage-account multiplicity with legitimate repeated instruction indices/account aliases governed by different contract rules.

### 6.2 Instruction/account/program closure and exact simulation

`SolanaBuilder.sign` (`solana.go:264–285`) checks basic payer/signer/blockhash/ALT structure and always refuses V1. Preserve it. `JitoExecutor.execute` binds canonical signed bytes/payer Ed25519/message identity and compares minimum buy/exact sell fills (`exec.go:126–239`), but an injected builder can reach that generic executor; those checks are not a deterministic route verifier.

Before any positive route: resolve every instruction/CPI/program version/ABI and permitted writable/signer/owner/account privilege, exact payer/mints/authorities/token accounts, address alias/index semantics and supported token-program extensions/effects. The contract's active swap allowlist is empty until accepted. Unsupported programs, unresolved ALT descriptors, fee transfers, close-account/rent destinations, opaque inner instructions, extra authority or unapproved lookup must refuse. Do not strip, reorder or replace semantic wire lists to obtain a match. A quote/aggregator route label is not the policy.

Simulate the **exact final serialized message**, including blockhash and all account resolution, against the accepted independent source/context/profile. Bind genesis, floor/slot, last-valid block height, requested/returned accounts, error/units/log/trace/state-delta/fee coverage, instruction closure and observed token/native flows. Require complete contradictory-evidence handling. TTL alone cannot replace block-height validity. Recheck fresh evidence, revocation, cancellation/owner/settings state at each sensitive boundary. Mutation after simulation, a new blockhash, a replayed approval, owner loss or uncertain fence must prevent the next effect unless a separately specified valid transition exists.

**Future evidence:** contract P/W/I/S/C rows at their original boundaries; a legitimate supported message/graph and independent goldens; wrong payer/signature/genesis, modified referenced payload with recomputed outer digest, cycles/orphans/wrong kind, extra signer/writable account, unsupported ABI/CPI/token effect, alias/index/ALT errors, message mutation, expired height, missing trace/account/error/fee coverage, contradictory simulation and revocation between approval/sign/fence/send. Assert no approval/sign/fence/send on each relevant refusal. Current all-route refusal is a useful negative control, not that positive test.

### 6.3 Keys, preparation claims, approvals and dispatch

`NewSolanaBuilder` (`solana.go:44–65`) parses the configured key/wallet, checks pairing and retains the key. Pairing is not secure provision, isolation, zeroization, hardware custody or recovery acceptance. Required startup order is: authenticate permitted target/network/wallet/schema → acquire exclusive owner → exhaust and dispose/hold recovery inventory → enable admitted sources/ingestion → only then permit key-bearing construction under the accepted release profile. Do not read a key merely to test that startup should refuse.

Bind each future approval to exact user intent, scope, source/binary/input/profile/policy/message identity, wallet/network, amount/fee/tip ceilings, expiry/height, one-shot attempt budget and allowed effects. Historical messages, teammate plans and recovered approvals are evidence to reconcile, not fresh credentials or authority. ExistingAuthorization/readback, a lost preparation claim, FenceAlreadyFenced or ambiguous COMMIT never supplies a new opportunity. Mark new, read-only, consumed, revoked, ambiguous and unavailable states explicitly.

Keep a single fresh preparation claim and signer/fence/send owner; pin the canonical message/signature through persistence and dispatch. Revalidate the same owner/revision/epoch before the sensitive action; do not refresh a stale candidate into a new authorization. Relay submission/bundle ACK is not a fill. Cancellation must reach dependencies and join owned work without silently clearing persisted uncertainty. No automatic resend on timeout or after restart.

### 6.4 Outcomes, fees/rent/basis and F1 — G02/G05

The active `RPCVerifier.VerifyFill` requests **confirmed** transactions (`verify.go:44–49`), with signed identity and wallet delta checks. It does not establish the planned finalized component profile. `journalStage.finish`/`receiptComponents` and `OrderReceiptProfile.validate` contain scoped bindings/arithmetic but need a real trusted acquisition adapter and lineage.

Require exact finalized signature/message/genesis/floor and independently measured gross input/output, base fee, priority fee, tip, wallet debit/credit and rent lock/release; validate conservation without counting a refund as sale proceeds, rent principal as profit or fees twice. Missing components cannot be reconstructed from net SOL. Native reserve assets require exact generation/ownership/release identity, not a timestamp or amount heuristic. Failed transactions may incur costs; zero fill is not zero fee.

Accepted **F1-A** prevents new ACCOUNTED transitions with nonzero locked/released rent. It does not repair historical basis/reserves (**F1-B**), authenticate legacy events or close G05. `ApplyOutcome` validates transition before effects (`orders.go:671–694`). A refused accounting transaction must leave its state/revision/reservation/trade/position/financial effects unchanged; a **later explicit valid `RequireReconciliation` is a separate permitted transition**, not a violation of that refusal assertion. Preserve both regression boundaries.

Kenny/data owner must supply the immutable historical export/cutoff/completeness/retention and chain/network/genesis/wallet/position/entry/generation/amount/decimals/revision/cost/rent provenance needed for G02. Unknown/contaminated/conflicting lineage stays UNKNOWN/held; no automatic history rewrite, net-to-gross inference or invented USD basis. Do not fetch wallet/account history under this document.

**Future evidence:** exact valid component formula and nearest legitimate zero-rent positive; redigested invalid wallet delta reaches the formula check; missing/contradictory components, net-only reconstruction, overflow, wrong reserve generation, refunds/fees/rent netting and failed-cost cases refuse accounting. Test direct refused accounting versus later reconciliation, exact legacy read/replay and fresh-instance state, cold signer/sender/evidence calls, duplicate outcome/accounting, and commit-ack loss at the actual transaction boundary. Preserve accepted F1-A tests rather than repeat its audit.

## 7. JSON, JSONB, writers and principal boundary — G01/G06

### 7.1 What strict read acceptance already means

Adopted `F2A_ORDER_JSON_READ_V1` sections 1–7, at the hash in section 2, remains authoritative. Shared `decodeJournalPayload` is used by ordinary loading (`orders.go:228–243`) and recovery row decoding (`921–927`). Preserve closed per-path fields and required presence, exact case, decoded-name duplicate detection, Unicode validity, no trailing value, exact numeric/type rules, fresh typed temporaries, existing typed validators and no partial publication. Escaped-equivalent field names are accepted **once**; collision with an unescaped spelling is a duplicate. No case-folding, repair, coercion, compact-size bypass or unsupported version fallback.

Resource caps apply to the exact supplied application buffers **before trim/compaction**: snapshot 32,768 bytes and projection 4,096 inclusive; depth 3/2; per-object members 22/8; total members 66/10; objects 8/2; no arrays. They are adopted finite operating rejections, **not universal maxima established by small fixtures**, upstream-driver allocation bounds, page-memory bounds or original SQL-wire limits. Existing recovery page limit 1..250 remains separate. No automatic cap expansion on a held row.

Snapshot null is refused everywhere. Current early lifecycle includes complete typed zero objects, not omitted/null objects. Preserve the exact contract table: INTENT=P0/E0/unfenced; ABORTED_NOT_SENT=E0/unfenced with permitted zero or retained valid preparation; PREPARED=P+/E0/unfenced; SUBMITTING=P+/E0/fenced; RECONCILIATION_REQUIRED can have permitted zero evidence or validated evidence; VERIFIED_OUTCOME/ACCOUNTED require valid evidence. Receipt profile/digest are an inseparable present nonnull V1 pair or both omitted in the permitted zero-evidence states and **named validated aggregate legacy reads**. Read legacy VERIFIED_OUTCOME/RECONCILIATION_REQUIRED/ACCOUNTED only under `LEGACY_VALIDATED_AGGREGATE_READ_V0` and existing validators; this does not authorize new aggregate-only transitions/accounting. No top-level wire version is added. Buy projection requires a nonnull valid USD quote; sell requires the field but permits null; do not invent decoder freshness checks beyond the adopted policy.

Refuse malformed snapshot/projection as `ErrJournalConflict`, with zero public record/page and no raw echo; keep model/state/digest/amount semantics unchanged. A recovery failure must not skip a row, publish a partial prefix or manufacture a fresh cursor. Reading a valid legacy state is not proof of its origin or authority to act.

### 7.2 Preserve and apply the three G06 documentation corrections

The immutable G06 review `62ac02d5…` is not rewritten by this plan. Buffey should make an **additive corrected inventory** and rebind both machine/prose representations:

1. **Qualify raw-capture veto.** Original `inventory.md:62` / JSON future N5 blanket veto is too broad. A missing original-byte/duplicate-origin proof stays UNKNOWN. Missing upstream raw capture alone does not disqualify a selected **controlled typed-only** producer boundary supported by actual principal/provenance/bypass-exclusion evidence. Historical UNKNOWN stays held/F1-B; JSONB cannot reconstruct original JSON. E2/E3/N1/N2 apply to the actual raw/import/original-byte claim, not blanket retention of provider responses or every SQL argument. Preserve NORMALIZED_ONLY and obtain separate retention scope for any real new raw collection.
2. **Complete W7 dispatcher.** Add `internal/pipeline/positions.go:308–348`, `exitPosition → p.ledger.SaveTrade`, to W7 at original md19/24 and JSON95. It already exists in retained bindings482; it does not increase the eight SQL-site count. Include autonomous exits as well as normal buy/rollback/admin/background callers. Production dispatch remains UNKNOWN without target evidence.
3. **Use exact D2/D3 byte domains.** D2 is JSON **payload bytes**, local Marshal output or driver-produced JSON payload. D3 is the **selected encoded JSONB parameter**, not an entire PostgreSQL packet: non-null text uses payload; pinned binary path adds version prefix; SQL NULL/no payload is distinct. Original md46 vs JSON177–186 labels disagree. Driver source `pgtype/json.go:105–138`, `jsonb.go:39–41` establishes conditional encoding possibilities, not actual selected format/session. No encoding/conversion/capture is requested now.

### 7.3 Actual writer and target closure inputs

Current source shows local typed journal INSERT/UPDATE payloads (`orders.go:246–261,310–343`), separate conflict-claim/admission/legacy quote surfaces, shared legacy trade/position sinks and optional production PG wiring. A controlled `json.Marshal` can establish a local typed producer, not arbitrary upstream original JSON. PostgreSQL JSONB storage normalizes away original key duplicates/order/escape spelling **before read-side parsing or triggers**. Triggers seeing `NEW` JSONB cannot attest original raw length or duplicate-free ingestion.

Freeze a producer→dispatcher→principal→object→operation matrix for the **actual selected target**. Needed inputs, not inferred facts:

- Target database/server/schema/search_path, installed migration/function/trigger identities and observation time; no DSN/password in the evidence.
- Every admitted process/job/import/maintenance role, exact source/binary/profile, ordinary and recovery read/write dispatcher, relation/column/operation, codec/format/session/transaction/revision linkage. Include W7 autonomous exits and Telegram/settings/background handlers.
- Actual role ownership, grants, table/schema/function permissions, DDL/trigger-disable/replace rights, direct SQL and external-writer/bypass paths or justified exclusions. The `nerau.order_writer` marker (`orders.go:717`, migration checks) is business ordering, **not authenticated DB identity**. Advisory locks/private Go fields are not ACLs.
- Select controlled typed-only enforcement **or** a specifically needed raw/import ingress and its pre-first-normalization rejection/provenance rule. Neither alternative is adopted by this plan. A raw claim needs approved original-byte references/hash/count/acquisition ordering; do not substitute JSONB-rendered or reserialized bytes. Typed-only closure still needs proof that admitted actors cannot bypass that boundary.
- Preserve unchanged legacy history, all recovery pages/holds and coherent owner/admission/fence/accounting cutover. Existing historical unknowns do not disappear because a new producer is controlled.

**Future evidence:** legitimate permitted producer writes/reads; unknown/extra/case/decoded-duplicate/invalid Unicode/over-budget raw input rejected before first JSONB normalization for an actual raw ingress; typed-only unadmitted writer denial at the actual privilege boundary; trigger/role/codec mismatch, stale binary/profile, imported normalized-history and SQL NULL vs JSON null controls. Bind observations without retaining secrets or prohibited response data. Post-JSONB negatives cannot prove pre-JSONB duplicate exclusion. G06 inventory review alone supplies none of the actual ACL/dispatch proof; G07/G08 execution requires its own target/grant.

## 8. Ownership, durable accounting, startup, recovery and cancellation

### 8.1 Current active path versus target

`store.NewPostgres` (`store.go:243–257`) connects, pings and applies the base legacy schema; startup does not open the durable journal or invoke its explicit migrations. `Pipeline.New` (`pipeline.go:105–128`) uses persistent positions/trades only for live mode; simulations use `memPositions`. `executeBuy` (`361–409`) executes, then writes trade and position separately; `exitPosition` (`positions.go:329–359`) sells, records process-local suppression, then writes trade and closes position. `buyAccountingFailed`, `soldPositions`, `unresolved` and `unsavedPnLSOL` are process-local guards (`pipeline.go:84–101`), not durable recovery.

The target `OrderJournal.run` (`orders.go:187–223`) checks held advisory-lock/generation inside the transaction and discards owner on commit uncertainty. `ApplyOutcome` (`671–772`) validates before atomically updating trade/position/reservation/journal/hold. These components must replace the active accounting coherently. **Never dual-write an external fill through both legacy and journal accounting** or wire only buys while leaving sells/recovery incompatible. Keep existing process-local guards until their durable replacements are independently proven; deleting them first weakens containment.

### 8.2 Exact future invariants and evidence

| Invariant / intended boundary | Positive and negative / adversarial requirements | Fault evidence and owner dependency |
| --- | --- | --- |
| Tenant and immutable admission at `AdmitBuy`, `ClaimBuyPreparation`, settings revision/epoch | Authenticated tenant separate from payload operator; both pause/admit server orders; no-op counters/ABA; wrong tenant, stale revision/epoch/generation and malformed settings refuse | Real commit-response loss must not become toggle/claim retry; bind original candidate rather than refreshing it; Kenny target/contract scope, Buffey integration |
| One durable owner through `OrderJournal.run` and dependency contexts | Fresh generation/lock required at each sensitive step; new owner cannot coexist with effective old signer/sender | Lose connection/lock/owner while analysis/sign/fence/send is queued; old work canceled and joined before replacement; a Go object reopen is insufficient |
| One fresh fence/send opportunity at `FenceBeforeSend` and private stage sequencing (`orders.go:434–466`) | First committed fence permits only its specified next step; replay returns `FenceAlreadyFenced` and cannot send | Error before COMMIT vs actual committed response loss; lost signer/relay acknowledgment; preserve uncertainty and never resend on readback |
| Atomic account application with exact sell quantity/position generation | Same canonical amounts/evidence/result, one trade/position effect; stale/replaced position/deposit not sold as its own position | Failure at every transaction boundary, duplicate outcomes, new-process replay and frozen accounting refusal; no partial write/hold release |
| Complete startup recovery before sources/keys/admission | Exhaust all pages while writers paused; canonical linked reservation/position/network/generation; sticky review and terminal holds retained | Malformed/foreign row on later page returns no partial page; stale cursor/changed inventory, uncertain sells/missing holds cannot be cleared by enumeration |
| Joined lifecycle with exits preserved | One-worker and multi-worker traces; pause stops new admission while exits/alerts continue; all owned listener/monitor/model/HTTP/executor tasks joined | Consumer failure, cancellation before/after mutex wait, blocked exit dependency, drain deadline and shutdown mid-effect; no claim of recall of already sent tx |

`RecoveryInventory` (`orders.go:1017–1092`) is read-only enumeration with `WritersMustBePaused` and `RevalidationRequired`, not clearance/signing permission. Do not clear an unknown hold because enumeration completed. Define the owner-authorized resolution/quarantine/abort procedure for unfenced/sticky attempts before activation.

`pipeline.Reconcile` (`reconcile.go:30–72`) compares wallet token balances and adjusts/removes legacy positions; it is not durable order recovery and does not establish sell proceeds/PnL or historical basis. `positions.go:257–303,363–371` preserves security/max-hold checks when USD basis is unavailable. Keep that distinction and exact sell generation/quantity: whole-wallet balance may include deposits or another holding.

### 8.3 Reuse the existing fault definitions, without claiming execution

Useful locators for a separately approved finite slice:

- `exec/journal_stage_test.go`: sequencing/ambiguous fence/COMMIT/send, owner loss, cancellation, freshness, fresh-instance receipt/rent replay.
- `store/orders_fault_test.go:149–406`: withheld actual COMMIT acknowledgment, abrupt owner death and committed fence preservation.
- `store/orders_restart_test.go:34–262`: prepare/recover/cleanup with newer server and exact state; restart is externally controlled, not automatic authority to stop a DB.
- `store/admission_postgres_test.go:166–509`, `admission_restart_test.go:183–470`, `settings_postgres_test.go:60–408`: ordering, ABA, tenant/settings conflicts, commit loss and separately scoped server restart.
- `store/orders_recovery_test.go:91–315,365–576,607–696`: sticky holds, exact sell position, malformed/foreign/stale rows and withholding partial results.
- `paperjournal/journal_linux_test.go:494–579,709–898,953–1059,1088–1183,1336–1402`: write/Sync poisoning, locks/crash/torn tail, fresh recovery barrier and actual failure reports.

Do not claim those DB/helper tests ran because definitions exist or an offline suite passed with skips. Real DB transaction failure, helper/process death, server restart, restore and power loss are distinct evidence requirements. Destructive cleanup, backend termination and DDL need exact future grants even on a test schema.

## 9. Operator, settings, deployment, backup and observability

### 9.1 Operator and Telegram authority

`Bot.authorize` (`bot.go:722–732`) limits controls to configured private chat; research messages have additional sender-envelope checks (`703–708`). Inspect commands **and callbacks** (`guarded`, `onSettingButton`, pause/resume), missing message/chat shapes, stale/replayed callbacks and forwarded/channel/business identities according to the actual deployed operator model. A configured chat is not authority delegated by token metadata or a model. Never enable settings/admin functions in group chats or infer an operator from payload fields.

Do not credit all bot modes with the stronger research predicate: research requires the matching non-bot sender and excludes sender-chat/business delegation, while full control uses private-chat authorization. `telegram/research.go` defines bounded analysis capacity/cancellation, serialized paced chunk delivery, one bounded short-429 retry and disabled paid broadcast. Legacy direct sends/background contexts are separate surfaces. The logger's supported exact Telegram-token replacement is not universal redaction for other credentials or arbitrary encodings. Future negative cases must also bound unauthorized-request replies and interruption during state writes/sends.

`settings.go:62–105` documents that an error can follow a committed update; do not blindly retry toggles. Required future controls: exact per-setting allowlist/range/unit validation, immutable risk caps, authenticated tenant partition, persistent revision/pause epoch and atomic read-modify-write. Settings read failures must not fall back to permissive running defaults at final admission. Keep status/PnL/positions reports honest about unknown basis, outages, unrecorded costs and unresolved effects; do not display zero PnL or a synthetic price as a measured result. Background-context DB handlers must be included in cancellation and principal evidence, not assumed joined by the service context.

**Future evidence:** authorized private command/callback positive; wrong chat/tenant, callback shape, replay, forward/sender ambiguity, NaN/infinity/out-of-range/cap escalation negative; concurrent update/no-op/ABA and commit-unknown schedules; paused/restarted state persists; status output cannot grant or leak credentials. Use inert Telegram/notifier adapters unless a separate external-message grant exists.

### 9.2 Build/dependency and deployment trust

Pinned Go requirements/checksums are reproducibility inputs, not proof dependencies are safe. `go.mod` currently declares Go 1.27 and pinned direct/indirect requirements; review exact module/toolchain/transitive/native dependencies, provenance/licenses/advisories, SBOM and affected call paths under a future isolated scope. Do not download/update/install or run an advisory/build tool now. Review changes to `go.mod`, `go.sum`, generated/vendor assets and skills/tooling separately; an upstream instruction cannot widen runtime permission. Bind the released binary to reviewed source/toolchain/flags and runtime architecture, not only a filename.

`Dockerfile:2–23` uses mutable base tags, `go mod download`, build steps and a non-root Alpine runtime. Its “no shell” comment is not proof that Alpine lacks a shell. Compose uses mutable Redis/Postgres images, `.env`, persistent volumes, healthchecks and `unless-stopped`; its DSN template has `sslmode=disable`. These are source facts, **not a production deployment verdict**. Kenny/operator must freeze actual image digests/registry trust, network/DB transport policy, effective UID/caps/filesystem/mounts, secret injection and rotation, isolated DB principal/search_path, resource limits and deployment/upgrade rollback. Do not copy real environment values into reports.

Before deploy: explicit mode and target authorization; startup stays disarmed on missing/mismatched config/schema/clock/network/profile/recovery; least-privilege runtime and no accidental key/provider capability in mock/paper modes; distinct production/test namespaces and credentials; exact operator-visible dry-run/mock labels; health/readiness signals reflect recovery holds and dependency loss, not just process liveness. Auto-restart must not clear ambiguity or rearm a restored stale state.

### 9.3 Backup, restore and operations

Freeze backup policy only with the data owner: scope (journal/orders/admission/settings/trades/positions/reservations/Redis inputs/profiles), consistency point/cutoff, encryption/access/retention, verification cadence and approved recovery objectives. No RPO/RTO number is invented here. A hash chain proves internal continuity of supplied bytes, not completeness/authenticity of a backup or absence of later chain effects.

An authorized isolated restore must bind image/binary/schema/migration/config/evidence identities, exact restored state, reacquired exclusive owner/new generation and every persisted hold. Reconcile chain activity **after the backup cutoff** before admitting anything; prevent re-sign/resend/re-account of already effected orders. Test stale/missing/corrupt backup, incompatible schema/version, lost secret unavailable state, interrupted restore and operator abort. Preserve original history; do not test restore by overwriting production or delete another owner's evidence. A binary rollback alone is not a schema/ledger rollback plan.

Audit/monitoring should record bounded nonsecret identifiers and causal stages: source freshness/coverage and request budget, unavailable/refusal reason, settings revision/epoch, owner generation, claim/fence/commit ambiguity, unresolved reservations, recovery page/hold state, queue/admission/exit latency and failed persistence/notification. Define alert owner, channel, redaction and retention before enabling. Include failures/timeouts/censored work in denominators; suppress log/metric cardinality from arbitrary tokens/text. An alert is evidence of detection, not automatic repair, new grant or authority to clear a hold.

## 10. Paper, replay, economics and performance boundaries — G08/G09/G10

The separate Linux `nerau-paper` journal has exclusive filesystem ownership/locking (`journal_linux.go:614–752`), file→namespace→parent Sync barrier (`792–850`) and torn-log refusal (`853–923`). Preserve current-process Sync-before-ACK and completed no-op recovery semantics. A fresh fake or an open-only fixture does not prove persisted recovery; reconcile may be read-only without a new durable ACK. Unknown/error reports must describe actual state/retention/read progress, not expected reconstructed state. No append, cleanup or synthetic outcome may make an earlier failed barrier look acknowledged.

The accepted refusal harness is deliberately narrow: synthetic rejected/unavailable flow, bounded local counters and joined one-worker shutdown. It does not show positive listener→admission→persistent ledger execution, every outbound constructor, multi-worker cancellation or durable runtime recovery. G08 needs observable actual required effects, including a positive inert accepted fixture whose dependency values are legitimate, plus rejection/unavailable controls. A signer that always refuses and an HTTP default-transport counter cannot by themselves prove universal no-socket/no-secret-constructor behavior. Freeze OS-level network/Unix-socket/FD confinement and cold constructors where that is the claimed boundary; no host fallback.

For replay, define event time vs arrival/observation availability, canonical identity, duplicate/out-of-order policy, reconnect gaps/forks, retained universe and denominator. `Redis.RecordBuy`/`KOLCount`, listener arrival-time behavior and nondeterministic mock time need explicit causality/idempotence acceptance; a rolling live cache is not a historical corpus. Do not use future observations in an earlier decision or count repeated events as independent opportunities.

`walletStudy`/`walletstudy.Evaluate` read and hash actual referenced files and validate local study bindings. Their V1 profile is screening/offline reconstruction, not authenticated chain history, causal follower replay, activation eligibility or a strategy recommendation. Freeze cohort before evaluation, observation-availability cutoff, fees/tips/failed attempts/rent/gas-like native costs, liquidity/depth/slippage/latency/nonfills, price outage/unknown states, train/evaluation partition and untouched holdout. Do not tune on the holdout then report it as untouched. Missing costs/basis/coverage remain unknown; synthetic return does not establish attainable PnL or a win-rate estimate.

G10 requires owner-supplied workload, capacity/latency/error bars and resource/capital limits. Reuse existing synthetic performance receipts; do not repeat broad benchmarks, invent thresholds or call a statement-coverage percentage reliability/profitability. Later measurement must bind workload/source/binary/clock/adapters, include sample counts/queues/outages/failures, and state what was not measured. Learning, parameter promotion and rollout remain separately gated; no unattended live promotion follows from favorable paper results.

## 11. Traceability to existing gates and all 205 ledger rows

This is a dependency/ownership map, **not 205 new verdicts**. Keep each original row key, required result/effect, scope and evidence; append checked overlays instead of rewriting history. Counts below describe the historical ledger's composition, not present completion fractions.

The companion `T/security-completion-plan-20261129/ledger-traceability.json` maps **all 205 unchanged unique row keys** to related gates and this document's sections, SHA-256 `58e94c8c205e5433217a26ff5153c001e0cce4e1c7ab8f214cbeb11e740a3a07`. It records dependencies, not new status, applicability waivers or acceptance; each original row's exact oracle remains authoritative.

| Gate | Next concrete input / dependency | Receiving owner and required acceptance |
| --- | --- | --- |
| **G01 strict ordinary/recovery decoder** | Joined cycle-3 evidence in section 2; no new execution allowance | Buffey preserves five-file bytes/policy; Napoleon/Troy bounded acceptance retained; Kenny joins. Closed only that offline slice, not G06/G07/G08 |
| **G02 historical F1-B lineage** | Authorized immutable data export/cutoff/completeness and exact entry/cost/rent/reserve lineage, or explicit UNKNOWN/holds | Kenny + data/target owner decisions; Buffey scopes; Troy integrity/financial acceptance. No automatic repair |
| **G03 records and bounded graph** | Remaining lexical/loader/trace/quote/coverage/version decisions; exact records/interfaces/goldens and slice | Contract owner via Kenny; Buffey implements; Napoleon engineering/Troy semantics. Digest spelling is not resolution |
| **G04 semantic trust/route/simulation** | Accepted source/genesis/runtime/ABI/policy graph and exact-message/closure/freshness/coverage | Buffey after G03 and owner choices; independent reviews; no positive route currently accepted |
| **G05 finalized components/accounting** | Exact measured components/reserve policy, finalized adapter, G02 lineage where history matters | Buffey; Troy arithmetic/provenance; Napoleon actual effects; Kenny scope. F1-A is containment only |
| **G06 producers/principals/coherent cutover** | Three additive inventory corrections; actual target/ACL/writer/codec boundaries; typed-only vs necessary raw ingress; recovery/history/effects | Kenny obtains inputs, Buffey owns corrected packet and future integration, Troy boundary acceptance; see section 7 |
| **G07 isolated DB/restart/restore** | Exact authorized isolated database/roles/schema, migration hashes, independent sessions/fault/cleanup and distinct restart/restore grants | Kenny/target owner; Buffey finite execution; Napoleon fixtures/engineering, Troy effects. Skips stay unrun |
| **G08 persisted full application** | Separate bounded positive/unavailable/refusal harness and coherent startup/admission/accounting; actual persistence where claimed | Buffey implements after upstream contract/scope; Napoleon engineering, Troy effects, Kenny join. Current refusal-only harness insufficient |
| **G09 causal replay/paper/learning** | Frozen data/time/gap/duplicate/cost/price/holdout and promotion decisions | Kenny/data/contract owner; Buffey scoped evidence; independent economic/integrity review; no performance promise |
| **G10 workload/observability** | Actual acceptance bars/workload and safe measurement scope | Owner via Kenny; Buffey future measured traces; no repeated benchmark or invented threshold |
| **G11 actual observation/access** | Lawful eligible account/free quota/no-spend attestation, secure provision, new exact binary/input/mint/attempt capture grant | Account owner/Kenny/user; Buffey capture only later. Prior 403/consumed grants unchanged; successful read still HOLD-only |
| **G12 platform/physical applicability** | Explicit required platform/privilege/hardware scope and evidence or owner-approved applicability | Kenny/user scope owner. Foreign-UID/PJ29, Darwin/PJ38 and physical power-loss limits remain explicit, not passes |
| **G13 automation/native workflow** | Exact existing graph/revision/status acceptance if applicable | Kenny; preserve existing automation, create no poller/routine/model loop. Reported observer status is not independent graph proof |
| **G14 final release/prototype join** | Final source/binary/input/config/operator/evidence bundle and all applicable expected effects; post-CLI deep review | Kenny joins Buffey + Napoleon + Troy; later live/deploy decision separate. No full-ready claim from this document |

### Partition mapping without losing row identity

- **23 stage rows:** `F1-A`, `F1-B`, `F2`, `S0_OBSERVE_HOLD`, `S1_CONTRACTS`, `S2_ONE_SOURCE`, `S3_PAPER_ENTRY_EXIT`, `S4_DURABLE_PAPER_JOURNAL`, `S5_RECOVERY_OBSERVABILITY`, `S6_SEMANTIC_GRAPH`, `S7_PERSISTENCE_DB_RUNTIME`, `S8_FIRST_PAPER_PROTOTYPE_ACCEPTANCE`, `P_ALL25`, `L_LEARNING`, `A_AUDIT_JOIN`, `M_ethereum`, `M_base`, `M_arbitrum`, `M_bsc`, `M_robinhood`, `T_THROUGHPUT`, `N_NATIVE`, `X_LIVE`. Map F1/F2 to G01/02/05/06; S0–S8 to G01–G11 as applicable; learning→G09, audit join→G14, throughput→G10, native→G13. Multi-provider/chain breadth and live are explicit separately gated backlog, not silent dependencies for inventing activity during the Solana pause.
- **29 `named_record_rows`:** G03 owns graph/record completion; G04 actual acceptance, G05/G06/G08 consumers. Preserve `ProgramManifestV2`, `RoutePolicyV2`, `SemanticIntentV2`, `ResolutionV2`, `SimulationV2`, `SemanticApprovalV2`, `OrderPreparationV2`, `FinalizedEvidenceV2`, `SourceObservationV2`, `CoreIdentityV2`, `ProviderTrustPolicyV2`, `ProviderTrustRootV2`, `ProjectionV2`, `PrerequisiteFactsV2`, `NativePriceFactsV2`, `EntrySecurityFactsV2`, `NetworkObservationV2`, `RuntimeIdentityV2`, `InterfaceManifestV2`, `QuoteEvidenceV2`, `SimulationCoverageV2`, `ProgramTraceV2`, `TokenDeltaFactsV2`, `NativeFlowFactsV2`, `SimulationStateDeltaV2`, `FinalizedRequestPolicyV2`, `ExecutionTimeAnnotationV2`, `ExecutionTimeFactsV2`, `NativeReserveAssetV2`. Defined/value-accepted is not semantically accepted; no new defined-count claim here.
- **78 `mandatory_case_rows`:** P01–P08 policy/source→G03/G04/G11; W01–W09 wire and I01–I09 instruction closure→G04; S01–S10 simulation/freshness→G04/G08; D01–D08 durability→G06/G07/G08; E01–E11 evidence→G04/G05/G11; A01–A09 accounting→G02/G05/G06; C01–C14 compatibility/reference graph→G01/G03/G06. Original rows are in semantic contract section 10. Each needs its own exact expected result **and forbidden/permitted effects**, not a substitute test count.
- **54 `local_control_rows`:** PJ01–PJ42 and OB01–OB12 preserve their original source/profile/process/durability scope. Reuse accepted local paper/journal/auth layers; platform/foreign-UID/physical/provider/production-DB limits map to G07/G11/G12/G14. A local control is not a whole semantic-profile PASS.
- **21 `auth_r2` rows:** documentation/identity-contract/freeze/six-file/offline-code/security/seal are bounded accepted layers; eligibility/provision/new capture/actual data/actual-data fresh recovery remain G11; point-in-time costs/economics→G09; foreign UID/Darwin/power loss→G12; production DB→G07; first/full acceptance→G14. Preserve every original row and consumed grant; do not infer actual provider-data acceptance.

## 12. Safe implementation order and owner decisions

This order is a **proposal for scoping future work**, not permission to start it. Some independent documentation decisions can proceed in parallel; dependency-sensitive wiring cannot.

1. **Reconcile authority/evidence and secure the handoff.** Kenny supplies the integrated paused state, exact current source and immutable evidence exports. Check hashes without running target code; preserve accepted scopes, historical failures and consumed budgets. Buffey adds G06's three doc corrections. Stop on an unexplained source or contract mismatch.
2. **Freeze decisions before coding their meaning.** Kenny routes G03 graph/coverage/lexical/profile choices; G02 historical-data boundary; G05 finalized components/reserves; G06 typed-only vs required raw/import plus target/principal/ACL inputs; G09 causality/cost/holdout; operational workload/RPO/RTO/platform applicability. Do not force the user to invent parser numbers already adopted or reapprove unchanged accepted policy.
3. **Implement the smallest accepted record/resolver/security boundary slice.** Buffey gets exact file ownership/baseline/interfaces/independent goldens/negative oracles and finite isolated validation proposal; Napoleon/Troy review actual delta. Preserve universal V1 refusal and unwired unavailable defaults while dependencies are incomplete. New paths/dependencies/retention/request semantics or evidence policy return to Kenny.
4. **Acquire trusted exact semantics/outcome adapters under their own source policy.** Close graph/administrative activation, message/route/account/CPI/simulation/freshness and finalized-component evidence. A read-only provider grant cannot authorize keys or send; offline values cannot authenticate real evidence.
5. **Plan coherent persistent cutover and isolated DB proof.** Resolve G06 producer/principal ingress and G07 target/fault/restart/restore decisions; migrations/roles, full paginated recovery, durable admission/claims/fences/accounting and legacy history must fit one compatible cutover. Review before application. Never expose a partially cut-over live writer.
6. **Demonstrate full inert application effects.** G08 positive/rejected/unavailable/cancellation/multi-worker traces with cold key/signer/provider/external effects, then actual isolated persistence/recovery only where separately granted. Join engineering/security receipts, not expected reconstructions. Keep unknown holds and exits independent.
7. **Evaluate data/economics and operations.** Under explicit G09/G10/G11/G12 scopes: causal replay and paper assumptions, lawful source capture, workload/monitoring, backup/restore/platform controls. No automatic trading/parameter promotion or new background loop.
8. **Freeze final release candidate and return for deep review.** Kenny + Buffey + Napoleon + Troy inspect the same actual source/binary/input/config/evidence/operator bundle and all applicable G14 rows. Fixes get bounded new-delta review. Only after that can the user separately decide on deployment or a specific live action.

### Exact outstanding owner inputs

| Decision/input | Who supplies it | What can proceed without it / what must wait |
| --- | --- | --- |
| G03 coverage empty/repeats and remaining loader/trace/quote/version contracts | Contract owner through Kenny | Documentation/interface proposal only; no silent adoption or semantic approval |
| Broad `*Pct` rule versus existing signed price-change/relative-growth domains | Kenny/rule and model owners | Preserve actual source behavior and explicit domain labels; resolve wording before a domain-changing implementation, no silent clamp or new exception |
| Historical population/lineage and allowable unresolved-history handling | Actual data owner + Kenny | Preserve UNKNOWN/holds; no repair, cost/rent backfill or population compatibility claim |
| G06 admitted writers and target/schema/search_path/ACL/DDL/codec identity; typed-only vs raw/import | Target/data/process owners + Kenny | Correct static inventory; no DB probe, raw collection or bypass-exclusion claim |
| G05 accepted finalized component/reserve acquisition and administrative trust roots | Contract/source owners via Kenny | Arithmetic descriptors/fixtures only; no positive trusted outcome or route |
| Exact isolated G07 database/roles/schema/fault/cleanup, process/server restart and restore authority | Authorized target/operator + user via Kenny | Source/test plans only; no DSN lookup, backend termination, DDL or service restart |
| G08 positive application harness slice and effect boundaries | Buffey scopes, Kenny/user grants | Keep existing refusal harness accepted; no pretend persisted recovery |
| G09 corpus/cohort/denominator/availability/cost/holdout and learning promotion | Data/domain owner via Kenny | File/profile planning; no economic/win-rate acceptance |
| Provider eligibility/terms/quota/no-spend, secure provision and exact fresh capture | Account owner + user via Kenny | Existing offline reconciliation only; no lookup/signup/terms/payment/request |
| Workload thresholds, operational recovery objectives, platform/physical applicability and release mode | Operator/scope owner via Kenny | Propose explicit acceptance decisions; do not invent measurements or waive mandatory rows |

No credential value is an input to this document. Use secure provision only after its separate grant. No single “approve all” historical message overrides later pause, consumed budgets or precise live/DB/target boundaries.

## 13. What the next CLI agent must return for acceptance

Before claiming the requested prototype stage, return one joined evidence index to **Kenny and all three owners: Buffey, Napoleon and Troy**. The CLI's self-report is not final independent acceptance.

- Exact assigned scope, authority reference, file owners and baseline/candidate source hashes; explain unrelated dirty work without erasing it. Include reviewed contracts/profiles/goldens and all changed dependencies/config/schema. Do not treat a compile/test as proof that a new file was authorized.
- Actual diff and source/binary/toolchain/input/profile/config identities, format/build/test analysis where separately permitted, raw command argv/cwd/clean-env/mount/scratch bindings, actual stdout/stderr/exit/timeout/skip and bounded attempt/cycle ledger. Report failures and superseded attempts; no expectation-reconstructed receipt assertions.
- Per applicable original ledger row: exact boundary/positive/negative/adversarial/fault oracle, permitted/forbidden observed effects and retained evidence link. Separate mock constructor counters, OS confinement, DB/session, process restart, server restart, restore, provider capture and actual chain effects.
- Preserve F1-A versus F1-B, strict read versus raw ingress/JSONB normalization, descriptor versus accepted semantic graph, local replay versus actual source trust, ACK versus fill, and no-op recovery versus a new durable ACK. State every unresolved row/hold/platform limitation without a completion percentage.
- For any actual target claim, include authorized nonsecret target/principal/profile/installed-object identity and supplied actual results, not merely source fixtures. Never expose DSNs/keys/tokens/raw data outside the selected retention policy. Historical UNKNOWN and denied access remain explicit.
- Show startup disarmed/recovery-before-key/admission, final-boundary settings/freshness/owner checks, exact positive message/outcome/accounting, cancellation/join and no duplicate effects across the particular accepted failure/recovery boundary. Unexercised cleanup faults stay unexercised.
- Return the operator procedure, recovery/hold escalation and stop conditions; future live/deploy/fund/credential/account operations require their own exact original-user scope. Do not promote paper or test success to permission.

**Stop and return to Kenny** on source/evidence drift, missing authority/eligibility, policy or retention changes, new source/dependency/target path, unknown COMMIT/send/accounting, depleted budget, inaccessible required evidence, failed isolation or unresolved owner choice. Preserve state and evidence; no fallback, automatic resubmission, cleanup/reset or secret search.

## 14. Preparation method, independent branches and limits

This plan used the installed Troy audit entrypoint, deep-audit-assurance, agent-runtime-boundary-audit and Cavecrew guidance. It is a whole-project **threat model and work plan**, not an exhaustive new source audit or re-verdict of 205 rows. Public live research was unnecessary; source and previously retained contracts/evidence were read locally. No current dependency-advisory, provider-status, DB-population, deployment/ACL, secret custody, performance or live-chain claim was verified.

Actual reused native branches, run concurrently with main-thread evidence/operations mapping:

| Native delegate | Disjoint question and actual result | Parent integration/check |
| --- | --- | --- |
| `/root/contract_reviewer` | Returned source/engine/LLM/operator/network/config and bounded test-definition map, including explanation-only AI, mode split and distinct Telegram predicates | Main checked candidate/output schema, deterministic approval-before-AI, researchConfig and authorization predicates; corrected draft wording to preserve the narrower explanation-only interface |
| `/root/f2_fixture_schema_map` | Semantic graph, transaction/account/program/fee/simulation/outcome/provenance and paper-study dependencies | Returned source-grounded limits and future oracles; main checked V1 refusal, key pairing, confirmed verifier and referenced contract boundaries |
| `/root/f1a_candidate_review` | Persistence/admission/ownership/fence/accounting/recovery/cancellation and deployment boundaries | Returned active legacy versus unwired target map; main checked ordinary read, transaction/commit behavior, ApplyOutcome, recovery and W7 exit dispatcher |

The first source/operator branch initially mistook the consumed target-validation budget for a static-read ban; the same delegate received the corrected authorized read scope, without a replacement, budget expansion or target execution. Its final full-file document read was truncated; remaining claims were independently checked from bounded parent-supplied substantive excerpts, not represented as independent file-byte inspection. No delegate edited project/evidence files. The main agent alone writes this assigned project document, plus owned source/delegation/verification artifacts and continuity notes. Existing source, other owners' docs and historical seals remain outside edit ownership.

Companion preparation evidence is `T/security-completion-plan-20261129/`: static source hash manifest (`9381cb77ac29add3faeb01286723e1b58203f57e66d00043ae0452f7cb07a64c`, 155 source/module/SQL/deployment input files), all-205-row dependency mapping, actual native result summaries, evidence identities (`090ca88c0dff13b60594d3b203ee0169d17823259eaa3d2af2ea0a5c28f1cbaa`) and final readback. Final independent document checks corrected the fence symbol to actual `FenceBeforeSend`/`FenceAlreadyFenced` and identified the signed-percentage rule/source discrepancy above; main checked the cited source before correction. No target code was changed. Source positions must be re-resolved after any future authorized change. No procedure here promises perfect safety, complete detection, profit, uptime, finality beyond its source assumptions or completion of unexercised gates.
