# PRD: APEX — Autonomous Memecoin Intelligence & Execution Agent
**Version:** 1.0.0  
**Target:** Claude Code (autonomous execution)  
**Platform:** Solana-primary, EVM-extensible  
**Stack:** TypeScript, Node.js, pnpm monorepo  
**Status:** Ready to build

---

## 0. PRIME DIRECTIVE FOR CLAUDE CODE

You are building APEX — a production-grade autonomous trading agent. Every requirement in this document is mandatory. Build in strict order: infrastructure → data → intelligence → execution → interface. Do not skip steps. Do not stub. Do not use mocks in production code. Every module must be real, functional, and tested before moving to the next.

When you encounter an API endpoint that requires a key from the operator, leave a clearly-marked `process.env.VARIABLE_NAME` placeholder with a comment `// REQUIRED: [description]`. Never hardcode credentials. Never hallucinate API endpoints — only use documented, real endpoints.

---

## 1. PROJECT OVERVIEW

### 1.1 What APEX Does

APEX is an autonomous, AI-powered memecoin intelligence and trading agent that:

1. **Tracks wallets** of competitive on-chain alpha traders (non-insider, verifiable profit history)
2. **Monitors every transaction** in microsecond detail, detecting synthetic volume, coordinated wallets, rug patterns, and wash trading
3. **Scans on-chain fundamentals** (liquidity, volume, holders, market cap, concentration) starting at $10K MC with ≥45 holders
4. **Monitors social media narratives** in real-time across X, TikTok, and Reddit — then instantly maps viral keywords to existing coin tickers
5. **Executes trades autonomously** (buy and sell) with sub-second decisioning after clearing all validation gates

### 1.2 Network Target

**Primary:** Solana (Raydium, Pump.fun, Meteora)  
**Secondary:** Base EVM (Uniswap v3, BaseSwap) — architecture must be extensible

### 1.3 Success Criteria

- Wallet scan-to-alert latency: <800ms
- Social narrative-to-ticker-match latency: <3s
- Buy execution latency: <400ms after final decision
- False positive rate on rug detection: <8%
- Minimum holder filter: 45 unique holders
- Minimum MC filter at scan entry: $10,000

---

## 2. MONOREPO STRUCTURE

```
apex/
├── packages/
│   ├── core/                    # Shared types, constants, event bus
│   ├── data-relay/              # WebSocket aggregator for all market feeds
│   ├── wallet-intel/            # Wallet tracking & profiling engine
│   ├── onchain-scanner/         # Transaction + holder + liquidity analysis
│   ├── social-radar/            # Social media narrative & ticker matching
│   ├── decision-engine/         # Claude AI-powered scoring & decision logic
│   ├── executor/                # Trade execution (Jito, Jupiter, etc.)
│   ├── mcp-server/              # MCP server exposing all tools to Claude
│   └── telegram-bot/            # Telegram interface layer
├── apps/
│   └── dashboard/               # Optional: Next.js monitoring dashboard
├── infra/
│   ├── redis/
│   └── docker-compose.yml
├── .env.example
├── pnpm-workspace.yaml
├── turbo.json
└── PRD.md                       # This file — keep in repo
```

---

## 3. ALL CREDENTIALS REQUIRED (PROVIDE BEFORE BUILD)

The operator must provide ALL of the following. Claude Code will use `process.env.*` throughout:

### 3.1 Core Infrastructure
```env
# Redis (mandatory — all caching, pub/sub, rate limiting)
REDIS_URL=redis://localhost:6379

# PostgreSQL (mandatory — persistent wallet profiles, trade history, decisions)
DATABASE_URL=postgresql://user:pass@localhost:5432/apex

# Anthropic
ANTHROPIC_API_KEY=sk-ant-...            # Claude API for decision engine
```

### 3.2 Telegram
```env
TELEGRAM_BOT_TOKEN=...                  # From @BotFather
TELEGRAM_ADMIN_CHAT_ID=...              # Your personal Telegram user ID (for alerts)
TELEGRAM_ALERT_CHANNEL_ID=...          # Optional: channel for team alerts
```

### 3.3 Solana RPC
```env
HELIUS_API_KEY=...                      # Primary: Helius (best parsed tx data)
HELIUS_RPC_URL=https://mainnet.helius-rpc.com/?api-key=...
QUICKNODE_RPC_URL=https://...           # Backup RPC
JITO_API_KEY=...                        # Jito block engine for MEV-protected bundles
JITO_RPC_URL=https://mainnet.block-engine.jito.wtf

# Wallet execution
SOLANA_PRIVATE_KEY=...                  # Base58 keypair — NEVER COMMIT
```

### 3.4 Market Data APIs
```env
BIRDEYE_API_KEY=...                     # Holder data, OHLCV, wallet rankings
DEXSCREENER_API_KEY=...                 # Optional (free tier available, key for higher limits)
DEFINED_FI_API_KEY=...                  # Advanced charting, token analytics
RUGCHECK_API_KEY=...                    # rugcheck.xyz rug risk scoring
BUBBLEMAPS_API_KEY=...                  # Wallet concentration bubble maps
GMGN_API_KEY=...                        # GMGN wallet tracker data
```

### 3.5 Social Media APIs
```env
# Twitter/X API v2
TWITTER_BEARER_TOKEN=...
TWITTER_API_KEY=...
TWITTER_API_SECRET=...
TWITTER_ACCESS_TOKEN=...
TWITTER_ACCESS_TOKEN_SECRET=...

# TikTok Research API (requires application approval)
TIKTOK_CLIENT_KEY=...
TIKTOK_CLIENT_SECRET=...

# Reddit (PRAW / Reddit API)
REDDIT_CLIENT_ID=...
REDDIT_CLIENT_SECRET=...
REDDIT_USERNAME=...
REDDIT_PASSWORD=...
```

### 3.6 Optional Enhancements
```env
AXIOM_API_KEY=...                       # Axiom.trade if they expose API
NANSEN_API_KEY=...                      # Smart money labels
WHALE_ALERT_API_KEY=...                 # Whale movement alerts
```

---

## 4. MODULE 1 — `packages/core`

### 4.1 Purpose
Shared types, event bus, constants, logger, and utilities used by ALL other packages.

### 4.2 Core Types (implement ALL, no `any`)

```typescript
// types/token.ts
export interface TokenSnapshot {
  address: string;            // Mint address (Solana) or contract address (EVM)
  symbol: string;
  name: string;
  chain: 'solana' | 'base' | 'ethereum';
  dex: 'raydium' | 'pumpfun' | 'meteora' | 'uniswap_v3' | 'baseswap';
  pairAddress: string;
  
  // Fundamentals
  priceUsd: number;
  marketCapUsd: number;
  liquidityUsd: number;
  
  // Volume (all windows)
  volume5m: number;
  volume1h: number;
  volume6h: number;
  volume24h: number;
  
  // Price change %
  priceChange5m: number;
  priceChange1h: number;
  priceChange24h: number;
  
  // Holder metrics
  holderCount: number;
  top10HolderPercent: number;   // % held by top 10 wallets
  top25HolderPercent: number;
  creatorHolding: number;       // % still held by deployer
  
  // Liquidity health
  liquidityLocked: boolean;
  liquidityLockPercent: number;
  lpBurnPercent: number;
  
  // Risk
  rugScore: number;             // 0-100, higher = more risky
  isHoneypot: boolean;
  isMintable: boolean;
  hasBlacklist: boolean;
  taxPercent: number;
  
  // Social
  hasSocialLinks: boolean;
  twitterFollowers?: number;
  websiteActive: boolean;
  
  // Metadata
  createdAt: number;            // Unix ms
  snapshotAt: number;           // Unix ms
  source: string;               // Which API sourced this
}

// types/transaction.ts
export interface ParsedTransaction {
  signature: string;
  blockTime: number;
  
  // Parties
  wallet: string;               // Signer/buyer/seller
  tokenMint: string;
  
  // Action
  type: 'buy' | 'sell' | 'swap' | 'transfer' | 'addLiquidity' | 'removeLiquidity';
  amountToken: number;
  amountUsd: number;
  priceAtTx: number;
  
  // Context
  dex: string;
  slippage: number;             // Estimated
  isBot: boolean;               // Detected via tx pattern
  
  // Wallet profiling (enriched)
  walletProfile?: WalletProfile;
}

// types/wallet.ts
export interface WalletProfile {
  address: string;
  label?: string;               // Human label if known (e.g. "BybitWallet1")
  
  // Performance metrics (30-day rolling)
  winRate: number;              // 0-100%
  avgPnlPercent: number;
  totalTrades30d: number;
  totalPnlUsd30d: number;
  
  // Behavior fingerprint
  avgHoldTimeSec: number;
  avgEntryMcap: number;         // Typical MC they buy at
  preferredDex: string[];
  
  // Risk flags
  isInsider: boolean;           // True if consistent pre-launch purchases
  isCoordinated: boolean;       // Moves in lockstep with other wallets
  isWashTrader: boolean;
  isBundler: boolean;           // Uses Jito bundles to snipe
  
  // Classification
  tier: 'elite' | 'smart' | 'degen' | 'bot' | 'unknown';
  lastUpdated: number;
}

// types/decision.ts
export interface TradeDecision {
  tokenAddress: string;
  action: 'BUY' | 'SKIP' | 'WATCH';
  confidence: number;           // 0-100
  
  // Scoring breakdown
  onchainScore: number;         // 0-100
  socialScore: number;          // 0-100
  walletScore: number;          // 0-100
  riskScore: number;            // 0-100 (lower = safer)
  
  // Trade parameters (if BUY)
  entryUsd?: number;
  targetPercent?: number[];     // [+100, +300, +500]
  stopLossPercent?: number;     // e.g. -25
  
  // Reasoning
  reasons: string[];
  warnings: string[];
  claudeAnalysis: string;       // Raw Claude response
  
  timestamp: number;
}

// types/alerts.ts
export interface Alert {
  id: string;
  type: AlertType;
  severity: 'info' | 'warning' | 'critical' | 'action';
  title: string;
  body: string;
  metadata: Record<string, unknown>;
  timestamp: number;
}

export type AlertType =
  | 'NEW_TOKEN_DETECTED'
  | 'SMART_WALLET_BUY'
  | 'RUG_RISK_HIGH'
  | 'SOCIAL_NARRATIVE_MATCH'
  | 'ENTRY_SIGNAL'
  | 'EXIT_SIGNAL'
  | 'TRADE_EXECUTED'
  | 'TRADE_FAILED'
  | 'COORDINATED_WALLETS'
  | 'LIQUIDITY_DRAIN'
  | 'WHALE_DUMP';
```

### 4.3 Event Bus
Use `EventEmitter` pattern with Redis pub/sub as the backbone so all packages can communicate:

```typescript
// events/bus.ts
// Internal (process): EventEmitter from 'events'
// Cross-process: Redis PUBLISH/SUBSCRIBE on channel 'apex:events'
// All events must be typed via the AlertType enum above
// Bus must auto-reconnect Redis on disconnect (exponential backoff, max 30s)
```

### 4.4 Logger
```typescript
// Use 'pino' logger
// All modules get a child logger with module name prefix
// Log levels: trace (raw WS data), debug (decisions), info (signals), warn (risk), error (failures)
// In production: JSON format, pipe to persistent log file with daily rotation
```

---

## 5. MODULE 2 — `packages/data-relay`

### 5.1 Purpose
Single aggregation hub for all real-time market data. Normalizes all incoming WebSocket and REST streams into `TokenSnapshot` format. All other packages consume from this relay — nothing hits external APIs directly except this module.

### 5.2 Data Sources

| Source | Protocol | Data Type | Priority |
|--------|----------|-----------|----------|
| DexScreener | REST poll + WebSocket | Price, volume, new pairs | HIGH |
| Birdeye | WebSocket + REST | OHLCV, holders, wallet activity | HIGH |
| Helius | WebSocket (geyser) | Raw Solana transactions | HIGH |
| GMGN | WebSocket | Smart wallet activity | MEDIUM |
| Defined.fi | REST | Advanced token analytics | MEDIUM |
| RugCheck | REST | Rug risk scoring | HIGH |
| BubbleMaps | REST | Holder concentration | MEDIUM |

### 5.3 DexScreener Integration
```typescript
// Polling interval: 5 seconds for tracked tokens, 15 seconds for discovery scan
// Discovery endpoint: GET https://api.dexscreener.com/latest/dex/tokens/solana?sort=trending
// Pair detail: GET https://api.dexscreener.com/latest/dex/pairs/{chain}/{pairAddress}
// Filter new pairs by: created < 24h AND liquidity > $5K AND volume5m > $500
// On new pair detection: publish NEW_TOKEN_DETECTED event to bus
```

### 5.4 Birdeye Integration
```typescript
// API base: https://public-api.birdeye.so
// Required endpoints:
//   GET /defi/token_list?sort_by=v24hUSD&sort_type=desc (trending discovery)
//   GET /defi/token_overview?address={mint}             (snapshot data)
//   GET /defi/txs/token?address={mint}&limit=100        (recent txs)
//   GET /defi/token_holder?address={mint}&offset=0&limit=100 (holder distribution)
// Birdeye WS: wss://birdeye-ws.birdeye.so/v1 — subscribe to price + trade events
// Rate limit: Handle 429 with exponential backoff and secondary RPC fallback
```

### 5.5 Helius Geyser WebSocket
```typescript
// Connect to: wss://atlas-mainnet.helius-rpc.com?api-key={HELIUS_API_KEY}
// Subscribe to: accountSubscribe for each tracked token's AMM pool account
// Subscribe to: logsSubscribe with filter for each tracked token mint
// On every transaction: parse to ParsedTransaction type, publish to bus
// Reconnection: auto-reconnect with 2s initial backoff, max 60s, unlimited retries
```

### 5.6 Normalization Pipeline

```typescript
// Every incoming raw data object must pass through normalizeToSnapshot()
// This function:
//   1. Maps source-specific fields to TokenSnapshot fields
//   2. Validates all required fields are present and non-null
//   3. Calculates derived fields (e.g., top10HolderPercent from holder array)
//   4. Stamps snapshotAt with current Date.now()
//   5. Stores in Redis with key: apex:token:{address}:snapshot (TTL: 60s)
//   6. Publishes SNAPSHOT_UPDATED event to bus
// If any required field is missing: log warning, skip storage, alert on 10+ consecutive failures
```

### 5.7 Rate Limiting

```typescript
// Implement token bucket rate limiter per API key
// DexScreener: 300 req/min free, 1000/min with key
// Birdeye: 100 req/min standard tier
// Helius: 10 WS connections, 100 req/s REST
// Use Redis for distributed rate limit state
// On rate limit hit: queue request, retry after window, never drop data
```

---

## 6. MODULE 3 — `packages/wallet-intel`

### 6.1 Purpose
Build and maintain profiles of every wallet that interacts with tracked tokens. Classify wallets as elite/smart/bot/insider. Track real-time moves of elite wallets. Detect coordinated wallet clusters.

### 6.2 Wallet Discovery
```typescript
// On every SNAPSHOT_UPDATED event for a new token:
//   - Fetch top 50 recent buyers from Birdeye /defi/txs/token
//   - For each buyer wallet: run profileWallet() if not already in DB
//   - Store profile in PostgreSQL table: wallet_profiles
//   - Update profile on subsequent buys/sells (rolling 30-day window)

// Also seed from known sources:
//   - Birdeye's wallet leaderboard (top 200 by 30-day PnL)
//   - GMGN's tracked wallets list
//   - Manual additions via Telegram /addwallet command
```

### 6.3 Wallet Profiling (`profileWallet(address: string): Promise<WalletProfile>`)

```typescript
// Step 1: Fetch last 200 transactions via Helius Enhanced Transactions API
//   GET https://api.helius.xyz/v0/addresses/{address}/transactions?api-key={key}&limit=200

// Step 2: For each swap transaction, calculate:
//   - Entry price (what they paid per token)
//   - Exit price (what they sold for, or current price if still holding)
//   - PnL in USD and %
//   - Hold time in seconds

// Step 3: Aggregate metrics:
//   winRate = (profitable_trades / total_trades) * 100
//   avgPnlPercent = mean(all trade PnL%)
//   avgHoldTimeSec = mean(hold times)
//   avgEntryMcap = mean(market caps at buy)

// Step 4: Classify tier:
//   'elite' = winRate > 65% AND totalPnlUsd30d > $20,000 AND totalTrades30d > 15
//   'smart' = winRate > 55% AND totalPnlUsd30d > $5,000 AND totalTrades30d > 8
//   'degen' = everything else with activity
//   'bot' = avgHoldTimeSec < 30 OR pattern of identical tx amounts
//   'unknown' = insufficient data (<5 trades)

// Step 5: Risk flag detection (run ALL flags independently)
//   isInsider: wallet buys within first 3 blocks of token creation consistently (>40% of their trades)
//   isCoordinated: see 6.4
//   isWashTrader: sells to self-controlled wallet within same block or consecutive blocks
//   isBundler: >60% of buys are Jito bundled transactions
```

### 6.4 Coordinated Wallet Detection
```typescript
// This is CRITICAL for rug detection. Implement ClusterDetector:
//
// Input: list of wallets that bought a specific token in the same 60s window
//
// Detection logic:
//   1. TEMPORAL CLUSTERING: ≥3 wallets bought within ±5 seconds of each other
//   2. AMOUNT SIMILARITY: Transaction amounts within 5% of each other across wallets
//   3. FUNDING SOURCE: All wallets funded from same parent wallet (trace 3 hops back)
//   4. TRANSACTION PATTERN: Identical slippage settings, same compute unit limit
//   5. HISTORY OVERLAP: >60% of tokens these wallets have traded are identical
//
// If ANY 2+ criteria match: mark wallets as isCoordinated = true
// If 3+ criteria match: emit COORDINATED_WALLETS alert (CRITICAL severity)
// If ALL 5 match: auto-flag token as HIGH_RISK_INSIDER, block from buy consideration
//
// Store clusters in PostgreSQL table: wallet_clusters
// key: cluster_id (UUID), wallets: string[], criteria_matched: number, risk_level: 1-5
```

### 6.5 Real-time Smart Wallet Monitoring
```typescript
// Maintain a watchlist in Redis: apex:smartwallets (SET of addresses, tier='elite' OR 'smart')
// For every ParsedTransaction event from bus:
//   - Check if tx.wallet is in smartwallets SET
//   - If yes: emit SMART_WALLET_BUY alert immediately with wallet profile + token data
//   - Log to PostgreSQL table: smart_wallet_signals
//
// Smart wallet alert must include:
//   - Wallet address (with link to Solscan)
//   - Wallet tier + 30d stats
//   - Token being bought + current MC/liquidity
//   - USD amount of their buy
//   - How many elite wallets are now in this token total
//   - Whether this wallet has previously traded this token (flag if yes = suspicious)
```

### 6.6 Anti-Insider Logic
```typescript
// IMPORTANT: We want COMPETITIVE traders, not insiders.
// A wallet is flagged as INSIDER if:
//   - It buys within the first 3 slots of token creation AND
//   - It does this in >40% of its historical trades AND
//   - Its wins are disproportionately concentrated in first-slot buys
//
// Insider wallets must be EXCLUDED from smart wallet watchlist
// Their buys in a token are counted as a RED FLAG, not green signal
// Add "INSIDER_ACTIVITY" to token's warnings array in TradeDecision
//
// COMPETITIVE smart wallet: buys at $10K-$100K MC range (not first slot), wins come from analysis not information
```

---

## 7. MODULE 4 — `packages/onchain-scanner`

### 7.1 Purpose
Deep, continuous on-chain analysis of token fundamentals. This is the primary risk and quality gate. A token must pass ALL filters to proceed to decision engine.

### 7.2 Entry Scan Triggers
```typescript
// Scan is triggered when:
//   1. NEW_TOKEN_DETECTED event with: MC > $10K AND volume5m > $1,000 AND holderCount ≥ 45
//   2. SMART_WALLET_BUY event (always scan regardless of MC)
//   3. Manual /scan {address} command via Telegram
//   4. SOCIAL_NARRATIVE_MATCH event (check for matching ticker)
//
// Rate: Maximum 200 full scans per hour (queue excess scans with priority system)
// Priority: SMART_WALLET_BUY > SOCIAL_NARRATIVE_MATCH > NEW_TOKEN_DETECTED > MANUAL
```

### 7.3 Holder Analysis (`analyzeHolders(mint: string): Promise<HolderAnalysis>`)

```typescript
// Fetch from Birdeye /defi/token_holder with limit=200
// Build HolderAnalysis object:

interface HolderAnalysis {
  totalHolders: number;
  top1Percent: number;          // % held by #1 holder
  top5Percent: number;
  top10Percent: number;
  top25Percent: number;
  
  creatorAddress: string;
  creatorHoldingPercent: number;
  
  // Distribution buckets (% of holders by holding size)
  whales: number;               // Holding > 2% each
  midTier: number;              // 0.5% - 2% each
  retail: number;               // <0.5% each
  
  // Flags
  isTooConcentrated: boolean;   // top10 > 40%
  creatorStillHolding: boolean; // creator > 5%
  suspiciousDistribution: boolean; // (see logic below)
  
  // BubbleMaps data
  clusterCount: number;         // How many clusters on bubblemaps
  largestClusterPercent: number;
}

// Concentration checks:
//   isTooConcentrated = top10Percent > 40%
//   suspiciousDistribution = (whales / totalHolders * 100) > 15 AND retail < 50%
//   CRITICAL FAIL = top1Percent > 20% (potential rug setup)
//
// BubbleMaps API call: GET https://api.bubblemaps.io/token/{chain}/{address}
//   Extract: largest connected cluster %, number of connected clusters
//   FAIL if largestClusterPercent > 35% (coordinated holdings)
```

### 7.4 Liquidity Analysis (`analyzeLiquidity(pairAddress: string): Promise<LiquidityAnalysis>`)

```typescript
interface LiquidityAnalysis {
  totalLiquidityUsd: number;
  lpTokenSupply: number;
  lpBurnedPercent: number;
  lpLockedPercent: number;
  lpLockedUntil?: number;         // Unix timestamp
  topLPProviders: { wallet: string; percent: number }[];
  
  // Rug vectors
  isLiquidityLow: boolean;        // < $20K
  isLiquidityThin: boolean;       // < $50K (caution)
  canRugByRemovingLP: boolean;    // lpBurned + lpLocked < 80%
  lpConcentrated: boolean;        // single LP provider > 50%
  
  // Price impact
  priceImpact1Sol: number;        // % price drop from 1 SOL sell
  priceImpact5Sol: number;
}

// Liquidity lock check:
//   Query Raydium LP program for burn records
//   Query common lockers: Unicrypt, Mudra, Team Finance
//   If burn: lpBurnedPercent from mint events
//   canRugByRemovingLP = true if (lpBurnedPercent + lpLockedPercent) < 80%
```

### 7.5 Volume Authenticity Analysis (`analyzeVolume(mint: string): Promise<VolumeAnalysis>`)

```typescript
interface VolumeAnalysis {
  volume5m: number;
  volume1h: number;
  
  // Authenticity
  uniqueBuyers5m: number;
  uniqueSellers5m: number;
  avgTransactionUsd: number;
  
  // Flags
  isWashTraded: boolean;
  isBotDominated: boolean;
  isVolumeSpikeUnnatural: boolean;
  
  // Pattern details
  botTxPercent: number;          // % of txs from detected bot wallets
  selfTradingDetected: boolean;  // Same wallet buys then sells to itself
  roundNumberPattern: boolean;   // >50% of txs are exactly round USD amounts
}

// Wash trade detection:
//   For each transaction in last 15 minutes:
//     Check if seller of token previously bought within same pool within 5 minutes
//     Check if buy and sell wallets share a funding source
//   selfTradingDetected = true if any wallet is both buyer and seller within 10 blocks
//
// Bot detection:
//   isBotTx = avgHoldTimeSec < 5 (bought and sold within 5 blocks)
//   isBotTx OR pattern of identical amounts to the lamport
//   botTxPercent = (botTx count / total txs) * 100
//   isBotDominated = botTxPercent > 60%
//
// Natural volume pattern:
//   Normal volume has high variance in tx sizes
//   isVolumeSpikeUnnatural = volume5m > volume1h * 0.8 (80% of 1h volume in last 5m)
//     AND uniqueBuyers5m < 10 (few wallets making all the volume)
```

### 7.6 Token Contract Analysis (`analyzeContract(mint: string): Promise<ContractAnalysis>`)

```typescript
// Use RugCheck API: GET https://api.rugcheck.xyz/v1/tokens/{mint}/report
// Extract ALL risk fields from response

interface ContractAnalysis {
  overallRiskScore: number;      // 0-1000 (RugCheck native scale), normalize to 0-100
  
  // Binary flags
  isMintable: boolean;           // Creator can mint more tokens
  isFreezeAuthority: boolean;    // Creator can freeze wallet holdings
  hasBlacklist: boolean;         // Contract can blacklist wallets
  isHoneypot: boolean;           // Cannot be sold
  hasHighTax: boolean;           // Buy/sell tax > 5%
  isProxyContract: boolean;      // Upgradeable proxy
  
  // Additional
  buyTax: number;
  sellTax: number;
  creatorAddress: string;
  creatorFirstTokenAge: number;  // Days since creator's first token deployed
  previousTokensDeployed: number;
  previousTokensRugged: number;
}

// HARD BLOCK conditions (auto-SKIP, no further analysis):
//   isHoneypot = true
//   hasBlacklist = true AND isMintable = true (classic rug setup)
//   isProxyContract = true (can change contract logic)
//   previousTokensRugged > 1 (creator has rugged before)
//   hasHighTax AND sellTax > buyTax (honeypot lite)
```

### 7.7 Composite On-chain Score (`computeOnchainScore(all analyses): number`)

```typescript
// Scoring (0-100, higher = better opportunity):
//
// POSITIVE signals (add points):
//   lpBurnedPercent > 50%: +20 pts
//   holderCount > 100: +15 pts
//   top10Percent < 25%: +15 pts
//   volume5m/liquidityUsd > 0.1 (10% of liquidity traded in 5m): +10 pts
//   creatorHolding = 0%: +10 pts
//   botTxPercent < 20%: +10 pts
//   uniqueBuyers5m > 20: +10 pts
//   priceChange5m > 15%: +5 pts
//   largestClusterPercent < 15%: +5 pts
//
// NEGATIVE signals (subtract points):
//   isTooConcentrated: -25 pts
//   canRugByRemovingLP: -25 pts
//   isWashTraded: -20 pts
//   isBotDominated: -15 pts
//   suspiciousDistribution: -15 pts
//   creatorStillHolding AND creatorHolding > 5%: -10 pts
//   selfTradingDetected: -20 pts
//   roundNumberPattern: -5 pts
//
// Final score clamped to [0, 100]
// MINIMUM PASSING SCORE: 55 (below this = auto-SKIP)
```

---

## 8. MODULE 5 — `packages/social-radar`

### 8.1 Purpose
Monitor X, TikTok, and Reddit in real-time for emerging narratives. Extract viral keywords and immediately search for matching memecoin tickers on-chain.

### 8.2 X (Twitter) Real-time Stream
```typescript
// Use X API v2 Filtered Stream endpoint
// Endpoint: GET https://api.twitter.com/2/tweets/search/stream
//
// Filter rules to add (use POST /2/tweets/search/stream/rules):
//   1. "lang:en -is:retweet has:hashtags" — English OG tweets with hashtags
//   2. "(memecoin OR meme coin OR $SOL OR solana OR crypto) lang:en -is:retweet"
//   3. "(rugpull OR rug pull OR 100x OR 1000x OR gem OR lowcap) lang:en -is:retweet"
//
// For each tweet received:
//   1. Extract: text, hashtags, metrics (likes, retweets, replies)
//   2. Calculate virality score = (retweets * 3 + likes + replies * 2) / follower_count * 1000
//   3. Extract ticker mentions: regex /\$([A-Z]{2,10})\b/g on tweet text
//   4. Extract keywords: run extractKeywords() on tweet text
//   5. Emit TWEET_RECEIVED event to social bus
//
// Rate limit: X API v2 filtered stream allows 25 rules on Basic plan
// Store raw tweets in Redis stream: apex:tweets (XADD, cap at 50,000 entries)
```

### 8.3 TikTok Trend Monitoring
```typescript
// TikTok Research API (requires approved access)
// Base URL: https://open.tiktokapis.com/v2/
//
// Poll every 60 seconds:
//   POST /research/video/query/
//   Body: { query: { and: [{ field: "hashtag_name", operation: "IN", field_values: 
//           ["memecoin", "solana", "crypto", "meme", "100x", "altcoin"] }] },
//           max_count: 50, start_date, end_date }
//
// For each trending video:
//   - Extract hashtags, video description
//   - Check if views > 50,000 in last 24h (viral threshold)
//   - Extract ticker mentions from hashtags and description
//   - Emit TIKTOK_TREND event to social bus
//
// If TikTok API unavailable: fall back to scraping TikTok trending page via Puppeteer
//   (implement as separate optional module, flag clearly as fragile)
```

### 8.4 Reddit Monitoring
```typescript
// Monitor subreddits: r/CryptoMoonShots, r/SatoshiStreetBets, r/solana, r/memecoins
// Use PRAW (Python Reddit API Wrapper) or Pushshift API alternative
// For Node.js: use 'snoowrap' library
//
// Stream new posts from all target subreddits
// For each post:
//   - Score >= 10 (some traction)
//   - Extract ticker mentions from title + body
//   - Extract keywords from title
//   - Emit REDDIT_POST event to social bus
```

### 8.5 Keyword Extraction (`extractKeywords(text: string): string[]`)

```typescript
// Keyword extraction pipeline:
// 1. Remove common stop words (the, a, is, in, on, at, etc.)
// 2. Remove crypto-generic words (crypto, token, coin, blockchain, web3, bullish, moon)
// 3. Extract remaining meaningful nouns and proper nouns
// 4. Normalize to uppercase (PEPE, DOGE, TRUMP, etc.)
// 5. Include: 2+ character words that are capitalized or preceded by $
//
// Priority words (always extract):
//   - Words that are ALLCAPS in original text
//   - Words preceded by $ (cashtag)
//   - Hashtag content (#PEPE → "PEPE")
//   - Words in quotes
//
// Returns: deduped array of keywords, max 20 per text
```

### 8.6 Ticker Matching (`matchTickerToKeywords(keywords: string[]): Promise<TokenMatch[]>`)

```typescript
interface TokenMatch {
  keyword: string;
  ticker: string;
  tokenAddress: string;
  matchType: 'exact' | 'partial' | 'fuzzy';
  matchScore: number;           // 0-100
  tokenSnapshot: TokenSnapshot;
}

// Matching logic (run in parallel):
//   1. EXACT: DexScreener search for exact ticker match
//      GET https://api.dexscreener.com/latest/dex/search?q={keyword}
//      Filter results: chain=solana, created < 72h ago (fresh coins only)
//
//   2. BIRDEYE SEARCH: GET https://public-api.birdeye.so/defi/token_list?keywords={keyword}
//
//   3. PARTIAL MATCH: If keyword is "TRUMP2028", also search "TRUMP" and "2028"
//
// For each match found:
//   - Verify token exists and is tradeable (has liquidity > $5K)
//   - Fetch full TokenSnapshot
//   - Emit SOCIAL_NARRATIVE_MATCH event (HIGH priority — triggers full scan immediately)
//
// Run this check every time trend score for a keyword exceeds threshold
```

### 8.7 Trend Aggregation & Scoring

```typescript
// Maintain trending keywords in Redis sorted set: apex:trending_keywords
// ZADD with score = trend_score, member = keyword
//
// Trend score calculation per keyword (rolling 15-minute window):
//   score = (tweet_count * 1.5) + (tiktok_videos * 3) + (reddit_posts * 2)
//           + (avg_engagement_multiplier)
//
// avg_engagement_multiplier:
//   sum(each_post_virality_score) / post_count
//
// On every score update:
//   Check if score crossed threshold (configurable, default: 50)
//   If crossed: run matchTickerToKeywords() immediately
//   Emit TREND_THRESHOLD_CROSSED event
//
// Display via /trends Telegram command: top 10 keywords + scores + any coin matches
```

---

## 9. MODULE 6 — `packages/decision-engine`

### 9.1 Purpose
The brain of APEX. Aggregates all signals from onchain-scanner, wallet-intel, and social-radar. Uses Claude API to reason over combined context. Outputs a definitive TradeDecision.

### 9.2 Decision Trigger
```typescript
// A full decision cycle is triggered when:
//   1. onchainScore >= 55 (passed onchain gate)
//   2. AND at least ONE of:
//      a. ≥1 'smart' or 'elite' wallet bought in last 30 minutes
//      b. Social narrative match exists (SOCIAL_NARRATIVE_MATCH event fired)
//      c. Manual /decide {address} via Telegram
//
// Decision cycle must complete in < 3 seconds end-to-end
```

### 9.3 Context Assembly (`assembleContext(mint: string): DecisionContext`)

```typescript
interface DecisionContext {
  token: TokenSnapshot;
  holderAnalysis: HolderAnalysis;
  liquidityAnalysis: LiquidityAnalysis;
  volumeAnalysis: VolumeAnalysis;
  contractAnalysis: ContractAnalysis;
  onchainScore: number;
  
  // Wallet intelligence
  smartWalletBuyers: WalletProfile[];   // Tier 'elite' or 'smart' who bought this
  totalSmartMoney: number;              // USD value smart wallets put in
  coordinatedWalletCount: number;       // Number of flagged coordinated wallets
  insiderCount: number;                 // Number of flagged insider wallets
  
  // Social context
  matchedKeywords: string[];
  currentTrendScore: number;
  socialSources: string[];              // ['twitter', 'tiktok'] if matched
  
  // Historical context
  previousDecisionOnToken?: TradeDecision;  // If we've seen this before
  creatorHistory: {
    totalTokens: number;
    ruggedCount: number;
    successCount: number;
  };
  
  // Market context
  solPrice: number;
  marketSentiment: 'fear' | 'greed' | 'neutral';  // From recent BTC/SOL price action
}
```

### 9.4 Claude API Call (`callDecisionClaude(context: DecisionContext): Promise<string>`)

```typescript
// Model: claude-sonnet-4-6 (claude-opus-4-6 if > $20 balance config option)
// Max tokens: 800
// Temperature: 0 (deterministic for trading decisions)
//
// System prompt (verbatim — do not paraphrase):
// ---
// You are APEX, an elite memecoin trading intelligence system. Your decisions directly trigger 
// real financial transactions. You must be ruthlessly precise and objective.
// 
// You analyze memecoin tokens on Solana and output ONE of three decisions:
// BUY, SKIP, or WATCH — with a confidence score 0-100.
//
// HARD RULES (non-negotiable):
// - SKIP immediately if: isHoneypot, isWashTraded with >50% bot volume, coordinatedWalletCount > 5 
//   with 3+ criteria matched, previousTokensRugged > 0 for creator, canRugByRemovingLP AND 
//   lpBurnedPercent < 30%
// - BUY only if: onchainScore >= 55, holderCount >= 45, liquidityUsd >= $25,000, 
//   no HARD FAIL conditions, at least one clear positive catalyst
// - WATCH if: promising but one key metric borderline (e.g., holders 35-44, liquidity $15-25K)
//
// Your response must be ONLY valid JSON. No preamble. No explanation outside the JSON.
// ---
//
// User message:
// "Analyze this token and give your trading decision.\n\n" + JSON.stringify(context, null, 2)
//
// Expected response format:
// {
//   "action": "BUY" | "SKIP" | "WATCH",
//   "confidence": 0-100,
//   "reasons": ["string", ...],   // max 5 reasons (positive signals)
//   "warnings": ["string", ...],  // max 5 warnings (red flags)
//   "onchainScore": 0-100,
//   "socialScore": 0-100,
//   "walletScore": 0-100,
//   "riskScore": 0-100,
//   "entryUsd": number | null,    // If BUY: recommended USD amount
//   "targetPercent": [100, 300, 500] | null,
//   "stopLossPercent": -25 | null,
//   "analysis": "2-3 sentence summary"
// }
//
// Parse JSON response, validate all fields, construct TradeDecision object
// If Claude returns invalid JSON: retry once, then emit DECISION_FAILED alert
```

### 9.5 Position Sizing

```typescript
// Calculate entryUsd based on confidence and risk:
//
// base_position_usd = configured MAX_POSITION_USD (default $100 equivalent in SOL)
//
// Multipliers:
//   confidence 90-100: 1.0x
//   confidence 75-89:  0.75x
//   confidence 60-74:  0.5x
//   confidence < 60:   0 (auto-WATCH, not BUY)
//
// Risk discounts (multiplicative):
//   riskScore 0-20: 1.0x (low risk, no discount)
//   riskScore 21-40: 0.85x
//   riskScore 41-60: 0.65x
//   riskScore > 60: 0 (auto-SKIP regardless of confidence)
//
// Smart wallet boost:
//   ≥2 elite wallets in: +20% to position (capped at MAX_POSITION_USD)
//   ≥1 smart wallet in: +10%
//
// Social narrative boost:
//   Match found on 2+ platforms: +15%
//   Match found on 1 platform: +8%
//
// Final entryUsd = base * confidence_multiplier * risk_discount * wallet_boost * social_boost
// Minimum enforced: $25 (no dust trades)
// Maximum enforced: MAX_POSITION_USD from config
```

### 9.6 Decision Output & Persistence

```typescript
// After decision:
//   1. Store TradeDecision in PostgreSQL table: trade_decisions
//   2. If action = 'BUY': emit BUY_DECISION event to executor package
//   3. If action = 'WATCH': add to Redis SET apex:watchlist with TTL 4 hours
//      Re-evaluate every 5 minutes while in watchlist
//   4. If action = 'SKIP': store with reason, never re-evaluate same token within 30 min
//   5. Always emit via Telegram alert with full decision summary
//
// Duplicate prevention:
//   Check Redis key apex:decided:{mint} (TTL 30 min) before running decision cycle
//   If key exists: skip (already decided recently)
```

---

## 10. MODULE 7 — `packages/executor`

### 10.1 Purpose
Execute buy and sell trades with maximum speed and minimum slippage. Use Jito bundles for MEV protection. Manage active positions with real-time P&L tracking and automated exit logic.

### 10.2 Architecture

```typescript
// Execution flow:
//   1. Receive BUY_DECISION event with TradeDecision
//   2. Pre-flight checks (10ms max):
//      - Confirm balance >= entryUsd + gas buffer (0.01 SOL)
//      - Confirm token still trades (last tx < 30s ago)
//      - Confirm price hasn't moved >15% since decision (price staleness check)
//   3. Build swap transaction via Jupiter
//   4. Bundle via Jito for MEV protection
//   5. Submit and await confirmation
//   6. On confirmation: create active Position, start monitoring
//   7. Emit TRADE_EXECUTED event

interface Position {
  id: string;                   // UUID
  tokenMint: string;
  entryPrice: number;
  entryMcap: number;
  entryUsd: number;
  tokenAmountBought: number;
  solAmountSpent: number;
  
  // Exit targets
  targets: { percent: number; sold: boolean; amountSold: number }[];
  stopLossPercent: number;
  
  // Real-time
  currentPrice: number;
  currentPnlPercent: number;
  currentPnlUsd: number;
  
  // Status
  status: 'open' | 'partial' | 'closed';
  openedAt: number;
  closedAt?: number;
  
  // Decisions
  decision: TradeDecision;
}
```

### 10.3 Jupiter Swap Integration

```typescript
// Jupiter V6 API:
// Step 1 - Get Quote:
//   GET https://quote-api.jup.ag/v6/quote
//   Params: inputMint=So11111111111111111111111111111111111111112 (SOL)
//           outputMint={tokenMint}
//           amount={lamports}
//           slippageBps=300 (3% slippage — adjust per liquidity)
//           onlyDirectRoutes=false
//           asLegacyTransaction=false
//
// Step 2 - Get Swap Transaction:
//   POST https://quote-api.jup.ag/v6/swap
//   Body: { quoteResponse: {quote}, userPublicKey: {wallet}, wrapAndUnwrapSol: true,
//           computeUnitPriceMicroLamports: 'auto', prioritizationFeeLamports: 'auto' }
//
// Step 3 - Deserialize, sign, then send via Jito (see 10.4)
//
// Slippage management:
//   liquidityUsd > $200K: 100 bps (1%)
//   liquidityUsd $50K-200K: 200 bps (2%)
//   liquidityUsd $20K-50K: 300 bps (3%)
//   liquidityUsd < $20K: 500 bps (5%) — high risk, reduce position size too
```

### 10.4 Jito Bundle Execution

```typescript
// Jito provides MEV-protected execution — prevents front-running
// 
// Jito RPC endpoint: https://mainnet.block-engine.jito.wtf/api/v1/bundles
//
// Bundle structure:
//   Transaction 0: Compute budget instruction (set priority fee)
//   Transaction 1: The actual Jupiter swap transaction
//   Transaction 2 (optional): Tip transaction to Jito tip account (0.0001-0.001 SOL)
//
// Jito tip accounts (randomly select one per bundle):
//   96gYZGLnJYVFmbjzopPSU6QiEV5fGqZNyN9nmNhvrZU5
//   HFqU5x63VTqvQss8hp11i4wVV8bD44PvwucfZ2bU7gRe
//   Cw8CFyM9FkoMi7K7Crf6HNQqf4uEMzpKw6QNghXLvLkY
//   ADaUMid9yfUytqMBgopwjb2DTLSokTSzL1TE1uU5Lrr7
//   DfXygSm4jCyNCybVYYK6DwvWqjY4X7Uneqv5PEtBm4qg
//   ADuUkR4vqLUMWXxW9gh6D6L8pMSawimctcNZ5pGwDcEt
//   DttWaMuVvTiduZRnguLF7jNxTgiMBZ1hyAumKUiL2KRL
//   3AVi9Tg9Uo68tJfuvoKvqKNWKkC5wPdSSdeBnizKZ6Vc
//
// Submit bundle, poll for confirmation every 400ms
// Timeout: 30 seconds (if not confirmed, retry once with higher tip)
// On second failure: emit TRADE_FAILED with error, alert via Telegram
```

### 10.5 Position Monitoring & Auto-Exit

```typescript
// For every open Position:
// Subscribe to price feed for that token via Birdeye WS or Helius
// On every price update, check exit conditions in this ORDER:

// PRIORITY 1 — Emergency exits (check FIRST, always):
//   Liquidity dropped >40% in last 5 minutes: SELL 100% IMMEDIATELY
//   Smart wallet that bought with us sold >70% of their position: SELL 100% IMMEDIATELY
//   Coordinated wallet cluster started selling: SELL 100% IMMEDIATELY
//   isHoneypot newly detected: attempt sell (may fail), alert immediately

// PRIORITY 2 — Stop loss:
//   currentPnlPercent < stopLossPercent: SELL 100%

// PRIORITY 3 — Take profit (tiered sells):
//   First target (+100%):  Sell 40% of position (recoup initial)
//   Second target (+300%): Sell 35% of remaining
//   Third target (+500%):  Sell 50% of remaining
//   Remainder: trail via manual command or configurable trailing stop

// PRIORITY 4 — Time-based:
//   Position open > 4 hours AND pnl < +50%: Sell 50% (reduce exposure)
//   Position open > 8 hours AND pnl < 0%: Sell 100% (dead coin, exit)

// On any sell:
//   Execute via Jupiter (same flow as buy, reversed pair)
//   Update Position record
//   Emit EXIT_SIGNAL → TRADE_EXECUTED events
//   Telegram alert with final PnL

// Maintain positions in PostgreSQL table: positions
// Cache active positions in Redis hash: apex:positions:{id}
```

### 10.6 Balance Management

```typescript
// Always maintain safety buffers:
//   minimum_sol_for_gas: 0.05 SOL (never trade below this)
//   max_concurrent_positions: configurable (default: 3)
//   max_portfolio_risk_percent: 60% (never have >60% of SOL in open positions)
//
// Before any buy:
//   availableBalance = walletSOL - (sum of open positions in SOL) - gas_buffer
//   If availableBalance < 0.05 SOL: reject trade with INSUFFICIENT_BALANCE alert
//   If concurrent_positions >= max: reject with MAX_POSITIONS alert
```

---

## 11. MODULE 8 — `packages/mcp-server`

### 11.1 Purpose
Expose all APEX capabilities as MCP tools so Claude can call them directly during reasoning. This enables Claude to request specific data on-demand rather than receiving a pre-assembled context dump.

### 11.2 MCP Tools to Expose

```typescript
// Tool 1: get_token_snapshot
//   Description: "Get current price, volume, liquidity, holder count for a token"
//   Input: { address: string, chain: 'solana' | 'base' }
//   Output: TokenSnapshot (from relay cache)

// Tool 2: get_holder_analysis  
//   Description: "Analyze holder distribution, concentration, and bubble map for a token"
//   Input: { address: string }
//   Output: HolderAnalysis

// Tool 3: get_recent_transactions
//   Description: "Get last 50 transactions for a token with wallet profiles"
//   Input: { address: string, limit?: number }
//   Output: ParsedTransaction[]

// Tool 4: check_wallet_tier
//   Description: "Get performance profile and risk classification of a wallet"
//   Input: { walletAddress: string }
//   Output: WalletProfile

// Tool 5: get_smart_wallet_activity
//   Description: "Get all smart wallet buys for a token in the last N minutes"
//   Input: { tokenAddress: string, windowMinutes?: number }
//   Output: { wallet: WalletProfile; transaction: ParsedTransaction }[]

// Tool 6: get_rug_check
//   Description: "Get full rug risk analysis from RugCheck and contract inspection"
//   Input: { address: string }
//   Output: ContractAnalysis

// Tool 7: get_trending_keywords
//   Description: "Get current trending keywords from social media and any matched coins"
//   Input: { limit?: number }
//   Output: { keyword: string; score: number; coinMatches: TokenMatch[] }[]

// Tool 8: get_open_positions
//   Description: "Get all currently open trading positions with real-time PnL"
//   Input: {}
//   Output: Position[]

// Tool 9: execute_emergency_exit
//   Description: "Immediately sell entire position for a token"
//   Input: { tokenAddress: string; reason: string }
//   Output: { success: boolean; txSignature?: string; error?: string }
//   REQUIRES: admin confirmation token in metadata

// Tool 10: add_wallet_to_watchlist
//   Description: "Add a wallet address to the smart money tracking list"
//   Input: { walletAddress: string; label?: string }
//   Output: { success: boolean; profile: WalletProfile }
```

### 11.3 MCP Server Implementation

```typescript
// Use @anthropic-ai/mcp-sdk or @modelcontextprotocol/sdk
// Transport: stdio (for local) AND HTTP with SSE (for Telegram bot remote calls)
// Bind to: 0.0.0.0:8765 for HTTP transport
// Auth: Bearer token (env: MCP_SECRET_TOKEN)
//
// All tool handlers must:
//   1. Validate input schema (use zod)
//   2. Check Redis cache first (skip if TTL-fresh data available)
//   3. Call relevant data-relay / wallet-intel / onchain-scanner functions
//   4. Return structured response (always JSON-serializable)
//   5. Log call duration — alert if any tool exceeds 2000ms
```

---

## 12. MODULE 9 — `packages/telegram-bot`

### 12.1 Purpose
The human interface to APEX. Delivers all alerts, accepts commands, shows dashboards, and requires confirmation for high-impact actions.

### 12.2 Library
```typescript
// Use grammy (TypeScript-native Telegram bot framework)
// Not telegraf (less TypeScript support)
// grammy supports: inline keyboards, conversations, sessions, file handling
```

### 12.3 Alert Formatting

Every alert sent to Telegram must follow this STRICT format:

```
🟢 ENTRY SIGNAL — $TICKER
━━━━━━━━━━━━━━━━━━━━━━━
📊 FUNDAMENTALS
  MC: $47,230    VOL 5m: $12,450
  LIQ: $89,000  HOLDERS: 127
  TOP10: 22%    CREATOR: 0%

🧠 INTELLIGENCE SIGNALS
  ✅ 2 elite wallets in ($4,200 combined)
  ✅ LP 85% burned
  ✅ TikTok trend match: "HAWK" (score: 847)
  ⚠️ 15% bot volume (below threshold)

🎯 DECISION: BUY @ $102 USD
  🎯 TP1: +100% | TP2: +300% | TP3: +500%
  🛑 SL: -25%
  🤖 Confidence: 81/100

🔗 [Birdeye](url) [DexScreener](url) [BubbleMaps](url) [RugCheck](url)

[✅ CONFIRM BUY] [👁 WATCH] [❌ SKIP]
```

### 12.4 Commands (implement ALL)

```
/start         — Initialize bot, show status
/status        — Show all active positions with real-time PnL
/positions     — Detailed position breakdown
/trending      — Show top 10 trending social keywords + coin matches
/scan {addr}   — Manually trigger full scan on any token address
/decide {addr} — Manually trigger decision cycle on any token
/wallets       — List tracked smart wallets with stats
/addwallet {addr} [label] — Add wallet to smart money tracking
/removewallet {addr}      — Remove wallet from tracking
/history       — Last 20 trade decisions (wins/losses)
/stats         — Overall bot performance stats (win rate, total PnL)
/config        — Show current configuration
/set {key} {value} — Update config value
/pause         — Pause automated execution (alerts still active)
/resume        — Resume automated execution
/sell {addr}   — Manually trigger sell for a position
/help          — Full command reference
```

### 12.5 Confirmation Flow for Auto-execution

```typescript
// When decision.action = 'BUY':
//   1. Send alert with inline keyboard: [✅ CONFIRM BUY] [👁 WATCH] [❌ SKIP]
//   2. Start 90-second countdown
//   3a. User clicks CONFIRM: execute immediately
//   3b. User clicks WATCH or SKIP: override decision
//   3c. Timeout (90s no response): 
//       If AUTO_EXECUTE_ENABLED=true: execute without confirmation
//       If AUTO_EXECUTE_ENABLED=false: treat as SKIP
//
// AUTO_EXECUTE_ENABLED is configurable via /set auto_execute true|false
// Default: FALSE (safe default — require human confirmation)
// After 50+ profitable trades with >60% win rate: suggest enabling auto-execute
//
// Emergency sell (PRIORITY 1 conditions):
//   Execute IMMEDIATELY without confirmation
//   Telegram alert AFTER execution, not before
//   This is intentional: rug detection must not wait for human
```

### 12.6 Session Persistence

```typescript
// Store bot session in Redis:
//   key: apex:tg:session:{userId}
//   Content: current conversation state, pending confirmations, preferences
//
// Admin authorization:
//   Only TELEGRAM_ADMIN_CHAT_ID can execute trades
//   All other users: read-only (can view status, alerts, but cannot execute or configure)
```

---

## 13. DATABASE SCHEMA (PostgreSQL)

```sql
-- All tables. Use Prisma ORM. Generate migrations.

CREATE TABLE token_snapshots (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  address       TEXT NOT NULL,
  chain         TEXT NOT NULL,
  symbol        TEXT,
  price_usd     NUMERIC,
  market_cap    NUMERIC,
  liquidity_usd NUMERIC,
  volume_5m     NUMERIC,
  volume_1h     NUMERIC,
  holder_count  INTEGER,
  top10_pct     NUMERIC,
  rug_score     INTEGER,
  raw_data      JSONB,
  snapshot_at   TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX ON token_snapshots (address, snapshot_at DESC);

CREATE TABLE wallet_profiles (
  address          TEXT PRIMARY KEY,
  label            TEXT,
  tier             TEXT NOT NULL,
  win_rate         NUMERIC,
  avg_pnl_pct      NUMERIC,
  total_pnl_30d    NUMERIC,
  total_trades_30d INTEGER,
  is_insider       BOOLEAN DEFAULT FALSE,
  is_coordinated   BOOLEAN DEFAULT FALSE,
  is_wash_trader   BOOLEAN DEFAULT FALSE,
  raw_stats        JSONB,
  last_updated     TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE wallet_clusters (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  token_address    TEXT NOT NULL,
  wallets          TEXT[] NOT NULL,
  criteria_matched INTEGER NOT NULL,
  risk_level       INTEGER NOT NULL,
  detected_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE trade_decisions (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  token_address    TEXT NOT NULL,
  token_symbol     TEXT,
  action           TEXT NOT NULL,   -- BUY | SKIP | WATCH
  confidence       INTEGER,
  onchain_score    INTEGER,
  social_score     INTEGER,
  wallet_score     INTEGER,
  risk_score       INTEGER,
  reasons          TEXT[],
  warnings         TEXT[],
  entry_usd        NUMERIC,
  target_pcts      NUMERIC[],
  stop_loss_pct    NUMERIC,
  claude_analysis  TEXT,
  full_context     JSONB,
  decided_at       TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX ON trade_decisions (token_address, decided_at DESC);

CREATE TABLE positions (
  id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  decision_id           UUID REFERENCES trade_decisions(id),
  token_mint            TEXT NOT NULL,
  token_symbol          TEXT,
  entry_price_usd       NUMERIC NOT NULL,
  entry_mcap_usd        NUMERIC,
  entry_amount_usd      NUMERIC NOT NULL,
  token_amount          NUMERIC NOT NULL,
  sol_spent             NUMERIC NOT NULL,
  buy_tx_signature      TEXT,
  targets_config        JSONB,   -- [{percent: 100, sold: false}, ...]
  stop_loss_pct         NUMERIC,
  status                TEXT DEFAULT 'open',
  close_reason          TEXT,
  realized_pnl_usd      NUMERIC,
  realized_pnl_pct      NUMERIC,
  sell_tx_signatures    TEXT[],
  opened_at             TIMESTAMPTZ DEFAULT NOW(),
  closed_at             TIMESTAMPTZ
);

CREATE TABLE social_signals (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  source        TEXT NOT NULL,   -- twitter | tiktok | reddit
  keyword       TEXT NOT NULL,
  coin_matched  TEXT,            -- token address if matched
  trend_score   NUMERIC,
  raw_content   JSONB,
  detected_at   TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE alerts_log (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  type        TEXT NOT NULL,
  severity    TEXT NOT NULL,
  title       TEXT,
  body        TEXT,
  metadata    JSONB,
  sent_at     TIMESTAMPTZ DEFAULT NOW()
);
```

---

## 14. CONFIGURATION (`config/default.ts`)

```typescript
export const CONFIG = {
  // Market filters
  MIN_MARKETCAP_USD: 10_000,
  MIN_HOLDERS: 45,
  MIN_LIQUIDITY_USD: 20_000,
  MIN_VOLUME_5M_USD: 500,

  // Scoring thresholds
  MIN_ONCHAIN_SCORE_FOR_DECISION: 55,
  MIN_CONFIDENCE_FOR_BUY: 60,
  MAX_RISK_SCORE_FOR_BUY: 60,

  // Position sizing (all in USD)
  MAX_POSITION_USD: 100,         // Operator configures this
  MIN_POSITION_USD: 25,
  MAX_CONCURRENT_POSITIONS: 3,
  MAX_PORTFOLIO_RISK_PERCENT: 60,
  GAS_RESERVE_SOL: 0.05,

  // Exit parameters
  TAKE_PROFIT_TARGETS: [100, 300, 500],     // Percent gains
  TAKE_PROFIT_SELL_PERCENT: [40, 35, 50],   // % of position to sell at each target
  DEFAULT_STOP_LOSS_PERCENT: -25,
  POSITION_MAX_AGE_HOURS: 8,

  // Social radar
  TREND_SCORE_THRESHOLD: 50,
  SOCIAL_MONITOR_SUBREDDITS: ['CryptoMoonShots', 'SatoshiStreetBets', 'solana', 'memecoins'],

  // Execution
  AUTO_EXECUTE_ENABLED: false,    // Human confirmation required by default
  CONFIRMATION_TIMEOUT_SEC: 90,
  MAX_SLIPPAGE_BPS: 500,

  // System
  DECISION_COOLDOWN_MIN: 30,      // Don't re-decide same token within N minutes
  MAX_SCANS_PER_HOUR: 200,
  WATCHLIST_TTL_HOURS: 4,
};
```

All CONFIG values must be overridable via environment variables OR Telegram /set command. Changes via /set persist to PostgreSQL table: config_overrides (key, value, updated_at). Load order: defaults → env vars → DB overrides.

---

## 15. ERROR HANDLING & FAILSAFES

### 15.1 Critical Failsafes
```typescript
// These CANNOT be disabled by any config or command:
//   1. Gas reserve: NEVER execute trade that would bring SOL below GAS_RESERVE_SOL
//   2. Honeypot: NEVER buy a token with isHoneypot = true
//   3. Creator rug history: NEVER buy if previousTokensRugged > 1
//   4. Transaction validation: NEVER sign transaction without re-validating price delta < 15%
//      between decision time and execution time
//   5. Slippage cap: NEVER execute swap with realizedSlippage > 8% (cancel and alert)
```

### 15.2 RPC Failover
```typescript
// Primary: Helius RPC
// Secondary: QuickNode
// Tertiary: Public Solana RPC (throttled, last resort only)
// Failover trigger: 3 consecutive timeouts OR 429 rate limit
// Auto-restore primary after 60 seconds
```

### 15.3 API Failure Handling
```typescript
// Every external API call wrapped in retry wrapper:
//   maxRetries: 3
//   initialDelay: 500ms
//   backoff: 2x exponential
//   on final failure: emit EXTERNAL_API_FAILURE alert, continue without that data source
//   if CRITICAL data source fails (Helius, Birdeye):
//     pause automated execution, alert admin, attempt reconnect every 30s
```

### 15.4 Transaction Safety
```typescript
// Before sending any swap transaction:
//   - Re-fetch current token price
//   - Verify price deviation from decision price is < 15%
//   - If > 15%: CANCEL transaction, emit PRICE_STALE alert, wait 30s, re-evaluate
//   - Verify wallet balance still sufficient
//   - Verify token is still tradeable (not honeypotted between decision and execution)
```

---

## 16. INFRASTRUCTURE (`infra/docker-compose.yml`)

```yaml
version: '3.8'
services:
  redis:
    image: redis:7-alpine
    restart: always
    ports: ["6379:6379"]
    volumes: ["redis_data:/data"]
    command: redis-server --appendonly yes --maxmemory 512mb --maxmemory-policy allkeys-lru

  postgres:
    image: postgres:16-alpine
    restart: always
    ports: ["5432:5432"]
    environment:
      POSTGRES_DB: apex
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes: ["postgres_data:/var/lib/postgresql/data"]

  apex:
    build: .
    restart: always
    depends_on: [redis, postgres]
    env_file: .env
    volumes: ["./logs:/app/logs"]

volumes:
  redis_data:
  postgres_data:
```

---

## 17. BUILD ORDER FOR CLAUDE CODE

Execute in STRICT sequence. Do not proceed until each step passes validation:

```
PHASE 1 — Infrastructure (Day 1)
  Step 1.1: Initialize pnpm monorepo with Turborepo config
  Step 1.2: Build packages/core (all types, event bus, logger)
  Step 1.3: Stand up Redis + PostgreSQL via docker-compose
  Step 1.4: Run Prisma migrate to create all tables
  Step 1.5: Validate: TypeScript compiles, DB tables exist, Redis connects

PHASE 2 — Data Relay (Day 1-2)
  Step 2.1: Build packages/data-relay
  Step 2.2: Integrate DexScreener REST polling first
  Step 2.3: Integrate Birdeye REST + WebSocket
  Step 2.4: Integrate Helius WebSocket
  Step 2.5: Validate: New token events flowing, TokenSnapshot stored in Redis

PHASE 3 — Intelligence (Day 2-3)
  Step 3.1: Build packages/onchain-scanner
  Step 3.2: Build packages/wallet-intel
  Step 3.3: Build packages/social-radar (Twitter stream first, then TikTok)
  Step 3.4: Validate: Scan completes in <3s, wallet profiles populated

PHASE 4 — Decision Engine (Day 3-4)
  Step 4.1: Build packages/decision-engine
  Step 4.2: Test Claude API integration with sample context
  Step 4.3: Validate: Decision cycle completes in <3s end-to-end

PHASE 5 — Executor (Day 4-5)  ← CRITICAL: Test on devnet FIRST
  Step 5.1: Build packages/executor with devnet endpoint
  Step 5.2: Test Jupiter quote fetch and transaction build
  Step 5.3: Test Jito bundle submission on devnet
  Step 5.4: Test position monitoring and auto-exit
  Step 5.5: Manual review of all transaction signing logic
  Step 5.6: Switch to mainnet ONLY after devnet validation
  Step 5.7: Validate: Execute test trade <$5 USD on mainnet, confirm exit works

PHASE 6 — Interface (Day 5-6)
  Step 6.1: Build packages/mcp-server
  Step 6.2: Build packages/telegram-bot
  Step 6.3: Validate: All /commands work, alerts formatted correctly, confirmations work

PHASE 7 — Integration & Hardening (Day 6-7)
  Step 7.1: Full end-to-end test with AUTO_EXECUTE_ENABLED=false
  Step 7.2: Inject fault conditions: RPC failure, API 429, bad token, honeypot
  Step 7.3: Verify all failsafes trigger correctly
  Step 7.4: Performance test: confirm latencies meet targets (section 1.3)
  Step 7.5: Deploy to VPS (Ubuntu 22.04, min 4GB RAM, 2 vCPU)
  Step 7.6: Set up PM2 process management + log rotation
```

---

## 18. VPS DEPLOYMENT

```bash
# Minimum server spec:
# OS: Ubuntu 22.04 LTS
# RAM: 4GB (8GB recommended)
# CPU: 2 vCPU
# Storage: 40GB SSD
# Location: US East or EU (low latency to Solana validators and API servers)

# Install:
curl -fsSL https://get.pnpm.io/install.sh | sh
curl -fsSL https://deb.nodesource.com/setup_20.x | bash && apt-get install -y nodejs
npm install -g pm2

# PM2 ecosystem config: apps/ecosystem.config.js
# Process: apex-relay, apex-scanner, apex-social, apex-decision, apex-executor, apex-telegram, apex-mcp
# All restart on failure, log to /app/logs/{name}.log
```

---

## 19. SUCCESS VALIDATION CHECKLIST

Before considering any phase complete, ALL of these must pass:

```
PHASE 2 (Data Relay):
  [ ] TokenSnapshot received for a new token within 5s of DexScreener listing
  [ ] WebSocket auto-reconnects after forced disconnect within 3s
  [ ] Rate limiter correctly throttles and queues excess requests

PHASE 3 (Intelligence):
  [ ] HolderAnalysis correctly identifies top10% concentration within 2s
  [ ] Coordinated wallet cluster correctly detected on test case with 3 matching criteria
  [ ] Social ticker match correctly found when keyword="HAWK" and $HAWK token exists on chain

PHASE 4 (Decision Engine):
  [ ] SKIP decision returned for honeypot token (inject test)
  [ ] SKIP decision returned for token with top10 > 50% (inject test)
  [ ] BUY decision with confidence > 70 returned for clean token with smart wallet signal
  [ ] Claude response parsing handles malformed JSON gracefully (retry + alert)

PHASE 5 (Executor):
  [ ] Swap transaction built and signed correctly (verify on devnet)
  [ ] Jito bundle submitted and confirmed within 30s
  [ ] Position monitoring triggers stop-loss sell within 5s of price crossing threshold
  [ ] Emergency sell executes within 2s of LIQUIDITY_DRAIN event
  [ ] Gas reserve enforced (test by setting wallet near threshold)

PHASE 6 (Telegram):
  [ ] All commands respond within 2s
  [ ] BUY alert formatted exactly per section 12.3 spec
  [ ] Inline keyboard confirmation flow works correctly
  [ ] 90s timeout correctly triggers auto-execute or skip based on config
  [ ] Admin authorization prevents non-admin execution
```

---

*End of PRD. Version 1.0.0. All requirements are mandatory. Build without shortcuts.*
