# G03 simulation coverage decisions — December 15, 2026

**Open.** Kenny and the contract owner need to specify which accounts an
independent simulation must observe and how to match each result to its
request. The [offline self-test](offline-self-test-20261214.md) exercises a
simulated trade in memory. It supplies no account coverage evidence.

The [independent C11 study](test-readiness-20261215/simulation/README.md)
tested 37 symbolic examples against two proposals. Ten checks passed. Six
examples distinguished the proposals. Neither proposal has been adopted.

## What the existing code proves

The [semantic contract](semantic-route-contract-20261127.md#supporting-digest-payloads-and-nested-facts)
at lines 248–250 and 267 declares `nerau/simulation-coverage/v2`. Its six
required fields, in order, are `Version` (the string `"2"`),
`RequestedAccountKeys`, `ReturnedAccountKeys`, `AllRequiredAccountsPresent`,
`InnerTracePresent` and `UnitsConsumedPresent`. No field is optional. Which
accounts a given route must request is a separate, unresolved question.

| Contract requirement | Current source | Missing evidence or decision | Owner |
| --- | --- | --- | --- |
| Resolve `SimulationV2.CoverageDigest` to the canonical record (lines 205, 248–250). | [SimulationV2](../internal/model/simulation.go) (41–45, 73, 221) checks digest syntax and stores the reference at zero-based index 16. [Tests](../internal/model/simulation_test.go) (76–112) check spelling and binding. | No `SimulationCoverageV2` type, parser or resolver exists. A well-formed digest can refer to unavailable bytes. | Kenny defines the profile. Buffey implements it after approval. |
| Preserve request order and verify complete returns (line 267). | The [generic codec](../internal/model/semantic_codec.go) (127–148, 254–274, 372–390) limits and hashes canonical arrays. It has no account matching rule. | Define required and optional roles, empty requests, return order and repeated keys. | Kenny and the contract owner |
| All three presence flags must be true (lines 267, 520–525). | [SimulationV2](../internal/model/simulation.go) (33–46) checks `UnitsConsumedKnown` and other parent flags. [State delta](../internal/model/simulation_state_delta.go) (3–16) checks two references. | Identify who verifies account results, the inner trace and measured units against the same request. Parent flags and delta hashes cannot establish these observations. | Kenny and the source owner |
| Resolve `COVERAGE` to this kind and domain from an independent source (lines 349–358, 512–525). | [Prerequisite facts](../internal/model/prerequisite_facts.go) (17, 23–25, 39–43, 65–73) recognize the kind and validate reference syntax. | Bind the actual bytes, source policy, final message, request and returned context. A different URL alone cannot prove independence from the builder. | Kenny and the source owner, with TroyHunt reviewing G04 |

## Decisions before implementation

`A` and `B` denote distinct account keys. Each example shows the request
followed by the return. The strict column reflects TroyHunt's
[unadopted option A](security-completion-plan-20261129.md#61-typed-graph-and-policy-activation--g03g04).
Neither column has been adopted.

| Case | Strict option | Alternative requiring explicit evidence |
| --- | --- | --- |
| Empty `[] → []` | Reject every empty list. | Permit two explicitly present empty lists only for a named profile independently shown to require zero accounts. All three flags must still be true. Missing or null lists never qualify. |
| Reordered `[A,B] → [B,A]` | Reject any index mismatch. | Permit an adapter to map results into request order before encoding only when each observation independently identifies its requested occurrence. Retain the original association. An unkeyed or ambiguous response cannot be repaired. |
| Repeated `[A,A,B] → [A,A,B]` | Reject any repeated request or return key. | Allow specifically declared repeated requests only with one matching observation per occurrence. Reject an extra return, a collapsed occurrence or a reused observation. Instruction aliases give no such permission. |

Kenny must also specify how the route determines the request **before** seeing
the response. For example, if `B` is optional, define when it may be omitted
from the request and who establishes that condition. Once requested, a missing
`B` in `[A,B] → [A]` is `UNKNOWN` under every option. Two matching lists
`[A] → [A]` cannot prove coverage if the route required `B` in the first place.
Never sort, deduplicate or infer a successful observation from a key alone.

An absent required observation is `UNKNOWN`. Malformed records, unsupported
variants and known contradictions are `REJECT`. Neither permits signing.
Missing, false or non-boolean presence flags cannot validate a descriptor.
An observed zero unit count differs from a missing measurement. The
[S01–S10 cases](semantic-route-contract-20261127.md#10-adversarial-acceptance-matrix)
still require separate proof of the complete workflow.

## What to decide from the examples

1. **Request membership.** With message `[B,C,A]` and expected route `[A,B]`,
   asking for `[A,X]` can yield a bank value for X. Asking for `[A,C]` stays
   inside the message and still omits B. Require independent message membership
   and route coverage before considering response length. The [node source
   review](test-readiness-20261215/simulation/README.md#what-the-node-can-return)
   explains why both checks matter.
2. **Order and repetition.** Review the unique, ordered profile first. If a
   supported route requires repeated observations, identify which source
   supplies independent evidence for each occurrence. A repeated lookup of
   the same stored value supplies no such proof. The [comparison](test-readiness-20261215/simulation/README.md#what-the-examples-measure)
   distinguishes reused evidence from independent observations.
3. **Closure.** Specify how to represent proven closure of a transient native
   account, or exclude such routes. Missing state, a measured zero and proof
   of a close instruction have distinct meanings. The [six fields](#what-the-existing-code-proves)
   alone do not distinguish them. Preserve the existing refusal of target
   token account closure.

Return these decisions with the [remaining obligations](test-readiness-20261215/simulation/README.md#decision-to-return),
including optional and empty requests, resource bounds and source ownership.

## Proposed implementation boundary

Under [WP04](technical-completion-plan-20261129.md#wp04--complete-pure-v2-record-graph-starting-at-simulationcoveragev2),
Kenny must record the selected rules, source responsibilities, limits and
exact scope. Freeze independently derived literal bytes, digests and expected
failures before implementing the encoder. A changed schema requires a new
version and domain. Preserve the generic codec, existing profiles and fixtures.

After approval, Buffey's proposed scope is `internal/model/simulation_coverage.go`
and `internal/model/simulation_coverage_test.go` only. Napoleon reviews
engineering and TroyHunt reviews the semantics. Both proposed tests are
**unimplemented and NOT RUN**.

- `TestSimulationCoverageV2LiteralAndPresence` would check the independent
  literals, digest, field order, flags and approved account examples.
- `TestSimulationCoverageV2MalformedUnsupportedAtomic` would check invalid keys,
  disallowed list cases, wrong types, missing or extra fields, nulls, duplicate
  or aliased object keys, unsupported versions, trailing data and resource
  limits. Failure must leave the receiver unchanged.

This decision note changes no runtime behavior or acceptance row. The
[roadmap](../ROADMAP.md#gate-by-gate-closure-map) keeps G03 open and reserves
trusted simulation and route approval for G04.
