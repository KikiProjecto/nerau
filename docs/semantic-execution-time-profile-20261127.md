# Execution-time facts: first offline profile

November 27, 2026, Asia/Jakarta. Scope owner: Buffey.

This freezes the first pure-model `ExecutionTimeFactsV2` leaf from section 4 of
`semantic-route-contract-20261127.md`, snapshot
`f1ce35baf066aae33415d4c7271b1dda3565b7b44a5b498e2ff454641f4e6447`.
It describes a reported time observation. Valid syntax or a matching digest
does not establish an authentic source, finality, a measured block time or a
transaction's existence. No provider or execution path is activated.

The complete canonical payload is exactly:

```text
["2",GenesisHash,Signature,Slot,BlockTimeKnown,BlockTimeMicros]
```

The digest domain is `nerau/execution-time-facts/v2`. Existing v2 codec rules,
resource ceilings, original-byte canonical parsing and error classification
apply. The boolean occupies its own fixed position; this is not an optional
array and an unknown time still occupies the final position as `"0"`.

## Required values and API boundary

- Version is exactly the string `"2"`.
- GenesisHash is canonical nonzero 32-byte base58, matching the existing
  `CoreIdentityV2` claimed-genesis rule. Check the 44-byte text ceiling before
  decoding a caller-created value. It claims scope; it does not verify a network.
- Signature is canonical nonzero 64-byte base58, following the existing order
  signature value rule. Check the 88-byte text ceiling before decoding. This
  leaf checks representation only: it has no message to verify cryptographically.
- Slot is a uint64 encoded as a canonical decimal string. Zero is representable;
  no positive-slot rule is introduced by this descriptor. A future accepted
  observation must bind the actual evidence slot and its applicable floor.
- BlockTimeKnown is a JSON boolean. False requires BlockTimeMicros equal to
  zero. True permits zero and every other uint64 value: known zero and unknown
  are different records. No wall clock, retrieval time, slot-duration estimate,
  positivity assumption or freshness inference is used to construct a time.
- BlockTimeMicros is UTC Unix microseconds as a canonical unsigned decimal
  string in this initial profile. Negative timestamps are unsupported, rather
  than silently clamped or converted. All integer precision must be preserved,
  including values above 2^53 and the uint64 maximum. Reject JSON numbers,
  signs, exponents, fractions, leading zeros, overflow and omitted fields.

Implement the existing leaf API convention: `Validate`, `CanonicalJSON`,
`Digest`, `ParseExecutionTimeFactsV2`, `MarshalJSON` and atomic
`UnmarshalJSON`. Failed parsing returns the zero record; failed receiver
decoding leaves its prior value unchanged. A nil receiver fails. Errors wrap
the existing unavailable sentinel and never echo untrusted payloads. Returned
canonical byte slices are independently owned. `ParseExecutionTimeFactsV2`
must receive the original bytes for complete raw canonicality; an enclosing
standard JSON decoder can consume outer whitespace before a custom unmarshaler.

`Validate` is value validation only. It must not be named or described as source
acceptance, signature verification, finalized evidence or time attribution.
Implement no provider, registry, evidence resolver, annotation attachment,
accounting or timestamp override in this slice. Parent evidence digests and
cashflows never change merely because this record is added.

## Ownership and acceptance

The proposed code ownership is only new
`internal/model/semantic_time.go` and `semantic_time_test.go`. Reuse the released
private codec without editing codec, root, v1, SQL, executor or runtime files.
The base contract and this reviewed profile remain frozen during implementation.

Freeze independent literal payload/digest fixtures before implementation for
unknown time, known zero, a known nonzero time, and integers above 2^53 through
uint64 maximum. Test every fixed field's order/type and digest binding, both
Known states, canonical/nonzero/wrong-size base58, inclusive bounds, exact
uint64 parsing, malformed/object/extra/missing/trailing/noncanonical input,
parser resource limits, atomic failed decoding and error redaction. Preserve
the v1, CoreIdentityV2 and provider-root goldens.

Acceptance requires independent review, focused tests/race repetitions,
unfiltered full offline tests/race, vet, build, formatting, whitespace and
protected-source hash checks. Record every skip. No database target is created
or connected to; the prior disposable target was removed. Unchanged existing
deterministic signing fixtures may run in the offline suite; no new signing or
dispatch is part of this leaf.

Authenticating this observation, resolving its evidence identity and attaching
append-only `ExecutionTimeAnnotationV2` remain separate unfinished work. A
future unknown-to-known enrichment must not mutate monetary evidence or invent
an execution time; contradictory known times need separate attribution review.
This leaf is not completion of the contract's 78-row adversarial matrix.
