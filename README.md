# MultiAgentFinanceBot

A mega multi-agent finance bot built with Go and the Google Agent Development Kit (ADK). Combines four powerful AI agent workflows for comprehensive stock market analysis, paper trading, and real-time monitoring. Includes a REST API for web app integration.

## Architecture

Four agent workflows combined into one system:

### 1. Hedge Fund Committee (Consensus Graph)
Simulates an investment committee with four specialized agents running **in parallel** (Go goroutines):
- **Technical Analyst** - RSI, MACD, Bollinger Bands, moving averages
- **Fundamental Analyst** - P/E, EPS, margins, debt ratios
- **Sentiment Analyst** - News and social media sentiment
- **Risk Manager** - Volatility, liquidity, macro risk assessment
- **Portfolio Manager** - Weighs all reports and makes final BUY/SELL/HOLD decision

### 2. Devil's Advocate (Adversarial Graph)
Forces critical thinking through a structured Bull vs Bear debate:
- **Bull Agent** - Finds every reason the stock will go UP
- **Bear Agent** - Destroys the bull case with counter-arguments
- **Fact-Checker** - Verifies claims from both sides
- **Referee** - Produces a balanced Due Diligence report

Runs in a **cyclic graph**: Bull opens → Bear counters → Bull responds → (3 rounds) → Referee decides.

### 3. Supply Chain Shock Bot (Reactive Graph)
Real-time news monitoring with instant supply chain impact analysis:
- **News Scraper** - Streams real-time news via WebSocket (Finnhub)
- **Impact Analyst** - Identifies affected companies and supply chain links
- **Supply Chain Mapper** - Maps suppliers, customers, and alternatives
- **Execution Strategist** - Generates trade signals (Long/Short)

### 4. Earnings Call Live Analyzer
Real-time earnings call analysis with BS detection:
- **Audio Transcriber** - Converts speech to text
- **BS Filter Agent** - Detects evasion, hedging, PR speak, and omissions
- **Guidance Extractor** - Extracts hard numbers from forward guidance
- **Alert System** - Sends real-time alerts via Telegram/Slack

## Multi-Provider LLM Support

All agents use a configurable LLM provider with automatic fallback:
- **Google Gemini**
- **Anthropic Claude**
- **OpenAI GPT-4**
- **DeepSeek**
- **GLM (Zhipu)**

Set `DEFAULT_PROVIDER` in `.env` or pass `-provider` flag. If a provider fails, the system automatically tries the next available one.

## Quick Start

```bash
# 1. Copy environment config and add your API keys
cp .env.example .env

# 2. Run mega analysis (all strategies combined)
go run cmd/bot/main.go -strategy mega -symbol AAPL

# 3. Run individual strategies
go run cmd/bot/main.go -strategy hedgefund -symbol TSLA
go run cmd/bot/main.go -strategy devilsadvocate -symbol NVDA
go run cmd/bot/main.go -strategy supplychain -symbol INTC

# 4. Analyze earnings call transcript
go run cmd/bot/main.go -strategy earnings -symbol AAPL -transcript transcript.txt

# 5. Watch supply chain in real-time
go run cmd/bot/main.go -strategy supplychain -symbol AAPL -watch

# 6. Paper trading
go run cmd/bot/main.go -buy AAPL -shares 10
go run cmd/bot/main.go -sell AAPL -shares 5
go run cmd/bot/main.go -portfolio

# 7. Generate PDF report
go run cmd/bot/main.go -symbol TSLA -report report_TSLA.pdf

# 8. Start REST API server
go run cmd/bot/main.go -serve
```

## REST API

Start the server with `go run cmd/bot/main.go -serve`. Listens on `PORT` (default 8080).

### Authentication

Set one or more API keys in `.env`:
```
API_KEYS=my-secret-key-1,my-secret-key-2
```

Send with every request via:
- Header: `X-API-Key: my-secret-key-1`
- Header: `Authorization: Bearer my-secret-key-1`

If `API_KEYS` is empty or not set, auth is disabled (for local dev).

### Endpoints

#### Health & Info

```
GET /api/v1/health
GET /api/v1/providers
```

#### Analysis

```
POST /api/v1/analyze/hedgefund
POST /api/v1/analyze/devilsadvocate
POST /api/v1/analyze/supplychain
POST /api/v1/analyze/earnings
POST /api/v1/analyze/mega
```

Body for all except earnings:
```json
{
  "symbol": "TSLA",
  "provider": "deepseek"
}
```

Body for earnings:
```json
{
  "symbol": "AAPL",
  "transcript": "CEO: We had a great quarter...\nAnalyst: Can you elaborate on margins?"
}
```

#### Market Data

```
GET /api/v1/market/quote/{symbol}
GET /api/v1/market/fundamentals/{symbol}
GET /api/v1/market/technicals/{symbol}
```

#### PDF Report

```
GET /api/v1/report/{symbol}
```

Generates a professional multi-page PDF investment analysis report. Returns the PDF file as a download.

The report includes:
- Cover page with current price
- Executive summary with BUY/SELL/HOLD recommendation
- Market overview (price, volume, highs/lows)
- Technical analysis (RSI, MACD, moving averages, Bollinger Bands)
- Fundamental analysis (P/E, EPS, margins, valuation assessment)
- Hedge Fund Committee analysis (4 agents + portfolio manager)
- Devil's Advocate due diligence (bull/bear case, fact-checks, verdict)
- Final consensus assessment
- Disclaimer

#### Portfolio (Paper Trading)

```
GET  /api/v1/portfolio
POST /api/v1/portfolio/buy
POST /api/v1/portfolio/sell
```

Buy/Sell body:
```json
{
  "symbol": "AAPL",
  "shares": 10,
  "reason": "technical breakout"
}
```

### Example Requests

```bash
# Health check (no auth needed)
curl http://localhost:8080/api/v1/health

# Hedge Fund analysis
curl -X POST http://localhost:8080/api/v1/analyze/hedgefund \
  -H "X-API-Key: my-secret-key" \
  -H "Content-Type: application/json" \
  -d '{"symbol":"TSLA"}'

# Get current quote
curl http://localhost:8080/api/v1/market/quote/TSLA \
  -H "X-API-Key: my-secret-key"

# Buy shares
curl -X POST http://localhost:8080/api/v1/portfolio/buy \
  -H "X-API-Key: my-secret-key" \
  -H "Content-Type: application/json" \
  -d '{"symbol":"AAPL","shares":10}'

# Portfolio status
curl http://localhost:8080/api/v1/portfolio \
  -H "X-API-Key: my-secret-key"

# Generate PDF report
curl http://localhost:8080/api/v1/report/TSLA \
  -H "X-API-Key: my-secret-key" \
  -o report_TSLA.pdf

# Generate PDF report via CLI
go run cmd/bot/main.go -symbol NVDA -report report_NVDA.pdf
```

### Response Format

All endpoints return JSON:

```json
{
  "symbol": "TSLA",
  "action": "HOLD",
  "confidence": 0.65,
  "reasoning": "...",
  "reports": [...]
}
```

Market data:
```json
{
  "symbol": "TSLA",
  "price": 422.24,
  "change": -21.05,
  "change_pct": -4.75,
  "open": 440.0,
  "high": 442.5,
  "low": 418.0,
  "prev_close": 443.29
}
```

Errors:
```json
{
  "error": "description of what went wrong"
}
```

## Project Structure

```
MultiAgentFinanceBot/
├── cmd/bot/                    # CLI + API server entry point
├── internal/
│   ├── api/                    # REST API (handler + server)
│   ├── alert/                  # Telegram/Slack alert system
│   ├── config/                 # Configuration management
│   ├── llm/                    # Multi-provider LLM abstraction
│   │   ├── provider.go         # Provider interface
│   │   ├── gemini.go           # Google Gemini
│   │   ├── anthropic.go        # Claude
│   │   ├── openai.go           # GPT-4
│   │   ├── deepseek.go         # DeepSeek
│   │   ├── glm.go              # GLM/Zhipu
│   │   └── router.go           # Provider router with fallback
│   ├── marketdata/             # Market data providers
│   │   ├── types.go            # Shared types
│   │   ├── yahoo/              # Yahoo Finance (free)
│   │   ├── finnhub/            # Finnhub (quotes + fundamentals)
│   │   ├── alphavantage/       # Alpha Vantage
│   │   ├── combined/           # Multi-provider fallback
│   │   └── news/               # Finnhub news streaming
│   ├── multiagent/
│   │   ├── orchestrator/       # Strategy router & coordinator
│   │   └── workflows/
│   │       ├── hedgefund/      # Idea 1: Committee consensus
│   │       ├── devilsadvocate/ # Idea 2: Bull/Bear debate
│   │       ├── supplychain/    # Idea 3: Real-time shock detection
│   │       └── earningscall/   # Idea 4: Earnings BS filter
│   ├── portfolio/              # Paper trading engine
│   └── report/                 # PDF report generator
├── .env.example
└── README.md
```

## Tech Stack

- **Language**: Go 1.24+
- **Agent Framework**: Google ADK (`google.golang.org/adk`)
- **LLM Providers**: Gemini, Claude, OpenAI, DeepSeek, GLM
- **Market Data**: Finnhub (quotes + fundamentals), Yahoo Finance (historical + technicals)
- **Concurrency**: Go goroutines + channels for parallel agent execution
- **REST API**: net/http with CORS, logging, API key auth
- **Alerts**: Telegram, Slack webhooks
- **Paper Trading**: Built-in portfolio with position tracking

## Strategy Details

| Strategy | Agents | Pattern | Best For |
|----------|--------|---------|----------|
| hedgefund | 4 parallel + 1 lead | Parallel → Merge | Quick single-stock analysis |
| devilsadvocate | Bull/Bear + FactChecker + Referee | Cyclic loop (3 rounds) | Deep critical analysis |
| supplychain | News → Impact → Signal → Execute | Reactive pipeline | Event-driven trading |
| earnings | BS Filter + Guidance + Alerts | Streaming | Live earnings calls |
| mega | All of the above | Combined | Complete analysis |

## API Keys

| Service | Env Variable | Free Tier | Required |
|---------|-------------|-----------|----------|
| Google Gemini | `GOOGLE_API_KEY` | Yes (limited) | Optional |
| Anthropic | `ANTHROPIC_API_KEY` | No | Optional |
| OpenAI | `OPENAI_API_KEY` | No | Optional |
| DeepSeek | `DEEPSEEK_API_KEY` | Yes (limited) | Optional |
| GLM | `GLM_API_KEY` | Yes (limited) | Optional |
| Finnhub | `FINNHUB_API_KEY` | Yes (60 req/min) | Recommended |

At least **one LLM API key** is required. Finnhub is recommended for market data (free, reliable).

## License

MIT
