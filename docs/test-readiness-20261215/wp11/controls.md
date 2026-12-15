# Paper journal and observation controls

[Observation evidence register](observation.md#evidence-register) · [Original inputs and effects](../../next-phases-20261215/acceptance.json) · [C18](../scenarios.md#evaluation-and-delivery)

**The 54 original controls describe the earlier V1 scope.** The index records `EXECUTED_SCOPED_OFFLINE_CONTROLS` for 51 rows. Three exceptions have their own dispositions in the table. The controls remain assigned to Buffey for implementation and receipts, TroyHunt for security and Kenny for coordination. The platform and access decisions belong to the owners in [rows 188 and 195–205](observation.md#original-observation-rows).

## Reading a row

* The number refers to the unchanged [index](../../next-phases-20261215/acceptance.json). PJ records `input_or_fault`, `expected_result` and `expected_effect` separately. OB combines the last two in `expected`. Use the complete fields and row digest for any future assignment. The summaries below identify the distinguishing effect.
* A locator names a current test declaration by file and line. `J` means [journal](../../../internal/paperjournal/journal_linux_test.go), `C` means [CLI](../../../cmd/nerau-paper/main_linux_test.go), and `S` means [collector](../../../internal/source/observation_test.go). The [checker](check.py) matches the names back to the original selectors when the historical evidence is available. Source lines locate the test today. Historical passes belong to the original files.
* [Packet P](observation.md#evidence-register) contains `final-ordinary.log` and `final-race.log` with matching receipts. Both streams contain all 39 distinct Go selectors named in the original controls. Each reports 529 named passes across 46 top-level tests and one skipped subtest. The skip is `TestPaperJournalPJ29FilesystemRefusal/foreign-uid`. A parent pass leaves that skip open.
* Extra references point inside P. `V` means `vertical-verification.json`, `R` means `vertical-receipts.json`, `A` means `additional-oracle-receipts.json`, `X` means `all-byte-suffix-reconcile.jsonl` and `additional-oracle-verification.json`, `M` means `pj37-mode-mapping.json`, `T` means `reviews/troy-jtest-01-closed.md`. `B` and `D` refer to the platform records and actual refusal described below. These letters apply only to this control table.

## V1 paper controls

| Ordinal | Original key | Tests and extra evidence | Effect to preserve and evidence boundary |
| --- | --- | --- | --- |
| 131 | `local_control_rows:PJ01` | J131 V | Four frames, cash 9,400, network fees 200, realized −600, no position. Compare literal bytes and digests. |
| 132 | `local_control_rows:PJ02` | C349 R | New read-only process returns the same head and state without sync, append or durability acknowledgment. |
| 133 | `local_control_rows:PJ03` | J150 R | Completed resume checks the entire log and syncs under lock before acknowledging. No second entry or exit. |
| 134 | `local_control_rows:PJ04` | J209 | Quantity 9,007,199,254,740,993 survives integer encoding, arithmetic and replay exactly. |
| 135 | `local_control_rows:PJ05` | J209 | A fee of 100 already includes priority 20. Charge 100 once. |
| 136 | `local_control_rows:PJ06` | J1062 J209 | Absence of a fee holds without debit. An explicitly measured zero permits the defined arithmetic. |
| 137 | `local_control_rows:PJ07` | J327 | Priority 101 exceeds total fee 100. Reject before creating a namespace. |
| 138 | `local_control_rows:PJ08` | J183 J278 | Hold for lock, release or both nonzero. Equal values still retain both unsupported movements. |
| 139 | `local_control_rows:PJ09` | C349 R | Unknown exit fee retains cash 8,900, quantity 100, basis 1,100 and realized 0. |
| 140 | `local_control_rows:PJ10` | J209 | A single floor on 19 divided by 10 with 10% slippage yields one unit. |
| 141 | `local_control_rows:PJ11` | J209 | Exit gross 99 less fee 100 closes the lot. Cash 8,899 and realized −1,101 preserve the loss. |
| 142 | `local_control_rows:PJ12` | J278 A | Over-cap, insufficient cash and output below floor each leave inventory and fees unchanged. |
| 143 | `local_control_rows:PJ13` | J209 J183 | A stored sum beyond uint64 holds. A wide intermediate with an in-range result succeeds. |
| 144 | `local_control_rows:PJ14` | J278 | Source age equal to 100 passes this bound. |
| 145 | `local_control_rows:PJ15` | J278 | Age 101 holds as stale without a financial effect. |
| 146 | `local_control_rows:PJ16` | J278 | Acquisition lag equal to 50 passes this bound. |
| 147 | `local_control_rows:PJ17` | J278 | Lag 51 holds without a financial effect. |
| 148 | `local_control_rows:PJ18` | J278 | Missing, future and reversed times hold. Never use the replay clock to supply missing timestamps. |
| 149 | `local_control_rows:PJ19` | J278 | An external mode or unaccepted trust or coverage cannot authorize a synthetic fill. |
| 150 | `local_control_rows:PJ20` | J327 | Reject disagreement among the synthetic body, digest, price and source time before journal creation. |
| 151 | `local_control_rows:PJ21` | J327 | Reject wrong version, structure, duplicate or aliased fields. No partial write. |
| 152 | `local_control_rows:PJ22` | J327 | Reject noncanonical amounts, overflow and extra data. No rounding or default value. |
| 153 | `local_control_rows:PJ23` | J327 A | Separate structural identity and reference errors from a well-formed sale against the wrong lot. Neither can adopt another position. |
| 154 | `local_control_rows:PJ24` | J150 J1027 | Identical replay returns the previous receipt only after the current process establishes durability. |
| 155 | `local_control_rows:PJ25` | J390 J1027 A | Reject conflicting intent or a physically duplicated event or frame. Expose no partial state. |
| 156 | `local_control_rows:PJ26` | J390 X | Keep torn bytes. Distinguish complete intermediate frames from a corrupted tail. A complete invalid frame fails. |
| 157 | `local_control_rows:PJ27` | J390 | Recompute the expected transition. A revised frame digest cannot justify changed economics. |
| 158 | `local_control_rows:PJ28` | J818 | A second process encountering the lock returns BUSY without waiting, appending or exposing unlocked state. |
| 159 | `local_control_rows:PJ29` | J422 C259 | `PARTIAL_FOREIGN_UID_CHECK_SKIPPED`. The filesystem controls leave distinct-owner refusal unproved. Retain this limit for G12. |
| 160 | `local_control_rows:PJ30` | J494 | Distinguish completed short writes from write or sync failure. Uncertain durability disables further writes and withholds state and acknowledgment. |
| 161 | `local_control_rows:PJ31` | J818 | Interrupt creation before OPEN acknowledgment. Never adopt or truncate an incomplete namespace. |
| 162 | `local_control_rows:PJ32` | J818 | Interrupt after OPEN sync. Explicit resume applies the remaining steps once. |
| 163 | `local_control_rows:PJ33` | J818 | Interrupt BUY before a receipt. Hold torn data or resume a valid prefix after sync. Preserve one debit. |
| 164 | `local_control_rows:PJ34` | J818 | Interrupt after SELL sync. Reconcile the incomplete log, then add only CLOSE. |
| 165 | `local_control_rows:PJ35` | J818 | Interrupt after CLOSE sync before output. Read-only and locked recovery agree on bytes and differ on durability acknowledgment. |
| 166 | `local_control_rows:PJ36` | J588 A | Reject oversized input, synthetic body, frame, journal or collection at its own V1 bound. |
| 167 | `local_control_rows:PJ37` | C390 C180 C112 C145 M | Apply the command-specific isolation rules below. A program-wide claim of zero network capability would be wrong. |
| 168 | `local_control_rows:PJ38` | B | `SCOPED_LINUX_AND_PORTABLE_EXCLUSION_PROVED_WHOLE_DARWIN_UNVERIFIED`. Keep the whole Darwin timeout open. |
| 169 | `local_control_rows:PJ39` | J327 | No import of production ledger, finalized, signed or legacy inventory rows. |
| 170 | `local_control_rows:PJ40` | J390 A | A valid held run stays held. Reject a premature or additional CLOSE and post-close frames. |
| 171 | `local_control_rows:PJ41` | J1088 J953 J1154 T | Withhold usable state and acknowledgment when fresh file or directory sync fails. No same-process retry. |
| 172 | `local_control_rows:PJ42` | J1088 J150 | A fresh successful barrier permits durable acknowledgment of the same complete bytes and effects. |

## V1 observation controls and V2 limits

| Ordinal | Original key | Tests and extra evidence | Effect to preserve and evidence boundary |
| --- | --- | --- | --- |
| 173 | `local_control_rows:OB01` | S75 J627 C145 R | V1 mocked success had three frames and no inventory. Keep V1 raw and normalized digest expectations inside V1. |
| 174 | `local_control_rows:OB02` | S273 C232 C180 | Refuse absent or invalid target, endpoint override or mode substitution before HTTP and namespace creation. |
| 175 | `local_control_rows:OB03` | S104 S375 | Stop on wrong genesis or RPC envelope. Preserve attempted and unattempted slots. |
| 176 | `local_control_rows:OB04` | S136 S104 | Missing mint or authority, unsupported owner or type, unknown units and inconsistent slots give no safety credit. |
| 177 | `local_control_rows:OB05` | S218 | A missing exact base pair holds. V1 can retain prior RPC facts. V2 clears all facts on failure. Keep market cap separate from FDV. |
| 178 | `local_control_rows:OB06` | S204 S300 S339 | Stop the sequence on HTTP, transport, redirect or certificate refusal. No retry, rotation or fallback. |
| 179 | `local_control_rows:OB07` | S174 S362 J902 | V1 bounded partial-read evidence uses a prefix digest. V2 records the read state only. Reject truncated data. |
| 180 | `local_control_rows:OB08` | S174 S218 S260 | Strict decoding refuses malformed data and conflicting pairs. V1 retained bounded raw bytes. V2 forbids retaining them. |
| 181 | `local_control_rows:OB09` | C145 R | Completed reconcile and resume collect nothing. Only locked recovery may acknowledge current-process sync. |
| 182 | `local_control_rows:OB10` | J1185 J660 | After OPEN alone, resume records an interrupted capture with unknown request completion. Torn bytes still block recovery. |
| 183 | `local_control_rows:OB11` | J278 C180 | Keep acquisition and fixture labels distinct. A consistent journal cannot establish provider authenticity or authorize a fill. |
| 184 | `local_control_rows:OB12` | D | `PARTIAL_EXECUTED_PROVIDER_403_REFUSAL`. The actual attempt and fresh recovery established a refusal. No actual chain or market fact was accepted. |

## What the extra records establish

* **V1 replay.** The eight vertical results in P record exits `0, 0, 0, 20, 30, 20, 20, 20`. The fourth retained an open position with unknown exit cost. The observation fixture used a test binary. The 1,360 suffix checks for PJ26 comprised three valid incomplete prefixes, one empty file and 1,356 torn prefixes. All returned 20, with unchanged bytes and no durable acknowledgment. Returning a validated incomplete prefix and exposing state from a torn frame are different behaviors.
* **PJ37.** The [CLI](../../../cmd/nerau-paper/main_linux.go) loads a credential only for `capture-hold --new` after V2 input validation. PAPER_ONLY, reconciliation and all resume paths must perform zero collection. The [journal](../../../internal/paperjournal/journal_linux.go) is separate from ingestion and the trading ledger. Preserve the [V2 preflight and recovery checks](../../evidence/paper-recovery-20261215/README.md) and the limited scope of their HTTP probe.
* **B.** P's `repository-build.receipt.json`, `nonlinux-exclusion.receipt.json` and `portable-observation-darwin.receipt.json` record zero exits at their old revision. `nonlinux-build.timeout.json` leaves whole Darwin compatibility open. Current Linux runs cannot resolve that timeout, the foreign UID skip or physical power loss.
* **D.** The original OB12 selector list is empty. Use `paper-observation-read-20261128/acceptance-delta.json` and `final-readback.json` under B in the [observation register](observation.md#evidence-register). No ordinary or race selector supplies the actual request. Preserve the consumed grant.

The [December V1 paper cases](../../evidence/paper-cli-20261215/README.md) independently cover a complete run, open entry, missing newline and altered outcome. A prepared file prefix cannot by itself prove a process died during an actual write. The [V2 output-loss case](../../evidence/paper-recovery-20261215/README.md) loses stdout after completion. Compare these with [application recovery](../recovery.md) before assigning evidence across modes. No transfer to PostgreSQL, chain finality, actual V2 collection or economic evaluation is justified.
