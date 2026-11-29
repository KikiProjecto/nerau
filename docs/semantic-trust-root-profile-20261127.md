# Provider trust-root descriptor: first offline profile

November 27, 2026, Asia/Jakarta. Scope owner: Buffey.

This is the local value profile for the next pure-model leaf in section 4 of
`semantic-route-contract-20261127.md`, snapshot
`f1ce35baf066aae33415d4c7271b1dda3565b7b44a5b498e2ff454641f4e6447`.
It freezes previously unspecified lexical choices before the first root
implementation. These are Nerau policy choices, not upstream API requirements.
No provider, URL, trust root, route or administrative acceptance is activated.

The canonical payload is exactly:

```text
["2",SourceID,HTTPSOrigin,ExpectedGenesis,Role,AssuranceKind,AcceptanceRevision]
```

The digest domain is `nerau/provider-trust-root/v2`. Existing v2 codec rules,
resource ceilings and raw canonical decoding apply. No v1 type/digest, codec
behavior, existing root history or runtime constructor changes in this slice.

## Required values

- Version is exactly the string `"2"`.
- SourceID is a nonempty ASCII identifier matching `[A-Za-z0-9_.:-]+`, up to
  the existing 4,096-byte scalar ceiling. Case is significant. No whitespace,
  Unicode, slash, control character or implicit trimming is allowed. This does
  not introduce the unrelated 128-byte order-ID or 256-byte origin-ID limits.
- ExpectedGenesis uses the same canonical nonzero 32-byte base58 rule as
  `CoreIdentityV2.GenesisHash`. It identifies a claimed scope, not a verified
  network observation.
- Role is exactly CHAIN_RPC, QUOTE_HTTP, MARKET_HTTP or SECURITY_HTTP.
- AssuranceKind is OPERATOR_ACCEPTED_RPC if Role is CHAIN_RPC, and exactly
  OPERATOR_ACCEPTED_HTTP for the three HTTP roles. These names describe the
  required external assurance; a caller-created record does not establish it.
- AcceptanceRevision is a positive uint64 encoded as a canonical decimal
  string. Zero, overflow, signs, leading zeros, exponents and JSON numbers
  are rejected.

## HTTPS origin spelling

The initial descriptor profile admits only a literal `https://` prefix followed
by an ASCII DNS hostname and an optional explicit port. It performs no DNS,
HTTP, certificate or provider availability checks.

- Hostname spelling is lowercase, with no trailing dot. Total hostname length
  is at most 253 bytes; each nonempty label is 1–63 bytes, contains only
  `a-z`, `0-9`, `-`, and begins and ends with a letter or digit. The hostname
  must contain at least one ASCII letter. Single-label fixture names are allowed.
- The final hostname label must not be entirely decimal digits, or `0x`
  followed by zero or more hexadecimal digits, regardless of its numeric range.
  Reject number-like host spellings rather than relying on a later URL client
  to interpret them. Refusal fixtures include `https://2130706433`,
  `https://0177.0.0.1`, `https://0x7f000001`, `https://0x7f.0.0.1` and
  `https://0x`, `https://0x.0x`, `https://0x:8443`, `https://0x.0x:8443`,
  `https://rpc.example.123` and `https://rpc.example.0x`;
  an optional port never changes this check.
- IP-literal forms, IPv6 brackets, zone identifiers, Unicode hostnames and
  percent escapes are unsupported in this first profile. ASCII `xn--` labels
  follow the same lexical rule without an IDNA lookup or conversion. This is
  syntactic admission only, not evidence about a domain's identity.
- An explicit port is a canonical decimal integer from 1 through 65535.
  Leading zeros, signs, an empty port and explicit default port 443 are
  rejected. The default port is represented only by its absence.
- User information, credentials, path (including `/`), query (including an
  empty `?`), fragment (including an empty `#`), whitespace and backslash are
  rejected. The implementation rejects alternate spellings; it never silently
  normalizes an origin before hashing it.

These restrictions freeze the first admitted value set; they do not assert that
other HTTPS origin forms are unsafe or nonexistent. Any later expansion needs
an explicit reviewed profile decision, compatibility fixtures and no automatic
administrative activation.

## Implementation and acceptance

The only source ownership proposed is new `internal/model/semantic_trust.go`
and `semantic_trust_test.go`. Implement `ProviderTrustRootV2` only, following the
existing identity API: validation, canonical bytes, domain digest, strict raw
parser, JSON marshal and atomic JSON unmarshal. Reuse private codec helpers
without editing their released files. No caller field or method may claim to
activate, approve, contact or authenticate a provider.

Freeze literal independent array/digest fixtures before implementation. Test
all four role/assurance combinations, positive uint64 edges and values above
2^53; every origin/identifier rule and inclusive boundary; malformed, missing,
extra, duplicate/object-shaped and noncanonical input; and unchanged receivers
on failed decoding. Preserve v1 and CoreIdentityV2 golden fixtures. Run focused
tests/race, full offline tests/race, vet, build, formatting and independent review.
Record all skips. These are leaf-model tests, not completion of the contract's
profile-level matrix or administrative trust acceptance.

`ProviderTrustPolicyV2`, method/commitment permission enums, referenced-root
resolution, active acceptance/revocation, program trust, canonical record graph
validation, databases and runtime wiring remain outside this leaf assignment.
They must not acquire placeholder allow-all behavior from this record.
