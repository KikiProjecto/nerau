# External CLI return reconciliation — December 22, 2026

**Disposition: BLOCKED / HOLD.** This records an intake and preflight review only. It is not the external CLI handback, does not satisfy the required post-handback four-owner whole-tree review, does not adopt gate contracts, and does not authorize source implementation or validation.

## 1. Baseline preserved

- Repository: `/home/kiki/Developments/nerau`
- Branch: `main`
- HEAD: `512dfdfb156b05c63a9ad4dbd0d35fc74e87d12d`
- Local `origin/main` observed at the same revision by the integration reviewer.
- Existing modified files, retained untouched:
  - `docs/test-readiness-20261215/README.md`
  - `docs/test-readiness-20261215/research.md`
  - `docs/test-readiness-20261215/scenarios.md`
  - `docs/test-readiness-20261215/tasks/plan.md`
  - `docs/test-readiness-20261215/tasks/todo.md`
- Existing untracked packet, retained untouched: the 14 files under `docs/evidence/redirects-20261216/`.
- No source diff from an external CLI agent was found in the checkout. No commits, reset, cleanup, checkout, builds, tests, database actions, network calls, signing, trading, or deployment were performed for this reconciliation.
- A `nerau research` process (PID 1803) was already running from `/home/kiki/.config/nerau`; it was observed and left untouched. The unrelated locked preparation worktree was also left untouched.

## 2. Candidate handback artifact examined

The package at `/home/kiki/OpenBot/Agents/agent-583af691-3aaf-4012-844f-05ad861b42fe/artifacts/nerau-whole-project-review-20261209/` is a historical **Buffey-only** review pinned to the older Nerau HEAD `be4582d3589692989b5e17496e05db65007d41fb`. It is not the current CLI agent's returned source diff/evidence package and is not four-owner acceptance.

The package manifest lists 13 files. Read-only verification found that the 12 non-self file entries match both recorded byte counts and SHA-256 digests. The manifest's own entry is stale: it claims 1,778 bytes and SHA-256 `1def9fc357b00645716403c3a3e89efc470854054c370036e801bb292488746b`, while the current manifest is 1,913 bytes with SHA-256 `555fcb7a88e64006976207200e67d5930bf50752b25c6674d0feb3aaede89bb4`. This discrepancy is unresolved and does not by itself establish why the manifest changed. It does not invalidate the old review's 12 independently matching payload hashes, but the package cannot be certified as wholly self-consistent from its current manifest.

The other located Nerau-named package under `/home/kiki/OpenBot/Agents/` is the November 29 **outgoing** roadmap handoff, not a returned CLI result. The in-repository `docs/cli-agent-roadmap-handoff-20261129.md` is likewise a staged request/return contract, not proof that a separate CLI run completed.

A second bounded recovery pass on December 22 found no candidate CLI return branch or worktree: `git branch -avv` showed `main` at this HEAD plus only the older `feat/autonomous-trading` branch at `ddc6e33`; `git worktree list` showed this checkout and one unrelated locked preparation worktree. The Nerau project thread listing exposed the current project thread and the already-completed handback-artifact checker, with no separate active CLI-return thread. The saved-session index has no additional Nerau handback thread title. These checks do not rule out an artifact in an unlinked external CLI session or machine.

The required return is still missing: exact baseline and changed-file manifest; complete source diff; command, status, and raw receipt evidence; G01–G14 and 205-row disposition; unresolved decisions and side effects. The next action to unblock intake is for the external CLI owner to supply the actual package path/thread and immutable return contents. Do not substitute the December 10 review or December 16 redirect receipts.

## 3. Owner preflight findings (not the formal final review)

Three of the four requested role reviewers returned read-only preflight dispositions on this checkout:

- **Kenny / integration: HOLD.** No valid handback; no G02/G03/G05/G06 freeze; the proposed G03 slice is conditional.
- **Buffey / domain and operations: HOLD.** Synthetic evidence does not prove observation, durable restart recovery, paper performance, or live readiness. Preserve continuous risk/exit behavior; do not infer wallet-wide balance completeness or restart safety.
- **TroyHunt / security: HOLD.** G03 and G05 semantics and G02 lineage remain unsettled; G06 actual target, producer/dispatcher, principals/ACLs, bypass exclusions, and claim-specific provenance are unavailable.
- **Napoleon / engineering: HOLD.** G03 can be implemented as a pure model record after semantic and fixture decisions, but its parser will not authenticate simulation coverage. The accounting and recovery boundaries remain unproved. His proposed new validation budget is exactly two test commands: the named model tests ordinary, then race-enabled.

These are useful preflight notes, not a formal whole-tree acceptance. After the actual handback is received, all four owners must review the same reconciled revision and its complete change/evidence set. Historical December 10 findings should be rechecked against current source rather than treated as current defects.

## 4. Gate-freeze disposition

No gate is advanced, no 205-row decision is changed, and no policy contract is frozen by this document. The current gate states remain as recorded in `ROADMAP.md` and the unchanged source ledgers.

- **G02 — OPEN / not freeze-ready:** the authorized owner must supply the bounded immutable historical population, identity, cutoff, completeness proof, and lot/basis/fee/rent lineage. Unknown holdings stay visible and held.
- **G03 — OPEN / not freeze-ready:** the contract owner must decide account roles and pre-response request formation, empty request policy, order/multiplicity, closure representation, limits, and source responsibilities. Parent flags or matching lists cannot authenticate actual route coverage.
- **G05 — OPEN / not freeze-ready:** Kenny and Buffey must settle finalized gross-flow components, fee/tip/rent ownership, reserve generation/release, quantity/tolerance, time attribution, failure costs, and daily-loss window semantics. Synthetic arithmetic examples are not runtime provenance.
- **G06 — OPEN / not freeze-ready:** typed-only and raw/import claims remain distinct. Actual target/schema, admitted actors and dispatchers, principal/ACL/ownership facts, bypass exclusions, and observed claim-specific provenance are missing. Preserve the W7 monitored-exit dispatcher and distinguish JSON payload bytes from encoded JSONB parameter bytes.

## 5. Conditional small-slice candidate and proposed finite budget

The smallest candidate remains a pure `SimulationCoverageV2` record branch, **only after** handback reconciliation, four-owner review, an accepted G03 contract, independent literal fixtures, and an explicit owner assignment:

- `internal/model/simulation_coverage.go`
- `internal/model/simulation_coverage_test.go`

The boundary excludes consumer/trust resolution, storage integration, route activation, signing, accounting, and unrelated changes. A record parser cannot establish that the required accounts were independently requested or observed.

Suggested validation allowance for that future two-file slice (a proposal, not yet exercised) is exactly two test commands:

1. One ordinary run of only `TestSimulationCoverageV2LiteralAndPresence` and `TestSimulationCoverageV2MalformedUnsupportedAtomic` in `./internal/model`.
2. One race-enabled run of those same two newly scoped tests.

Both commands must be run offline (`GOPROXY=off` and `GOSUMDB=off`), with `GOMAXPROCS=1` and a disk-backed Go build cache. Format only the two assigned files before these two test runs; do not count the formatting action as a test command.

No `go test ./...`, `go build ./...`, provider or database test, cache-reuse workaround, or rerun of the exhausted G01 command set is included. Exact executable/version, the two command lines and exit statuses, disk-backed cache path, receipt location, and any separate build requirement must be recorded with the post-handback assignment before execution. This proposed test budget would validate only those new tests; it would not meet the repository-wide Definition of Done or promote project readiness.

## Stop condition

Stop here until the actual external CLI return is supplied and reconciled. Preserve all current dirty files and artifacts. If the handback cannot be located, the user or external CLI owner must provide its exact path/thread or deliver the return package; no synthetic handback, gate freeze, implementation, or test result may be claimed.
