# Semantic route, policy and durable approval contract

Date: November 27, 2026, Asia/Jakarta. Evidence retrieved November 26, 2026 UTC
(November 27 locally). Draft: Napoleon; completion, domain acceptance and
integration: Buffey. Document ownership transferred to Buffey before corrections.

**Status: proposed implementation contract; no executable route accepted.**
This document changes no Go, SQL, configuration, account, service or deployment.
The private offline stage is accepted only within its existing scope. Every
current Jupiter V1 assembled route remains refused. Changing a URL, finding an
IDL, passing simulation or accepting this document does not enable signing.

## 1. Decision and evidence vocabulary

- **FACT** means a statement established by the local source snapshot or the
  identified primary source. Source identifiers resolve in section 13.
- **POLICY** means the proposed Nerau requirement below, not an upstream promise
  or an implemented feature. MUST/MUST NOT apply to a future v2 implementation.
- **UNVERIFIED** means unavailable evidence. It is not zero, false or approval.
- **REJECT** means a known contradiction, malformed input or unsupported variant.
  **UNKNOWN** means required trustworthy evidence is unavailable. Neither admits
  a signer. After the submission fence, either outcome retains reconciliation.
- **ACCEPT-FIXTURE** means an offline fixture satisfies a fully populated proposed
  policy. It never means a mainnet route, endpoint or funded release is accepted.

POLICY: the active swap-route set is **empty**. The first candidate is a single
ExactIn SOL/classic-SPL-token pair, one hop, one reviewed venue, one transaction,
one wallet signer, no lookup tables, no integrator fee and one explicit capped
Jito tip. Its swap discriminator, venue program/account/CPI closure and deployed
program identity are not established by this research. They MUST NOT be filled
with guessed identifiers or the old V1 IDL. Candidate packaging rules are
specified here so decoder, storage and rejection fixtures can proceed offline.

## 2. Current code and the boundary this contract closes

FACT, inspected local source:

| Current element | Existing guarantee | Missing production contract |
| --- | --- | --- |
| `internal/model/order.go:OrderIntent` | Frozen chain/network/genesis/wallet/operator/order/origin, token, side, raw bounds and sell generation | Explicit mint pair, recipient, policy/version, tip/rent limits and decoder identity |
| `OrderPreparation` | Intent digest, signature, message digest, blockhash, last-valid block height | Durable approval/context/program/lookup binding |
| `OrderEvidence` | Finalized-shaped, signature/preparation-bound raw fill or fee-only failure | Authenticated chain observation, fee/rent decomposition and persisted simulation floor |
| `internal/exec/journal_stage.go:stageApproval` | Private exact-message/simulation claim; unavailable default validator | Trusted semantic validation and durable approval |
| `journalStage.run/finish` | Fresh outcome slot floor, exact-message payer Ed25519 verification, new fence and no resend | Verified replay cannot recover an ephemeral approval; production owner-cancellation and evidence adapters absent |
| `internal/store/orders.go` | Locked/CAS transitions, signature/reservation ownership, atomic accounting and inventory | No approval-before-sign API or v2 policy/context checks |
| `migrations/0001_order_journal.sql` | Frozen v1 JSON identity/preparation/evidence; signature, position and accounting guards | Same-state approval transition and component-aware v2 guards |

The local dependency is `github.com/gagliardetto/solana-go v1.25.0` in `go.mod`.
No compatibility with a newly documented transaction version is inferred from
the package name. The final offline stage hashes are:

```text
journal_stage.go       eb0bbca035d3fae759a8f0b90c7f0b4ed833b573d5512a8c843292a6a942a1fe
journal_stage_test.go  14b58d98796cee4e974f822a39f64f9c671d310b89ec89ae51fb8b390e29590b
```

FACT: the current v1 digests hash version-prefixed marshaled Go structs;
appending zero-valued fields can change those digests. The current loader uses
`json.Unmarshal`, which ignores unknown fields. Existing SQL freezes preparation
and permits no approval-only change to an INTENT snapshot. Existing buy basis is
the whole recorded native debit; sell display price uses net proceeds. These
must not silently become different accounting definitions.

POLICY: leave v1 Go types, digest domains, historical snapshots and the applied
migration-one bytes/checksum unchanged. Introduce separate v2 types, a new
version-dispatched schema migration and explicit APIs. Do not retrofit approval
claims onto an existing attempt. Database rehearsal recorded in
`journal-integration-20261127.md` does not prove these not-yet-implemented changes.

## 3. Verified external interfaces and access limits

### Jupiter: HTTP schema is not an instruction validator

FACT [JUP-OVERVIEW, JUP-RATES, JUP-OPENAPI, JUP-BUILD, JUP-MIGRATION]:

| Surface | Documented contract | Nerau decision |
| --- | --- | --- |
| Swap API V2 | `api.jup.ag/swap/v2`; `/order` plus `/execute` provides managed execution; `/build` provides Metis instructions for custom assembly | No implicit replacement of the current V1 builder. Managed execution is outside this single external-send design. |
| Access | Narrative docs advertise keyless 0.5 requests/second, 30/minute; free-key tier 1/second, 60/minute; 60-second sliding window | No key/account/subscription was requested. Actual unauthenticated endpoint availability was not tested. Quota is not an SLA or free chain execution. |
| Schema discrepancy | Pinned `/build` OpenAPI declares `ApiKeyAuth`, while narrative docs advertise keyless access | Preserve the discrepancy. A later separately authorized access probe must resolve it; do not invent authentication or bypass limits. |
| `/build` | ExactIn only; required `inputMint`, `outputMint`, `amount`, `taker`; instructions contain `programId`, ordered `{pubkey,isWritable,isSigner}` accounts and base64 `data` | Decode every instruction independently; HTTP field names do not prove economic meaning. |
| Route controls | DEX filters, account/size controls and `forJitoBundle` exist | A DEX label/filter does not establish one hop, an on-chain program identity or safe remaining accounts. |
| Version migration | V2 routing uses canonical `bps`, not legacy `percent`; V2 instructions omit the former fee events | No V1 fee-event or percentage decoder may be reused as V2 evidence. |
| Fees/tips | `/build` is documented without a Jupiter swap fee; integrator-fee options exist; `tipAmount` serves Jupiter's submission pipeline | Require integrator/platform fee zero; omit Jupiter pipeline tip and reject any unexpected returned tip. Construct exactly the separately approved Jito transfer locally. |

Three different version axes MUST remain separate: **Jupiter HTTP API version**,
**Jupiter routing-instruction version**, and **Solana transaction wire version**.
The pinned RPC implementation distinguishes legacy/v0 from wire-v1 packaging
[RPC-IMPL]. That is reference-code evidence, not proof of cluster feature
activation. This candidate supports legacy only; a later v0 profile has separate
resolver acceptance. Wire-v1 and every unknown wire variant remain unsupported.
A 1,232-byte complete-transaction ceiling is this candidate's conservative
legacy/v0 boundary, not a claim about every current Solana wire version.

FACT [JUP-LEGACY-IDL]: the reviewed official archived CPI repository pins a
historical `route`/`sharedAccountsRoute` interface using `percent:u8`. This
research did not establish a current V2 IDL plus deployed-program and complete
remaining-account/CPI contract from the reviewed official corpus. That is a
bounded missing-evidence finding, not proof that no newer schema exists anywhere.

### Jito: submission receipt is not outcome evidence

FACT [JITO-SOURCE]: default sending is documented without an approved auth key,
at one request/second/IP/region. Bundle submission accepts up to five signed
transactions and requires at least 1,000 lamports of tip, without guaranteeing
inclusion. `sendTransaction` always skips preflight. A bundle ID is receipt
evidence, not landing; inflight status covers five minutes. Uncled-block
rebroadcast can break bundle-level atomicity. Prose and example differ on
`confirmationStatus` versus `confirmation_status`.

POLICY: support at most **one** transaction in a future `sendBundle`; its swap
and tip share transaction atomicity. No separate tip transaction, managed
Jupiter execution, second relay, automatic resend or retrying HTTP middleware.
Use the locally derived signature and exact chain transaction, never a bundle
status field, as accounting identity. A status spelling mismatch is UNKNOWN.
Every read/poll is bounded; provider status remains advisory.

The documentation lists `96gYZGLnJYVFmbjzopPSU6QiEV5fGqZNyN9nmNhvrZU5` among
tip recipients [JITO-SOURCE]. This is a documentation snapshot, not fresh account
validation or an activated recipient. A future candidate may select this exact
key only through its reviewed policy and account evidence. The active tip list
in this document is empty. A 1,000-lamport candidate tip would only meet the
documented minimum, not guarantee competitive landing; never increase it from
a floor oracle or failed submission.

## 4. Normative v2 records and digest construction

All names in this section are **proposed local types/APIs**, not existing Go or
upstream types. Every required field must be present; unknown fields/versions,
duplicate JSON keys, noncanonical integers, unbounded blobs and trailing bytes
are rejected. Optional evidence uses an explicit Known flag, never a zero sentinel.

### Canonical representation

1. Keep exact integer amounts as canonical decimal strings (`0` or a nonzero
   leading digit followed by digits); monetary components fit uint64. Signed
   deltas/PnL use canonical signed decimal and checked arbitrary-precision sums.
   No float64, JavaScript Number round-trip, exponent or fractional raw units.
2. Public keys/signatures use canonical decoded/re-encoded base58, hashes lower
   case 64-character SHA-256 hex. The all-zero **System program key is valid**;
   do not reuse a wallet/mint validator that rejects it. It is not a valid payer
   for this profile. Time fields use UTC Unix microseconds as decimal strings.
3. Each record's digest payload is a compact JSON **array in its schema's
   declared field order**, recursively ordered, with ASCII identifiers and no
   maps/floats/optional elision. Booleans are JSON booleans. Schemas explicitly
   encode an absent optional item as `[false]` and a present one as `[true,value]`.
   Instruction/account/lookup lists retain wire order; set-like collections use
   their explicitly declared per-list ordering below. Unknown enum fails.
4. `H(domain, payload) = SHA256(UTF8(domain + "\n") || canonical_payload)`.
   Domain names below end in `/v2`. `MessageDigest` remains SHA-256 of the exact
   canonical unsigned message bytes so it can be checked directly against wire.
5. Before implementation, golden fixtures must freeze each array's complete
   field order and bytes. A changed schema requires a new version/domain, not
   changed interpretation of an existing digest. Canonical JSON is our explicit
   protocol; JSONB's key order is not its hash input.

Scalar encoding is fixed for every payload below: `Version` is the JSON string
`"2"`; all other integer fields, indices, limits and timestamps are canonical
decimal JSON strings, never JSON numbers. Unsigned quantities/slots/heights/
indices/revisions fit uint64; existing positive database/operator IDs also fit
signed int64. Only fields explicitly named signed deltas/PnL use signed decimal
strings; reject `-0`. An unsigned zero is `"0"`. Enum names are exact ASCII strings;
boolean fields are JSON `true`/`false`. UTF-8 text is not silently normalized.
The encoder uses no insignificant whitespace, escapes quote/backslash and uses
`\b`, `\t`, `\n`, `\f`, `\r` for those control characters; other U+0000–U+001F
characters use lowercase `\u00xx`. Every remaining Unicode scalar is literal
UTF-8 (including `<`, `>`, `&`, U+2028 and U+2029); slash is not escaped. Do not
inherit Go's HTML-escaping default. Invalid UTF-8, extra array elements and an
unknown tag fail validation. Object-shaped API input uses strict field-presence
and duplicate/unknown-key checks before conversion to these digest arrays.

Fields represented as `Known,Value` occupy two fixed positions: when Known is
false, Value is the canonical typed zero, not omitted; a known zero is distinct.
All other optional fields use exactly `[false]` or `[true,value]`, including
optional digest/key/slot/reserve fields. Optional absence is not an all-zero hash
or the System program key. `FailureDigest` is absent for FILLED and present for
FAILED. `SourceObservationV2.EvidenceOrApprovalDigest` is the tagged reference
`["APPROVAL",digest]` or `["EVIDENCE",digest]`, not an untyped parent hash.

Dependency graph, without self-reference:

```text
ProgramManifest -> Policy -> SemanticIntent
SemanticIntent + Message + Resolution + Simulation -> Approval
SemanticIntent + Approval + Message + Signature -> Preparation
Preparation + normalized finalized chain facts -> Evidence
Evidence + frozen basis/rent state -> Accounting
```

Approval is not part of the intent hash. Retrieved-at times/raw response hashes
are audit observations, not changing identities of otherwise identical final
chain facts. No digest proves authenticity by itself.

### Required fields and invariants

Each row below declares the payload field order, left to right. Referenced
records are identified by their version plus digest, not mutable pointers.

| Record/domain | Ordered required fields | Validation |
| --- | --- | --- |
| `ProgramManifestV2` / `nerau/program-manifest/v2` | `Version, ProgramPins, DecoderPins, RouteTemplates, RoleTemplates, CPIEdges` | Each pin binds exact program key, loader kind, source URL/commit/body hash, ABI hash, decoder build hash, expected executable hash and upgrade policy. RoleTemplates is the tagged union defined below. Missing deployed identity leaves it inactive. Empty route set is deny-all. |
| `RoutePolicyV2` / `nerau/route-policy/v2` | `Version, PolicyID, Revision, GenesisHash, NetworkLabel, ManifestDigest, AllowedRouteIDs, WireVersions, TokenProgramIDs, MaxMessageBytes, MaxAccounts, MaxInstructions, MaxCPIEvents, MaxResponseBytes, MaxComputeUnits, MaxMicroLamportsPerCU, MaxNetworkFeeLamports, MaxTipLamports, MaxRentLockLamports, MaxRentReleaseLamports, MaxNativeDebitLamports, MaxApprovalAgeMicros, MaxContextSlotSpread, MaxObservationAgeMicros, TipRecipients, FeeRecipientRule, UpgradeRule, ProviderTrustPolicyDigest` | Positive finite structural limits, explicit zero monetary caps allowed only as zero-permission. Candidate complete transaction <=1,232 bytes; one signer/one hop/one route. Values are reviewed risk configuration, not inferred from a quote. Active state is separate administrative metadata and excluded from this immutable digest. |
| `SemanticIntentV2` / `nerau/semantic-intent/v2` | `Version, CoreIdentity, Token, Side, InputMint, OutputMint, NativeSettlementKind, Payer, RecipientOwner, InputAccount, OutputAccount, ExactInputRaw, MinOutputRaw, TokenDecimals, PolicyDigest, ProjectionDigest, FixedTipRecipient, FixedTipLamports, NetworkFeeCeiling, RentLockCeiling, RentReleaseCeiling, NativeDebitCeiling, FrozenPosition` | Preserve existing identity and full-sell-generation rules. Buy input is native SOL/wSOL representation and output the exact token; sell reverses them. Payer/recipient owner equal scoped wallet. Amounts/ceilings cannot increase later. Input/output accounts derive under the approved token program. |
| `ResolutionV2` / `nerau/account-resolution/v2` | `Version, GenesisHash, WireVersion, StaticKeysAndFlags, LookupDescriptors, EffectiveKeysAndFlags, AccountStateFacts, ProgramStateFacts, PrerequisiteFactDigests` | Prerequisite facts have no approval/evidence backlink. Program and account facts include owner, executable flag, data hash, mint/owner/decimals/delegate/close-authority/native reserve as applicable, and context slot. Future ALT facts include table key/owner/data hash/metadata/indexed addresses and context. Store public facts/hashes, not a reconstructable message or full instruction bytes. |
| `SimulationV2` / `nerau/exact-simulation/v2` | `Version, GenesisHash, SemanticIntentDigest, MessageDigest, ResolutionDigest, RequestCommitment, SigVerify, ReplaceRecentBlockhash, RequestedMinContextSlot, ReturnedContextSlot, Blockhash, LastValidBlockHeight, ObservedBlockHeight, ErrorIsNull, UnitsConsumedKnown, UnitsConsumed, CoverageDigest, TraceDigest, StateDeltaDigest, FeeEstimateKnown, FeeEstimateLamports` | Fixed flags below; returned slot >= requested floor. Account/trace coverage and measured fee estimate required. Simulation success is an observation, not safe route authorization or future landing proof. |
| `SemanticApprovalV2` / `nerau/semantic-approval/v2` | `Version, OrderID, SemanticIntentDigest, PolicyDigest, ManifestDigest, QuoteEvidenceDigest, MessageDigest, ResolutionDigest, SimulationDigest, NetworkObservationDigest, MinOutcomeSlot, Blockhash, LastValidBlockHeight, ObservedBlockHeight, CheckedAtMicros, ExpiresAtMicros` | `MinOutcomeSlot` equals the accepted simulation context slot; required chain observations satisfy its floor/spread policy and every prerequisite its age/identity policy. Block height is not a slot. Expiry <= checked time + policy maximum, with fresh block-height/policy checks before sign, fence and final dispatch. |
| `OrderPreparationV2` / `nerau/order-preparation/v2` | `Version, SemanticIntentDigest, ApprovalDigest, Signature, MessageDigest, RecentBlockhash, LastValidBlockHeight` | Same message/blockhash/height as committed approval; one Ed25519 signature valid for the scoped payer. No signed or unsigned wire payload persisted. |
| `FinalizedEvidenceV2` / `nerau/finalized-evidence/v2` | `Version, PreparationDigest, ApprovalDigest, GenesisHash, Signature, MessageDigest, FinalizedRequestPolicyDigest, Slot, Outcome, FailureDigest, ActualInputRaw, ActualOutputRaw, NetworkFeeLamports, PriorityFeeKnown, PriorityFeeLamports, TipLamports, RentLockedLamports, RentReleasedLamports, PayerDeltaLamports, TokenDeltaFactsDigest, NativeFlowFactsDigest, ProgramTraceDigest` | Exact identity, persisted slot floor, finality/coverage and component equations below. Block-time annotations are outside this immutable monetary digest. Metadata `fee` is total network fee, not an additional fee to charge after priority fee. |
| `SourceObservationV2` / `nerau/source-observation/v2` | `Version, EvidenceOrApprovalDigest, SourceID, RequestedCommitment, RequestedMinContextSlot, ReturnedSlotKnown, ReturnedSlot, RetrievedAtMicros, NormalizedFactsDigest, RawResponseDigest` | Append-only audit metadata excluded from its parent's prerequisites/hash. Requested commitment/minimum slot use explicit options: record only fields actually sent. SourceID has no URL credential. Raw response bytes are not saved if they contain a complete signed transaction, message/signature pair or secrets. |

Variable-sized lists must use the ordered nested schemas below, never arbitrary
JSON maps. The first model slice implements these definitions and their golden
encodings; it must not treat an arbitrary caller-supplied 64-character hash as
proof that its referenced record exists or validates. Each `ProgramPin` is ordered
`[ProgramID,LoaderKind,SourceURL,SourceCommit,SourceBodyHash,ABIHash,DecoderHash,
ExecutableIdentity,UpgradeRule]`; each `DecoderPin` is `[ProgramID,VariantID,SchemaHash,
DecoderBuildHash]`. A `RouteTemplate` is `[RouteID,HTTPAPIVersion,
InstructionVersion,SwapVariantID,SwapSchemaHash,VenueProgramIDs,
OrderedInstructionRoleIDs,AccountRoleIDs,CPIEdgeIDs,ExactIn,HopCount]`.
An `AccountRoleTemplate` is `[RoleID,KeyRule,FixedKey,DerivationRoleIDs,
ExpectedOwner,SignerAllowed,WritableAllowed]`; `KeyRule` is FIXED, WALLET or ATA
in this schema. ATA role inputs are exactly wallet/token-program/mint. Other
derivations need a new explicit schema, not opaque executable expressions.
An `InstructionRoleTemplate` is `[RoleID,ProgramID,VariantID,SchemaHash,
ExactDataLength,OrderedAccountRoleIDs,AmountBindingRule]`. The manifest's
`RoleTemplates` contains only `["ACCOUNT",AccountRoleTemplate]` or
`["INSTRUCTION",InstructionRoleTemplate]`, sorted by tag then RoleID; IDs are
unique within a tag. Route account-role references resolve only ACCOUNT members;
ordered instruction-role and CPI parent-role references resolve only INSTRUCTION
members. Missing, wrong-tag or duplicate targets fail; a bare untagged member
is not a third encoding. A `CPIEdge` is
`[EdgeID,ParentRoleID,ChildProgramID,VariantID,SchemaHash,OrderedAccountRoleIDs,
AmountBindingRule,MaxOccurrences]`. Amount rules are EXACT_INPUT, AT_LEAST_OUTPUT,
EXACT_TIP, RENT_LOCK, RENT_RELEASE or NO_VALUE_MOVEMENT, not arbitrary code.
Unknown template kind/rule is unsupported. No swap schema or venue edge has been
populated by this document, so no complete route template exists for activation.

`ExecutableIdentity` is `["BUILTIN",RuntimeIdentityDigest]` for a runtime builtin
or `["ELF",ExecutableHash]` for a loaded program. Its tag must agree with the
pinned LoaderKind. A builtin must resolve its runtime record, not a fabricated
ELF account/hash. Initial UpgradeRule is exactly `"IMMUTABLE_ONLY"`;
FeeRecipientRule is exactly `"ZERO_INTEGRATOR_FEES"`. Other rule values are
unsupported, not arbitrary executable policy strings. Token/program source pins
must not be confused with an accepted deployed executable identity.

### Supporting digest payloads and nested facts

These definitions close the dependency graph. Version is the first element of
every named record; their domains are listed explicitly. A digest reference
requires the canonical record to be available, hash-matching and validated.
Source observations that point back to approval/evidence are audit associations
only and **never** an input to resolution, simulation, policy or evidence hashes.

| Record/domain | Remaining ordered fields after Version | Rules |
| --- | --- | --- |
| `CoreIdentityV2` / `nerau/core-identity/v2` | `Chain,Network,GenesisHash,Wallet,OperatorID,OrderID,OriginID` | Existing v1 value rules; new encoding does not change v1 digests. Embedded in SemanticIntent rather than an unvalidated string. |
| `ProviderTrustPolicyV2` / `nerau/provider-trust-policy/v2` | `Sources,AllowedMethods,AllowedCommitments,FinalityRule,MaxResponseBytes` | Source entry `[SourceID,HTTPSOrigin,ExpectedGenesis,TrustRootKind,TrustRootDigest]`; no credential/query token. Initial rule is explicitly operator-accepted RPC trust, not a cryptographic light client; no trust root is accepted by this document. Sources sort by SourceID; method/commitment enums sort lexicographically. |
| `ProviderTrustRootV2` / `nerau/provider-trust-root/v2` | `SourceID,HTTPSOrigin,ExpectedGenesis,Role,AssuranceKind,AcceptanceRevision` | Role is CHAIN_RPC, QUOTE_HTTP, MARKET_HTTP or SECURITY_HTTP; AssuranceKind is OPERATOR_ACCEPTED_RPC for CHAIN_RPC, otherwise OPERATOR_ACCEPTED_HTTP. Sources match their root fields exactly; TrustRootKind equals AssuranceKind. AcceptanceRevision is positive. Active operator acceptance is external registry state, checked explicitly; a caller-created/hash-matching record cannot self-authorize. No such root is activated here. |
| `ProjectionV2` / `nerau/projection/v2` | `TokenDecimals,USDObservation,EntrySecurityObservation` | USD `[false]` or `[true,[USDPerSOLDecimal,ObservedAtMicros,PrerequisiteFactsDigest]]`; security `[false]` or `[true,[Honeypot,MintRevoked,FreezeRevoked,Top10PctDecimal,PrerequisiteFactsDigest]]`. Exact non-exponent decimals have no leading/trailing zero ambiguity; USD >0, percentage 0..100. No float-to-exact reconstruction. Native accounting does not invent missing USD. |
| `PrerequisiteFactsV2` / `nerau/prerequisite-facts/v2` | `SourceID,RequestKind,GenesisHash,RequestedCommitment,RequestedMinContextSlot,ReturnedContextSlot,RetrievedAtMicros,FactsKind,FactsDigest` | FactsKind identifies ACCOUNT, PROGRAM, NETWORK, QUOTE, NATIVE_PRICE, ENTRY_SECURITY, COVERAGE, TRACE, TOKEN_DELTA or NATIVE_FLOW payloads below. It has no approval/evidence parent. Source is validated by ProviderTrustPolicy. RequestedCommitment is `[false]` for non-chain HTTP facts or `[true,commitment]`; both slot fields are likewise explicit options. Chain facts require all three present. Non-chain absence never becomes a fabricated slot/commitment. |
| `NativePriceFactsV2` / `nerau/native-price-facts/v2` | `SourceID,GenesisHash,NativeMint,QuoteCurrency,USDPerSOLDecimal,ObservedAtMicros` | Exact source/scope, native mint and QuoteCurrency=`USD`. Price >0 and source observation time known/fresh; retrieval time is separate in PrerequisiteFacts. Projection price/time must equal this payload and its referenced prerequisite must have FactsKind=NATIVE_PRICE. |
| `EntrySecurityFactsV2` / `nerau/entry-security-facts/v2` | `SourceID,GenesisHash,TokenMint,Honeypot,MintRevoked,FreezeRevoked,Top10PctDecimal,ObservedAtMicros` | All listed measurements known; a partially known set cannot produce a present projection observation. Exact token/source/scope and equality to projected fields; percentage 0..100. Its referenced prerequisite has FactsKind=ENTRY_SECURITY. This snapshot does not substitute for other required token-risk gates. |
| `NetworkObservationV2` / `nerau/network-observation/v2` | `SourceID,ExpectedGenesis,ObservedGenesis,Blockhash,LastValidBlockHeight,ObservedBlockHeight,ContextSlot,RetrievedAtMicros,RuntimeIdentityDigest` | Genesis equality, accepted source and explicit block-height validity. Runtime identity resolves to the schema below; uncertainty is unavailable, not an arbitrary hash. |
| `RuntimeIdentityV2` / `nerau/runtime-identity/v2` | `ValidatorBuildID,SortedFeatureIDs,InterfaceManifestDigest` | Exact build identifier, unique feature public keys sorted by decoded bytes, and a validated interface manifest. This is accepted-source evidence, not an on-chain cryptographic runtime attestation. |
| `InterfaceManifestV2` / `nerau/interface-manifest/v2` | `SourcePins` | Each pin `[SourceURL,SourceCommit,SourceBodyHash]`; unique tuples sorted lexicographically by UTF-8 URL then commit then hash. Source bodies must be available and match, and the approved provider/runtime policy must accept their compatibility. Unrelated matching hashes alone do not establish a coherent runtime release. |
| `QuoteEvidenceV2` / `nerau/quote-evidence/v2` | `SourceID,HTTPAPIVersion,InstructionVersion,InputMint,OutputMint,ExactInputRaw,QuotedOutputRaw,ThresholdOutputRaw,SlippageBps,RoutePlanFacts,RawEnvelopeDigest,RetrievedAtMicros` | Each hop fact `[PoolKey,InputMint,OutputMint,InRaw,OutRaw,Bps]`. Pool key is not a program ID. Venue identity comes from the independent route manifest. Require one hop/10000 bps in candidate; quote output cannot lower intent floor. No raw transaction envelope persisted. |
| `SimulationCoverageV2` / `nerau/simulation-coverage/v2` | `RequestedAccountKeys,ReturnedAccountKeys,AllRequiredAccountsPresent,InnerTracePresent,UnitsConsumedPresent` | Preserve requested order, validate complete coverage, reject duplicates outside the defined requests. Required presence flags true. |
| `ProgramTraceV2` / `nerau/program-trace/v2` | `OrderedTraceFacts` | Fact `[Depth,ParentIndex,ProgramID,VariantID,OrderedAccountKeys,DecodedDataDigest,Success]`; depth-first invocation order, root ParentIndex absent and child ParentIndex an earlier trace index with depth exactly one less. Full supported decode required. Digest of decoded data uses the pinned variant's canonical field array under `nerau/decoded-instruction/v2`, with payload `[Version,ProgramID,VariantID,SchemaHash,OrderedDecodedFields]`, never only an opaque byte hash. Store hashes/semantic facts, not complete replayable wire instructions. |
| `TokenDeltaFactsV2` / `nerau/token-delta-facts/v2` | `OrderedTokenAccountFacts` | Fact `[AccountKey,TokenProgram,Mint,Owner,Decimals,PreAmountRaw,PostAmountRaw,Closed]`; zero/closed values require measured coverage, not absent-array inference. Sort by decoded account key. |
| `NativeFlowFactsV2` / `nerau/native-flow-facts/v2` | `OrderedBalanceFacts,OrderedMovementFacts` | Balance `[AccountKey,PreLamports,PostLamports,Created,Closed]`, sorted by decoded account key; movement `[Kind,Source,Destination,Lamports,InstructionOrCPIIndex]` uses the typed endpoints/indexes below and retains execution order. Kind is SWAP_INPUT, SWAP_OUTPUT, NETWORK_FEE, TIP, RENT_LOCK or RENT_RELEASE. Every movement is measured and decoded; unknown kind cannot be classified by guesswork. |
| `SimulationStateDeltaV2` / `nerau/simulation-state-delta/v2` | `TokenDeltaFactsDigest,NativeFlowFactsDigest` | Same canonical structures for simulation observations; not evidence that execution landed. |
| `FinalizedRequestPolicyV2` / `nerau/finalized-request-policy/v2` | `ProviderTrustPolicyDigest,Encoding,Commitment,MaxSupportedTransactionVersion,RequiredMetadataFields` | Candidate uses base64, finalized, maximum version0; separately rejects v0 content. Required field names sorted and exhaustive for the closed flow. |
| `ExecutionTimeAnnotationV2` / `nerau/execution-time-annotation/v2` | `EvidenceDigest,SourceID,BlockTimeKnown,BlockTimeMicros,RetrievedAtMicros,FactsDigest` | Append-only outside EvidenceDigest; FactsDigest resolves ExecutionTimeFactsV2 with the same signature/slot/genesis as the evidence and equal Known/time fields. Unknown→known does not conflict with monetary evidence. Contradictory known times require time-attribution review, not mutation of final cashflows. |
| `ExecutionTimeFactsV2` / `nerau/execution-time-facts/v2` | `GenesisHash,Signature,Slot,BlockTimeKnown,BlockTimeMicros` | Independently accepted-source observation without an evidence/annotation backlink. Known=false requires time zero; Known=true requires the actual measured block time. Never infer execution time from retrieval, restart or an assumed slot duration. |
| `NativeReserveAssetV2` / `nerau/native-reserve-asset/v2` | `GenesisHash,Wallet,AccountKey,AssetGeneration,OwnerProgram,Mint,PrincipalLamports,CreationEvidenceDigest,State,ReleaseEvidenceDigest,Revision` | State is LOCKED or RELEASED; creation evidence mandatory, release digest absent while LOCKED and present while RELEASED. Creation/release flow facts must match the same owned account/principal; same-transaction create/close may reference the same evidence. Principal/identity never change within a generation; re-creation uses a new generation. Revision is positive and CAS-monotonic; released history is retained. |

`KeyAndFlags` is `[PublicKey,Signer,Writable]`. `AccountStateFact` is
`[AccountKey,ContextSlot,AccountBody]`. Body is `[false]` only for a measured null
account result at that context, or `[true,[Owner,Executable,Lamports,DataHash,
DecodedState]]` for a present account. A missing requested response is UNKNOWN,
never that measured-null encoding. DecodedState is `[Kind,Fields]`: MINT fields
are `[Decimals,Supply,IsInitialized,MintAuthority,FreezeAuthority]`; TOKEN fields
are `[Mint,Owner,Amount,State,Delegate,DelegatedAmountRaw,CloseAuthority,
NativeReserve]`. State is the exact UNINITIALIZED/INITIALIZED/FROZEN enum; the
candidate requires initialized, unfrozen accounts and initialized mints. Each
absent authority/reserve is `[false]`, not a zero key; absent delegate also
requires delegated amount zero. NATIVE_WALLET has empty Fields and requires the
System owner/non-executable role. Unknown account kinds are unsupported.
`ProgramStateFact` is `[ProgramKey,LoaderKind,ExecutableHash,ProgramDataKey,
UpgradeAuthority,LastDeploymentSlot,ContextSlot]`, with explicit optional arrays.
ExecutableHash is absent for a builtin; the accepted manifest/runtime binding
supplies its identity. Loaded programs require an executable hash. ProgramDataKey,
UpgradeAuthority and LastDeploymentSlot are optional only as allowed by their
exact loader kind; absence never proves an upgradeable program is immutable.
`LookupDescriptor` is `[TableKey,WritableIndices,ReadonlyIndices,
TableOwner,TableDataHash,DeactivationSlot,LastExtendedSlot,LastExtendedStartIndex,
ResolvedWritableKeys,ResolvedReadonlyKeys,ContextSlot]`; it is always an empty
list in the initial candidate. A frozen sell position is `[true,[ID,Generation,
QuantityRaw,CostLamports,BasisVersion,EntryEvidenceDigest]]`; a buy uses `[false]`.

Present projection observations resolve the matching NATIVE_PRICE/ENTRY_SECURITY
prerequisite and compare every projected value/time/scope; a hash of unrelated
facts does not supply provenance. ObservedAt is the source's measurement time,
not an assumed retrieval time. Exact nonnegative decimals match
`(0|[1-9][0-9]*)(\.[0-9]*[1-9])?`; reject signs, exponent, trailing zeros after a
decimal point or an empty fractional part. Signed raw/PnL amounts have their
separate integer grammar. Native price/security observation ages are checked
even when their non-chain source has no slot. Only required chain facts use the
approval's slot floor/spread checks; a public price never invents chain context.

Movement endpoints are exactly `["ACCOUNT",PublicKey]` or `["RUNTIME_FEE"]`.
NETWORK_FEE has the exact payer ACCOUNT source, RUNTIME_FEE destination and
`["TRANSACTION_METADATA"]` index, with amount equal to finalized metadata F; no
recipient account or instruction index is fabricated for runtime fee collection.
Every other movement has two ACCOUNT endpoints and exactly
`["TOP_LEVEL",instructionIndex]` or
`["CPI",topLevelInstructionIndex,traceIndex]`. References must resolve to the
decoded instruction/trace. A transfer that returns both swap proceeds and rent
is decomposed into separate SWAP_OUTPUT/RENT_RELEASE legs at the same index.
Do not count wrapping, the swap CPI and the unwrap as multiple economic payments:
trace facts retain internal actions, whereas payer-flow I/O/L/R each enter the
section 8 equation once. Unexplained residual movement makes the proof UNKNOWN.

All schema references above are resolved from a bounded registry of canonical
records/decoder schemas, never accepted merely for being 64 hex characters.
The decoder schema fixes each OrderedDecodedFields element's name/type/order;
an unknown variant has no generic fallback. Route lists sort by RouteID, program
pins by decoded ProgramID, decoder pins by ProgramID then VariantID and CPI edges
by EdgeID. Semantic wire-order lists are never resorted. NetworkLabel is human
context; GenesisHash and the accepted trust policy determine the network scope.

Every remaining set-like list has an explicit order: AllowedRouteIDs,
AccountRoleIDs and CPIEdgeIDs sort by ASCII identifier; TokenProgramIDs,
TipRecipients and VenueProgramIDs by decoded public-key bytes; WireVersions by
the enumeration order LEGACY, V0, WIRE_V1; PrerequisiteFactDigests by decoded hash
bytes. The current candidate accepts only LEGACY regardless of a declared future
version enum. AccountStateFacts sort by AccountKey and ProgramStateFacts by
ProgramKey, each by decoded bytes with one fact per key. All these lists reject
duplicates. Record constructors sort set inputs; canonical-payload decoders
require the encoded order already canonical and never silently drop duplicates.
OrderedInstructionRoleIDs, OrderedAccountRoleIDs, lookup descriptors/indices and
static/effective keys retain their semantic/wire order, including only explicitly
allowed repeated role references. DerivationRoleIDs for ATA is the fixed ordered
wallet/token-program/mint tuple. NETWORK_FEE is first in movement facts; other
legs follow top-level/trace execution order. A split swap-output/rent-release at
the same close index orders SWAP_OUTPUT before RENT_RELEASE. No unlisted
collection may use a language map's iteration order as canonical order.

`PrerequisiteFactsV2.FactsKind` resolves exactly as follows. ACCOUNT hashes
`[Version,AccountStateFact]` under `nerau/account-state/v2`; PROGRAM hashes
`[Version,ProgramStateFact]` under `nerau/program-state/v2`. NETWORK, QUOTE,
NATIVE_PRICE, ENTRY_SECURITY, COVERAGE, TRACE, TOKEN_DELTA and NATIVE_FLOW resolve
respectively to NetworkObservationV2, QuoteEvidenceV2, NativePriceFactsV2,
EntrySecurityFactsV2, SimulationCoverageV2, ProgramTraceV2, TokenDeltaFactsV2 and
NativeFlowFactsV2 with their declared domains. No kind is permitted to resolve to
SourceObservation, SemanticIntent, Simulation, Approval, Preparation or Evidence.
Resolve at most 1,024 distinct canonical records and 8 MiB of aggregate record
payload per attempt; reject a cycle, unresolved reference or exceeded budget.

`FinalityRule` initially equals `"ACCEPTED_RPC_FINALIZED"`, subject to the explicit
operator-accepted trust root above. The schema does not implement a light client.
AllowedMethods are `[SourceID,MethodName]` pairs sorted by SourceID then method,
with duplicates rejected; an HTTP source cannot grant itself CHAIN_RPC authority.
The local JSON snapshot maps SemanticIntentV2.CoreIdentity to `intent.identity`
while its canonical array retains the declared embedded CoreIdentityV2 encoding;
SQL generated-column compatibility is not a reason to alter the digest payload.

`FailureDigest` hashes the normalized Solana error variant and typed values as
`nerau/transaction-error/v2` with payload
`[Version,ErrorSchemaHash,VariantID,OrderedTypedValues]`. ErrorSchemaHash resolves
to the error-variant schema in the accepted runtime/interface registry, fixing
each typed value's type/order (including an instruction index when the variant
has one). Unknown error variants/schema are unavailable, not arbitrary text.
Decoder
build/schema/source hashes are verified registry artifacts, not locally invented
trust. Source URL text is an identifier, not authority to fetch or execute it.
Add a golden construction test that resolves every prerequisite record in
topological order and proves no approval/evidence backlink enters its own hash.

POLICY: the immutable schema-v2 parser ceiling is 262,144 UTF-8 bytes per record,
4,096 bytes per scalar string, 256 elements per list, 64 observations per order
and recursion depth 16; nesting/decoded lengths count before allocation. Depth
counts array containers: the root array has depth 1, each contained array
adds 1, and scalar leaves add none. Sixteen nested arrays around a scalar are
within the ceiling; seventeen are rejected. These
are proposed resource bounds, not financial caps. Lower route/response/account/
instruction limits in the pinned policy also apply; none may enlarge these hard
ceilings without a new schema version. MaxMessageBytes measures the unsigned
message, while the candidate's complete transaction including signature framing
must independently fit 1,232 bytes. This document does not choose operator
spending caps. An active policy cannot contain unset limits, unresolved programs
or missing trust policy.

## 5. Candidate instruction grammar; active swap allowlist remains empty

Verified public identifiers:

| Role | Identifier | Source |
| --- | --- | --- |
| System | `11111111111111111111111111111111` | SDK-IDS, SYSTEM-IDL |
| Compute Budget | `ComputeBudget111111111111111111111111111111` | SDK-IDS, COMPUTE |
| Classic SPL Token | `TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA` | SPL-TOKEN-ID |
| Associated Token Account | `ATokenGPvbdGVxr1b2hvZbsiqW5xWH25efTNsLJA8knL` | ATA-ID |
| Native mint representation | `So11111111111111111111111111111111111111112`, nine decimals | NATIVE-MINT |

These identifiers alone are not an executable allowlist. Inactive candidate:

```text
ComputeUnitLimit ; ComputeUnitPrice(0) ; approved ATA setup* ;
[SystemTransfer(exact SOL input -> wallet native ATA) ; SyncNative]? ;
ONE currently unsupported reviewed swap variant ;
[CloseAccount(wallet native ATA -> same wallet)]? ;
SystemTransfer(exact approved tip -> exact approved Jito recipient)
```

POLICY: initial priority price is explicitly zero, not omitted or provider
selected. A later nonzero-price policy needs fee-schedule/runtime fixtures and
`ceil(CU_limit * microLamportsPerCU / 1_000_000)` checked arithmetic; the pinned
calculation uses the requested limit, not actual consumed units [FEE-CALC].
Unlike the reference implementation's saturating fallback, Nerau must reject
overflow/unsupported fee rules. Runtime/fee-feature compatibility still requires
the separate accepted runtime manifest; a source pin is not deployment proof.
A zero price does
not make the transaction free or guarantee acceptance by an auction.

| Instruction | Exact candidate permission | Reject boundary |
| --- | --- | --- |
| Compute Budget `SetComputeUnitLimit` | Tag 2 + u32 LE, exactly 5 bytes, no accounts; exactly once, first | Zero/over-cap, duplicates, malformed/trailing bytes, any other position |
| Compute Budget `SetComputeUnitPrice` | Tag 3 + u64 LE, exactly 9 bytes, no accounts; exactly once, second; zero in first candidate | Nonzero price in first candidate; tags 0/1/4 or unknown; hidden request elsewhere |
| System `Transfer` | u32 LE tag 2 + u64 LE lamports, exactly 12 bytes, exact source/destination pair; input funding or the one tip only | Other System variants, nonce, arbitrary destination, excess/duplicate tip, extra account/data, unbounded amount |
| ATA `CreateIdempotent` | One byte `[1]`; exact ordered funding wallet/ATA/wallet/mint/System/Token keys; ATA PDA seeds `[wallet,token_program,mint]` | Create `[0]`, RecoverNested `[2]`, unknown tag, foreign owner/mint, noncanonical PDA, unexpected account; rent beyond approved bound |
| Token `SyncNative` | One-byte tag 17, the exact native ATA | Other native accounts, extra accounts/bytes, unknown prestate |
| Token `CloseAccount` | One-byte tag 9, exact native ATA, wallet destination, wallet authority; native ATA zero token amount except the intended unwrap | Target-token ATA closure, foreign destination/authority, delegate/multisig, unrelated reserve, unexplained preexisting wSOL |
| Token `TransferChecked` | Tag 12 + u64 LE amount + u8 decimals, exactly 10 bytes; **only a fully specified CPI edge of the future reviewed swap template**, not arbitrary top-level transfer | Unknown decimals/mint, unbounded amount, source/destination outside the closed graph; no top-level token transfer outside wrapper grammar |
| Jupiter swap and venue CPIs | **No permitted variant yet**; no V2 discriminator is invented here | Opaque instruction data, archived-V1 interpretation of V2, shared-account routes, RFQ, split/multihop/ExactOut, missing remaining-account contract |

Token `Transfer` tag 3 is known in the pinned interface but is **not** currently
allowed by this candidate; a venue requiring it needs an explicit exact CPI
variant contract. All approvals, authority/delegate changes, mint/burn,
Token-2022/extensions, transfer hooks, arbitrary memos, account reallocations,
third-party fee transfers and unlisted instructions fail closed [SPL-TOKEN-IX].

The ATA instruction repeats the wallet in funding and owner roles legitimately.
Reject duplicate static/effective keys, but do not reject a template's intentional
repeated instruction index. Privileges are the message-wide union: the payer is
writable/signing even when an individual CPI role only needs readonly. Validate
the exact permitted union; never accept an extra writable account as harmless.

## 6. Deterministic validation before approval

POLICY, performed without any signer capability:

1. Load the exact policy/manifest versions by immutable digest; verify schema and
   trusted source/decoder hashes. Missing or disabled route means REJECT; missing
   required observation means UNKNOWN. Mutable configuration may stop an attempt
   but must not alter it or widen its limits.
2. Authenticate configured cluster/genesis, wallet and provider trust identity.
   A provider's self-reported network or two agreeing untrusted RPCs is not a
   cryptographic finality proof. Default trust is unavailable until separately
   accepted provider/verification policy exists.
3. Freeze `SemanticIntentV2` and its projection under the existing scoped owner
   and reservations before transaction assembly/signing. A quote is untrusted
   evidence; its route label and provider simulation never set policy limits.
   Reject API numeric rounding, wrong mint/direction/taker, nonzero integrator
   fees, output below the frozen floor or instruction-version mismatch.
4. Decode one canonical message, round-trip its bytes and enforce the candidate
   complete-transaction size including the one signature. Reject unknown wire
   versions, noncanonical compact lengths, invalid indices, duplicate effective
   keys, extra signatures/signers, writable programs, zero blockhash and durable
   nonce instructions. Payer is the exact wallet; recipient is not arbitrary API
   input. Decode instruction data by the pinned ABI with full byte consumption.
5. Current candidate rejects **every ALT descriptor, including an empty one**.
   For later v0 acceptance: fetch the actual table account through the accepted
   source, verify lookup-program owner and metadata/lifecycle/activation against
   pinned runtime rules, resolve each index, and form `static || loaded writable
   || loaded readonly` keys [V0, SDK-IDS]. Reject deactivated/unwarmed/missing/
   out-of-range/changed tables, unexpected aliases and signer lookups. Never use
   Jupiter's `addressesByLookupTableAddress` as authenticated table state.
6. Independently decode mint/token accounts and owners. Require classic-token
   layouts, exact decimals and wallet authority, no delegated/foreign closure
   authority and no unexplained wSOL or same-mint inventory. A sell consumes the
   full frozen raw position generation, never a float or current total balance.
   Extra deposits/accounts are discrepancies, not free attribution to that basis.
7. Verify each required program's executable/loader/deployed-code and upgrade
   facts, not only a Git source hash. Initial policy is immutable-program-only;
   no alternative trusted upgrade authority is accepted here. A future decision
   to trust upgradeable code must explicitly address the upgrade/dispatch race.
   A pre-send hash read cannot make that race atomic.
8. Match the complete ordered instruction/account/privilege graph to exactly one
   route template. Inspect every known CPI edge; opaque remaining accounts or
   an unknown callee/variant means UNKNOWN or unsupported REJECT. HTTP one-hop
   claims and successful simulation do not establish a closed CPI graph.
9. Check every native movement, fee, tip and rent transition against its own
   ceiling and a total debit ceiling, with overflow-safe arithmetic. Explicitly
   forbid other credits/debits, sponsorship/gasless payers and nonzero referral
   accounts. Reconcile the flow graph against expected measured accounts.
10. Independently simulate the final exact message under section 7, then build
    the immutable approval. Any change to message, blockhash, CU parameters,
    instruction order, account set or tip requires a new full validation and
    simulation **before** an approval has been committed. Once committed, no
    refresh/rebuild is allowed for that attempt.

No missing proof above can be replaced by an LLM decision, a price/score, the
HTTP envelope, a cached source page, an `err:null` alone or an account-name label.

## 7. Exact-message simulation and the durable sign boundary

FACT [RPC-IMPL]: the pinned simulation handler supports unsigned transactions and explicit
signature-verification/blockhash-replacement flags. A minimum context slot is a
floor, not an immutable account snapshot or a promise about future execution.

POLICY: submit an unsigned envelope containing the final canonical message,
with explicit `encoding=base64`, `sigVerify=false`,
`replaceRecentBlockhash=false`, accepted `commitment=confirmed`,
`minContextSlot` and requested account/inner-instruction coverage. No provider
chosen replacement blockhash, partial account coverage or hidden signature
policy. Pin the complete request digest and accepted normalized result. Zero
signature slots are allowed only for this unsigned simulation, never dispatch.

The independent source must be outside Jupiter's build/simulation trust boundary;
being a different URL is insufficient. `err` must be known null; expected
accounts, trace, state deltas, fee estimate and context must all be available.
An absent `innerInstructions`, missing requested account or unclassified movement
is UNKNOWN. Bound response size, accounts, trace count, depth, attempts and time.
If an RPC does not expose the necessary observation, the adapter is unavailable.

Retain the independently authenticated blockhash/last-valid-block-height pair.
Use an explicit current block-height check for validity; wall-clock TTL is an
additional bound, never a replacement. Do not convert slots into block height
or expiry using an assumed duration. The persisted minimum outcome slot is the
accepted simulation slot, not a quote timestamp or reconstructed restart value.

Proposed state/API sequence (all unimplemented v2 APIs):

```text
CreateIntentV2 (INTENT, no approval)
  -> validate + independently simulate exact message in memory
RecordApprovalV2 (INTENT, immutable approval reference; CAS commit)
  -> authoritative readback + owner/context/freshness revalidation
  -> signer consumes only that committed approval and in-memory message
  -> verify exact message, signer and Ed25519 signature locally
PrepareV2 (PREPARED; approval/preparation/public signature commit)
  -> owner/block-height/approval readback checks
FenceBeforeSendV2 (one NEW committed SUBMITTING decision)
  -> final owner/context/message, policy-enabled and fresh block-height checks
  -> sendOnce (one transaction)
  -> exact finalized observation -> RecordEvidenceV2 -> ApplyOutcomeV2
```

`RecordApprovalV2` atomically inserts the unique immutable approval and sets the
snapshot reference with one revision increment. It requires the held advisory
lock/current owner generation, exact old revision, INTENT/unfenced/no preparation,
and matching order/intent/policy/message digests. A deferred two-way invariant
rejects orphan sidecars, missing references and inconsistent duplicate approvals.
Identical replay returns existing data but **never** signer authorization.

Every dependency has a bounded context; preserve the stage's current 5-second
step/30-second run upper bounds unless separately reviewed. A dependency must
honor cancellation before effects. Readback and dispatch are not atomic. The
owner lifecycle must cancel before another owner starts; a post-dispatch loss
remains uncertainty. Do not advertise exactly-once network delivery.

Recheck enabled route/policy, approval age and fresh block height immediately
before dispatch as well as before signing/fencing. A slow fence or readback may
cross last-valid height while wall-clock TTL is still fresh. Failure/unavailability
after the committed fence means no send and retained uncertainty, never rebuild
or ABORTED_NOT_SENT. Even a successful final check does not atomically bind the
future external dispatch to a database or chain observation.

Only the message digest, public signature and approved public metadata persist.
Do not persist signed bytes, a complete unsigned message plus signature, full
wire-returning RPC responses or reconstructable serialized transaction payloads.
Source/IDL files and synthetic fixtures are not signed transaction evidence.

| Durable state on restart | Required v2 behavior |
| --- | --- |
| INTENT without or with approval | Never reconstruct, sign or send. Authoritatively abort only if unfenced under the same locked contract, or retain review hold. |
| PREPARED | Never fence/send automatically. Preserve signature claim and abort/quarantine only through separately reviewed recovery. |
| SUBMITTING / RECONCILIATION_REQUIRED | Observe saved signature under persisted approval/policy; never rebuild/resign/resend. Contradictory evidence remains sticky. |
| VERIFIED_OUTCOME | Require complete matching policy/approval/preparation/evidence chain, including persisted slot floor, then idempotent accounting only. |
| ACCOUNTED | Read-only accounting result; never reapply effects. |
| Any missing/unknown version, approval or evidence | Visible recovery blocker and buy hold; never infer policy or disappear from inventory. |

For **v1** VERIFIED_OUTCOME, the current offline behavior remains documented;
it must not be rebranded as v2 approval. Production cutover inventories it as
legacy review. No fresh chain observation can retroactively prove that the
missing pre-sign semantic check happened.

## 8. Finalized evidence, native accounting and rent

FACT [TX-STATUS, RPC-IMPL]: the pinned transaction metadata exposes native and
token pre/post balances, total fee, error and optional execution details. A
payer's one net balance difference cannot identify gross swap, fee, tip and rent
components by itself. A null transaction response is not proof of non-execution.

POLICY: request the exact saved signature using explicit finalized commitment,
base64 transaction encoding and maximum wire version actually supported (legacy/
v0 boundary 0; candidate still rejects v0). Decode/round-trip, verify the expected
signature and payer Ed25519 signature, exact message digest, cluster identity,
slot >= persisted approval floor, error and complete measured metadata. A
confirmed response or Jito `Landed` does not satisfy this contract. Provider
trust/finality evidence remains a separately required policy, not a claim of
light-client cryptographic verification.

The pinned `getTransaction` handler does not apply a `minContextSlot` request
floor [RPC-IMPL]. Enforce the persisted outcome floor against the returned transaction
slot locally; record requested minimum slot as absent in its audit observation.
Do not claim this handler applied the local persisted floor.

Normalize stable chain facts before calculating `EvidenceDigest`. Request IDs,
JSON key order, retrieval time and optional changing presentation fields are not
evidence identity. Keep the first successful observation time separately;
identical final facts replay idempotently without retimestamping. Canonically
different complete chain facts commit a conflict/hold even with a stale caller
revision. Never overwrite earlier evidence to make recovery pass.

For ordinary FILLED accounting, require `ActualInputRaw == ExactInputRaw`,
`ActualOutputRaw >= MinOutputRaw`, the expected mint/recipient token-account
deltas, and for a sell exactly the locked full position generation and raw
quantity. Partial/extra input, a smaller output or changed generation are actual
violations retained for audit/hold; they never reach ordinary ACCOUNTED.

For the candidate, define all amounts in lamports:

```text
I = actual gross native swap input (buy; otherwise 0)
O = actual gross native swap proceeds (sell; otherwise 0)
F = total network fee from finalized metadata
P = priority-fee component of F (0 in the first candidate)
T = measured explicit same-transaction Jito tip
L = measured rent principal locked in wallet-owned accounts
R = measured rent principal returned to the same wallet
D = measured main payer post-balance minus pre-balance (signed)

F >= P; base fee = F - P                  # do not charge F + P
D = O - I - F - T - L + R               # other native movement must be 0
buy economic basis = I + F + T
sell realized PnL = O - F - T - frozen economic entry basis
failed transaction realized expense = -F
SOL/token execution price =
  (gross swap lamports * 10^TokenDecimals) / (actual raw token units * 10^9)
```

F is the measured total, charged once. Reference fee construction takes signature
fee and prioritization fee together and returns total fee [FEE-TOTAL]; the
priority calculation is pinned separately [FEE-CALC]. This is reference-runtime
behavior. Nonzero-price activation still needs explicit runtime compatibility
and component fixtures; `PriorityFeeKnown=false` is not an observed zero. The
first candidate's explicit zero CU price must validate under that same pinned
runtime contract before P=0 is accepted.

The price is a display projection; canonical amounts and signed PnL remain
exact. A positive gross dust-sell output smaller than fees/tip is a valid fill
with negative net proceeds, never a negative execution price or a failed fill.
Compute price as an exact rational before a checked finite display projection.
For 2,000,000,000 lamports and 4,000,000 raw units at six decimals, the price is
0.5 SOL/token. Four raw units at zero decimals, or 4,000,000,000 at nine decimals,
give the same price. Lamports/raw-unit alone is not SOL/token.
Embedded venue trading fees already reflected in actual wallet swap input/
output must not be charged again. Separate referral/integrator transfers are
forbidden. If a later profile permits them it needs distinct flow/cap fields.

POLICY: `NativeDebitCeiling` bounds **gross outgoing** payer obligations
`I + F + T + L`, before offsetting any proceeds/refunds. Tip, total network fee,
rent lock/release and raw input/output are independently bounded. Use checked
big integers for sums; monetary records must fit declared component domains.
Never derive I or O by subtracting guessed fees/rent from a wallet-net number.
Gross swap amounts require the reviewed account/CPI flow plus measured deltas.

Rent is an asset movement, not automatically PnL, a tip, swap proceeds or cost
basis. Add durable `NativeReserveAssetV2` records keyed by genesis/wallet/account,
with creation identity, principal, owner/mint, revision and locked/released
state. They survive token-position deletion and participate in inventory. The
candidate may create the exact token ATA and transient native ATA within approved
rent bounds. It may close only the native ATA. Native ATA creation and closure
can yield equal L/R in one transaction; that is not a profitable refund. Unknown
preexisting wSOL or unproven reserve ownership is UNKNOWN. No later operation
may silently expense or adopt old rent. Target-token ATA closure is unsupported.

For finalized failure: require authenticated non-null `meta.err`, zero actual
swap input/output, zero tip/rent changes and measured F > 0. The same-transaction
tip rolls back with the failed strategy; retain fee-only expense, no fill and no
position effect. Contradictory balances or a separately landed tip are outside
this profile and require reconciliation. A failed provider response alone is
not a failed on-chain transaction.

Actual finalized budget/flow violations must be retained as audit claims and
trigger a wallet-wide hold; never discard a real debit or rewrite the approved
budget to reach ACCOUNTED. Normal `ApplyOutcomeV2` must refuse the contradiction.
A separate adjudication/exception-accounting design is required before claiming
all such outcomes operationally resolved.

Use an authenticated block time only when known. Keep it in append-only
`ExecutionTimeAnnotationV2`, outside immutable monetary evidence. Unknown→known
enrichment for the same signature/slot does not create a contradictory monetary
claim. Contradictory known times add a time-attribution review flag; they do not
rewrite cashflows or erase the earlier annotation.

For v2 SQL, `created_at` is the immutable first successful retrieval time for
operations; add nullable `executed_at` plus explicit `time_attribution` and do not
label retrieval/restart time as execution time. Canonical native accounting may
commit with unknown execution time. Calendar-day risk uses known-time PnL plus
**all negative time-unknown PnL and no positive time-unknown credit**, until a
validated annotation supplies attribution. Reporting exposes a separate unknown
time bucket. Attribution updates are audited and cannot clear unrelated holds.
Missing USD never becomes zero USD: preserve native accounting with unknown USD
projection; admission requiring that valuation remains unavailable. Update v2
queries/rendering and tests together rather than reusing legacy timestamp meaning.

## 9. Concrete schema/API compatibility plan

POLICY: use the existing journal identity/registry tables across versions; do
not create a parallel signature namespace or reservation ledger. Preserve the
owner advisory-key namespace `nerau/order-owner/v1/` and wallet generation;
renaming it `/v2/` would allow simultaneous owners. Common JSON paths required
by generated columns (`intent.identity`, `intent.token`, `intent.side`, `state`,
`submission_fenced`, `prepared.signature`) stay at the same locations in the
separate v2 snapshot type. V2 hashes/interpretation are independently dispatched.

Proposed additive migration `0002_semantic_approval.sql`:

1. Under writer exclusion and the existing global migration lock, add explicit
   journal `contract_version` (existing rows 1; new v2 writes explicitly 2),
   policy/manifest registries, immutable approval/evidence-observation sidecars,
   reserve-asset inventory and necessary component/accounting columns. Preserve
   all existing signature, origin, wallet/mint/position and trade uniqueness.
2. Add immutable version and two-way order/approval/preparation references;
   same-state INTENT approval CAS is the **only** new snapshot transition.
   Unknown versions fail writes and remain visible as inventory blockers.
3. Replace guard functions with explicit v1/v2 dispatch, including trade,
   position, wallet, deferred accounted/reservation consistency and rent guards.
   V2 economic basis/price/component equations cannot reuse v1's whole-debit
   basis checks. V1 historical values/digests remain unchanged.
4. Add a database-wide minimum writer-capability gate for the live ledger, not
   merely a scoped wallet flag: legacy trade/position APIs lack wallet/genesis
   and could otherwise write an unrelated mint. Reject old unlinked live writes
   and simulation writes to that ledger. Use separate restricted application
   roles/versioned APIs; no role or permission change is executed by this doc.
5. Acquire bounded DDL locks and commit schema, guards, capability requirements
   and migration-two checksum together. Keep migration-one checksum immutable.
   Existing owner sessions/signers must be stopped before activation; a DB guard
   cannot stop an old executor from sending before its later ledger write fails.
6. New APIs check schema/version capability on opening and every mutation.
   A reader sees the version before strict decoding; old v1 write APIs refuse
   v2 rows. Unknown fields/versions are never unmarshaled then re-marshaled with
   silently dropped data. Do not operate old and new live writers together.

Proposed common mutation lock order: pinned existing advisory owner; wallet row;
canonical sorted mint rows; order row(s) sorted by ID; reservation; exact position;
reserve assets sorted by account; signature ownership. Normalize all v2 mutations
and version-aware legacy recovery to that order, with deadlock/rollback tests.
Each approval/fence/evidence/accounting CAS rechecks owner generation and lock in
the transaction. Multi-page recovery remains a revalidated inventory, not a
snapshot or standalone admission permission.

V1 history is never upgraded by defaulting fields. V1 ACCOUNTED buys may still
own an open position/reservation with historical all-debit basis. Those holdings
must appear as explicit legacy exit/reconciliation blockers: a v2 sell must not
reinterpret their generation/basis or leave them silently unmonitored. An
evidence-backed exit-only/adjudication contract is a separate dependency. No
empty-position scan may clear unresolved orders, rent assets or review holds.

Exact proposed next code/API surfaces, **not authorization to edit them**:

| File/module | Required change and tests |
| --- | --- |
| New `internal/model/order_semantics.go` + `_test.go` | Separate strict v2 records, canonical encodings/digests, fee/rent/flow validators; v1 golden digests unchanged; unknown version/field, uint64/2^53 and hash-cycle regressions |
| New `internal/store/migrations/0002_semantic_approval.sql`; `internal/store/store.go` | Ordered migration runner, checksum/version/capability dispatch; never mutate migration one; component-aware PnL and explicit time-unknown behavior |
| New `internal/store/orders_semantics.go` + `_test.go`; `internal/store/orders.go` | `CreateIntentV2`, `RecordApprovalV2`, `LoadApprovedV2`, `PrepareV2`, `FenceBeforeSendV2`, `RecordEvidenceV2`, `ApplyOutcomeV2`, version-aware `RecoveryInventory`/position/rent loading; unified locks/claims; retain v1 read compatibility and explicit legacy blockers |
| New `internal/exec/semantic_policy.go`, `semantic_decode.go`, `semantic_simulation.go` and tests | Immutable registry loader; canonical message/account/ABI validation; default unavailable adapter; fake-only exact-message simulation protocol; no new runtime constructor yet |
| New later `internal/exec/semantic_outcome.go` + tests; existing `verify.go` only in a separately scoped transition | Exact finalized signature/message/program/slot and canonical flow verification; no legacy net-only receipt reuse |
| Existing frozen `journal_stage.go` and `_test.go`, later explicitly reassigned | Approval-before-sign API/CAS readback and v2 contracts; persisted floor on VERIFIED replay; no current edits or production callers |
| Later `internal/pipeline/accounting.go`, `positions.go`, `reconcile.go`, `pipeline.go`, `cmd/nerau/main.go` and tests | Coherent buy/sell/accounting/recovery cutover only after previous gates, writer exclusion and separate authorization; never partially mix v2 accounting with legacy position mutation |
| Test fixtures under `internal/exec/testdata/semantic_v2/` | Pinned public source/ABI metadata, canonical synthetic messages, normalization and expected result files; no application keys or broadcastable funded payloads |

Required SQL tests use a **new separately authorized disposable target**; the
previous rehearsal server has been removed. This document neither reconnects
nor provisions anything. Test populated v1/v2/unknown-version histories, missing
and orphan sidecars, approval CAS/rollback/response loss, cross-version signature
claims, old-writer refusal, reserve assets after full sell, exact PnL and restart
inventory before accepting the migration or repository changes.

## 10. Adversarial acceptance matrix

Every row is mandatory before activating its relevant profile. All initial
decoder/model/stage rows run with deterministic offline fakes. DB rows require
the separately scoped target above. A denotes ACCEPT-FIXTURE, R REJECT, U UNKNOWN.
No A row overrides the currently empty active route allowlist. A/R and R/U rows
are separate positive/negative or contradiction/missing-evidence subfixtures,
never a nondeterministic expected result. R/U applies to the operation named by
the fixture; a refused later time annotation does not erase prior accounting.

| ID | Fixture/perturbation | Expected | Required effect/assertion |
| --- | --- | --- | --- |
| P01 | Empty active route set, otherwise valid swap | R | No approval/sign/fence/send |
| P02 | Complete, reviewed synthetic one-hop profile and exact message | A | Only the declared instruction/account graph validates |
| P03 | Current Jupiter V1 assembled transaction | R | Existing refusal unchanged |
| P04 | HTTP V2 response decoded with archived V1 IDL/percent | R | Version mismatch before approval |
| P05 | Missing current swap ABI, venue CPI rule or deployed program pin | U | No signer; missing artifact named |
| P06 | Policy/decoder/source digest changes after INTENT or approval | R | Immutable attempt preserved; mutable config cannot widen it |
| P07 | Keyless advertised access but authentication/schema not established | U | No guessed credentials or automatic paid tier |
| P08 | Same HTTP field rounded above 2^53, exponent or fractional raw unit | R | No float-derived amount enters intent |
| W01 | Legacy canonical complete transaction within candidate bounds | A | Exact bytes/digest and one required signer |
| W02 | v0 before resolver acceptance; wire-v1/unknown version | R | No implicit SDK/version upgrade |
| W03 | Empty or nonempty ALT descriptor in current candidate | R | Descriptor count, not referenced-address count, checked |
| W04 | Future v0 resolver: wrong owner/lifecycle/warmup/index/ordering | R/U | Missing state U; known invalid state R; no API-map trust |
| W05 | Extra signer, foreign payer/recipient, writable program | R | No signer invocation |
| W06 | Static/loaded alias, invalid index, trailing bytes/length overflow | R | Bounded parser; no partial decode |
| W07 | ATA funding wallet repeated in its exact owner role | A | Legitimate instruction index reuse survives; privileges bounded |
| W08 | Extra writable key/unrecognized remaining account | R | No permissive 'unused account' fallback |
| W09 | System all-zero program ID used as program, valid role | A | Not rejected by the identity nonzero-key rule |
| I01 | Compute tags/lengths/order and fixed zero price as specified | A | Requested fees, not consumed units, used for caps |
| I02 | Duplicate CU limit/price; tags 0/1/4; price above policy | R | No hidden priority-fee increase |
| I03 | Swap split/multihop/shared accounts/ExactOut or unknown callee | R | One-hop claim decoded, not trusted from HTTP label |
| I04 | ATA wrong mint/owner/program/derived address, RecoverNested | R | Exact PDA and state rules |
| I05 | Token-2022, extension/hook, delegate/authority/mint/burn | R | No unknown token semantics |
| I06 | Whole-wallet sell exceeds frozen generation/quantity | R/U | Extra deposit U if attribution unresolved; never sell it automatically |
| I07 | Unexpected token transfer, closure or preexisting wSOL | R/U | No foreign funds/basis/reserve adoption |
| I08 | Tip wrong recipient, pipeline tip plus Jito tip, extra transfer | R | One fixed same-transaction tip only |
| I09 | Rent lock/release or total gross debit above its cap | R | Proceeds/refunds do not mask debit obligations |
| S01 | Independent exact-message unsigned simulation, full coverage | A | Explicit false signature/blockhash flags, accepted context/facts |
| S02 | Provider simulation only; wrong digest/changed blockhash | R/U | Missing independent source U; known mismatch R |
| S03 | Missing account/trace/fee/units/error field | U | Not interpreted as zero/success |
| S04 | Returned context below requested floor, stale/spread observation | R/U | No approval from unsupported context |
| S05 | Approval expires during readback, signing, fence or final dispatch check | R | No next sensitive side effect; post-fence no send and uncertainty retained |
| S06 | Block height becomes expired during fence/readback though TTL fresh | R | Fresh height rechecked immediately before dispatch; zero send after expiry |
| S07 | Message/CU/tip/recipient changed after successful simulation | R | No partial reapproval or reuse of old simulation |
| S08 | Policy/route disabled after approval or fence | R | Recheck before signing and final dispatch; no send, hold persists after fence |
| S09 | Final owner/height/policy freshness read unavailable or cancelled | U | No send; committed fence never becomes permission to rebuild or abort as not sent |
| S10 | Required pre-sign native valuation/security evidence unavailable | U | Admission unavailable; never substitute an unknown projection with zero or a caller-supplied digest |
| D01 | RecordApprovalV2 commit then lost response | U | No signing on that run/restart; exact approval still discoverable |
| D02 | Orphan approval or missing/mismatched snapshot reference | R | Deferred transaction rollback; no half-approval |
| D03 | Approval/signature/preparation replay with changed identity | R | Conflict quarantine; no second approval/sign/send |
| D04 | Correct message signed by wrong key/nonzero tampering | R | Local Ed25519 rejection before PREPARED/fence |
| D05 | Owner loss/cancel before any dependency, or after its commit | U | No detached mutation/sign/send after loss; fence survives |
| D06 | Replayed/ambiguous fence, including crash before HTTP | U | Zero resend; never ABORTED_NOT_SENT after fence |
| D07 | Send succeeds but acknowledgement lost or substituted | U | Locally known signature retained; one send invocation |
| D08 | RequireReconciliation write fails or commits without response | U | Existing fence/hold survives same/fresh instance replay |
| E01 | Exact finalized transaction, persisted floor and complete deltas | A | Store normalized stable evidence then atomic apply |
| E02 | Finalized slot below floor; wrong signature/message/genesis | R | No accepted evidence/accounting; quarantine after fence |
| E03 | Null/pruned transaction, timeout, confirmed-only or bundle Landed | U | Never infer failure, expiry clearance or successful fill |
| E04 | Same final facts with different JSON order/retrieval time | A | Same evidence digest; first time retained; no duplicate effects |
| E05 | Contradictory complete evidence, including stale revision | R | Conflict and wallet hold committed before refusal |
| E06 | Finalized failure with measured F, no fill/tip/rent movement | A | Fee event once; zero position effect |
| E07 | Error response guessed as chain failure; missing fee/debit | U | No fabricated fee-only evidence |
| E08 | Actual finalized debit/fee over budget | R | Preserve audit claim and risk hold; do not rewrite budget or erase debit |
| E09 | Finalized partial/extra input, below-floor output or wrong sell generation | R | Retain actual claim and wallet hold; no ordinary ApplyOutcome or fabricated complete fill |
| E10 | Same valid evidence, execution time unknown then authentically enriched | A | Monetary digest/effects unchanged; append time annotation once and update attribution only |
| E11 | Same evidence with contradictory known execution-time annotations | R | Reject ordinary attribution update, record time-review flag; do not alter accepted cashflows |
| A01 | Buy with known target-ATA rent and transient wSOL L/R | A | Basis I+F+T; reserve asset separate; conservation equation exact |
| A02 | Sell gross output positive but smaller than F+T | A | Positive gross price, negative net/PnL, real fill |
| A03 | Rent refund incorrectly counted as sell proceeds | R | Separate principal ownership and flow required |
| A04 | Priority fee charged both inside and after metadata F | R | No double-counting |
| A05 | Wallet net offered without distinguishable gross/rent components | U | No guessed component values |
| A06 | Full sell deletes token position but rent asset remains | A | Asset remains in inventory/recovery and is not silently expensed |
| A07 | Complete valid native outcome; optional execution time/USD unknown | A | Native accounting once, explicit unknown time/USD, all negative time-unknown risk debits retained; projections/admission needing missing facts remain unavailable |
| A08 | Exact price examples at 0/6/9 decimals and raw amounts above 2^53 | A | Rational SOL/token uses both scales; the three section 8 examples all equal 0.5; no floating-point reconstruction |
| A09 | Wrap/swap/unwrap or rent principal counted twice | R | Economic I/O/L/R counted once; internal actions remain in trace facts, not duplicate PnL |
| C01 | Existing v1 canonical data and digests after migration two | A | Bytes/values unchanged; no defaulted approval or basis rewrite |
| C02 | v1 VERIFIED replay offered as v2-approved | R | Explicit legacy blocker, never invented simulation floor |
| C03 | Unknown contract version or dropped-field decoder | R/U | Refuse writes; visible recovery blocker rather than omission |
| C04 | Old unscoped live writer on an unrelated mint after cutover | R | DB-wide capability/role boundary, not only reservation collision |
| C05 | V1/V2 owner attempt in different lock namespaces | R | Same advisory namespace/generation; simultaneous owner impossible |
| C06 | Duplicate signature/origin or active mint across versions | R | Unified ownership/reservation uniqueness |
| C07 | V1 ACCOUNTED buy still has an open generation | U | Legacy exit/review explicitly inventoried; no silent stranding/adoption |
| C08 | Approval/evidence/apply transaction rollback, response loss/restart | U/A | Never resend; committed facts recover; trade/position/rent/PnL effects once |
| C09 | Simulated request shares live order/mint identifiers | R | Separate simulation namespace; cannot fence/clear live claims |
| C10 | Construct every supporting record in topological order, then alter a referenced payload or add an ancestor backlink | A/R | Valid DAG resolves; changed payload/hash or approval/evidence hash cycle rejected before approval |
| C11 | Unknown/missing template tag, scalar type, optional encoding or unresolved prerequisite kind | R | Canonical encoding has one interpretation; unvalidated 64-hex strings never grant trust |
| C12 | Metadata network fee uses invented destination/instruction index | R | Only typed RUNTIME_FEE/TRANSACTION_METADATA representation; amount equals metadata F |
| C13 | Reserve creation/release, recreate same account or stale asset revision | A/R | Matching generation/evidence conserves principal; re-creation new generation; stale or duplicate release refuses without losing history |
| C14 | Set-input permutations, duplicate members or noncanonical encoded order | A/R | Constructor permutations yield the same digest; duplicate members and unsorted canonical payloads refuse; semantic wire lists are never reordered |

For each row record fixture hash, policy/schema/source pins, requested/returned
context, expected typed reason, dependency call trace, persisted before/after
state and side-effect counts. Negative tests must demonstrate the asserted
failure, not pass because a default unavailable dependency rejected earlier.
Golden component examples must include uint64 edges, checked sum overflow,
amounts above 2^53, zero-but-known observations and one-lamport PnL.

## 11. Narrow implementation order and external prerequisites

The first recommended bounded implementation is **v2 pure record/canonical
digest validation and adversarial fixtures only**, in
`internal/model/order_semantics.go` and `_test.go`. Freeze every array schema,
error reason and v1 compatibility fixture. No signer/provider/runtime changes.
This yields reviewable, executable validation work without choosing an
unsupported swap decoder or accessing a database.

Next separately scoped slices: approval-sidecar/versioned repository and
migration-two rehearsal; offline envelope/ABI/account-flow decoders using a
complete reviewed route manifest; fake-only exact-message simulation/finalized
evidence adapters; then explicit stage/runtime integration after domain review.
Keep owner lifecycle, buys/sells, rent/basis and recovery changes coherent.

Before any executable route is accepted, all of the following are still real
prerequisites, not work that this document claims to have performed:

1. Pin a current exact swap ABI/discriminator and complete one-venue account/CPI
   template, decoder implementation and adversarial fixtures. The historical
   V1 IDL and V2 HTTP schema cannot supply the missing semantics by analogy.
2. Establish acceptable deployed-program/source/runtime/upgrade identity and
   provider/network/finality trust, with fresh account/mint/recipient evidence.
   This requires separately authorized chain/provider access; none was made here.
3. Resolve advertised keyless versus OpenAPI authentication behavior through a
   separately authorized bounded free-access check. API access still grants no
   signing, funded use, paid tier or endpoint-switch permission.
4. Implement/rehearse v2 migration, approval durability, component accounting,
   writer exclusion, legacy exit/reconciliation and reserve-asset recovery.
   No production DB or new disposable DB is authorized by this artifact.
5. Complete Buffey's domain acceptance, independent security review, startup
   ownership/recovery and operational rollout gates. Funding/deployment remain
   separately closed even after an offline decoder passes all fixtures.

## 12. Scope and review record

This task may create only this project document. Existing Go/SQL/module files,
the frozen stage, integration checklist and applied migration are not edited
by the contract corrections. Final status links may be updated separately by
Buffey after review; they do not implement the contract.
Public official documentation/source GETs are the only external requests.
No quote/build/order/execute, RPC, chain, simulation, tip-account or provider API
was called. No account/key/subscription was created; no signing, dispatch,
database connection, migration, service, deployment or commit occurred.

Temporary evidence contains raw **public source files**, source hashes and the
non-secret local baseline. Direct Solana HTML retrieval returned HTTP 429; no
bypass was attempted. No separately retained successful body/readback for those
HTML references was available in the handoff, so they are not used as established
facts. Pinned RPC/status/fee sources supply the cited implementation evidence.
An initially suggested ATA commit returned 404 and was
withdrawn; the verified replacement is recorded below. Missing schema/bytecode
evidence remains explicit. These failures are not live API availability tests.

Independent review must check: the external-fact/source pins; version/digest
compatibility; absence of hash cycles; old-writer/owner exclusion; exact approval
and slot recovery; complete instruction rejection; native/rent conservation;
no persisted replayable payload; and actionable acceptance fixtures. Release
requires resolving every material finding and a final source/ownership readback.

## 13. Primary-source registry

The following are immutable source-body pins unless explicitly marked mutable
documentation. SHA-256 covers the fetched response bytes, not deployed program
bytes. Separate repositories/releases are **reference snapshots**, not a claim
that they form one compatible runtime release. Retrieval timestamps are UTC;
their local date is November 27, 2026. No source/IDL is a chain attestation.

Source-body pins and exact retrieval metadata follow below.

### JUP-OVERVIEW

[Official pinned source](https://raw.githubusercontent.com/jup-ag/docs/d40d936979af3ec75a12a053e3fbeb1f75eb31ce/swap/index.mdx).

Retrieved `2026-11-26T20:14:09.266406+00:00`; 17,364 bytes.

```text
SHA-256 29856959224b6f092e91d9f01238cd4af60f1b2d943eb631a913451e43f40417
```

### JUP-RATES

[Official pinned source](https://raw.githubusercontent.com/jup-ag/docs/d40d936979af3ec75a12a053e3fbeb1f75eb31ce/portal/rate-limits.mdx).

Retrieved `2026-11-26T20:14:09.301618+00:00`; 5,435 bytes.

```text
SHA-256 b973eaaf917e40f32b49d4629a78ef0f78dbc6d163264798c40a02f66eaba3d3
```

### JUP-OPENAPI

[Official pinned source](https://raw.githubusercontent.com/jup-ag/docs/d40d936979af3ec75a12a053e3fbeb1f75eb31ce/openapi-spec/swap/v2/swap.yaml).

Retrieved `2026-11-26T20:14:09.282345+00:00`; 32,982 bytes.

```text
SHA-256 c6da6e2d3a048b3dcf81c43bc4002ac7cedd4ad774d4a372b474a8e93dfb1734
```

### JUP-BUILD

[Official pinned source](https://raw.githubusercontent.com/jup-ag/docs/d40d936979af3ec75a12a053e3fbeb1f75eb31ce/swap/build/index.mdx).

Retrieved `2026-11-26T20:14:09.240298+00:00`; 25,780 bytes.

```text
SHA-256 3284c0efec41636569a6cc8ffa3540235015046155b1231d3ae8d45078386165
```

### JUP-MIGRATION

[Official pinned source](https://raw.githubusercontent.com/jup-ag/docs/d40d936979af3ec75a12a053e3fbeb1f75eb31ce/swap/migration/metis-to-build.mdx).

Retrieved `2026-11-26T20:14:09.604610+00:00`; 5,547 bytes.

```text
SHA-256 2f12fc3f5dadb0856e8d9fc560b6672deee0f45dbebd385ac5e9d73351e44c44
```

### JUP-LEGACY-IDL

[Official pinned source](https://raw.githubusercontent.com/jup-ag/jupiter-cpi/12bc5f67b94a2c3edc74d6e721a19442124a0bad/idl.json).

Retrieved `2026-11-26T20:14:09.709562+00:00`; 76,690 bytes.

```text
SHA-256 764ea6d71b77458fd33aeb308d6e6bb19e660fc5320c5359f3b9cac96eba5c50
```

### JITO-SOURCE

[Official pinned source](https://raw.githubusercontent.com/jito-labs/jito-docs/e759605532483bc858553fc05bc2675dfab94729/docs/source/lowlatencytxnsend.md).

Retrieved `2026-11-26T20:14:09.666547+00:00`; 36,053 bytes.

```text
SHA-256 bd516d3890f500f842ea95020718dc7e07f1cc8693b09b0ce0db70d940146ec5
```

### SPL-TOKEN-ID

[Official pinned source](https://raw.githubusercontent.com/solana-program/token/31646dce3df0a03d468a14913f01b9fd3c3adad0/interface/src/lib.rs).

Retrieved `2026-11-26T20:08:31.985886+00:00`; 676 bytes.

```text
SHA-256 897b5652c8261da299a7b512fd39744916da84a9fc937650ac6c1853aa482ee4
```

### SPL-TOKEN-IX

[Official pinned source](https://raw.githubusercontent.com/solana-program/token/31646dce3df0a03d468a14913f01b9fd3c3adad0/interface/src/instruction.rs).

Retrieved `2026-11-26T20:08:31.995189+00:00`; 69,361 bytes.

```text
SHA-256 4f26ecac09a04fd307adb52024061996fff3b660c12693bb050313eedeed2fcc
```

### NATIVE-MINT

[Official pinned source](https://raw.githubusercontent.com/solana-program/token/31646dce3df0a03d468a14913f01b9fd3c3adad0/interface/src/native_mint.rs).

Retrieved `2026-11-26T20:12:38.704126+00:00`; 234 bytes.

```text
SHA-256 3b1f3971bd007cae10f0b3eb45ad50699c382f9eed178fdea7be9e3b692b0d9c
```

### ATA-ID

[Official pinned source](https://raw.githubusercontent.com/solana-program/associated-token-account/0b867b5340cd001e5980d8ca7928effc4e10015c/interface/src/lib.rs).

Retrieved `2026-11-26T20:12:37.804787+00:00`; 301 bytes.

```text
SHA-256 c459c7ce80d2438327b551a15ddd488fcc12098bd915892fe7918943516796e0
```

### ATA-IX

[Official pinned source](https://raw.githubusercontent.com/solana-program/associated-token-account/0b867b5340cd001e5980d8ca7928effc4e10015c/interface/src/instruction.rs).

Retrieved `2026-11-26T20:12:37.917536+00:00`; 6,357 bytes.

```text
SHA-256 033191cb1316fe2370fb9f694b0a0f9f140f647ca44661f07cb661ed4aa8c56d
```

### ATA-ADDRESS

[Official pinned source](https://raw.githubusercontent.com/solana-program/associated-token-account/0b867b5340cd001e5980d8ca7928effc4e10015c/interface/src/address.rs).

Retrieved `2026-11-26T20:12:37.912997+00:00`; 1,899 bytes.

```text
SHA-256 b3a86ce5683f5b09327602fef8139f8896863c98505d6410b2de5e22461b5959
```

### SYSTEM-IDL

[Official pinned source](https://raw.githubusercontent.com/solana-program/system/e9cb05138ea802b01f1ddf79ea140dcd765c9db6/idl.json).

Retrieved `2026-11-26T20:12:38.002998+00:00`; 55,273 bytes.

```text
SHA-256 bb1a83194457a7fc735f9e5a806ecaced94a17276fc7b45f356171810f15b63a
```

### COMPUTE

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/solana-sdk/0eafbd26898435e1154213bf1b133a06a68db110/compute-budget-interface/src/lib.rs).

Retrieved `2026-11-26T20:08:31.977802+00:00`; 3,415 bytes.

```text
SHA-256 79a548b93131470df20ebc5df5841068bfcdc036beec130f91d41d4ca817f1a2
```

### SDK-IDS

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/solana-sdk/0eafbd26898435e1154213bf1b133a06a68db110/sdk-ids/src/lib.rs).

Retrieved `2026-11-26T20:12:38.510445+00:00`; 3,736 bytes.

```text
SHA-256 2f19559c47833a57d82674bb95dc6e22c8839c7a111e8234516c22905360921b
```

### V0

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/solana-sdk/0eafbd26898435e1154213bf1b133a06a68db110/message/src/versions/v0/mod.rs).

Retrieved `2026-11-26T20:08:32.432724+00:00`; 29,213 bytes.

```text
SHA-256 f26d3e246e1ba658a32f2ff66a9c6852172db9cba2873684dd57c7118421734e
```

### RPC-IMPL

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/agave/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs).

Retrieved `2026-11-26T20:08:32.545407+00:00`; 386,905 bytes.

```text
SHA-256 ea327e7db369929af46f8fbe5810b70a5d15ff8a6cd1efadfc309886083b518d
```

### TX-STATUS

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/agave/a203300045b405f86c9c84308b2eae76af69ac3b/transaction-status-client-types/src/lib.rs).

Retrieved `2026-11-26T20:08:32.427980+00:00`; 36,896 bytes.

```text
SHA-256 05a87660370afba4ce79779235bf59f12ac8e1fba5ecde6e11af059709e858e3
```

### FEE-CALC

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/agave/a203300045b405f86c9c84308b2eae76af69ac3b/compute-budget/src/compute_budget_limits.rs).

Retrieved `2026-11-26T20:40:44.488940+00:00`; 3,493 bytes.

```text
SHA-256 2d945ab0c88f2f0964f1468ea4f3fa49d3acf066ba89a33aa84f7c3cad073d9c
```

### FEE-TOTAL

[Official pinned source](https://raw.githubusercontent.com/anza-xyz/agave/a203300045b405f86c9c84308b2eae76af69ac3b/fee/src/lib.rs).

Retrieved `2026-11-26T20:40:45.292389+00:00`; 3,837 bytes.

```text
SHA-256 ef2edccd6b5a4f8095e8473eb0ec0cc5afff3e60c07493194c95c10780ef1349
```

### Unretrieved mutable documentation references

- **SIM-DOC:** [Solana simulateTransaction](https://solana.com/developers/docs/rpc/http/simulatetransaction).
- **FINAL-DOC:** [Solana getTransaction](https://solana.com/developers/docs/rpc/http/gettransaction).
- **TX-DOC:** [Solana transaction structure and version documentation](https://solana.com/developers/docs/core/transactions).
- **UPGRADE-DOC:** [Solana deployment and upgrade documentation](https://solana.com/developers/docs/core/programs/deploying).

The original direct GET records for these references contain HTTP 429 failures,
not successful body hashes. No successful independent read is asserted by this
artifact. These are navigation references only; normative external claims above
use the retained pinned sources instead. They are not proof of cluster feature
activation. Pinned RPC-IMPL/TX-STATUS/V0/FEE-CALC/FEE-TOTAL provide the relevant
implementation references.
No quote/build/order/execute or live RPC endpoint was requested to research
this document; RPC documentation/source URLs are public references only.
