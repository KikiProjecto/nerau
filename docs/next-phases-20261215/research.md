# Primary sources and their consequences for Nerau

[Phase map](README.md#phase-map) · [Nerau's pinned registry](../semantic-route-contract-20261127.md#13-primary-source-registry)

Reviewed December 15, 2026, Asia/Jakarta. These are public documentation and source observations. No running node, wallet, provider account, database, image or live route was inspected. Versioned code establishes behavior at that revision. A documentation page can describe capabilities absent from a deployed node. Recheck the selected target and record the compatibility decision before relying on any capability.

## Detection

| Primary source | Observation | Consequence to test |
| --- | --- | --- |
| Solana [getSignaturesForAddress](https://solana.com/docs/rpc/http/getsignaturesforaddress) and Agave [address-history handler](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs#L1858-L1884) | Address references arrive newest first. History uses signature bounds. A signature entry can have null block time. | In [WP02](foundation.md#wp02) overlap live events with backfill, keep the cursor independent of wall time, reconcile the earliest contiguous boundary and require attribution before counting any buy. |
| Redis [ZADD](https://redis.io/docs/latest/commands/zadd/) and [transactions](https://redis.io/docs/latest/develop/using-commands/transactions/) | Reusing a sorted-set member updates its score. A transaction queues operations and does not supply automatic rollback for runtime command failures. | In [RecordBuy](../../internal/store/store.go), a negative `SETNX` result does not condition later queued updates. Test the complete duplicate path including expiry and a separately induced projection failure. The [as-of example](foundation.md#counterexample-to-a-simple-endpoint-fix) demonstrates why a wallet's latest score loses history. |
| DEX Screener [API reference](https://docs.dexscreener.com/api/reference) and [boosting](https://docs.dexscreener.com/boosting) | Pair data includes scoped market fields. Paid promotion influences visibility. | Preserve pair identity and distinguish observed pool age from mint creation. In [WP03](foundation.md#wp03) a boosted candidate with no measured mentions must fail the existing mention requirement. |
| Solana [token extensions](https://solana.com/docs/tokens/extensions) | Mint and account extensions can introduce extra state, transfer behavior and restrictions. | Recognizing a token program does not prove a specific transfer is supported. Test a known classic token, an extension requiring additional behavior and an unclassified account. Keep unsupported variants refused. |

## Simulation

The Solana [simulation result schema](https://solana.com/docs/rpc/http/simulatetransaction) allows null account entries. The ordinary account structure contains data, owner and balance information. There is no general guarantee that a returned account value independently identifies its request key. `owner` refers to the owning program. The request association therefore matters.

The [Agave source file](https://raw.githubusercontent.com/anza-xyz/agave/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs) matched the [existing project pin](../semantic-route-contract-20261127.md#rpc-impl) at 386,905 bytes and SHA-256 `ea327e7db369929af46f8fbe5810b70a5d15ff8a6cd1efadfc309886083b518d`. The [simulation handler](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs#L4116-L4168) limits requested address count by message account count. A simulation error can produce one null per requested address. On success the handler iterates requested addresses and [looks up encoded accounts](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs#L2580-L2601) using post-simulation data and the bank. The length check alone cannot establish role membership, complete state changes or independent observations.

| Proposed WP04 and WP05 probe | What the probe should establish |
| --- | --- |
| Two required account roles, one omitted before the request | The role validator catches under-requesting even when the RPC returns everything requested. |
| Two requested addresses, two nulls, known error | The evidence reader blocks approval before trusting presence flags. |
| Same number of observations as roles, wrong association | An unkeyed array cannot be sorted into a provable identity map. Verify the accepted positional contract or mark the mapping unsupported. |
| A legal repeated instruction index and one account observation | Instruction aliasing and observation multiplicity have separate contracts. Require owner choice for any repeated requested account. |
| Measured zero units versus a missing units field | Preserve presence independently of value. A present measurement alone supplies no approval. |

This supports proposing nonempty, unique, ordered coverage as a small initial profile. The [owner decision](../g03-simulation-coverage-decisions-20261215.md) still controls the canonical rules. None of the sources adopts that policy for Nerau.

## Execution

| Primary source | Observation | Consequence to test |
| --- | --- | --- |
| Jupiter [Swap API](https://developers.jup.ag/docs/swap) | The V2 interface distinguishes an assembled order with managed execution from a build path returning instructions. | Neither response establishes the deployed program, approved role set or all inner calls. Preserve Jupiter V1 refusal. Keep any future [semantic adapter](foundation.md#wp05) separately versioned and inactive until verified. |
| Jito [bundle submission and statuses](https://docs.jito.wtf/lowlatencytxnsend/) | Submission can return a bundle identifier before landing. Status can be absent. | In [WP08](durability.md#wp08), retain the saved transaction identity and fence if delivery is uncertain. A transport acknowledgment cannot advance portfolio accounting. |
| Solana [getSignatureStatuses](https://solana.com/docs/rpc/http/getsignaturestatuses) | The default lookup searches a recent status cache. A signature can return null. History search and node capabilities affect what can be seen. | Simulate cache absence after an interruption. An empty result must not authorize a resend or erase exposure. |
| Solana [getTransaction](https://solana.com/developers/docs/rpc/http/gettransaction) and the [pinned handler](https://github.com/anza-xyz/agave/blob/a203300045b405f86c9c84308b2eae76af69ac3b/rpc/src/rpc.rs#L1775-L1856) | A `minContextSlot` request floor concerns the node's evaluation context. The pinned handler does not enforce that floor. No other release or target is assumed to support it. Transaction metadata and block time can each be null. | Keep the [local slot check](../semantic-route-contract-20261127.md#8-finalized-evidence-native-accounting-and-rent). For the pinned profile omit the request floor and record it as absent. In a separate fixture model a node enforcing the request floor. Both fixtures must check the returned transaction slot against `MinOutcomeSlot`. Changing the request profile requires a compatibility decision. |
| Solana [fees](https://solana.com/docs/core/fees) and Nerau's [fee source pin](../semantic-route-contract-20261127.md#fee-calc) | For the compute-budget calculation, the requested limit and unit price determine priority cost. Fee calculation depends on transaction format. | In [WP07](durability.md#money-and-reserve-oracles) use measured total fee once, validate the component independently and vary consumed units at a fixed requested limit. Keep other wire versions outside the selected profile. |

**Example for the slot check.** A simulation was accepted at slot 800. A node at slot 900 returns a transaction at 799. The node is current enough to evaluate the request, but the transaction predates the simulation. Reject that evidence. A response at slot 800 passes only the slot check. It still needs the other finalized facts. In the fixture that enforces a request floor of 800, a node at 799 should return `-32016`. This leaves the outcome unresolved and permits no resend.

## Storage

PostgreSQL 16 is the family named in [Compose](../../docker-compose.yml). The installed server version, privileges, protocol and deployment state are unresolved.

| Primary source | Observation | Consequence to test |
| --- | --- | --- |
| PostgreSQL [JSON types](https://www.postgresql.org/docs/16/datatype-json.html) | JSONB drops insignificant whitespace and object key order. Only the last value for a duplicate key survives. | In [WP06](durability.md#wp06), a historical JSONB row cannot establish original spelling, length or duplicate absence. Choose a bounded typed-producer claim or prove raw validation before normalization. |
| PostgreSQL [explicit locking](https://www.postgresql.org/docs/16/explicit-locking.html) | Session advisory locks can outlive a rolled-back transaction and are released explicitly or when the session ends. Their meaning depends on participating applications. | Test owner-session loss and transaction rollback independently. Verify target permissions and generation, including alternate writer paths. |
| PostgreSQL [transaction isolation](https://www.postgresql.org/docs/16/transaction-iso.html) | Successive reads at Read Committed can see different snapshots. | A paged inventory needs stable writer exclusion and revalidation. Use two sessions and actual ordering evidence. A sequence of read calls alone cannot prove consistent recovery. |
| PostgreSQL [continuous archiving and point-in-time recovery](https://www.postgresql.org/docs/16/continuous-archiving.html) | A recovery strategy based on a base backup and archived WAL needs a continuous log range. | In [WP13](operations.md#wp13), inventory the exact recovery point and verify the restored obligations. An incomplete log range or unobserved interval after the restore point keeps admission on hold. |

## Evaluation

The Helius [credit documentation](https://www.helius.dev/docs/billing/credits) distinguishes method charges, monthly allowance and additional credit sources. It provides no evidence about this project's current balance, billing configuration or authority. The [four-slot plan](operations.md#wp11) is a code boundary. Require account-owner evidence of eligibility, method costs and no-spend conditions before any newly authorized attempt. No price or quota is assumed.

Bailey, Borwein, López de Prado and Zhu, [The Probability of Backtest Overfitting](https://www.davidhbailey.com/dhbpapers/backtest-prob.pdf), discuss selection across multiple strategy configurations and why a held-out result alone can hide the amount of searching. For Nerau, keep a trial registry, reserve future observations after policy freeze, report held-out degradation and account for dependence among wallets, overlapping episodes and market regimes. Any resampling analysis requires its own assumptions and sufficient data. The paper establishes no expected performance for this project.

## Delivery

The [Alpine release table](https://alpinelinux.org/releases/) lists April 1, 2026 for the end of regular v3.20 support, with additional fixes on request. The [Dockerfile](../../Dockerfile) uses that branch. Docker's [base image guidance](https://docs.docker.com/build/building/best-practices/) explains that a tag can move and a digest identifies a specific image. Resolve support horizon and artifact identity separately. A pinned older digest can still have inadequate maintenance coverage. Review and test each planned image update before claiming platform support.

## What still requires direct evidence

No public source can supply this ledger's historical basis, actual target privileges, selected runtime, complete market history, permitted account access, production performance, operator pairing or recovery state. Collect those only within their assigned scopes. Use the [decision register](README.md#decisions-to-collect-in-order) to identify the owner of each unresolved claim.
