# Subscription identity · WP02

[Evidence index](../verification-20261215/README.md) · [Socket scenario](../../test-readiness-20261215/scenarios.md#detection-and-history) · [Checksums](SHA256SUMS)

The [original selection](listener-before-scope.json) on the [earlier source](listener-before.sha256) produced [five failures](before-listener.stdout). A notification could pass before acknowledgment, with only part of the wallet set acknowledged, under an unknown subscription or for a different tracked owner.

The [corrected scope](listener-scope.json) on the [listener snapshot](listener.sha256) passed 12 top-level tests and 47 names in both [ordinary](listener-ordinary.stdout) and [race](listener-race.stdout) runs. The [subscription code](../../../internal/source/listener_subscription.go) binds exact integer request and subscription IDs to a wallet on the current socket. It sets a finite handshake deadline, holds at most 256 early notices from acknowledged subscriptions and requires the complete set before resolution. The [session](../../../internal/source/listener.go) checks the resolved owner before emission. The [fixtures](../../../internal/source/listener_subscription_test.go) use local sockets.

The [later resolver change](../resolution-20261215/README.md) changed `listener.go` and `listener_test.go`. Three session tests have only the earlier test-file bytes in this selection. See the `earlier` rows in the [test index](../verification-20261215/test-index.tsv). A successful handshake says nothing about missed transactions, fork changes, membership revisions, reconnect backfill or a durable cursor.
