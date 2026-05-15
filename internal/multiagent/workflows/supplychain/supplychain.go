package supplychain

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/llm"
	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
	"github.com/sergejbarboskin/multiagentfinancebot/internal/portfolio"
)

type NewsImpact struct {
	Headline       string   `json:"headline"`
	ImpactAnalysis string   `json:"impact_analysis"`
	AffectedCos    []string `json:"affected_companies"`
	SupplierMap    []string `json:"supplier_map"`
}

type TradeSignal struct {
	Symbol    string  `json:"symbol"`
	Action    string  `json:"action"`
	Shares    float64 `json:"shares"`
	Urgency   string  `json:"urgency"`
	Reasoning string  `json:"reasoning"`
	Strategy  string  `json:"strategy"`
}

type ShockReport struct {
	News         NewsImpact   `json:"news"`
	Signals      []TradeSignal `json:"signals"`
	Timestamp    time.Time    `json:"timestamp"`
	ProcessedIn  string       `json:"processed_in"`
}

type SupplyChainBot struct {
	llm          *llm.Router
	dataProvider marketdata.Provider
	newsProvider marketdata.NewsProvider
	port         *portfolio.Portfolio
	provider     string
}

func New(llmRouter *llm.Router, dataProvider marketdata.Provider, newsProvider marketdata.NewsProvider, port *portfolio.Portfolio, provider string) *SupplyChainBot {
	return &SupplyChainBot{
		llm:          llmRouter,
		dataProvider: dataProvider,
		newsProvider: newsProvider,
		port:         port,
		provider:     provider,
	}
}

func (s *SupplyChainBot) ProcessNews(ctx context.Context, item marketdata.NewsItem) (*ShockReport, error) {
	start := time.Now()

	impact, err := s.analyzeImpact(ctx, item)
	if err != nil {
		return nil, fmt.Errorf("impact analysis: %w", err)
	}

	signals, err := s.generateSignals(ctx, impact)
	if err != nil {
		return nil, fmt.Errorf("signal generation: %w", err)
	}

	for _, sig := range signals {
		if err := s.executeSignal(sig); err != nil {
			log.Printf("Failed to execute signal %s %s: %v", sig.Action, sig.Symbol, err)
		}
	}

	return &ShockReport{
		News:        *impact,
		Signals:     signals,
		Timestamp:   time.Now(),
		ProcessedIn: time.Since(start).String(),
	}, nil
}

func (s *SupplyChainBot) Watch(ctx context.Context, symbols []string) <-chan *ShockReport {
	reportCh := make(chan *ShockReport, 50)

	go func() {
		defer close(reportCh)
		newsCh, err := s.newsProvider.StreamNews(ctx, symbols)
		if err != nil {
			log.Printf("Failed to start news stream: %v", err)
			return
		}

		for {
			select {
			case <-ctx.Done():
				return
			case item, ok := <-newsCh:
				if !ok {
					return
				}
				report, err := s.ProcessNews(ctx, item)
				if err != nil {
					log.Printf("Failed to process news: %v", err)
					continue
				}
				select {
				case reportCh <- report:
				default:
					log.Printf("Report channel full, dropping report for: %s", item.Title)
				}
			}
		}
	}()

	return reportCh
}

func (s *SupplyChainBot) analyzeImpact(ctx context.Context, item marketdata.NewsItem) (*NewsImpact, error) {
	prompt := fmt.Sprintf(`You are a Supply Chain Impact Analyst. Analyze this breaking news for supply chain disruptions.

NEWS: [%s] %s
Summary: %s
Related Symbols: %s

Identify:
1. Which companies are directly affected?
2. Which suppliers/partners in the chain are impacted?
3. Who benefits (alternative suppliers)?
4. Who suffers (customers of affected companies)?

Respond as JSON with: headline, impact_analysis (detailed), affected_companies (array of ticker symbols), supplier_map (array of related companies).`,
		item.Source, item.Title, item.Summary, strings.Join(item.Symbols, ", "))

	resp, err := s.llm.ChatJSON(ctx, s.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		return nil, err
	}

	var impact NewsImpact
	json.Unmarshal([]byte(resp.Content), &impact)
	return &impact, nil
}

func (s *SupplyChainBot) generateSignals(ctx context.Context, impact *NewsImpact) ([]TradeSignal, error) {
	allSymbols := append(impact.AffectedCos, impact.SupplierMap...)
	uniqueSymbols := unique(allSymbols)

	var quotes map[string]float64
	var wg sync.WaitGroup
	var mu sync.Mutex
	quotes = make(map[string]float64)

	for _, sym := range uniqueSymbols {
		wg.Add(1)
		go func(symbol string) {
			defer wg.Done()
			q, err := s.dataProvider.GetQuote(ctx, symbol)
			if err != nil {
				return
			}
			mu.Lock()
			quotes[symbol] = q.Price
			mu.Unlock()
		}(sym)
	}
	wg.Wait()

	pricesJSON, _ := json.Marshal(quotes)

	prompt := fmt.Sprintf(`You are an Execution Strategist for a trading desk. Based on the supply chain impact analysis, generate trade signals.

Impact Analysis:
Headline: %s
Analysis: %s
Affected Companies: %v
Supply Chain Map: %v

Current Prices: %s

For each company, determine:
- Action: BUY (beneficiary), SELL (victim), SHORT (overvalued victim), or HOLD
- Position size in shares (consider available cash ~$%.0f)
- Urgency: IMMEDIATE, HIGH, NORMAL

Respond as a JSON array of objects with: symbol, action, shares, urgency, reasoning, strategy.`,
		impact.Headline, impact.ImpactAnalysis,
		impact.AffectedCos, impact.SupplierMap,
		string(pricesJSON), s.port.GetCash())

	resp, err := s.llm.ChatJSON(ctx, s.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = s.llm.ChatJSON(ctx, "", "", []llm.Message{{Role: "user", Content: prompt}}, nil)
		if err != nil {
			return nil, err
		}
	}

	var signals []TradeSignal
	json.Unmarshal([]byte(resp.Content), &signals)
	return signals, nil
}

func (s *SupplyChainBot) executeSignal(sig TradeSignal) error {
	if s.port == nil {
		return nil
	}

	switch strings.ToUpper(sig.Action) {
	case "BUY":
		_, err := s.port.Buy(sig.Symbol, sig.Shares, 0, sig.Reasoning, "supply_chain")
		return err
	case "SELL":
		_, err := s.port.Sell(sig.Symbol, sig.Shares, 0, sig.Reasoning, "supply_chain")
		return err
	case "SHORT":
		_, err := s.port.Short(sig.Symbol, sig.Shares, 0, sig.Reasoning, "supply_chain")
		return err
	default:
		return nil
	}
}

func unique(slice []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range slice {
		s = strings.TrimSpace(strings.ToUpper(s))
		if s != "" && !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
