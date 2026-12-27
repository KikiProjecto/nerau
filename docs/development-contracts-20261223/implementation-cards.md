# Next implementation cards — proposals, not grants

December 23, 2026 · parent-owned research output. No implementation or validation
is authorized by this file. The current task remains research-only.

## 1. Selection and ownership protocol

Return **one** selected card, not "all cards": accountable author, exact file
allowlist, baseline/diff identity, independent literal positive/fault oracles,
reviewer, exclusions, finite validation/effect budget and first-failure stop.
Kenny, Buffey, Napoleon and TroyHunt below are requested future roles, not people
who reviewed or approved this packet. Actual missing facts remain UNKNOWN.
Preserve current signing refusal, risk caps, required missing-data rejection,
exit continuity, spent fences and accounting holds. No paid/GMGN/EVM path.

The [seven-phase dependency plan](/home/kiki/Developments/nerau/docs/research-expansion-20261223/synthesis.md:236)
remains the roadmap. These cards make its next branches smaller, not parallel
permission to edit shared production files. One writer owns each shared path;
complete/review one slice before releasing it to the next.

## 2. Proposed immediate independent choice

### T1 — test-only paper partial-capture reporting (recommended candidate)

**Why first:** this is a bounded local assertion gap independent of unknown
G02/G03/G05/G06 policy, not a retry or diagnosis of the source-origin attempt.
It does not close the external CLI handback or authorize the formal review.

- **Prerequisite:** user/path coordinator selects this exact slice and returns
  an explicit fresh budget; test author and independent literal reviewer named.
- **Only proposed new path:**
  `/home/kiki/Developments/nerau/cmd/nerau-paper/partial_capture_contract_linux_test.go`.
  No collector/production modification or new runner.
- **Proposed single top-level selector:**
  `TestFollowup20261223PaperPartialCaptureContract`, no subtests. Scope its body
  to one successful capture case and one populated-capture-plus-error case.
- **Positive oracle:** one inert collector call; exact independent complete
  bytes including frame terminators; existing HOLD 20; exact expected three
  synthetic journal frames. No provider/network/account access.
- **Fault oracle:** one inert collector call returns populated capture plus
  error; existing FAIL 30; every financial field present and null; only the
  exact opening frame, no partial suffix/action or state claim. Test success
  means these nonzero command outcomes are correctly asserted.
- **Review:** compare independent fixture/oracle bytes with the owned diff;
  expected output must not come from the helper under test.
- **Ceiling proposal, NOT granted:** one new test file, one format write/check
  pair; at most two exact-selector Go invocations, ordinary then race only if
  ordinary passes; no retries. Exact argv/tool/baseline/resources/isolation and
  artifact paths are frozen by the later grant, not left to an adaptive runner.
- **Stop:** first failure/timeout/skip/mismatched count, unexpected external
  effect, production edit, missing cache/tool or identity mismatch. No download,
  replacement wrapper, transferred unused run or expanded selector.

**Alternative, not additional authority:** existing B2 cleanup-constructor-error
proposal in the prior synthesis. Do not run T1 and B2 under one two-run ceiling.

## 3. New contracts converted into later owner-bounded branches

| Card | Exact proposed write boundary / owner | Prerequisite decision | Positive/fault completion boundary |
| --- | --- | --- | --- |
| D0 diagnostic policy, docs only | Parent routes decisions from [diagnostic contract §6](/home/kiki/Developments/nerau/docs/development-contracts-20261223/diagnostic-contract.md:230). | Security/operator select allowed code/stage/status/amount, fixed Error compatibility and cancellation-identity rule. No real logs or credentials sought. | One explicit policy revision and literal expected event membership; unknown sink/ACL/retention stays unknown. |
| D1 one nonsecret fallback event | One exec owner: existing `internal/exec/fees.go`, `internal/exec/solana.go`, narrowly existing `internal/exec/solana_test.go`, proposed new `internal/exec/fee_diagnostic_contract_test.go`. | D0 and separately scoped code/test authority. Choose code-only+typed-status assertion OR safe fixed status text; not cumulative alternatives. | Socketless 200 floor=200000; 503/302 fallback=5000000, exact enumerated scalar event, transport/body-close counters, zero redirect/sign/send. Read error wins over status; unknown formatter not invoked. Preserve numerical/read-prefix/fallback/cancellation behavior. No global-handler or sibling-Jupiter cleanup. |
| I0 operator policy, docs only | Parent routes [operator decisions](/home/kiki/Developments/nerau/docs/development-contracts-20261223/operator-intent.md:199). | Enrollment/adoption witness; real sender/delegation; issued message/session/action lifetime; replay retention and render policy. Existing staged L1/no-op/ABA semantics retained. | Distinct chosen policy/profile with literal O1–O16 applicability. No invented default TTL or all-sends-stopped acknowledgment. |
| I1 pure operator value | One model owner; proposed new `internal/model/operator_intent.go` and `_test.go`. | I0 and original `AdmissionSettings` reuse. | Pure shape/state validation and literal revision/expiry/overflow cases; no second authority/counter model, storage, bot or signer capability. |
| I2 enrollment/atomic control | One settings owner; exact existing `internal/store/settings.go`, proposed new `internal/store/operator_intent_test.go`; coordinate existing initializer in `internal/store/admission.go`. | I0/I1, one accepted persistence interface, separately chosen migration path if needed. | No implicit reenrollment from absence; one intent effect/replay readback; unknown commit no retry. Schema/actual-target proof is separate; no renumber/reuse of frozen 0002. |
| I3 controller binding | One Telegram owner; existing `internal/telegram/bot.go`, proposed new `internal/telegram/operator_intent_test.go`. | I2 accepted port and explicit legacy-panel compatibility. | Server-issued actor/message/session/revision binding; exact inert Answer/Edit counts, context cancellation and no mutation retry after delivery failure. No polling/research-quota/KOL expansion. |
| S0 G03 freeze, docs only | Kenny/contract owner returns SC01–SC13 in [simulation worksheet](/home/kiki/Developments/nerau/docs/development-contracts-20261223/simulation-evidence.md). | Required request roles/universe before response; empty/order/multiplicity/presence; profile/source/compatibility/registry responsibilities and independent literals. | An explicit adopted contract, not this proposal. No synthetic "echoed" account keys or inferred observed-zero/complete CPI trace. |
| S1 pure coverage value | One model owner; proposed new `internal/model/simulation_coverage.go` and `_test.go`. | S0; independent literal payload and digest frozen before encoder implementation. | Strict/atomic parse, list/presence/limits selected by owner. Zero RPC/sign/fence/send. Existing V1/codec bytes unchanged. No source authenticity or G04 clearance from syntax. |
| S2 inert presence-aware adapter | Exact source/test paths UNKNOWN until adapter owner returns minimal profile seam; no dependency cache edit. | S0/S1, G04 source/trace policy and SC13 compatibility. | Independent missing/null/zero/variant raw envelopes; bind frozen request/options and full cardinality. Unsupported trace refuses. No real transport, silent dependency upgrade or route activation. |
| L0 inventory/exit policy, docs only | G02/G05/domain owners use [lot/exit decision tables](/home/kiki/Developments/nerau/docs/development-contracts-20261223/lot-exit-contract.md). | Included account/program/asset scope, raw lot generation/basis lineage, partial/unknown treatment and pending/peak-gap policy. | Explicit decision with lineage exclusions. Deposits/equal replacement/one ATA zero cannot silently grow/rebasis/close a lot. No arbitrary account sweep or invented price/PnL. |
| L1 exact-lot/exit values and inert port | Exact proposed paths assigned only after L0; coordinate `internal/model/order.go`, `internal/exec/solana.go`, `internal/pipeline/positions.go` owners without concurrent writes. | L0, accepted supported semantic version and lineage. | Compare frozen intent, builder input, outcome and accounting in raw units; partial/unknown retains obligation; old generation cannot affect reopened mint. Existing full-lot/V1 zero-rent refusal remains. |
| R0 recovery-first/cutover design | Integration owner finalizes [recovery contract](/home/kiki/Developments/nerau/docs/development-contracts-20261223/recovery-cutover.md); docs only first. | All writer reachability mapped, G02/G03/G05/G06 choices and actual-target facts supplied as applicable. | Inert construction barriers; complete staged inventory before clearance; one selected backend. No claim that settings reads or DB constructors are harmless. |
| R1 atomic application cutover | Exact multi-file set UNKNOWN until R0 selects its minimal closed lifecycle boundary; not one opportunistic caller edit. | Reviewed interfaces and matching writer/owner/recovery/admission contracts; explicit separate implementation grant. | Entry, autonomous exit, emergency flatten, fee-only/unknown, accounting close, repair and loss/admission coherent; zero competing legacy financial writes. Manual exit currently not registered; new command requires new scope. |

Paths in the table denote proposed work boundaries, not deliverables created by
this research. New migrations, sender seams and unsupported record versions
must be concretely selected before code; UNKNOWN is not permission to improvise.

## 4. Dependency order and independently observed counters

1. Obtain actual CLI handback and reconcile exact baseline/diff/evidence; only
   then request four-owner whole-changed-tree review. Do not call research its
   substitute. Independent test design can proceed without falsifying this gate.
2. Freeze owner inputs, separate normative choices from actual target facts,
   and select at most one independent small card or pure value slice.
3. Source/intent/lot contracts precede backend-dependent integration. Model,
   Telegram and pipeline shared paths are sequential, never a parallel swarm.
4. Recovery barrier must finish all inventory pages before any admission/sign/
   dispatch capability is released. A later-page failure cannot publish partial
   clearance. Already due risk/exit obligations remain visible, not discarded.
5. Persisted application positive sequence precedes crash/fault schedules:
   clean A→clean B, fresh owner generation, paused buys, same lot and one fake
   exit; independently observe every order/fence/send/accounting/close.
6. Fault schedules separately observe unknown send, lost committed reply,
   stale owner, fence replay, missing later page and peak gap. A reached send
   remains send=1 even if verified/accounted=0; no replay yields send=2.
7. Lawful observation, causal costed paper, workload/SLO, packaging/platform and
   current-tree DoD follow their own gates. No live or funded stage is incidental.

For monetary examples, a fixture PASS can establish arithmetic on **supplied**
components, not their true origin or an adopted policy. No price, fill, fee,
rent, basis, ownership, completeness, unknown loss time or actual principal may
be filled in from an optimistic default to meet a test oracle.

## 5. Required future validation grant — empty until supplied

Every selected card must return: tool/compiler path and identity; complete
source/test/fixture membership and hashes; exact selectors/argv/modes; explicit
network/credentials/DB/process exclusions; command/attempt/time/resource limits;
observer counters; disk-backed scratch/cache paths; evidence memberships; first
failure stop and named reviewer. All inner commands count, even through wrappers.

This packet grants **zero** Go/build/test/vet/formatter/project-validator or
runtime attempts. Historical G01 nine commands, advisor 2/2 and the stopped
source-origin scope remain spent/closed. No reuse, subdividing, retry, race
transfer, timeout extension, cache-based replay or disguised equivalent run.
Before any later approved build, check live RAM/disk, keep large caches off
RAM-backed `/tmp`, limit parallelism, and stop rather than provision silently.

The final current-tree `go build ./...` and `go test ./...` obligation remains
unmet by this research. It needs a distinct legitimate scope, not a rebranded
spent command. Test-ready, paper-ready, release-ready and live-ready are separate
claims supported only by their actual accepted evidence.
