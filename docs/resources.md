# Resource contracts checked for the mechanism upgrade

Checked December 28–29, 2026 for the offline catalog hardening pass. Tests use
local fixtures, not these services; the dated source-inspection notes below are
historical research inputs. Public availability, limits and provider coverage
can change. A documented endpoint is not a verified production integration;
unavailable evidence rejects.

| Resource | Official reference | Use and limit |
| --- | --- | --- |
| Solana mint accounts | https://solana.com/docs/rpc/http/getaccountinfo | Parsed SPL Token/Token-2022 authority and supply observations; validate owner/type/initialization and envelope. |
| Solana complete accounts | https://solana.com/docs/rpc/http/getprogramaccounts | Mint-filtered account scan with context/minContextSlot; aggregate owners only after exact supply reconciliation. Requests may be blocked or exceed our 1 MiB bound. |
| Solana largest accounts | https://solana.com/docs/rpc/http/gettokenlargestaccounts | Documents a 20-account sample. Deliberately not treated as complete owner coverage. |
| DexScreener | https://docs.dexscreener.com/api/reference | Keyless `/tokens/v1/solana/{mint}`; validate exact base mint, pair identity, fields and units. The same adapter/cache supplies SOL/USD from the exact wrapped-SOL base mint. No hourly-average previous-window substitution. |
| RugCheck | https://api.rugcheck.xyz/swagger/doc.json | Public GET `/v1/tokens/{id}/report`; never request paid `refresh`. Swagger does not specify a complete verified honeypot/tax safety schema; unknown remains null. |
| Birdeye | https://data.birdeye.so/docs/data-api/stats/get-defi-token-overview | Optional `/defi/token_overview`; requires `X-API-KEY`, so it is not part of the keyless default. Check exact echoed `data.address`; free-plan limits still apply. |
| Bubblemaps | https://docs.bubblemaps.io/data/api/tokens/map | Optional Solana map `/v0/tokens/map/solana/{mint}`; requires `X-ApiKey` and credits (25 base credits in the checked docs). A returned map has no mint echo; saved-response checking is shape-only. Paid x402 is not a free fallback. |
| Bubblemaps metrics | https://docs.bubblemaps.io/data/api/tokens/metrics | `bubblemaps-metrics` describes `/v0/tokens/metrics/solana/{mint}`. Requires `X-ApiKey` and credits. Returns the metrics object directly, without a mint echo. |
| GMGN | https://docs.gmgn.ai/index/gmgn-agent-api | Optional read-only token-info request requires an API key. It must not gate the pipeline or enter execution. Check exact echoed address; no signature or trading route is generated here. |
| DEXTools | https://api.dextools.io/v3/docs | The template uses `https://api.dextools.io/v3/tokens/{chain}/{address}` with an `X-API-Key` placeholder. Requests consume plan credits. The caller supplies the chain ID; Solana support and its identifier remain unverified. |
| Nansen | https://docs.nansen.ai/api/token-god-mode/token-screener | Optional read-only Solana screener. The template requires `--mint` and sets `filters.token_address`. Key and plan credits apply; not a keyless runtime dependency. |
| Dune | https://dune.com/docs/api-reference/executions/endpoint/get-query-result | Optional result retrieval for a caller-supplied query ID; it does not execute SQL. API-key and plan/credit boundaries apply. A completed query envelope is not a token safety verdict. |
| Solana RPC `getAccountInfo` | https://solana.com/docs/rpc/http/getaccountinfo | The catalog checks the generic account response shape and reports `not_proven` identity. The [production adapter](../internal/source/rpc.go) requires an SPL Token or Token-2022 owner, parsed `mint` type, and explicit initialization. |
| Responses structured output | https://developers.openai.com/api/docs/guides/structured-outputs | Wire format for the opt-in Xingchi client: `text.format` JSON Schema. Application still checks completion, refusal, types, size and action-free output. No OpenAI API call or fallback. |

## Offline provider request/response catalog

`nerau apis list`, `nerau apis request`, and `nerau apis check` are offline
helpers. `request` prints a documented request description with explicit
credential placeholders; `check` reads only a local saved JSON file (bounded to
1 MiB). Neither command sends network requests, loads API keys, changes runtime
source selection, signs, or trades. A passing check means only that the
documented/synthetic envelope and available identity fields matched. It is not
live provider verification, proof of sellability, or a safety verdict.

```sh
mint=So11111111111111111111111111111111111111112
nerau apis list
nerau apis request --provider dexscreener --mint "$mint"
nerau apis check --provider dexscreener --mint "$mint" --file ./saved-response.json
nerau apis request --provider nansen --mint "$mint"
nerau apis request --provider bubblemaps-metrics --mint "$mint"
nerau apis check --provider bubblemaps-metrics --mint "$mint" --file ./metrics.json
```

Use a saved response in a trusted local directory. Fixtures in
`internal/apicatalog` are synthetic, not captures. For DEXTools, both commands
require an explicit `--chain-id`; the CLI does not know whether it is a valid
Solana identifier or whether the account can access it. A DEXTools check can
report `address_match`, not verification of the chain. Bubblemaps, RugCheck,
and Solana RPC can pass shape checks with identity still `not_proven`. Dune
checks the query ID, not the identity of any token in the rows.

Nansen's template requests page 1 of the 24-hour Solana screener with five
rows per page and `filters.include_native_tokens: true` so wrapped SOL is
eligible. The filter is not proof of identity. `check` independently compares
the expected mint to the saved rows; a symbol match alone never qualifies.

Saved-response rules for the Solana catalog:

- DexScreener documents `pairAddress` as optional. The local saved-response
  check is stricter: it requires a canonical Solana pair address on the
  matching base-mint row, a positive `priceUsd`, a positive `pairCreatedAt`,
  and nonnegative `liquidity.usd` and `volume.m5` before reporting verified
  identity. That status refers to the base mint and chain, not the pool's
  existence. Check `accepted` separately.
- RugCheck's full-report Swagger entry does not define a success schema. As a
  local minimum, `token` must contain a nonnegative numeric `supply` or a
  `mintAuthority` or `freezeAuthority` (null or a Solana address). Optional
  `risks` and `markets` fields must be arrays when present. A top-level `mint`,
  if present, must match exactly. Neither case proves identity.
- Solana `getAccountInfo` requires the template's numeric ID `1`, a positive
  slot, owner address, lamports, executable flag, rent epoch and account data.
  The `jsonParsed` wrapper or its base64 fallback must agree with the outer
  `space` when provided. The ID correlates the response with the template;
  it cannot distinguish two requests for different mints.
- Both Bubblemaps checks require all six `supply_stats` shares and the Gini
  and Herfindahl-Hirschman indexes in `[0, 1]`, plus a nonnegative integer
  Nakamoto coefficient. `scores.bubblemaps_score` may be `null` or a finite
  number in `[0, 100]`. The two file formats differ:
  - `bubblemaps` reads the nested `metrics` object, requires the score key,
    and checks that `metadata.dt_update` and `metadata.ts_update` identify
    the same positive Unix second.
  - `bubblemaps-metrics` reads `supply_stats` and `scores` at the top level.
    The score key may be omitted. Missing or null scores do not mean zero.
- Nansen requires a successful page with a positive `pagination.page`,
  `per_page` from `1` through `1000`, and no more returned rows than the page
  size. Every row must have `chain` equal to `solana`, a canonical Solana
  `token_address`, and a nonblank `token_symbol`. At least one matching row
  must have a positive `price_usd`.
- Dune requires `result.rows` to be an array of objects. If supplied,
  `result.metadata` must be an object and each supplied count must be an
  unsigned integer. `row_count` must equal the saved page length and
  `total_row_count` must be at least that length. Dune defines the row keys,
  which can differ by case. The catalog checks the query ID for identity.
  Recognized provider fields use their documented casing, and exact duplicate
  JSON member names cause rejection.

Existing production adapters remain unchanged; the catalog does not activate
any provider or replace runtime validation.

The installed `/home/kiki/.local/bin/xingchi-codex-runner.py` establishes the
local launcher's default upstream (`https://api.xingchiapi.com/v1`) and model
(`gpt-6.1-sol`). The application uses that protocol directly with a tool-free
request; it does not inherit CLI configuration, MCP servers, skills, tools,
shell access or the trading process environment. Only `XINGCHI_API_KEY` is
used for authentication. The account's free-access/billing conditions were
not inferred or tested by making a model call.

The existing `.agents/skills/nerau/SKILL.md` is the project playbook. Its GMGN
references are methods, not permission to invoke `gmgn-cli` or require a key.
No additional paid tool, skill download or credential is required for the
delivered foundation.

SOL/USD observations record local acquisition time at PostgreSQL microsecond
precision. The cache preserves that timestamp. New buys require an observation
within 30 seconds and check it again before submission. This does not verify
the provider's underlying update time. A live sell can retain verified native
accounting when conversion is unavailable; its USD marks remain unknown.
Mock conversion is a labelled synthetic $150/SOL, never a fallback for a failed
public data request. See `internal/model/pricing.go` and the accounting tests.

## Additional reference checks — November 22, 2026

DexScreener's official reference was rechecked for the token endpoint and base
token `priceUsd` fields. These Solana references were also checked to define
the next evidence collector; they are research inputs, not implemented gates:

| Resource | Official reference | Intended evidence and limits |
| --- | --- | --- |
| Token-2022 transfer fees | https://solana.com/docs/tokens/extensions/transfer-fees | Inspect active/next fee configurations, basis points, maximum fee and update authority. Transfer-fee settings alone do not establish route-level buy/sell taxes. |
| Token-2022 transfer hooks | https://solana.com/docs/tokens/extensions/transfer-hook | Hooks can invoke custom transfer logic, including additional fees or a failed transfer. Unknown hook behavior remains unavailable. |
| RPC simulation | https://solana.com/docs/rpc/http/simulatetransaction | Simulation can run without a signature when `sigVerify` is false and does not broadcast. Validate errors, account changes, observed slot and response coverage; a successful simulation is not a confirmed fill or future sellability guarantee. |

The simulation and fee/hook interpretation above defines our next validation
work. No new simulation request, signing action or token-program transaction
was made while checking these references.
