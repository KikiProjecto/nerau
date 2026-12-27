# Nerau launch-mode capability map · December 23, 2026

**Status: source-grounded documentation proposal.** This maps launch routing,
configuration loading, and source-visible constructors. It does not invoke a
mode, inspect process environment values, establish runtime reachability, or
authorize deployment or validation.

## Scope

Inspected only `cmd/nerau/{main.go,research.go,inspect.go}` and the relevant
configuration code in `internal/config/config.go`. Line anchors below identify
the inspected source. No executable, validator, formatter, service, provider,
or network request was run. Environment variable *names* are discussed; their
values were not read.

## Capability matrix

| Entry | Configuration and inputs | Source-visible construction / effects | What its label does not establish |
| --- | --- | --- | --- |
| No subcommand | `run` calls `config.Load()` then `startApplication` (`cmd/nerau/main.go:30-58`). `Load` imports project `.env` and process environment (`internal/config/config.go:146-165`). | `startApplication` may construct Redis and optionally PostgreSQL, then `assembleTasks` builds sources, advisor, executor selection, Telegram bot and pipeline (`main.go:92-205`). Both Telegram and pipeline tasks are started. Live-only branches can construct balance reader, Solana builder and RPC verifier if configuration enables them (`main.go:152-183`). | “Normal launch” does not mean offline, read-only, or key-free. Configuration defaults and successful validation do not prove external target identity, actual network reachability, or safe operational scope. |
| `research [--mock]` | `researchConfig` uses `LoadWithoutDotEnv`, disables trade/AI/Postgres, clears private-key and subwallet fields in the in-memory config, and sets source mock selection from the flag (`research.go:18-59`). Telegram token and admin chat are read separately from process environment (`config.go:260-268`; `research.go:31-37`). | Builds source adapters and engine, then starts `telegram.NewResearch(...).Run` (`research.go:39-47`). Telegram polling is part of the mode; real source adapters are selected unless `--mock` sets `APIs.UseMocks=true`. | `--mock` labels source fixtures; it does not remove Telegram polling or prove the host has no inherited credentials. “Research” is not a no-network or offline guarantee. Clearing trade fields in this config does not prove credentials are absent from the process environment. |
| `inspect [--mock] <mint>` | Shares `researchConfig`; the mint must parse as a Solana public key (`inspect.go:18-38`). A 20-second analysis context is created (`inspect.go:39-41`). | Constructs source adapters and an engine, calls `Analyze` with zero KOL confluence, and writes a JSON inspection result (`inspect.go:39-57`). No Redis, Telegram bot, or trading executor is constructed in this function. | Without `--mock`, source adapters may make provider requests. “Read-only inspection” describes the intended application operation; it is not proof of offline behavior, provider eligibility, or process credential isolation. |

## Configuration boundary

`config.Load` and `LoadWithoutDotEnv` both read process environment through the
same loader; the difference is whether `godotenv.Load()` first imports a local
`.env` file (`internal/config/config.go:146-165`). Thus “no dotenv” means no
project-local dotenv import in that call, not a sanitized or isolated process
environment. `TelegramConfig` independently reads token/chat settings from
process environment (`config.go:260-268`).

Application configuration includes RPC, provider, AI, trade and database fields
from environment even when a particular mode later disables or does not use
some fields (`config.go:166-240`). Presence of a value is not evidence that a
constructor used it; conversely, absence of a constructor in a mode is not
proof that the process has no such value. `ValidateApplication` is applied by
the full application startup, while research/inspect use `researchConfig` and
`Config.Validate` (`main.go:92-105`; `research.go:50-59`).

## Owner decisions still needed

- **Release mode:** which command is an approved operator-facing mode, with
  which exact binary/config identity and allowed network destinations?
- **Credential boundary:** which inherited environment names may be present
  for each mode, and what evidence proves unwanted values were not supplied?
- **Research operation:** is Telegram polling required for research delivery;
  if so, which operator identity, chat, retention, and acknowledgment contract
  applies?
- **Provider policy:** which real-source requests are allowed, under what
  quota/spend, retention, and data-use terms? `--mock` does not answer this for
  any other invocation.
- **Trade capability:** what independent barrier must precede key-bearing
  constructors and live-only RPC construction? Existing refusal behavior stays
  in force until separately reviewed.

Unknown answers remain **UNKNOWN**; this map does not infer permission from a
mode name, a dry-run flag, a source-mock flag, or a successful local config
parse.

## Documentation oracle and future fault cases (NOT RUN)

A completed owner contract should name each mode’s dotenv behavior, process
environment boundary, store/schema construction, key-bearing constructors,
provider requests, Telegram polling, and independent monitor availability.
Later inert fixtures may check that `research --mock` is not described as
offline, that `inspect` with real-source selection is not described as
network-free, and that a dry-run setting is not described as key isolation.
These are proposed review cases only; no mode was launched here.

## Stops

Stop any follow-up that needs to print environment values, read `.env`, invoke a
mode, inspect service state, contact Telegram/provider/RPC/DB, or alter startup
behavior. Those actions need their own exact scope and authorization. This
document grants no test or validator attempts.

