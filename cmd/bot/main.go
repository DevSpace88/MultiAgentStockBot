package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/joho/godotenv/autoload"

	"github.com/DevSpace88/multiagentfinancebot/internal/api"
	"github.com/DevSpace88/multiagentfinancebot/internal/alert"
	"github.com/DevSpace88/multiagentfinancebot/internal/config"
	"github.com/DevSpace88/multiagentfinancebot/internal/llm"
	"github.com/DevSpace88/multiagentfinancebot/internal/marketdata/yahoo"
	"github.com/DevSpace88/multiagentfinancebot/internal/multiagent/orchestrator"
	"github.com/DevSpace88/multiagentfinancebot/internal/report"
)

func main() {
	serve := flag.Bool("serve", false, "Start API server mode")
	strategy := flag.String("strategy", "mega", "Strategy to run: hedgefund, devilsadvocate, supplychain, earnings, mega")
	symbol := flag.String("symbol", "AAPL", "Stock symbol to analyze")
	transcript := flag.String("transcript", "", "Path to earnings call transcript file (for earnings strategy)")
	watch := flag.Bool("watch", false, "Enable continuous watch mode (supply chain)")
	outputJSON := flag.Bool("json", false, "Output as JSON")
	showPortfolio := flag.Bool("portfolio", false, "Show portfolio summary")
	buySymbol := flag.String("buy", "", "Buy shares of symbol")
	sellSymbol := flag.String("sell", "", "Sell shares of symbol")
	shares := flag.Float64("shares", 10, "Number of shares to trade")
	provider := flag.String("provider", "", "LLM provider to use: gemini, anthropic, openai, deepseek, glm (default: auto-detect)")
	reportOutput := flag.String("report", "", "Generate PDF report (specify output path, e.g. report_NVDA.pdf)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	llmRouter := llm.NewRouter(cfg)
	alerter := alert.New(cfg.AlertSlackWebhook, cfg.TelegramBotToken, cfg.TelegramChatID)
	orch := orchestrator.Setup(llmRouter, cfg.AlphaVantageAPIKey, cfg.FinnhubAPIKey, cfg.PortfolioInitialCash, alerter, *provider)

	if *serve {
		handler := api.NewHandler(orch, llmRouter)
		server := api.NewServer(handler, cfg.APIKeys, cfg.Port)
		log.Fatal(server.Start())
		return
	}

	ctx := context.Background()

	if *showPortfolio {
		port := orch.GetPortfolio()
		dp := orch.GetDataProvider()
		positions := port.GetPositions()
		prices := make(map[string]float64)
		for sym := range positions {
			if q, err := dp.GetQuote(ctx, sym); err == nil {
				prices[sym] = q.Price
			}
		}
		fmt.Println(port.Summary(prices))
		return
	}

	if *buySymbol != "" {
		port := orch.GetPortfolio()
		dp := orch.GetDataProvider()
		q, err := dp.GetQuote(ctx, yahoo.SanitizeSymbol(*buySymbol))
		if err != nil {
			log.Fatalf("Quote error: %v", err)
		}
		trade, err := port.Buy(q.Symbol, *shares, q.Price, "manual trade", "manual")
		if err != nil {
			log.Fatalf("Buy error: %v", err)
		}
		fmt.Printf("Bought %.0f shares of %s @ $%.2f (Total: $%.2f)\n", trade.Shares, trade.Symbol, trade.Price, trade.Shares*trade.Price)
		return
	}

	if *sellSymbol != "" {
		port := orch.GetPortfolio()
		dp := orch.GetDataProvider()
		q, err := dp.GetQuote(ctx, yahoo.SanitizeSymbol(*sellSymbol))
		if err != nil {
			log.Fatalf("Quote error: %v", err)
		}
		trade, err := port.Sell(q.Symbol, *shares, q.Price, "manual trade", "manual")
		if err != nil {
			log.Fatalf("Sell error: %v", err)
		}
		fmt.Printf("Sold %.0f shares of %s @ $%.2f (P&L: $%.2f)\n", trade.Shares, trade.Symbol, trade.Price, trade.PnL)
		return
	}

	sym := yahoo.SanitizeSymbol(*symbol)

	if *reportOutput != "" {
		fmt.Printf("Generating PDF report for %s...\n", sym)
		fmt.Printf("Available LLM providers: %v\n", llmRouter.Available())
		data := orch.GenerateReportData(ctx, sym)
		if err := report.Generate(data, *reportOutput); err != nil {
			log.Fatalf("Report generation error: %v", err)
		}
		fmt.Printf("Report saved to: %s\n", *reportOutput)
		return
	}

	providerName := *provider
	if providerName == "" {
		providerName = "auto"
	}
	fmt.Printf("Running strategy '%s' for %s (provider: %s)...\n", *strategy, sym, providerName)
	fmt.Printf("Available LLM providers: %v\n\n", llmRouter.Available())

	switch strings.ToLower(*strategy) {
	case "earnings":
		if *transcript == "" {
			log.Fatal("Earnings strategy requires -transcript flag with path to transcript file")
		}
		data, err := os.ReadFile(*transcript)
		if err != nil {
			log.Fatalf("Reading transcript: %v", err)
		}
		result, err := orch.RunEarningsAnalysis(ctx, sym, string(data))
		if err != nil {
			log.Fatalf("Earnings analysis error: %v", err)
		}
		fmt.Println(result)

	case "supplychain":
		if *watch {
			fmt.Println("Starting supply chain watch mode... Press Ctrl+C to stop.")
			reportCh := orch.WatchSupplyChain(ctx, []string{sym})
			for report := range reportCh {
				fmt.Println(report)
				fmt.Println("---")
			}
		} else {
			result, err := orch.RunStrategy(ctx, orchestrator.StrategySupplyChain, sym)
			if err != nil {
				log.Fatalf("Supply chain error: %v", err)
			}
			printResult(result, *outputJSON)
		}

	default:
		result, err := orch.RunStrategy(ctx, orchestrator.Strategy(*strategy), sym)
		if err != nil {
			log.Fatalf("Strategy error: %v", err)
		}
		printResult(result, *outputJSON)
	}
}

func printResult(result string, asJSON bool) {
	if asJSON {
		var raw any
		if err := json.Unmarshal([]byte(result), &raw); err == nil {
			pretty, _ := json.MarshalIndent(raw, "", "  ")
			fmt.Println(string(pretty))
			return
		}
	}
	fmt.Println(result)
}
