# Parent primary-reference notes · December 23, 2026

These are narrow documentation checks supporting the research synthesis, not
runtime observations, installed-version qualification, test execution, or
approval of a new action. The five workers used local sources and explicitly
identified installed dependency excerpts; this parent supplement adds three
public primary references. Context7 remained quota-exhausted and was not retried.

## Retrieval and scope

The parent attempted the system web search and a direct Go-doc open; neither
returned usable content or citation identifiers in this session. One subsequent
Tavily extract request retrieved the three public pages below successfully, with
no failed results. No `chunks_per_source` parameter was used. Only the relevant
passages were interpreted, not every navigation link or code example. No link
was followed from attacker-controlled token metadata. No Nerau runtime market,
model, Telegram, RPC, signing, trading, DB or deployment request was performed.
The research-service billing provider supplied no per-task token/cost totals.

## R1 — Go result-event semantics

Primary source: <https://pkg.go.dev/cmd/test2json>, retrieved December 23, 2026.
Moving command documentation, not a pinned Go 1.27.5 source receipt.

The command documentation distinguishes test-start/run events, named test
pass/fail events and package-level events. JSON conversion makes observed
execution inspectable; an expected test selector is not an observed event.
A nonexistent output stream does not identify where an enclosing launcher
stopped. No diagnostic invocation follows from reading these docs.

**Project application:** the source-origin receipt has zero observed events,
so its two expected selectors receive zero execution credit. This is already
established by the saved receipt; documentation does not establish a root cause.
See [the stopped packet](/home/kiki/Developments/nerau/docs/evidence/source-origin-20261223/README.md)
and [the delivery analysis](/home/kiki/Developments/nerau/docs/research-expansion-20261223/validation-delivery.md:138).

## R2 — Builder context versus final runtime contents

Primary source: <https://docs.docker.com/build/concepts/context/>, retrieved
December 23, 2026. Moving Docker documentation, not proof of the installed
Docker/BuildKit version or the contents of any Nerau image.

A filesystem build context makes recursively selected files available to the
builder; ignore rules filter that context. Availability to a build and presence
in a final image are different claims. A narrow final COPY cannot by itself
certify the input context or all intermediate/cache exports.

**Project application:** inspect the current `COPY . .` and `.dockerignore`
separately from final runtime COPY. Do not assert that development evidence is
present in the final image, or that a native CLI build qualifies an image. No
build, pull, image inspection or Docker command was run for this research.
See [delivery findings](/home/kiki/Developments/nerau/docs/research-expansion-20261223/validation-delivery.md:236).

## R3 — Logging confidentiality is separate from escaping and truncation

Primary source:
<https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html>,
retrieved December 23, 2026. Guidance, not a Nerau security acceptance.

The data-exclusion and event-collection sections distinguish useful event
classification from sensitive payload retention. Access/session tokens,
passwords, database connection strings and primary secrets should not be
recorded directly; untrusted event values need safe treatment appropriate to
the output sink. Structured encoding and size bounds do not alone decide which
information may be disclosed.

**Project application:** the static `fees.go` body excerpt → `solana.go` warning
→ global JSON logger path needs its own nonsecret diagnostic contract. No
actual exposure, credential value or target log was observed. Dummy-value fault
oracles are future proposals only. Preserve NORMALIZED_ONLY retention rather
than storing raw responses to investigate this issue. See
[SO-05](/home/kiki/Developments/nerau/docs/research-expansion-20261223/security-operations.md:259).

## Interpretation limit

These references support terminology and review questions only. They neither
renew any spent validation allowance nor establish provider entitlement, source
truth, DB identity, a trusted route, operational readiness or whole-tree
acceptance. The reports' exact local source anchors remain the evidence for
Nerau-specific implementation statements.
