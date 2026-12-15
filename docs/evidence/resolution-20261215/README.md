# Transaction balance evidence · WP02

[Evidence index](../verification-20261215/README.md) · [Resolution scenario](../../test-readiness-20261215/scenarios.md#detection-and-history) · [Checksums](SHA256SUMS)

The [before scope](resolution-before-scope.json) on the [earlier snapshot](resolution-before.sha256) recorded [12 failing names](before-resolution.stdout). The resolver returned a candidate for all eleven incomplete variants. In one, native balance moved from 1,000 to 995 with an omitted fee. A fee of five would account for the entire difference. Another variant removed the owner of a prior holding equal to the claimed gain.

The [corrected selection](resolution-scope.json) on the [final snapshot](resolution.sha256) passed 14 top-level tests and 136 names in [ordinary](resolution-ordinary.stdout) and [race](resolution-race.stdout) runs. [Complete balance checks](../../../internal/source/listener.go) require a fee, unique present account keys, matched native arrays, token history on both sides and attributable rows. The [loopback fixtures](../../../internal/source/listener_evidence_test.go) distinguish explicit zero fees, balances and decimals from absent values, and an empty array from omitted history. [Delta tests](../../../internal/source/listener_test.go) cover arithmetic, decimals, tie resolution and payment.

The heuristic still cannot prove exchange semantics, historical completeness, authority or consistency between independent sources. Resolution failure still skips the occurrence in this session. Reconnect backfill, gaps and chain attribution remain open. [Application build](../application-20261215/README.md) uses these source hashes.
