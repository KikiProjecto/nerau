# G03 simulation-evidence decision worksheet

December 23, 2026 · Research proposal only · Parent-owned report.

**New output:** the distinction between an account request, a returned array
position, observed account existence, typed value presence, and accepted semantic
coverage is made explicit below. This is not a frozen `SimulationCoverageV2`
contract, a code change, a test execution, or permission to simulate/sign/send.
The active route set and Jupiter V1 pre-sign refusal stay unchanged.

## 1. Evidence hierarchy and scope

- **S / source fact:** observed exact local source or dated local plan.
- **D / documentation fact:** public primary documentation, accessed December
  23, 2026. Current web prose is not a pin of this machine's RPC implementation.
- **I / inference:** consequence conditional on a future consumer taking the
  described shortcut; not a reproduced Nerau incident.
- **P / proposal:** future design or test oracle, not an adopted policy.
- **U / owner input:** no decision/evidence supplied; dependent implementation
  remains held.

Inputs are the existing narrowed [synthesis](/home/kiki/Developments/nerau/docs/research-expansion-20261223/synthesis.md),
[semantic route contract, lines 246–288](/home/kiki/Developments/nerau/docs/semantic-route-contract-20261127.md:246),
[technical plan WP04](/home/kiki/Developments/nerau/docs/technical-completion-plan-20261129.md:239),
and [security plan option A](/home/kiki/Developments/nerau/docs/security-completion-plan-20261129.md:158).
These plans disagree with no current grant: G03 semantics still require their
owner's decision. Neither research nor a complete descriptor activates G04.

The local cache directory says `solana-go@v1.25.0`, matching the dependency
selected in [go.mod](/home/kiki/Developments/nerau/go.mod:8). Its exact file bytes
were inspected, but this pass did not run module verification, obtain published
module bytes, or authenticate cache-to-upstream equivalence. The cache's local
encoding regression tests are not Nerau test receipts and were not executed.

## 2. What exists, versus what a future consumer still needs

| Boundary | S: current source | Not established by that fact |
| --- | --- | --- |
| Outer simulation value | [simulation.go:9–49](/home/kiki/Developments/nerau/internal/model/simulation.go:9) requires version 2, confirmed request commitment, both simulation flags false, success/units/fee-known flags true, well-shaped references, context floor and inclusive block-height comparison. | A source actually returned those values; explicit RPC-field presence; referenced record availability; current approval or runtime trust. |
| Canonical parse | [simulation.go:109–234](/home/kiki/Developments/nerau/internal/model/simulation.go:109) demands the 21-element array, scalar kinds, canonical integers and exact re-encoding. | Resolution of `CoverageDigest`, `TraceDigest` or `StateDeltaDigest`, or actual economic correctness. |
| Existing literal tests | [simulation_test.go:14–159](/home/kiki/Developments/nerau/internal/model/simulation_test.go:14) declares golden, boundary, invalid-value, field-binding and atomic parse cases. | A fresh execution result, a coverage descriptor, RPC adapter acceptance or complete-profile proof. |
| Prerequisite facts | [prerequisite_facts.go:23–73](/home/kiki/Developments/nerau/internal/model/prerequisite_facts.go:23) has source/kind/scope/context/retrieval and facts digest; chain requests require explicit option pointers. | Accepted source, independent request origin, referenced bytes, temporal coherence or truthful coverage. |
| Account existence | [account_state.go:12–24,65–79](/home/kiki/Developments/nerau/internal/model/account_state.go:12) refuses missing Body; measured-null has a nonnil Body with Present=false and no account. | That a requested response really contained the null or that null is permitted for a particular route role/phase. |
| Coverage descriptor | WP04 proposes only new `simulation_coverage.go` and `_test.go`; current model directory has no such file/type. | No production coverage API exists merely because the ordered payload is documented. |

The context/height zero cases in the existing model are representable typed
values, not proof of a measured genesis slot, known current height or fresh
observation. A future adapter must establish required raw presence before
constructing an otherwise valid typed descriptor.

## 3. New request-to-response mechanics map

**S:** local [simulateTransaction.go:95–131](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/simulateTransaction.go:95)
defines request options for commitment, minimum slot, inner instructions and
returned accounts. At [lines 151–184](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/simulateTransaction.go:151),
the method builds a configuration map; false booleans are omitted, nonempty
commitment is sent, a nonnil minimum-slot pointer is sent even for zero, and
nonempty/default account encoding plus the caller's address list are retained.
No raw request receipt is created by those statements alone.

**S:** its [response declaration, lines 27–75](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/simulateTransaction.go:27)
contains `Accounts []*Account`, `Err any`, `Logs []string`, pointer units/fee,
and `InnerInstructions []InnerInstruction`. The account bodies have owner,
lamports, data and flags, **not the requested account's address**:
[types.go:368–386](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/types.go:368).

**I:** a future `ReturnedAccountKeys` value cannot honestly be called an
independently echoed identity list just by copying requested keys. Positional
association may be a legitimate accepted-RPC contract, but it must be recorded
as such, with the original ordered request and exact returned cardinality. It
cannot prove the provider returned the requested truth or that the request
included all required roles. Selecting the request universe after inspecting a
response would make an equality check circular.

**S:** [types.go:30–37](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/types.go:30)
uses scalar `uint64` for context slot. [jsonrpc.go:416–440,749–763](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/jsonrpc/jsonrpc.go:416)
decodes the RPC result via the dependency's JSON unmarshal path. There is no
separate raw-presence member on these response declarations. Do not claim a
specific malformed-response experiment from inspecting these types.

**I:** a typed-only result cannot independently attest whether every required
raw member was present. In particular, a nil interface is not an independent
`err`-member-presence receipt, and a scalar zero is not a slot-presence receipt.
A nonnil units pointer holding zero can represent a known zero; a nil pointer
does not distinguish omitted from explicit null. Empty slices, nil slices and
`omitempty` reserialization must not be promoted to equivalent source facts.
A consumer needs the accepted distinction before its first decode, not a
presence flag guessed later from a reconstructed JSON document.

**S:** [internal/source/http.go:166–205](/home/kiki/Developments/nerau/internal/source/http.go:166)
has a separate bounded whole-body duplicate/case-alias scanner before typed
source decoding. It is private to that path. Its existence does not cover the
Solana dependency's JSON-RPC result decoder and does not itself validate a
source's truth or a complete simulation request. This is a path distinction,
not a proposal to modify a dependency cache or copy old validation effects.

## 4. Public primary reference limits

**D / R1:** Solana's current `simulateTransaction` reference describes optional
account, inner-instruction and compute fields; null results and returned context
must be handled. It distinguishes blockhash replacement from signature checks.
**P:** Nerau must explicitly bind the effective request and classify absent,
null and present values before constructing success flags. Documentation does
not select Nerau's empty-list, role, closure, freshness or source-trust policy.
No RPC call or cluster-compatibility experiment was performed.

Reference R1, accessed December 23, 2026:
`https://solana.com/docs/rpc/http/simulatetransaction`

The documentation page is moving and was read through the research tool. No
full response-body hash, archived revision or deployed runtime pin is claimed.
The exact local cache bytes above are a separate reference class.

### Static trace-encoding compatibility obligation — not a reproduced failure

**D / R1:** the moving page currently describes `innerInstructionsEncoding`
(`json` or `jsonParsed`), says that option is available from Agave v4.5, and
says earlier nodes ignore it and return parsed form. Parsed and partially
decoded instructions use program/account addresses; compiled instructions use
indices. It describes nullable `u32` `stackHeight`. These are documentation
claims, not this machine's node-version or returned-trace evidence.

**S:** the exact installed SDK options at
[simulateTransaction.go:95–117](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/simulateTransaction.go:95)
have no `InnerInstructionsEncoding` member. Its request serialization at
[151–184](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/simulateTransaction.go:151)
sends `innerInstructions=true` but no encoding selector. The result's
`[]InnerInstruction` resolves to `Instructions []CompiledInstruction`, with
numeric `ProgramIDIndex`, numeric `Accounts` and a nonpointer `uint16`
`StackHeight` at
[types.go:286–309](/home/kiki/go/pkg/mod/github.com/gagliardetto/solana-go@v1.25.0/rpc/types.go:286).

**I/P:** requesting a trace therefore cannot itself establish that this SDK
represents every returned trace variant without loss. A future adapter must
bind the admitted node/profile and effective response shape, retain required
presence, and refuse an unsupported variant; merely receiving a nonempty typed
slice is not complete CPI coverage. Missing parsed-only fields must not become
compiled zero indices. An address-string/numeric mismatch and nullable/wider
stack height need independently literal decoder expectations. No decoder was
executed, no actual malformed response observed, and no deployed compatibility
failure or exploit is alleged. Upgrading dependencies or editing the module
cache is **not** authorized by this observation.

The moving reference also contains commitment/finality prose not adopted by
this report. Existing `SimulationV2` still requires `confirmed`; no equivalent
finality assumption or request-policy change follows from a current web page.

## 5. Owner decision table — every row remains unadopted here

| ID | Required decision / evidence | Alternatives or distinction to resolve | Dependency / no-guess boundary |
| --- | --- | --- | --- |
| SC01 | Meaning of `ReturnedAccountKeys` | Positionally associated request keys versus separately identified observations; neither is an authenticated echo by default. | G03 + RPC adapter/source-policy owner. Do not invent provider identity fields. |
| SC02 | Complete required request universe | Exact roles chosen from the accepted message/program/account closure **before** response; required and optional roles explicitly listed. | G03/G04. Equal lists of one irrelevant account are not complete coverage. |
| SC03 | Empty request and response lists | Adopt proposed strict option A, or specify legitimate empty contexts with explicit applicability. | Kenny/contract owner. Empty equality alone never proves safety. |
| SC04 | Repeated requested addresses | Nonempty unique option A versus a concrete multiplicity-aware request profile. | G03. Do not sort/deduplicate or confuse repeated instruction indices with request-list multiplicity. |
| SC05 | Required presence meaning | Result slot observed versus account body exists; pre-state and post-state roles can have different existence requirements. | G03/G04. A measured null is not a missing response, nor automatically a permitted route account. |
| SC06 | Inner trace | Explicit requested/returned field versus decoded complete CPI closure; whether empty trace is allowed for the exact profile. | G03/G04. Logs/return data do not replace supported trace decoding. |
| SC07 | Units and fee presence | Known zero, null and omission; exact origin of any separately obtained fee fact and its identity/context binding. | G03/G05. Do not infer fees from consumed units or promote an optional RPC capability to measured availability. |
| SC08 | Context and request identity | Exact message, blockhash, source/network, effective options and floor; accepted relationship between other prerequisite contexts. | G04. A minimum slot is not a same-slot or same-fork certificate. |
| SC09 | Raw versus typed evidence retention | Admissible transient parse facts and retained normalized records under the selected source profile. | G06/source owner. No blanket mandate to retain forbidden raw responses or full messages. |
| SC10 | Bounds | Applicable record/list/response/graph budgets and their source; compatibility with provider-request limits. | G03/G04. Existing codec bounds are representation ceilings, not measured provider limits. |
| SC11 | Strict lexical acceptance | Account key class (including System program role), exact order, malformed member handling, unknown/duplicate/case-alias fields. | G03. Reuse accepted codec rules without changing older bytes or wallet/mint key semantics. |
| SC12 | Evidence registry ownership | Who resolves canonical coverage/trace/state bodies, checks their kinds and applies accepted administrative revisions. | G04/G06. Caller-created descriptors and matching digests do not activate trust. |
| SC13 | RPC trace/SDK compatibility | Exact admitted compiled/parsed/partially-decoded variants, node/profile capability, effective encoding and nullable/wider stack-height treatment. | G03/G04 + adapter/dependency owner. No implicit SDK upgrade, parsed-to-zero-index conversion, or completeness claim from `innerInstructions=true`. |

Security plan option A is explicitly proposed and unadopted, not the default
selected by this worksheet. This table does not add a new prerequisite to the
already accepted bounded G01 decoder.

## 6. Minimal sequence after an owner freeze — not assignments

1. Owner returns SC01–SC13 applicability and an immutable-enough revision,
   exact supported roles/variants and independent literal examples. UNKNOWN
   leaves the dependent slice held. No target/credential discovery is needed.
2. One author is scoped only to new
   `internal/model/simulation_coverage.go` and
   `internal/model/simulation_coverage_test.go`. Freeze independent payload
   bytes and expected digest first; do not generate expected output using the
   encoder under test. Preserve existing record/codec and V1 fixtures.
3. That value-layer slice validates only selected local structure, ordered
   keys, presence booleans and atomic strict parse. It must not claim to have
   requested accounts or to know the provider's returned values.
4. A later, separately owned presence-aware adapter slice binds a frozen inert
   request to an independently supplied raw response. It supplies no signer,
   route activation, live transport, DB or cached caller-created approval.
5. A later consumer resolves the approved record graph and checks that the
   requested universe was required by the accepted closure, not vice versa.
   G04 trust/semantic simulation remains separate from G03 syntax.
6. Only after the relevant scopes are explicit may a fresh finite validation
   card be proposed. The historical G01, advisor and stopped source-origin
   allowances cannot fund any of these effects.

## 7. Future oracle matrix — symbolic until literals are accepted

A/B/C below are **symbols**, not invented public keys, encoded goldens or a
chosen list profile. Every row is a proposed deterministic offline test.
No implementation, command, run or PASS is claimed.

| Case | Input condition | Independent expected observation |
| --- | --- | --- |
| Closed-profile positive | Accepted request roles A/B, retained order and independently constructed complete source facts. | One fake simulation invocation; exact options/bytes; one accepted value-layer result only; zero sign/fence/send/accounting calls. |
| Missing entire result | Request A/B, omitted/null response value. | No successful coverage result; zero downstream effect. |
| Truncated array | Request A/B, one returned result position. | No zip/repair/coverage claim; zero downstream effect. |
| Extra array position | Request A/B, three results. | No silent truncation; zero downstream effect. |
| Ordered mismatch | Keyed evidence A/B versus B/A, if selected profile uses keyed evidence. | Exact failure, no sorting repair. For unkeyed RPC arrays, do not claim a detectable reorder without another identity observation. |
| Incomplete universe | Caller asks only A while accepted closure requires A/B. | Descriptor syntax alone cannot authorize; consumer rejects missing B even if request/response counts agree. |
| Duplicate request | A/A request. | Outcome frozen by SC04; never derive it from the implementation's behavior. |
| Empty lists | No account request and empty returned list. | Outcome frozen by SC03 and applicability; no automatic vacuous pass. |
| Required absent body | A observed null in a phase requiring its existence. | Retain measured-null fact if profile permits retention, but refuse route approval. |
| Permitted phase-null | Exact role/phase explicitly permits measured pre-null and requires observed post-state. | Only that declared applicability may pass; missing position is still unavailable. |
| Missing `err` vs explicit `err:null` | Two independently literal raw envelopes otherwise equal. | No success flag from missing member; explicit null is only one success prerequisite. |
| Units zero/null/missing | Literal `0`, `null`, omission. | Known zero remains zero, other two unavailable under required-measurement contract; no default grant. |
| Trace empty/null/missing | Three raw cases with the same higher-level context. | Preserve the distinction; accepted empty applicability needs SC06, never logs-as-trace. |
| Missing context slot | Raw absent field versus observed numeric zero. | No fabricated measured slot from typed zero; exact selected zero rule remains owner-defined. |
| Post-simulation mutation | Same later pipeline but changed message/blockhash/accounts/options/policy. | No semantic approval from stale evidence; zero sign/fence/send. |
| Duplicate/case alias | Raw ambiguous recognized member names. | Refuse atomically; prior receiver and original request unchanged. |
| Unsupported trace variant | Literal parsed and partially-decoded envelopes versus compiled-only admitted profile; null/omitted stack height and values beyond the installed numeric range separately. | No silent conversion to zero program/account indices, truncation or completeness claim. Exact supported acceptance and preserved-null oracle require SC13; zero sign/fence/send. |
| Later-reference failure | Coverage value valid but referenced trace/state/source revision missing/conflicting. | No partial semantic clearance or durable approval. |

The route remains refused even if every future value-layer oracle passes.
An inert fake counter is not a live RPC count, a provider-source authentication
proof or a finalized execution receipt.

## 8. Read declarations and limits

Full-text source reads: `internal/model/simulation.go` (235 lines),
`simulation_test.go` (159), `prerequisite_facts.go` (210), and local-cache
`rpc/simulateTransaction.go` (195). Targeted source reads: account-state
1–155, JSON source decoder 155–208, SDK types 25–43, 280–320 and 360–398, SDK JSON-RPC
405–450 and 745–765, SDK simulation tests 18–96. MD extents and content
identities are recorded in the parent reading register; a routed reference
or a truncated output is not counted as a full read.

No test/build/formatter/auditor/validator was invoked. No credentials, account,
provider RPC, database, running Nerau process or operational target was accessed.
No pricing, SLO, policy adoption, G disposition or historical ledger row changed.
