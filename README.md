# MultiAgentFinanceBot

A mega multi-agent finance bot built with Go and the Google Agent Development Kit (ADK). Combines four powerful AI agent workflows for comprehensive stock market analysis, paper trading, and real-time monitoring.

## Architecture

Four agent workflows combined into one system:

### 1. Hedge Fund Committee (Consensus Graph)
Simulates an investment committee with four specialized agents running **in parallel** (Go goroutines):
- **Technical Analyst** - RSI, MACD, Bollinger Bands, moving averages (uses Gemini)
- **Fundamental Analyst** - P/E, EPS, margins, debt ratios (uses Claude/Anthropic)
- **Sentiment Analyst** - News and social media sentiment (uses OpenAI)
- **Risk Manager** - Volatility, liquidity, macro risk assessment (uses DeepSeek)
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

Each agent can use a different LLM provider:
- **Google Gemini** (default)
- **Anthropic Claude**
- **OpenAI GPT-4**
- **DeepSeek**
- **GLM (Zhipu)**

The system routes requests to available providers and falls back gracefully.

## Quick Start

```bash
# 1. Copy environment config
cp .env.example .env
# Edit .env with your API keys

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
```

## Project Structure

```
MultiAgentFinanceBot/
├── cmd/bot/                    # CLI entry point
├── internal/
│   ├── alert/                  # Telegram/Slack alert system
│   ├── config/                 # Configuration management
│   ├── llm/                    # Multi-provider LLM abstraction
│   │   ├── provider.go         # Provider interface
│   │   ├── gemini.go           # Google Gemini
│   │   ├── anthropic.go        # Claude
│   │   ├── openai.go           # GPT-4
│   │   ├── deepseek.go         # DeepSeek
│   │   ├── glm.go              # GLM/Zhipu
│   │   └── router.go           # Provider router
│   ├── marketdata/             # Market data providers
│   │   ├── types.go            # Shared types
│   │   ├── yahoo/              # Yahoo Finance (free, no key needed)
│   │   ├── alphavantage/       # Alpha Vantage
│   │   └── news/               # Finnhub news provider
│   ├── multiagent/
│   │   ├── orchestrator/       # Strategy router & coordinator
│   │   └── workflows/
│   │       ├── hedgefund/      # Idea 1: Committee consensus
│   │       ├── devilsadvocate/ # Idea 2: Bull/Bear debate
│   │       ├── supplychain/    # Idea 3: Real-time shock detection
│   │       └── earningscall/   # Idea 4: Earnings BS filter
│   └── portfolio/              # Paper trading engine
├── .env.example
└── README.md
```

## Tech Stack

- **Language**: Go 1.24+
- **Agent Framework**: Google ADK (`google.golang.org/adk`)
- **LLM Providers**: Gemini, Claude, OpenAI, DeepSeek, GLM
- **Market Data**: Yahoo Finance (free), Alpha Vantage, Finnhub
- **Concurrency**: Go goroutines + channels for parallel agent execution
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
| Google Gemini | `GOOGLE_API_KEY` | Yes (limited) | Recommended |
| Anthropic | `ANTHROPIC_API_KEY` | No | Optional |
| OpenAI | `OPENAI_API_KEY` | No | Optional |
| DeepSeek | `DEEPSEEK_API_KEY` | Yes (limited) | Optional |
| GLM | `GLM_API_KEY` | Yes (limited) | Optional |
| Alpha Vantage | `ALPHA_VANTAGE_API_KEY` | Yes (25 req/day) | Optional |
| Finnhub | `FINNHUB_API_KEY` | Yes (60 req/min) | For news/supply chain |

At least **one LLM API key** is required. Yahoo Finance works without an API key.

## License

MIT
