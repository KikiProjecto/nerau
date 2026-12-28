# Resource contracts checked for the mechanism upgrade

Checked November 21, 2026. Tests use local fixtures, not these services. Public
availability, limits and provider coverage can change. A documented endpoint
is not a verified production integration; unavailable evidence rejects.

| Resource | Official reference | Use and limit |
| --- | --- | --- |
| Solana mint accounts | https://solana.com/docs/rpc/http/getaccountinfo | Parsed SPL Token/Token-2022 authority and supply observations; validate owner/type/initialization and envelope. |
| Solana complete accounts | https://solana.com/docs/rpc/http/getprogramaccounts | Mint-filtered account scan with context/minContextSlot; aggregate owners only after exact supply reconciliation. Requests may be blocked or exceed our 1 MiB bound. |
| Solana largest accounts | https://solana.com/docs/rpc/http/gettokenlargestaccounts | Documents a 20-account sample. Deliberately not treated as complete owner coverage. |
| DexScreener | https://docs.dexscreener.com/api/reference | Keyless `/tokens/v1/solana/{mint}`; validate exact base mint, pair identity, fields and units. The same adapter/cache supplies SOL/USD from the exact wrapped-SOL base mint. No hourly-average previous-window substitution. |
| RugCheck | https://api.rugcheck.xyz/swagger/doc.json | Public GET `/v1/tokens/{id}/report`; never request paid `refresh`. Swagger does not specify a complete verified honeypot/tax safety schema; unknown remains null. |
| Birdeye | https://data.birdeye.so/docs/data-api/stats/get-defi-token-overview | Optional `/defi/token_overview`; requires `X-API-KEY`, so it is not part of the keyless default. Check exact echoed `data.address`; free-plan limits still apply. |
| Bubblemaps | https://docs.bubblemaps.io/data/api/tokens/map | Optional Solana map `/v0/tokens/map/solana/{mint}`; requires `X-ApiKey` and credits (25 base credits in the checked docs). A returned map has no mint echo; saved-response checking is shape-only. Paid x402 is not a free fallback. |
| GMGN | https://docs.gmgn.ai/index/gmgn-agent-api | Optional read-only token-info request requires an API key. It must not gate the pipeline or enter execution. Check exact echoed address; no signature or trading route is generated here. |
| DEXTools | https://api.dextools.io/v3/docs | Current V3 token route is `/v3/tokens/{chain}/{address}` and uses an API key; requests consume plan credits. The offline template accepts a caller-supplied chain id, but Solana support/identifier is unverified and no provider call was made. |
| Nansen | https://docs.nansen.ai/api/token-god-mode/token-screener | Optional read-only screener request; key and finite plan credits apply. Not a keyless runtime dependency. Check exact Solana token-address rows. |
| Dune | https://dune.com/docs/api-reference/executions/endpoint/get-query-result | Optional result retrieval for a caller-supplied query ID; it does not execute SQL. API-key and plan/credit boundaries apply. A completed query envelope is not a token safety verdict. |
| Solana RPC `getAccountInfo` | https://solana.com/docs/rpc/http/getaccountinfo | Existing configured RPC path. Account-info responses do not echo the queried pubkey; envelope/shape checks alone cannot establish account identity. |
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
```

Use a saved response in a trusted local directory. Fixtures in
`internal/apicatalog` are synthetic, not captures. For DEXTools, both commands
require an explicit `--chain-id`; the CLI does not know whether it is a valid
Solana identifier or whether the account can access it. A DEXTools check can
report `address_match`, not verification of the chain. Bubblemaps, RugCheck,
and Solana RPC can pass shape checks with identity still `not_proven`. Dune
checks the query ID, not the identity of any token in the rows. Nansen's
request describes a screener page, not an exact-mint lookup; `check` requires
the expected mint and looks for it in the saved page.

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
