# Security error-sink contract proposal · December 23, 2026

**Status: bounded source research and proposal only.** This document maps a
small set of existing error paths and proposes sink-specific handling. It does
not establish a leak, define a project-wide retention policy, change runtime
code, or grant a validation or operational attempt.

## Scope and method

Read only `internal/exec/fees.go`, `internal/exec/solana.go`,
`internal/telegram/bot.go`, `internal/telegram/research.go`,
`internal/store/settings.go`, and `cmd/nerau/main.go`, at the relevant ranges
below. No commands that build, test, format, validate, invoke a service, or
contact a provider were run. No credentials, environment files, or real
responses were inspected. This is a source-text map, not a complete audit of
all error paths.

## Observed source facts

| Edge | Source fact | Input trust and current sink |
| --- | --- | --- |
| Tip-floor HTTP status | `internal/exec/fees.go:42-50` reads at most 1 MiB, then includes up to 200 response bytes in the non-200 error. JSON decode failures wrap the decoder error at `:52-54`. | The response body is remote input. The returned error reaches `internal/exec/solana.go:251-257`, where `slog.Warn` records it as `err`. `cmd/nerau/main.go:214-219` installs a JSON handler on stdout. This establishes a possible body-to-log path, not that a secret was observed. |
| Telegram dispatcher | `internal/telegram/bot.go:136-155` logs full dispatcher errors in full mode. Research-only mode logs a generic handler message, and delivery failures log only sent/total part counts. | Errors can originate in handlers or dependencies. The source does not prove every dependency error is sanitized before reaching the full-mode logger. |
| Telegram callback and guarded reply | `internal/telegram/bot.go:785-787` uses an authorization error string for a callback answer; `:883-891` uses an authorization error string in a guarded reply. | These are user-visible sinks. The inspected code does not establish that arbitrary dependency errors reach these exact sites; keep their contract separate from log retention. |
| Research token redaction | `internal/telegram/research.go:150-220` wraps the default slog handler and replaces the configured Telegram token in messages and attributes, including error strings. | This is a narrow exact-token redactor. It does not establish removal of URLs, query parameters, response bodies, DSNs, control text, or other credentials. |
| Settings errors | `internal/store/settings.go:32-131` returns wrapped storage errors from load/initialize/update paths. | These errors may be consumed by callers with different sinks. The inspected file alone does not establish what an underlying driver includes or where each error is retained. |

## Proposed sink contract (owner decision required)

For each edge, the owning security and interface owners should choose an
explicit allowlist. Until that choice exists, preserve actionable status while
preferring stable classifications and bounded nonsecret correlation fields.

| Sink | Candidate allowed fields | Fields to exclude pending explicit approval |
| --- | --- | --- |
| Structured application log | operation class, status code, stable error class, bounded request/correlation ID if already nonsecret, duration, and fallback outcome | raw body, full URL, query, headers, DSN, credential-bearing error text, arbitrary provider strings |
| Operator-facing Telegram message | concise action/outage status and a safe correlation ID when available | raw dependency error, response excerpt, URL/query, DSN, credentials, stack or request internals |
| Restricted incident evidence | only fields and retention interval selected by the security/operations owner; record access boundary and deletion rule | implicit raw-response retention or copying secrets into ordinary logs/reports |

These are proposed defaults, not an adopted retention or incident policy.
Neither truncation nor JSON escaping is a confidentiality control. Exact token
replacement is defense in depth, not a general sanitizer.

## Positive documentation oracle

The follow-up is complete only when every mapped edge identifies: (1) source
and trust boundary, (2) stable error class, (3) intended sink, (4) fields
allowed at that sink, (5) forbidden raw material, and (6) any approved
correlation/retention rule. The same remote failure should remain distinguishable
as an outage without exposing response/request material. Unknown policy values
must remain marked **UNKNOWN**.

## Fault oracle to specify, NOT RUN

Use inert dummy strings only in a later separately scoped fixture: fake token,
URL query, DSN-like text, control characters, oversized or malformed response,
wrapped storage error, and cancellation. For each sink, specify expected
status/classification and forbidden fields. Do not claim a blanket substring
absence property unless its scope and encoding cases are stated. Do not use
actual keys or provider responses.

## Stops and dependencies

- O4 in `security-operations.md` must supply the allowed diagnostic fields,
  correlation policy, sink access, and retention decision.
- Stop if source ownership changes, if analysis requires reading credentials or
  live responses, or if a question requires sending Telegram traffic or making
  a provider/DB request.
- Any source edit, dependency change, executable probe, test, formatting, or
  validator requires a separate exact path and finite authorization. This
  document does not reopen source-origin or advisor evidence scopes.

## Inspected boundary

- `internal/exec/fees.go:35-57`
- `internal/exec/solana.go:240-266`
- `internal/telegram/bot.go:136-155,785-787,883-891`
- `internal/telegram/research.go:140-220`
- `internal/store/settings.go:32-131`
- `cmd/nerau/main.go:214-219`

