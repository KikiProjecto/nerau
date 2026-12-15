# Observation access and evidence · December 15, 2026

[Assessment](../README.md) · [Assignments 28–31](../tasks/plan.md#wp11-evaluation) · [Paper controls](controls.md) · [Replay](replay.md)

**The authenticated V2 collector, Linux journal and CLI already exist.** The November 29 reviews cover a specific offline implementation. All three implementation files and two of its three test files still match. The [December 15 delta](../../evidence/verification-20261215/source-delta.tsv) adds a transport counter and lost-output coverage to the CLI test file. A new capture still requires G11. The only actual request in the original observation record ended in HTTP 403.

## How to read the history

The [index](../../next-phases-20261215/acceptance.json) preserves the November 28 decisions. The [security plan](../../security-completion-plan-20261129.md#partition-mapping-without-losing-row-identity) subsequently recognized the bounded V2 layers. Keep both dates when reviewing a row. None of the later receipts changes an original status or grants future use. The [technical assignment](../../technical-completion-plan-20261129.md#wp11--observation-access-durable-paper-and-causal-research) asks for this comparison before any further implementation.

### Evidence register

The [security register](../../security-completion-plan-20261129.md#immutable-reference-register) defines the local roots `B` and `T`. `N` is Napoleon's artifacts root from [operations reference E02](../../final-goal-and-operations-20261129.md#16-checked-source-and-evidence-register). These historical files remain with their owners. The original ledger's eight `source_bindings` matched their recorded hashes. The table gives the additional identities and the scope of each check.

| Ref | File under the indicated root | SHA-256 and result |
| --- | --- | --- |
| D | Original `source_decision` in `B/fixed-provider-auth-integration-r2-20261128/acceptance-ledger-r2.json` | `76ea163bbf6381ab0959adb4deb2254561ae8794b642f54fdc5aedd857a67f75` identifies the documentation decision. Reuse it. |
| P | `B/paper-journal-acceptance-20261128/evidence-manifest.json` | `38036dcb9097ba245a04d4f3526a670f4e41f6e012ae1acf0b546cb5efe9e0ce` covers 135 entries, including the [V1 controls](controls.md). |
| R | `B/paper-observation-read-20261128/final-readback.json` | `f30e678d8e9066f793da4c6dae83780aaad5807456c31f408a4aa2b515c4b392` records one public V1 attempt, three unattempted slots and two fresh offline processes. All three exits were 20. The grant was consumed. |
| F | `B/helius-v2-literal-freeze-r2-20261129/freeze-manifest.json` | `1725e98f1396b1ecfe50223e307da647ac7a3e7d51b1f83fa72e2601e3d0dea6` covers 85 entries. Its policy digest is `1577a069db9c6be557524c52d59f466d14dc8aec6f42a77e132780c935fcc462`. |
| V | `B/helius-v2-offline-implementation-20261129/freeze-manifest.json` | `e4aeb4113c28eb74e971c473ab2d68688821d554e1f027bbf2fa177bc1b8f2d0` covers 109 entries and binds F. Its implementation report predates the reviews. |
| S | `T/helius-v2-offline-implementation-review-20261129/review.md` | `047f02b8f703129553e18b4fdf9e787becd7e821ff5f31d1a978bcfb8e97693f` accepts the six frozen files for offline security scope. |
| E | `N/helius-v2-next2-review-20261129/review.md` | `2fa6627b4a39eb1d67b1aef29a3eda14574d435d937c4c61ec51f0a8902106b5` verifies engineering receipts and corrects the granularity of the source comparison. |
| L | [December 15 paper selection](../../evidence/paper-recovery-20261215/README.md) and [compiled V1 command](../../evidence/paper-cli-20261215/README.md) | The two Go streams contain 12 V2 child reports each. Nine separate V1 commands exercised synthetic paper journals. These already appear in the [46 results](../../evidence/verification-20261215/run-index.tsv). |

**Source attribution correction from E.** In V, use `logs/ordinary-candidate-v1.json` and `logs/race-candidate-v1.json`. The older `*-final` logs have 130 named passes and predate the candidate. The six selected package commands recorded individual starting hashes and checked equality afterward. The separate 16-command `offline-proof.json` checked one source set around the entire batch. Its command rows have no individual source snapshots. Preserve the earlier compiler refusal as well. No command was repeated to fill in evidence.

V's [three source and test pairs](../../evidence/offline-20261214/source.sha256) match the December intake. Compare the [collector](../../../internal/source/observation.go) and [tests](../../../internal/source/observation_test.go), [journal](../../../internal/paperjournal/journal_linux.go) and [tests](../../../internal/paperjournal/journal_linux_test.go), [CLI](../../../cmd/nerau-paper/main_linux.go) and [tests](../../../cmd/nerau-paper/main_linux_test.go) with the [application manifest](../../evidence/application-20261215/source.sha256). November's paper binary `c1052cacce775b2b7df70ebd8d1f1a396f6bc3a7dc6a096d6c454c9f3945c3d1` and December's [compiled paper binary](../../evidence/combined-20261215/cli-builds-result.json) have different hashes. A file match alone cannot transfer an executable review.

## Original observation rows

The number, key and disposition below correspond to the original row. Each evidence reference points to the register above. The last column assigns the unresolved decision or the boundary to preserve.

| Ordinal | Original key | Original status | Evidence and remaining work | Owner |
| --- | --- | --- | --- | --- |
| 185 | `auth_r2:SOURCE_DOCUMENTATION_HANDOFF` | `DONE_DOCUMENTATION_ONLY` | D covers source selection. No account entitlement or host connectivity follows. Keep the report and avoid another inquiry. | Napoleon and Buffey |
| 186 | `auth_r2:KEYLESS_BRANCH_MISMATCH` | `DONE_SCOPE_MAPPING_ONLY` | D, R and F distinguish the legacy public RPC from the fixed authenticated transport. Preserve V1 replay and refuse new V1 capture. | Buffey |
| 187 | `auth_r2:AUTH_IDENTITY_ECHO_CONTRACT` | `OPEN_REVIEW_OWNED_CONCURRENTLY` | F and S cover request identity, projection and supported collisions. Reopen only an assigned change to the profile or trust assumptions. | TroyHunt, Kenny and Buffey |
| 188 | `auth_r2:ACCESS_ELIGIBILITY_FREE_ALLOWANCE` | `OPEN_ORIGINAL_USER_DECISION` | D supplies no current project permission, permitted delegation, allowance or billing controls. Hold before any lookup. | Account owner via Kenny |
| 189 | `auth_r2:USER_AUTH_EDIT_TEST_GRANT` | `OPEN_NOT_GRANTED` | V and S describe the subsequent six-file work. Retain its historical scope. Obtain a separate decision for any expanded edit, test or capture. | Original user via Kenny, Buffey implements |
| 190 | `auth_r2:V2_POLICY_TRANSCRIPT_FREEZE` | `OPEN_AFTER_DESIGN_AND_GRANT` | F binds V2 literals, allowed fields, requests, reasons and frames. Preserve both version domains and the original V1 bytes. | Buffey, TroyHunt and Kenny |
| 191 | `auth_r2:SIX_EXISTING_FILE_DELTA` | `OPEN_NO_IMPLEMENTATION_GRANT` | V binds six files and the patch. L changes just the CLI test in this set. Review that delta separately. | Buffey |
| 192 | `auth_r2:TARGETED_OFFLINE_AUTH_ACCEPTANCE` | `OPEN_UNRUN` | V and E show 24 top-level and 108 nested passes per mode. Keep the collector, journal, injected CLI and binary recovery results separate. | Buffey and TroyHunt |
| 193 | `auth_r2:FROZEN_CODE_SECURITY_ACCEPTANCE` | `OPEN_NOT_STARTED_FOR_CODE` | S reviewed the exact candidate. E checks receipt compatibility. The full changed tree still needs independent review after handback. | TroyHunt, Kenny and Buffey |
| 194 | `auth_r2:PATCH_BINARY_INPUT_SEAL` | `OPEN_AFTER_DELTA_ACCEPTANCE` | F, V and E bind the old patch, input, binary and output records. Identify the exact reviewed executable and input again for a future grant. | Buffey |
| 195 | `auth_r2:SECURE_CREDENTIAL_PROVISION` | `OPEN_NO_LOOKUP_OR_PROVISION_AUTHORIZED` | V and L cover local refusal. Any real credential requires authorized private provision following eligibility. Keep it out of arguments, files and reports. | Account owner and Buffey |
| 196 | `auth_r2:NEW_WSOL_ONE_SHOT_GRANT` | `OPEN_OLD_GRANT_CONSUMED` | R and the OB12 delta close the old attempt. A new one requires all [capture decisions](#before-any-real-observation) and a fresh namespace. | Original user via Kenny, Buffey executes only if authorized |
| 197 | `auth_r2:ACTUAL_VALID_SOURCE_DATA` | `OPEN_NO_SUCCESSFUL_DATA_ACCEPTANCE` | R contains a refusal. V and L use synthetic inputs. Actual coverage requires allowed normalized facts from all four slots in order. | Buffey, Kenny and Napoleon |
| 198 | `auth_r2:ACTUAL_AUTH_JOURNAL_FRESH_RECOVERY` | `OPEN_V2_UNRUN_V1_REFUSAL_RECOVERY_DONE` | R covers public refusal recovery. V and L establish offline controls. Match a future actual V2 journal across fresh read-only and locked processes with zero collection. | Buffey |
| 199 | `auth_r2:POINT_IN_TIME_QUALITY_COST_POLICY` | `OPEN_SEPARATE_CONTRACT` | P and V leave executable prices, coverage and costs unresolved. Freeze clocks, depth and missing-outcome treatment under [G09](replay.md). | Kenny, Buffey and independent reviewers |
| 200 | `auth_r2:ECONOMIC_PAPER_EVALUATION` | `OPEN_UNIMPLEMENTED_UNMEASURED` | P and L show fixture results only. Require a frozen population, isolated lifecycle, cost sources, untouched holdout and all outcome counts. | Buffey, Kenny and independent reviewers |
| 201 | `auth_r2:FOREIGN_UID_LIMIT` | `OPEN_SKIPPED_UNACCEPTED` | P records the PJ29 skip in both modes. Retain the limit unless the target owner supplies an authorized distinct identity and fixture. | Kenny and Buffey |
| 202 | `auth_r2:DARWIN_WHOLE_BUILD_LIMIT` | `OPEN_TIMEOUT_UNACCEPTED` | P records the PJ38 timeout. Decide platform applicability separately from the Linux and portable subset results. | Buffey and Kenny |
| 203 | `auth_r2:PHYSICAL_POWER_LOSS_LIMIT` | `OPEN_UNPROVED` | P, V and L cover software behavior. Declare hardware assumptions and exclusions under G12. No physical experiment was authorized. | Kenny and Buffey |
| 204 | `auth_r2:PRODUCTION_DB_RUNTIME_FIXTURES` | `OPEN_UNRUN_SEPARATELY_GATED` | P uses files. Preserve [14 settings and 12 admission schedules](../tasks/plan.md#wp07-storage-and-accounting) pending assigned target, principal, version and effect permissions. | Kenny, Napoleon and Buffey |
| 205 | `auth_r2:FIRST_AND_FULL_ACCEPTANCE` | `OPEN_NOT_READY` | P, V and L leave actual observation, economic evaluation and [application recovery](../recovery.md) open. Join all applicable gates and four reviews on the same handback. | Kenny coordinates Buffey, Napoleon and TroyHunt |

## First refusal and recovery

The [collector tests](../../../internal/source/observation_test.go) contain 54 frozen negative cases. These differ from the 54 original PJ and OB controls. The two November candidate streams each include every named negative subcase. The 46 attempted failures below used an inert transport. All require `UNKNOWN_HOLD` and an empty projection of provider facts, including facts from previously completed slots.

| First failure | Cases | Example and expected primary reason | Attempts per case | Later `NOT_ATTEMPTED` |
| --- | ---: | --- | ---: | ---: |
| 1 · `getGenesisHash` | 21 | Wrong genesis gives `GENESIS_MISMATCH`. An ordinary, completely read 403 or 429 gives `HTTP_ERROR`. | 1 | 3 |
| 2 · `getAccountInfo` | 14 | Missing mint gives `MINT_ABSENT`. Invalid authority gives `AUTHORITY_UNKNOWN`. | 2 | 2 |
| 3 · `getSlot` | 4 | A confirmed tip below the account context gives `SLOT_GAP_UNKNOWN`. | 3 | 1 |
| 4 · Solana market | 7 | Contradictory pair gives `PAIR_CONFLICT`. No usable base pair gives `MARKET_DATA_UNKNOWN`. | 4 | 0 |

Two cancellation fixtures stop before the first or second request with zero or one attempt. Six fixtures exercise the scanner alone. The separate positive collector test observes four mock attempts. CLI children receive an already projected record. Combining the mock count with a child's HTTP count would double-count different experiments. A deadline expiring during a real request, timing under load and the integrated transport remain unmeasured.

The [collector](../../../internal/source/observation.go) at lines 238–287 checks encoding before reading, then read or close error, body cap, HTTP status and strict decoding. Invalid local timing can override the reason while preserving the observed read state. On a successful projection, a supported collision with the credential clears the facts. The [journal](../../../internal/paperjournal/journal_linux.go) at lines 1230–1442 enforces the four ordered slots and their 12 fields, 16 fact fields, reason order, identity and timing. The projection omits pair and authority addresses. Pool selection uses greatest eligible liquidity then lexical pair identity. A missing market cap stays absent even with FDV available.

| Outcome | Evidence to distinguish it | Permitted effect |
| --- | --- | --- |
| Bad flags, wrong target identity or disabled legacy capture | Exit 30 before loading a credential for these input errors | No collection or new journal |
| Missing or invalid local credential | Exit 20 and local reason, one loader call, no collector | No request or namespace |
| First provider refusal | Exit 20 on a normally completed HOLD report, attempted slot and remaining unattempted suffix | Unknown facts, no retry or fallback |
| Four successful projections | `OBSERVED_HOLD`, exit 20, source timestamp, costs, coverage and slot policy unresolved | No financial state, action or raw verification |
| Recovery from OPEN alone | `CAPTURE_INTERRUPTED`, four `UNKNOWN_AFTER_CRASH` slots on resume | Attempt count unknown. Never collect again. |
| Lost stdout after completion | L observed a 17-byte unusable prefix and return 30 | Preserve journal bytes. Fresh read-only reconciliation checks the model. Locked resume acknowledges only after current-process sync. |

## Before any real observation

1. Kenny and the account owner must confirm lawful use and delegation for this host, free allowance, actual method charges, and disabled paid routes, upgrades, top-ups and automatic scaling. Public documentation cannot establish any of them. Do not probe a project to learn its permissions.
2. Bind the approved program, input and policy digests, exact WSOL mint, target and owner, one unused journal directory, permitted retention, expiry and interruption rule. The original proposal caps one sequence at **four requests and three standard RPC credits**. This is a proposed ceiling. If actual charges or authority are unknown, stop before any request.
3. Preserve the fixed three RPC requests and separate keyless DEX request, 20 seconds overall, 4 seconds per request, at least 500 ms between RPC starts and 1 MiB per response. Require separate secure provision and a new exact grant. Stop at first failure, with no redirect, retry, account change or paid fallback.
4. Retain only the permitted normalized projection, status, timing and local record identities for **every** V2 slot. Exclude raw responses, headers, lengths, raw or prefix digests, sensitive URLs and arbitrary diagnostics. Collision checks cover the specified encodings only. Preserve the [host and provider trust limits](../../security-completion-plan-20261129.md#53-network-rate-redirects-access-and-secret-retention).
5. Keep coverage, fresh keyless recovery and valuation as separate decisions. Compare input, immutable journal, head, state, actual exits and action prohibition. Read-only recovery cannot acknowledge durability. An ambiguous write blocks progress until reconciled. No evidence here authorizes a capture or financial action.
