# Which accounts did the simulation cover?

[C11](../scenarios.md#c11--simulation-coverage--01-05-08a) · [Open G03 decisions](../../g03-simulation-coverage-decisions-20261215.md) · [Task 01](../tasks/plan.md#wp00-decision-packet)

**A complete reply can answer the wrong question.** Suppose the resolved message contains `[B,C,A]` and the route requires `[A,B]`. A request for `[A,X]` can return two ordinary account values while leaving B unobserved. A request for `[A,C]` stays inside the message and still omits B. Derive the required roles from the route before looking at either reply.

## What the node can return

The [Solana schema](https://solana.com/docs/rpc/http/simulatetransaction) allows nulls. The implementation below is the [project's pinned Agave revision](../../semantic-route-contract-20261127.md#rpc-impl). The findings describe source code. No node was contacted.

1. The [simulation handler](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs#L4116-L4168) compares the number requested with the number of message accounts. A failed simulation can produce one null per request. On success the handler indexes simulated accounts by public key and iterates the requested addresses. Repeating a key can read the same entry twice.
2. [get_encoded_account](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs#L2580-L2601) calls the [account resolver](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc/account_resolver.rs#L6-L14). If the key is missing from the simulated map, the resolver tries the bank. This is why X can have a value. The result does not carry a per-item assertion that the simulator changed X.
3. The `accounts` response follows the request. A balance by message index needs a separate lookup. For balances `[8,2,11]` in message order `[B,C,A]`, the two roles `[A,B]` map to indexes `[2,0]` and values `[11,8]`. Taking the first two entries gives `[8,2]`. An instruction may refer to A twice without creating a second account observation.

## What the examples measure

The [37 examples](cases.json) specify both expected outcomes independently of the [comparison code](probe.py). Each row replaces fields in a common baseline. The profiles are synthetic. `pair` requires A then B, `conditional` depends on a separately supplied fact about C, `repeated` specifies A twice then B, `zero` is the only named exemption, and `native` requires A and transient N. Message `m1`, slot floor 800 and a required movement are fixed assumptions. The test symbols are neither addresses nor signed data.

An observation records its expected key, request index, evidence identity and state. These are independent test witnesses. An actual response may lack them. `position` assumes an accepted ordered source, `occurrence` assumes independently proven request indexes and distinct evidence identities, and `none` supplies neither. Two equal account bodies with the same owner can be exchanged with no visible change. No algorithm that inspects only those bodies can detect the exchange. The reversed contradiction case includes a witness to the mismatch.

| Candidate rule | Match | Known refusal | Missing evidence | Representation on hold |
| --- | ---: | ---: | ---: | ---: |
| Nonempty unique request, exact positions | 4 | 18 | 14 | 1 |
| Named exemption, explicit occurrences, independently mapped replies | 7 | 13 | 16 | 1 |

`match` means the example satisfied the illustrated checks. No outcome confers approval or qualifies a source. Six rows distinguish the proposals. The second proposal matches `named-zero`, `repeated-proved` and `reversed-proved`. It still holds `collapsed` and `repeated-unproved` for missing evidence and rejects `repeated-reuse` for a reused identity. The first proposal refuses all six on shape or order.

The [ten checks](results.txt) include two exhaustive comparisons in small, fixed sets.

* All 16 ordered two-key requests over A, B, C and X fit the count limit. Nine use message keys, six use distinct message keys, two contain exactly A and B, and one follows the required order. These counts depend on the chosen example universe.
* With request `[A,A,B]`, there are 125 ordered triples over five possible returns. Those choices are two distinct A observations, B, a reused A observation and null. Exactly six permutations carry all three distinct occurrences under the second proposal. The first refuses the repeated request before matching responses.

The remaining checks cover missing versus measured zero, type and integer bounds, missing inputs, unchanged fixture data and a contradiction after a null. A known error with two nulls fails at the simulation step. An absent error field leaves the result unknown. A present empty trace cannot establish the required movement in these examples.

## Decision to return

I recommend the unique, nonempty positional profile for the first review. It requires fewer independent facts. A legitimate route needing repeated observations or no observations would remain unsupported. The alternative requires a named exemption or independent occurrence evidence that the examined response alone does not establish. Kenny and the contract owner still need to choose and freeze each rule.

| Owner input | Example that distinguishes the decision | Evidence the implementation would need |
| --- | --- | --- |
| Role derivation and exemptions | Required B missing even though A returned. C omitted with a proven false condition versus no condition. | Bind the route, message, resolved indexes, guards and selected roles to a request before observing the response. |
| Return association | Two indistinguishable bodies, reversed independently identified replies, one reused item. | Specify the trusted positional source or an independent key, index and occurrence witness. Preserve original order. Never repair an ambiguous reply. |
| Transient accounts | Missing N, zero balance, and a separate close witness all have different limitations. | Bind the prestate, creation, authorized destination, movements and reserve release. Even with a witness, the six fields have no explicit closed state. Decide representation or exclude that profile. [Target token closure](../../semantic-route-contract-20261127.md#5-candidate-instruction-grammar-active-swap-allowlist-remains-empty) remains unsupported. |
| Limits and responsibilities | A syntactically short request can exceed the resolved message length. | Specify per-profile count, bytes, depth, time and trace limits, the request builder, source verifier and resolver. Exercise the approved boundaries in [WP04](../../next-phases-20261215/foundation.md#wp04) and WP05. |

The [parent](../../../internal/model/simulation.go) checks reference syntax. The [private stage](../../../internal/exec/journal_stage.go) retains its unavailable validator. This study supplies no wire bytes, golden digest, implementation of `SimulationCoverageV2`, program policy, route approval or acceptance of S01–S04. The production tests in the [decision note](../../g03-simulation-coverage-decisions-20261215.md#proposed-implementation-boundary) remain unrun.

## Evidence

The [scope](scope.json) identifies the inputs, source references, original rows, exact isolated command and expected names. The [receipt](receipt.json) records exit 0, empty stdout, the verbose [stderr](results.txt) and unchanged input hashes. The [tests](test_probe.py) used only these symbolic inputs in a private network namespace. Check the saved files from this directory with `sha256sum -c SHA256SUMS`. The [checksum list](SHA256SUMS) covers the whole package except itself.
