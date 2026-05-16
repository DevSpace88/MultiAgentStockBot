package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/DevSpace88/multiagentfinancebot/internal/alert"
	"github.com/DevSpace88/multiagentfinancebot/internal/llm"
	"github.com/DevSpace88/multiagentfinancebot/internal/marketdata"
	"github.com/DevSpace88/multiagentfinancebot/internal/marketdata/combined"
	finnhubdata "github.com/DevSpace88/multiagentfinancebot/internal/marketdata/finnhub"
	"github.com/DevSpace88/multiagentfinancebot/internal/marketdata/news"
	"github.com/DevSpace88/multiagentfinancebot/internal/marketdata/yahoo"
	"github.com/DevSpace88/multiagentfinancebot/internal/multiagent/workflows/devilsadvocate"
	"github.com/DevSpace88/multiagentfinancebot/internal/multiagent/workflows/earningscall"
	"github.com/DevSpace88/multiagentfinancebot/internal/multiagent/workflows/hedgefund"
	"github.com/DevSpace88/multiagentfinancebot/internal/multiagent/workflows/supplychain"
	"github.com/DevSpace88/multiagentfinancebot/internal/portfolio"
	"github.com/DevSpace88/multiagentfinancebot/internal/report"
)

type Strategy string

const (
	StrategyHedgeFund    Strategy = "hedgefund"
	StrategyDevilsAdv    Strategy = "devilsadvocate"
	StrategySupplyChain  Strategy = "supplychain"
	StrategyEarnings     Strategy = "earnings"
	StrategyMega         Strategy = "mega"
)

type Orchestrator struct {
	llm           *llm.Router
	dataProvider  marketdata.Provider
	newsProvider  marketdata.NewsProvider
	alerter       *alert.Alerter
	portfolio     *portfolio.Portfolio
	provider      string
}

func New(llmRouter *llm.Router, dataProvider marketdata.Provider, newsProvider marketdata.NewsProvider, alerter *alert.Alerter, port *portfolio.Portfolio, provider string) *Orchestrator {
	return &Orchestrator{
		llm:          llmRouter,
		dataProvider: dataProvider,
		newsProvider: newsProvider,
		alerter:      alerter,
		portfolio:    port,
		provider:     provider,
	}
}

func DefaultSetup(llmRouter *llm.Router, cfg interface {
	GetAlphaVantageAPIKey() string
	GetFinnhubAPIKey() string
	GetPortfolioInitialCash() float64
}) *Orchestrator {
	dataProvider := yahoo.NewProvider()

	var newsProvider marketdata.NewsProvider
	_ = cfg

	return New(llmRouter, dataProvider, newsProvider, nil, nil, "")
}

func (o *Orchestrator) GenerateReportData(ctx context.Context, symbol string) *report.ReportData {
	data := &report.ReportData{
		Symbol:      symbol,
		GeneratedAt: time.Now().UTC().Format("January 2, 2006 15:04 MST"),
	}

	data.Quote, _ = o.dataProvider.GetQuote(ctx, symbol)
	data.Fundamentals, _ = o.dataProvider.GetFundamentals(ctx, symbol)
	data.Technicals, _ = o.dataProvider.GetTechnicalIndicators(ctx, symbol)

	committee := hedgefund.NewCommittee(o.llm, o.dataProvider, o.newsProvider, o.provider)
	decision, err := committee.Analyze(ctx, symbol)
	if err != nil {
		data.HedgeFundErr = err.Error()
	} else {
		data.HedgeFund = convertHFDecision(decision)
	}

	da := devilsadvocate.New(o.llm, o.dataProvider, 2, o.provider)
	ddReport, err := da.Analyze(ctx, symbol)
	if err != nil {
		data.DevilsAdvErr = err.Error()
	} else {
		data.DevilsAdv = convertDAReport(ddReport)
	}

	return data
}

func convertHFDecision(d *hedgefund.ConsensusDecision) *report.HedgeFundResult {
	r := &report.HedgeFundResult{
		Symbol:     d.Symbol,
		Action:     d.Action,
		Confidence: d.Confidence,
		Reasoning:  d.Reasoning,
	}
	for _, a := range d.Reports {
		r.Reports = append(r.Reports, report.AgentReport{
			Agent:      a.Agent,
			Symbol:     a.Symbol,
			Signal:     a.Signal,
			Confidence: a.Confidence,
			Summary:    a.Summary,
			Details:    a.Details,
		})
	}
	return r
}

func convertDAReport(d *devilsadvocate.DueDiligenceReport) *report.DevilsAdvResult {
	r := &report.DevilsAdvResult{
		Symbol:      d.Symbol,
		BullCase:    d.BullCase,
		BearCase:    d.BearCase,
		Verdict:     d.Verdict,
		Confidence:  d.Confidence,
		RiskFactors: d.RiskFactors,
		Action:      d.Action,
	}
	for _, fc := range d.FactChecks {
		r.FactChecks = append(r.FactChecks, report.FactCheckResult{
			Claim:      fc.Claim,
			Verdict:    fc.Verdict,
			Evidence:   fc.Evidence,
			Confidence: fc.Confidence,
		})
	}
	return r
}

func (o *Orchestrator) RunStrategy(ctx context.Context, strategy Strategy, symbol string) (string, error) {
	switch strategy {
	case StrategyHedgeFund:
		return o.runHedgeFund(ctx, symbol)
	case StrategyDevilsAdv:
		return o.runDevilsAdvocate(ctx, symbol)
	case StrategySupplyChain:
		return o.runSupplyChain(ctx, symbol)
	case StrategyEarnings:
		return "", fmt.Errorf("earnings strategy requires a transcript; use RunEarningsAnalysis instead")
	case StrategyMega:
		return o.runMega(ctx, symbol)
	default:
		return "", fmt.Errorf("unknown strategy: %s", strategy)
	}
}

func (o *Orchestrator) RunEarningsAnalysis(ctx context.Context, symbol, transcript string) (string, error) {
	analyzer := earningscall.NewAnalyzer(o.llm, o.provider)
	result, err := analyzer.AnalyzeTranscript(ctx, symbol, transcript)
	if err != nil {
		return "", err
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	return string(output), nil
}

func (o *Orchestrator) RunLiveEarningsSegment(ctx context.Context, symbol string, speaker, text string) (string, error) {
	analyzer := earningscall.NewAnalyzer(o.llm, o.provider)
	result, err := analyzer.ProcessLiveSegment(ctx, symbol, earningscall.TranscriptSegment{
		Speaker:     speaker,
		Text:        text,
		SegmentType: "qa",
	})
	if err != nil {
		return "", err
	}

	if o.alerter != nil && len(result.Alerts) > 0 {
		for _, a := range result.Alerts {
			o.alerter.Send(alert.Alert{
				Level:    alert.Level(alert.LevelWarning),
				Title:    a.Message,
				Message:  a.Message,
				Symbol:   symbol,
				Strategy: "earnings",
			})
		}
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	return string(output), nil
}

func (o *Orchestrator) WatchSupplyChain(ctx context.Context, symbols []string) <-chan string {
	bot := supplychain.New(o.llm, o.dataProvider, o.newsProvider, o.portfolio, o.provider)
	reportCh := bot.Watch(ctx, symbols)
	outputCh := make(chan string, 50)

	go func() {
		defer close(outputCh)
		for report := range reportCh {
			output, _ := json.MarshalIndent(report, "", "  ")
			outputCh <- string(output)

			if o.alerter != nil {
				for _, sig := range report.Signals {
					level := alert.LevelInfo
					if sig.Urgency == "IMMEDIATE" {
						level = alert.LevelCritical
					} else if sig.Urgency == "HIGH" {
						level = alert.LevelWarning
					}
					o.alerter.Send(alert.Alert{
						Level:    level,
						Title:    fmt.Sprintf("%s %s", sig.Action, sig.Symbol),
						Message:  sig.Reasoning,
						Symbol:   sig.Symbol,
						Strategy: "supplychain",
					})
				}
			}
		}
	}()

	return outputCh
}

func (o *Orchestrator) runHedgeFund(ctx context.Context, symbol string) (string, error) {
	committee := hedgefund.NewCommittee(o.llm, o.dataProvider, o.newsProvider, o.provider)
	decision, err := committee.Analyze(ctx, symbol)
	if err != nil {
		return "", err
	}

	if o.portfolio != nil && decision.Action != "" {
		switch strings.ToUpper(decision.Action) {
		case "BUY":
			shares := int(o.portfolio.GetCash() * 0.1 / 100)
			if shares > 0 {
				quote, _ := o.dataProvider.GetQuote(ctx, symbol)
				if quote != nil {
					o.portfolio.Buy(symbol, float64(shares), quote.Price, decision.Reasoning, "hedgefund")
				}
			}
		case "SELL":
			positions := o.portfolio.GetPositions()
			if pos, ok := positions[symbol]; ok {
				quote, _ := o.dataProvider.GetQuote(ctx, symbol)
				if quote != nil {
					o.portfolio.Sell(symbol, pos.Shares, quote.Price, decision.Reasoning, "hedgefund")
				}
			}
		}
	}

	output, _ := json.MarshalIndent(decision, "", "  ")
	return string(output), nil
}

func (o *Orchestrator) runDevilsAdvocate(ctx context.Context, symbol string) (string, error) {
	da := devilsadvocate.New(o.llm, o.dataProvider, 3, o.provider)
	report, err := da.Analyze(ctx, symbol)
	if err != nil {
		return "", err
	}

	output, _ := json.MarshalIndent(report, "", "  ")
	return string(output), nil
}

func (o *Orchestrator) runSupplyChain(ctx context.Context, symbol string) (string, error) {
	if o.newsProvider == nil {
		return "", fmt.Errorf("news provider required for supply chain analysis")
	}

	bot := supplychain.New(o.llm, o.dataProvider, o.newsProvider, o.portfolio, o.provider)
	news, err := o.newsProvider.GetNews(ctx, []string{symbol}, 5)
	if err != nil {
		return "", err
	}
	if len(news) == 0 {
		return "", fmt.Errorf("no recent news for %s", symbol)
	}

	report, err := bot.ProcessNews(ctx, news[0])
	if err != nil {
		return "", err
	}

	output, _ := json.MarshalIndent(report, "", "  ")
	return string(output), nil
}

func (o *Orchestrator) runMega(ctx context.Context, symbol string) (string, error) {
	var results strings.Builder
	results.WriteString(fmt.Sprintf("=== MEGA ANALYSIS for %s ===\n\n", symbol))

	committee := hedgefund.NewCommittee(o.llm, o.dataProvider, o.newsProvider, o.provider)
	decision, err := committee.Analyze(ctx, symbol)
	if err != nil {
		results.WriteString(fmt.Sprintf("Hedge Fund Committee: ERROR: %v\n\n", err))
	} else {
		results.WriteString("## Hedge Fund Committee Decision\n")
		results.WriteString(fmt.Sprintf("Action: %s (Confidence: %.0f%%)\n", decision.Action, decision.Confidence*100))
		results.WriteString(fmt.Sprintf("Reasoning: %s\n\n", decision.Reasoning))
	}

	da := devilsadvocate.New(o.llm, o.dataProvider, 2, o.provider)
	ddReport, err := da.Analyze(ctx, symbol)
	if err != nil {
		results.WriteString(fmt.Sprintf("Devil's Advocate: ERROR: %v\n\n", err))
	} else {
		results.WriteString("## Devil's Advocate Due Diligence\n")
		results.WriteString(fmt.Sprintf("Verdict: %s (Confidence: %.0f%%)\n", ddReport.Verdict, ddReport.Confidence*100))
		results.WriteString(fmt.Sprintf("Action: %s\n", ddReport.Action))
		results.WriteString(fmt.Sprintf("Risk Factors: %s\n\n", strings.Join(ddReport.RiskFactors, ", ")))
	}

	quote, err := o.dataProvider.GetQuote(ctx, symbol)
	if err == nil {
		results.WriteString(fmt.Sprintf("## Current Market Data\n"))
		results.WriteString(fmt.Sprintf("Price: $%.2f (%.2f%%)\n\n", quote.Price, quote.ChangePct))
	}

	if o.portfolio != nil {
		prices := map[string]float64{symbol: quote.Price}
		results.WriteString(fmt.Sprintf("## Portfolio Status\n%s\n", o.portfolio.Summary(prices)))
	}

	return results.String(), nil
}

func (o *Orchestrator) GetPortfolio() *portfolio.Portfolio {
	return o.portfolio
}

func (o *Orchestrator) GetDataProvider() marketdata.Provider {
	return o.dataProvider
}

func Setup(llmRouter *llm.Router, alphaVantageKey, finnhubKey string, initialCash float64, alerter *alert.Alerter, provider string) *Orchestrator {
	yahooProvider := yahoo.NewProvider()

	var dataProvider marketdata.Provider = yahooProvider

	var newsProvider marketdata.NewsProvider
	if finnhubKey != "" && !strings.HasPrefix(strings.ToLower(finnhubKey), "your-") {
		finnhubData := finnhubdata.NewFinnhubProvider(finnhubKey)
		dataProvider = combined.NewCombinedProvider(finnhubData, yahooProvider)
		newsProvider = news.NewFinnhubProvider(finnhubKey)
	}

	var port *portfolio.Portfolio
	if initialCash > 0 {
		port = portfolio.New(initialCash, "portfolio.json")
	}

	return New(llmRouter, dataProvider, newsProvider, alerter, port, provider)
}

// LogSetup logs the available providers
func LogSetup(o *Orchestrator, router *llm.Router) {
	log.Printf("LLM Providers: %v", router.Available())
	log.Printf("Data Provider: %s", o.GetDataProvider().Name())
	log.Printf("Portfolio: $%.2f", o.GetPortfolio().GetCash())
}
