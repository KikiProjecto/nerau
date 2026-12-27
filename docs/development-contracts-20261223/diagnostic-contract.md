# Fee-fallback diagnostic contract proposal · December 23, 2026

**Research only; proposed contract, not implementation or owner acceptance.**
Scope: the concrete `fees.go` response/error → `solana.go` fallback warning →
`main.go` global handler. **No incident is alleged; no actual secret, response,
log archive or leakage was sought or observed.** F = inspected fact; H =
conditional consequence; P = proposed owner choice; U = unknown actual evidence.

Authority: [current request](/home/kiki/Developments/nerau/docs/development-contracts-20261223/REQUEST.md:1),
[prior synthesis P1-E](/home/kiki/Developments/nerau/docs/research-expansion-20261223/synthesis.md:203),
[SO-05](/home/kiki/Developments/nerau/docs/research-expansion-20261223/security-operations.md:259).
No G01–G14 disposition, 205-row ledger item, fee policy, signing refusal or
validation allowance changes. The exhausted source-origin/G01/advisor scopes
remain closed. Context7 was not retried. No children were started.

**Parent integration note:** the research worker's provider run failed after
saving this draft; it did not report successful completion. The saved draft
was fully read and retained. On December 23 the parent took ownership only for
integration, removed child-session-only citation markers in favor of the
stable official source URLs already present, and added this provenance note.
No worker restart, source/test edit or validation was used to recover it.
Original saved draft SHA-256: `1df01a0426ce8d2193202171c4cb34c0b0509d91cb65861e028254d13f82c1ff`.

## 1. Pinned local construction, wrapping and sink map

F: observed HEAD `0bba35fd0ce5e6fb019bd18133571147cb2f71eb` is not the
working-tree identity. Initial `git status --short --untracked-files=all`
recorded existing modified readiness documents and `internal/ai/xingchi.go`,
untracked advisor/source-origin/research packets, current request/baseline and
new tests. None was cleaned, reset, formatted, executed or overwritten.
Exact full-file byte hashes and read extents appear in section 8.

| Edge | F: exact construction/flow | Boundary and consequence |
| --- | --- | --- |
| Configuration → global logger | [main.go:52–57](/home/kiki/Developments/nerau/cmd/nerau/main.go:52): successful `config.Load` precedes `setupLogging`; [209–215](/home/kiki/Developments/nerau/cmd/nerau/main.go:209) parses level, defaults invalid text to INFO and installs `JSONHandler(os.Stdout, HandlerOptions{Level:l})`. | No `ReplaceAttr`, global redactor or custom handler is configured here. A higher minimum level can suppress WARN; this is not an always-delivered alert. |
| Assembly → fee client | [main.go:171–185](/home/kiki/Developments/nerau/cmd/nerau/main.go:171): real builder only for trade-enabled, non-dry-run assembly. [solana.go:59–80](/home/kiki/Developments/nerau/internal/exec/solana.go:59): nonempty configured floor URL creates its own client, 3-second timeout; redirects return `http.ErrUseLastResponse`. | Tip requests do not use `b.do`, which adds Jupiter's API-key header. Configuration validation checks HTTPS/hostname/no user information, not query absence: [config.go:383–395](/home/kiki/Developments/nerau/internal/config/config.go:383). URL text is not a diagnostic identifier. |
| Swap → optional lookup | [solana.go:187–204](/home/kiki/Developments/nerau/internal/exec/solana.go:187): positive `tipSOL` calls builder `tipLamports`; [240–252](/home/kiki/Developments/nerau/internal/exec/solana.go:240) converts configured ceiling, caps at 5,000,000 lamports, skips absent oracle. | The lookup is before `sign`; the later unconditional V1 intent refusal does not prove no lookup occurred. This is a static path, not an executed lookup. |
| Request / transport construction | [fees.go:33–41](/home/kiki/Developments/nerau/internal/exec/fees.go:33): GET request creation or `Client.Do` error is returned directly. | No local error-text projection. Transport/request errors are not presumed nonsecret. |
| Response → error | [fees.go:42–48](/home/kiki/Developments/nerau/internal/exec/fees.go:42): defer body close; `ReadAll(LimitReader(body,1<<20))`; read error returned directly; only then non-200 becomes `fmt.Errorf("tip floor status %d: %.200s", status, body)`. | Body excerpt enters error text. Read failure wins over HTTP status. The 1 MiB prefix limit does not establish original response size/completeness or an explicit oversize result. No diagnostic response header is selected here. |
| Decode / value → error | [fees.go:50–70](/home/kiki/Developments/nerau/internal/exec/fees.go:50): JSON error wrapped with `tip floor decode: %w`; empty window fixed text; nonfinite/overflow branch formats median; zero branch fixed text. | `%w` preserves the original error, not a confidentiality boundary. Even parser/numeric errors are to be classified, not copied wholesale into the proposed sink. |
| Error → builder warning | [solana.go:252–255](/home/kiki/Developments/nerau/internal/exec/solana.go:252): global `slog.Warn("jito tip floor unavailable, using configured tip", "err", err, "lamports", ceiling)` then `return ceiling,nil`. | **The oracle error is consumed.** It is not returned by this branch to main's fatal path or directly sent to Telegram. The warning carries the original error as an attribute; the fallback succeeds under current policy. |
| Global warning → writer | [main.go:214](/home/kiki/Developments/nerau/cmd/nerau/main.go:214), R1: default structured handler serializes an error attribute using `Error()`, if WARN is enabled. | Intended writer is stdout. Actual collector, viewers, forwarding, access control, retention and delivery are U. No archived output was inspected. |
| Other paths, explicitly not this chain | [main.go:23–27](/home/kiki/Developments/nerau/cmd/nerau/main.go:23) logs returned non-cancellation errors as `fatal`; [solana.go:298–315](/home/kiki/Developments/nerau/internal/exec/solana.go:298) independently returns transport/read errors or status/body excerpts, wrapped by quote at 167 and swap at 215; swap simulation text at 225 is another input. | The minimum proposal below does **not** certify constructor, Jupiter, pipeline, Telegram, report or fatal errors. Do not equate the warning's consumption with all-error confinement. |

F: sibling cap/above-floor messages use locally computed numeric fields at
[solana.go:245–259](/home/kiki/Developments/nerau/internal/exec/solana.go:245).
H: an untrusted response or transport error could contain sensitive echoes or
control/markup text. Existing truncation and JSON encoding do not select what
may be disclosed. This hypothesis requires only inert future cases, not a hunt
for real values. No claim about actual provider behavior follows.

## 2. Why existing redaction is not the selected boundary

F: [bot.go:96–97](/home/kiki/Developments/nerau/internal/telegram/bot.go:96)
constructs a bot-local logger. [research.go:150–221](/home/kiki/Developments/nerau/internal/telegram/research.go:150)
wraps the current default handler and replaces the exact configured Telegram
token in supported message/key/string/error/Stringer/group values. It does not
replace the process default. The global fee warning bypasses this wrapper.

F: R1 documents resolved attributes before `ReplaceAttr`, and JSON error
attributes invoking `Error()`. P: never hand this event an arbitrary `error`,
`Stringer`, `LogValuer`, marshaler, request/response, map, struct or nested group
and then hope a generic handler discovers all sensitive data.
A defensive handler can supplement, not replace, projection at construction.

P: exact-token replacement, substring/regex filtering, JSON escaping, HTML
escaping and truncation are not universal credential removal. Unknown values,
encoding transformations, fragments, nested/custom formatting and semantic
sensitive facts are not closed by them. A short dummy credential can coincide
with a public fixed code or number; the oracle is **allowed fields and data
flow**, not a promise that every possible secret substring is absent.
The [existing security policy](/home/kiki/Developments/nerau/docs/security-completion-plan-20261129.md:150)
explicitly records that collision limitation. This lane reads no credentials.

## 3. Small typed, zero-raw proposal — no fee-policy change

P / recommended: one private `tipFloorFailure` value with only an internal code
enum, stage enum and optional bounded integer HTTP status. No raw cause/string,
URL, response, header, request ID, body bytes, raw length or body digest lives
in that value. Its `Error()` returns the fixed code only. Do not retain a raw
cause through `Unwrap`; if later identity semantics are needed, allow only
explicit standard cancellation sentinels under a separately reviewed rule.

At the existing request/Do/read/status/decode/empty/value failure sites,
construct this typed failure **without formatting the discarded input**.
At the builder warning, select validated scalar attributes from the private
value. Unexpected errors become `TIP_UNKNOWN` / `unknown`, with no `.Error()`,
`fmt.Sprint`, `%v`, recursive dump or arbitrary dynamic type name. Known wrapped
values may be recognized by typed traversal only; never print the wrapper.
Invalid code/stage/status combinations collapse to UNKNOWN rather than logging
the offending value. A safe typed error is not a license to print other errors.

| P: allowed failure code | Exact stage | Construction condition, preserving current branch order |
| --- | --- | --- |
| `TIP_REQUEST_INVALID` | `request` | Request constructor failed. |
| `TIP_TRANSPORT_FAILED` | `transport` | `Do` failed; neither recognized cancellation nor deadline sentinel. |
| `TIP_CANCELED` | `transport` or `read` | `errors.Is` recognizes `context.Canceled` at that failure site. |
| `TIP_DEADLINE_EXCEEDED` | `transport` or `read` | Recognized `context.DeadlineExceeded`, after cancellation check. Other errors do not gain a timeout claim from their text. |
| `TIP_BODY_READ_FAILED` | `read` | Body read failed without those sentinels, regardless of HTTP code. |
| `TIP_HTTP_STATUS` | `status` | Successful read, non-200 response, HTTP integer 100–599. Only this code carries `http_status`; 200 is invalid here. |
| `TIP_JSON_INVALID` | `decode` | JSON unmarshal failed on the bytes the current limit supplied. |
| `TIP_EMPTY_WINDOW` | `value` | Decoded list empty. |
| `TIP_MEDIAN_OUT_OF_RANGE` | `value` | Existing nonfinite/overflow branch; do not add the median value. |
| `TIP_MEDIAN_ZERO` | `value` | Existing rounded-zero branch, including current no-positive-median cases. |
| `TIP_UNKNOWN` | `unknown` | Unrecognized error or invalid diagnostic shape; no inferred cause. |

This is a diagnostic vocabulary, not a new validation of provider truth or a
change to missing/negative/zero fee handling. P: retain all current numerical
selection, rounding, configured ceiling/hard cap, fallback return `(ceiling,nil)`,
timeouts, redirect refusal and V1 signing refusal. In particular, **do not turn
cancellation into a new returned builder failure in this slice**. If the owner
wants different cancellation/fallback semantics, that is a distinct fee/control
change requiring its own scope; no proposal here authorizes a retry.

### Sink-specific allowlist

| Sink | P: permitted default | Explicitly not admitted |
| --- | --- | --- |
| Existing global warning / stdout | Existing fixed message, `component="jito_tip_floor"`, exact `code`, exact `stage`, validated `http_status` only for status code, existing `lamports` as integer 1–5,000,000 after unchanged ceiling calculation. Handler time/level remain normal metadata. | `err`, `error`, `cause`, raw message/type/stack, response status text, body/sample/length/digest, headers, URL/host/path/query/fragment/userinfo, mint/wallet/order/account labels, caller-supplied names. No additional `With` attributes or groups on this event. |
| Counters, if later adopted | Fixed component plus finite enumerated code/stage; totals for lookup attempts, fallback decisions and diagnostic emissions/drops. Distinguish decision count from enabled/delivered log count. | Provider strings/status text/request IDs as metric labels; logs-as-proof-of-fill; silent high-cardinality dimensions. No exporter is added by this proposal. |
| Telegram / reports | No new delivery or sink added. If separately approved, static operator projection such as `Tip floor unavailable; using configured tip. Code: TIP_HTTP_STATUS; HTTP: 503.` | Raw diagnostic/error forwarding, automatic incident attachment, body digests or remote correlation IDs. Existing fee fallback has no direct Telegram delivery. |
| Optional local operator detail | Default OFF. Only separately approved normalized fields, e.g. an operator-assigned static alias and local non-provider-derived sequence, with bounded vocabulary and destination/access/expiry selected first. | A DEBUG flag that restores raw errors, private credentials or a covert raw-retention mode. |

U / owner alternatives: (A) recommended minimal fields above; (B) stricter
code-only event, omitting amount/status; (C) bounded **normalized-only** local
context under a separate owner-approved contract. Do not choose among these as
if Kenny/security/operator approval already exists. Raw local evidence would be
a different policy/effect request and is not an option granted by this report.

## 4. Independently literal future socketless cases — NOT RUN

P: a new `internal/exec/fee_diagnostic_contract_test.go`, with one nonparallel
integration test plus tabled cases; construct `SolanaBuilder` directly with an
explicit inert `RoundTripper`. Reuse the existing function-adapter pattern,
**not** `httptest.NewServer` or a real/default transport. Use `.invalid` fixture
URLs, nil keys/RPC and in-memory response bodies with counted closes. No config
load, environment lookup, real constructors, wallets, subprocesses or sockets.
Unexpected transport/path/destination fails the case; no fallback transport.

P: capture the warning using a private logger seam or a carefully restored
default logger. For the latter, save/restore slog default and affected standard
log writer/flags/prefix/bridge level; no parallel test may mutate those globals.
A test-only handler removes **only** top-level `time`, sets INFO, and writes to
memory. Production time/level policy is unchanged. Compare exact JSON bytes
including one trailing newline **and** exact key/type membership; do not strip
arbitrary fields, whitespace-normalize away extra records, or build expected
codes from production helpers. The local-handler case alone is not proof that
main's installed handler, an actual collector or Telegram received anything.

The following are independent literals, not current output or executed results.
`EMPTY` is exactly zero bytes. `S503`, `S302`, `T`, `C`, `D`, `R`, `J`, `E`, `O`,
`Z`, `Q`, `U` are respectively the exact single lines below, each ending `\n`:

```json
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_HTTP_STATUS","stage":"status","http_status":503,"lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_HTTP_STATUS","stage":"status","http_status":302,"lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_TRANSPORT_FAILED","stage":"transport","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_CANCELED","stage":"transport","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_DEADLINE_EXCEEDED","stage":"transport","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_BODY_READ_FAILED","stage":"read","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_JSON_INVALID","stage":"decode","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_EMPTY_WINDOW","stage":"value","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_MEDIAN_OUT_OF_RANGE","stage":"value","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_MEDIAN_ZERO","stage":"value","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_REQUEST_INVALID","stage":"request","lamports":5000000}
{"level":"WARN","msg":"jito tip floor unavailable, using configured tip","component":"jito_tip_floor","code":"TIP_UNKNOWN","stage":"unknown","lamports":5000000}
```

Counters per isolated case: tuple **(RT, close, fallback, warn)** = fake
RoundTrip invocations, response body closes, fallback decisions, captured WARN
records. All cases require **real network=0, redirected=0, Jupiter/RPC/sign/send=0,
Telegram/report sends=0**. Counters are synthetic harness observations, not
new retained production provider facts. All tip results below require `err=nil`.

| Case / frozen inert input | Exact result / output | Exact counter tuple |
| --- | --- | --- |
| Positive: status 200, `[{"landed_tips_50th_percentile":0.0002}]`; configured 0.005 SOL. | 200000 / EMPTY | (1,1,0,0) |
| Oracle absent, configured 0.005 SOL. | 5000000 / EMPTY | (0,0,0,0) |
| 503 body `DUMMY_BODY_ECHO https://fixture.invalid/?key=DUMMY_QUERY_ECHO postgres://DUMMY_DSN_ECHO\n<tag>\u001b[31m`; arbitrary inert `X-Request-ID`, `Set-Cookie`, `Location`, `Retry-After` values. | 5000000 / S503; header/body contents supply no fields. | (1,1,1,1) |
| 302 plus `Location: https://other.invalid/?key=DUMMY_LOCATION_ECHO`; fake destination would return success if reached. | 5000000 / S302, not destination success | (1,1,1,1) |
| Fake transport returns an error whose text would echo a URL/query/body marker; `Do` may wrap it in `url.Error`. | 5000000 / T; no URL/op/cause attribute | (1,0,1,1) |
| Fake transport deterministically returns `context.Canceled`, then separate case `context.DeadlineExceeded`; no timer or sleep. | 5000000 / C, then 5000000 / D | (1,0,1,1) each |
| Response status 503; reader returns some inert bytes then a non-sentinel read error before EOF. | 5000000 / R, not S503; no partial-body record | (1,1,1,1) |
| Status 200 body `not json DUMMY_PARSE_ECHO`; separately JSON type mismatch `[{"landed_tips_50th_percentile":"DUMMY_TYPE_ECHO"}]`. | 5000000 / J | (1,1,1,1) each |
| Status 200 body `[]`, then `[{}]`, then `[{"landed_tips_50th_percentile":-1}]`. | 5000000 / E, then Z, then Z | (1,1,1,1) each |
| Status 200 valid finite P50 `1e300` so existing SOL-to-lamport calculation overflows. | 5000000 / O; no numeric echo | (1,1,1,1) |
| Invalid constructor URL `https://fixture.invalid/%zz`; body/transport would fail case if reached. | 5000000 / Q | (0,0,1,1) |
| Status 200: first 1,048,576 bytes are `x`, followed by inert suffix beyond cap. | 5000000 / J; synthetic bytes-read=1048576, no production length field, no `TIP_BODY_TOO_LARGE` assertion | (1,1,1,1) |
| Status 200: `[]` followed by whitespace to fill exactly first 1,048,576 bytes, then extra non-whitespace suffix. | 5000000 / E under current prefix-only behavior; do not falsely claim suffix rejection/completeness | (1,1,1,1) |

Additional isolated projection oracles, no transport: unknown error with an
instrumented `Error()` / Stringer / LogValuer that returns an inert marker must
produce U with formatter calls=0, raw attrs=0 and records=1. Valid typed error
inside an inert wrapper yields its allowed literal without formatting wrapper
or cause; an invalid private enum or code/status pairing yields U. Nested
objects/groups are not accepted inputs to this diagnostic API. A fixture marker
equal to `WARN` must **not** cause public `level="WARN"` to disappear.

P: separately assert read-stage cancellation/deadline map to the same fixed
codes with exact `stage="read"`; close=1, fallback=1, warn=1. At handler ERROR
threshold the same 503 case yields EMPTY with `(1,1,1,0)`: suppressed output is
not zero fallback. A failing memory writer must not cause raw-error recursion,
extra HTTP, retry or changed tip; successful delivery cannot be inferred.
Preserve current above-floor clamp and configured hard-cap numerical oracles
in the same inert fixture style, without changing existing server-based tests.
No test names, selectors, runner, execution budget or validation grant is frozen
or spent here; these are inputs for a separately authorized future slice.

## 5. Existing tests: what they assert and do not establish

| F: inspected existing test | Bounded assertion / gap, not a test result |
| --- | --- |
| [fees_test.go:11–73](/home/kiki/Developments/nerau/internal/exec/fees_test.go:11): `TestTipLamports`, `TestTipLamportsWithoutOracleUsesConfiguredTip`, `TestTipLamportsCapsConfiguredAboveCeiling`. | Nine table cases include successful floor, ceiling/highest median, empty/malformed/500/zero/negative fallback; two more functions cover absent oracle/hard cap. Helper opens `httptest.NewServer`; **not** an acceptable future socketless harness as-is. No asserted output schema/formatter/body-close contract. |
| [solana_test.go:89–170](/home/kiki/Developments/nerau/internal/exec/solana_test.go:89): `TestSolanaBuilderRefusesRedirects`. | Inert `RoundTripper`; quote/swap/tip × three destination classes × five statuses; expects original status text, absence of one dummy key, initial/redirected/forwarded-key=1/0/0. Does not put that key into the response body or assert global warning projection. Existing status-text expectation may need a separately reviewed expectation update if the oracle's error becomes code-only. |
| [solana_test.go:172–239](/home/kiki/Developments/nerau/internal/exec/solana_test.go:172): `TestSolanaBuilderDirectResponsesAndTipRedirectFallback`. | Inert direct quote/swap and floor then redirect fallback; quote/swap/floor/redirect=1/1/2/0, no Jupiter key on floor request; V1 intent refusal remains. Does not capture global logs. |
| [solana_test.go:437–550](/home/kiki/Developments/nerau/internal/exec/solana_test.go:437): raw-amount and invalid-parameter tests. | Conversion bounds; invalid inputs make zero inert HTTP calls. This is not a fee-error confidentiality test. |
| [research_test.go:161–179](/home/kiki/Developments/nerau/internal/telegram/research_test.go:161): `TestTokenRedactingHandlerCleansMessagesAttrsGroupsAndErrors`. | Exact dummy Telegram-token replacement through a TextHandler, with retained actionable strings. Not arbitrary-credential removal, global JSON logging or a fee-path test. |
| `cmd/nerau/*test.go` targeted names/logging-symbol scan, section 8. | No matching setupLogging/default-logger output assertion was found in that scan. This is not a whole-tree absence claim or a body-level review of these command tests. |

**Compatibility stop:** code-only `tipFloorFailure.Error()` conflicts with the
existing redirect test's `"status N"` substring for tip-floor cases. Resolve in
the future grant, not silently weaken it: preferred explicit status access plus
unchanged status/transport counters for tip-floor only; quote/swap expectations
remain untouched. This adds existing `solana_test.go` to the minimum write set.
An owner may instead choose a fixed safe `Error()` such as `TIP_HTTP_STATUS:
status 302`, with status taken only from its validated integer, to retain that
old assertion; that is an explicit alternative contract, not the recommended
code-only oracle. Neither approach accepts provider body text.

## 6. Minimal owner/path slice and remaining inputs

P: **one future execution-source owner**, coordinated through Kenny with a
security reviewer and Buffey/domain input; no named person has approved this.
Recommended finite write set (only after a new exact grant):

1. [fees.go](/home/kiki/Developments/nerau/internal/exec/fees.go): private typed failures and diagnostic construction at current error sites; unchanged computation/read/redirect policy.
2. [solana.go](/home/kiki/Developments/nerau/internal/exec/solana.go): replace only fallback warning's raw error attribute with scalar projection; private logger/projection seam if required.
3. [solana_test.go](/home/kiki/Developments/nerau/internal/exec/solana_test.go:153): only tip-floor redirect error expectation changes to typed status, preserving transport/status assertions; no broad fixture rewrite.
4. Proposed `/home/kiki/Developments/nerau/internal/exec/fee_diagnostic_contract_test.go`: independent inert cases and literal sink oracle above. This file does not exist as a deliverable of this lane.

No production edit to `main.go`, Telegram, shared model, fee amounts/caps or
provider configuration is needed for this single event. A global handler
allowlist, startup-fatal classification or sibling Jupiter-error cleanup is a
**separate** slice with different owners/paths; do not advertise system-wide
confinement from the four-file recommendation. If choosing the safe-status
Error alternative, the owner can decide whether the existing-test edit is
unnecessary; do not make both alternatives cumulative work.

U: owner must select vocabulary/status/amount exposure, Error compatibility,
cancellation identity, output channel/privacy class and any local detail policy.
Actual source/binary/profile/host identity, stdout/stderr collector/forwarding,
ACL/principals, backups/rotation/deletion and retention duration are UNKNOWN.
Do not invent an incident responder, TTL, alert SLO or operational provenance.
No DB/provider observation is required or permitted to write this design.

P: code hashes bind inspected bytes only. A local code enum/status identifies
a program branch, not an authenticated provider statement, receipt, fill,
original response or historical truth. A counter proves only its instrumented
boundary; a log write is not evidence of collector persistence. Never hash a
forbidden body to manufacture provenance. Preserve Helius `NORMALIZED_ONLY`
without claiming it already governs every client; the cited policy explicitly
distinguishes that profile from fees/Jupiter. No new retained production bytes,
headers, raw length or digest is authorized here.

## 7. Public primary references and limits

Checked December 23, 2026 via public documentation only. These are moving pages,
not an installed-toolchain/build attestation. `go.mod` declares Go 1.27 and pins
application dependencies; the compiler actually used by a future run remains U.
No examples were executed, no packages installed and no Context7 retry made.

- **R1:** official Go `log/slog`, `SetDefault`, `JSONHandler.Handle`, `HandlerOptions`, `Value.Resolve`; `https://pkg.go.dev/log/slog`. Top-level calls use the default logger; SetDefault also bridges the standard log logger. JSON error attributes invoke Error; ReplaceAttr sees resolved values. JSON is line-delimited; options control level/attributes. These facts justify scalar projection, not universal redaction.
- **R2:** official Go `net/http`, `Client.Do`, `Client.CheckRedirect`, `RoundTripper`; `https://pkg.go.dev/net/http`. Non-2xx does not itself cause Do error; returned errors are documented as `*url.Error`; response bodies require closing. `ErrUseLastResponse` returns the last response without following it. An injected RoundTripper supplies a socketless test boundary, not actual provider behavior.
- **R3:** official Go `net/url`, `Error`; `https://pkg.go.dev/net/url#Error`. The error structure includes operation, URL and underlying error; no inference that generic transport text is confidentially safe follows.
- **R4:** official Go `log`, state/accessor functions; `https://pkg.go.dev/log`. Standard-logger output/flags/prefix are process-global test-isolation considerations, not a reason to touch production logger state in research.

## 8. Exact read declaration — full-file SHA-256, content extent

Hashes were computed from named local regular files, not secrets or runtime
state. Full-file hashing does not imply full content review. Full means all
listed file lines read; partial/search means only those passages/matches.
All links are absolute local paths. The report itself was fully read back;
that self-read is not independent review or a project validator.

| Local file | Content read extent | Exact SHA-256 |
| --- | --- | --- |
| [AGENTS.md](/home/kiki/Developments/nerau/AGENTS.md) | Full 1–124 | `1aa327f47a86fe8d7fc349997787225dfc6002db0606fc6ecec355ad69833b06` |
| [Nerau skill](/home/kiki/Developments/nerau/.agents/skills/nerau/SKILL.md) | Full 1–347 | `e4095241c11b3d282407ebcbae40426a3826997ff4593479eee55794f8138b2a` |
| [ROADMAP.md](/home/kiki/Developments/nerau/ROADMAP.md) | Full 1–363, bounded excerpts | `4baf3082229fe3cb14945a14b2b743b7434d47f75b7b11d6285a871c5a4f74b9` |
| [Current REQUEST](/home/kiki/Developments/nerau/docs/development-contracts-20261223/REQUEST.md) | Full 1–70 | `98994c845f22e7e6b34838298d23a28170ed0fc3e62323397ff610e1767fec82` |
| [Prior synthesis](/home/kiki/Developments/nerau/docs/research-expansion-20261223/synthesis.md) | Full 1–473, recovered bounded excerpts after initial truncation | `b18a5a2261fe58ede96672a58c82d9459d98d44520f7095c9a138f555fbdd4bc` |
| [Prior security/operations](/home/kiki/Developments/nerau/docs/research-expansion-20261223/security-operations.md) | Partial 259–285 (SO-05), 374–446, 505–596; heading matches; no whole-file coverage credit from truncated initial output | `d6e101fe26c499c0b4b7a86ef7903f74a7b8e6bafcbd3db705c9ccbf69377d42` |
| [Security plan](/home/kiki/Developments/nerau/docs/security-completion-plan-20261129.md) | Partial 145–158 only | `b6ebc35c6279e5944adf0a19a8ef88b1627500813e9fad9845d74130c75e58d7` |
| [go.mod](/home/kiki/Developments/nerau/go.mod) | Full 1–47 | `1b400c5eee8d3499390322e31de480eb28891188be8f1b37725b8e50cf650965` |
| [fees.go](/home/kiki/Developments/nerau/internal/exec/fees.go) | Full 1–72 | `327f846ceac86259216eb7890ac5927161055e51e23c85b7609eeae964985c69` |
| [solana.go](/home/kiki/Developments/nerau/internal/exec/solana.go) | Full 1–346 | `e54aa29ae9d292e0d9e0ad9592f7b82f21d54f72be67e0eba37eead2522236ce` |
| [main.go](/home/kiki/Developments/nerau/cmd/nerau/main.go) | Full 1–215 | `9e38a9f37483e206f0a13dd7a8d26716bc24de3402f3767c8eaadd14c1e33ab5` |
| [fees_test.go](/home/kiki/Developments/nerau/internal/exec/fees_test.go) | Full 1–73 | `e5f8527f73e3dd6eac2b4470e5c5a55f1fb85476703b5f520984a83c43644eb6` |
| [solana_test.go](/home/kiki/Developments/nerau/internal/exec/solana_test.go) | Partial 1–240, 437–556; named-test/diagnostic matches elsewhere | `93f446ee4261e65e23c72f32c69398b680b78f0331279c94b8601434f2eba566` |
| [config.go](/home/kiki/Developments/nerau/internal/config/config.go) | Partial 375–405; LogLevel/JitoTipFloorURL declarations/loader matches at 27,92,166,202,387 | `c8458a8897f35a0ee4c6edb63950590b660da091b510832385b94356c194e048` |
| [telegram/research.go](/home/kiki/Developments/nerau/internal/telegram/research.go) | Partial 145–225 and redactor symbol matches | `b44fd9c533062a8ee04f8888b72131d09ea5c259b9f809b6863f1cb659aad79a` |
| [telegram/research_test.go](/home/kiki/Developments/nerau/internal/telegram/research_test.go) | Partial 135–220; redaction-related matches at 265,293,407 only elsewhere | `5fe219ac88f5567f6f8f0c52fcea74c2bcc309448c0fac93a2ff4d0ce798def0` |
| [telegram/bot.go](/home/kiki/Developments/nerau/internal/telegram/bot.go) | Search matches at 96–97 only | `600a712e3243fc0e633d76b7d992289da4490a55810570d15b3b4501b1e4d122` |
| [app_test.go](/home/kiki/Developments/nerau/cmd/nerau/app_test.go) | Named-test/logging-symbol matches only, no bodies | `1bbec36642c71c1008d89192b44ee7048f7d464e23e0382d9f9e1053bf397918` |
| [startup_test.go](/home/kiki/Developments/nerau/cmd/nerau/startup_test.go) | Named-test/logging-symbol matches only, no bodies | `5d916a70510ce325e6756c0152b4eebb1735e708d759afeef55964a4ce6c8640` |
| [inspect_test.go](/home/kiki/Developments/nerau/cmd/nerau/inspect_test.go) | Named-test/logging-symbol matches only, no bodies | `4607f301eec1e83512d9464c0c3cfa10112ad7afe8868366f2e6703235d18baf` |
| [cmd research_test.go](/home/kiki/Developments/nerau/cmd/nerau/research_test.go) | Named-test/logging-symbol matches only, no bodies | `4ea5766bbbde2f0ead8b1754cf8df9658ba114ec7391f6f26756aa9b05efd379` |
| [selftest_test.go](/home/kiki/Developments/nerau/cmd/nerau/selftest_test.go) | Named-test/logging-symbol matches only, no bodies | `bd7b5191e7d3d397c94aae78d012d4d2081e72adf321a8e4020282939e6c936a` |
| [wallet_study_test.go](/home/kiki/Developments/nerau/cmd/nerau/wallet_study_test.go) | Named-test/logging-symbol matches only, no bodies | `d37272183a1754c58c9ad0378353b43f2d834d65f9b9f1c1875602b471f383e6` |

Not read: credentials, `.env`, environment values, real logs/provider payloads,
actual collector/retention configurations, dependency cache, private handbacks,
DB/service/process state, peer continuation reports or ledger bytes. File names
from initial status/path enumeration alone are not content-read declarations.
No Go/build/test/formatter/validator/old runner/auditor was invoked. Public
reference reads and local source/status/hash reads supplied research evidence,
not new execution authentication, acceptance, readiness or permission.

**Worker-owned report; parent-integrated after failure:** `/home/kiki/Developments/nerau/docs/development-contracts-20261223/diagnostic-contract.md`.
