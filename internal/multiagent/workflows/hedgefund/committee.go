package hedgefund

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/llm"
	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
)

type AnalysisReport struct {
	Agent      string  `json:"agent"`
	Symbol     string  `json:"symbol"`
	Signal     string  `json:"signal"`
	Confidence float64 `json:"confidence"`
	Summary    string  `json:"summary"`
	Details    string  `json:"details"`
}

type ConsensusDecision struct {
	Symbol     string  `json:"symbol"`
	Action     string  `json:"action"`
	Confidence float64 `json:"confidence"`
	Reasoning  string  `json:"reasoning"`
	Reports    []AnalysisReport `json:"reports"`
}

type Committee struct {
	llm          *llm.Router
	dataProvider marketdata.Provider
	newsProvider marketdata.NewsProvider
	provider     string
}

func NewCommittee(llmRouter *llm.Router, dataProvider marketdata.Provider, newsProvider marketdata.NewsProvider, provider string) *Committee {
	return &Committee{
		llm:          llmRouter,
		dataProvider: dataProvider,
		newsProvider: newsProvider,
		provider:     provider,
	}
}

func (c *Committee) Analyze(ctx context.Context, symbol string) (*ConsensusDecision, error) {
	var wg sync.WaitGroup
	reportCh := make(chan *AnalysisReport, 4)
	errCh := make(chan error, 4)

	agents := []struct {
		name string
		fn   func(context.Context, string) (*AnalysisReport, error)
	}{
		{"technical_analyst", c.runTechnicalAnalyst},
		{"fundamental_analyst", c.runFundamentalAnalyst},
		{"sentiment_analyst", c.runSentimentAnalyst},
		{"risk_manager", c.runRiskManager},
	}

	for _, a := range agents {
		wg.Add(1)
		go func(name string, fn func(context.Context, string) (*AnalysisReport, error)) {
			defer wg.Done()
			report, err := fn(ctx, symbol)
			if err != nil {
				errCh <- fmt.Errorf("%s: %w", name, err)
				return
			}
			reportCh <- report
		}(a.name, a.fn)
	}

	wg.Wait()
	close(reportCh)
	close(errCh)

	var reports []AnalysisReport
	for r := range reportCh {
		reports = append(reports, *r)
	}

	for err := range errCh {
		log.Printf("Agent error: %v", err)
	}

	if len(reports) == 0 {
		return nil, fmt.Errorf("all agents failed for %s", symbol)
	}

	return c.runPortfolioManager(ctx, symbol, reports)
}

func (c *Committee) runTechnicalAnalyst(ctx context.Context, symbol string) (*AnalysisReport, error) {
	quote, err := c.dataProvider.GetQuote(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("getting quote: %w", err)
	}

	ti, err := c.dataProvider.GetTechnicalIndicators(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("getting technicals: %w", err)
	}

	prompt := fmt.Sprintf(`You are a Technical Analyst (Quant). Analyze the following market data and provide a trading signal.

Symbol: %s
Current Price: $%.2f
Change: %.2f (%.2f%%)

Technical Indicators:
- RSI(14): %.2f
- MACD: %.4f
- SMA(20): $%.2f | SMA(50): $%.2f | SMA(200): $%.2f
- Bollinger Bands: Upper $%.2f / Lower $%.2f
- ATR(14): %.2f

Provide your analysis as JSON with: signal (BUY/SELL/HOLD), confidence (0-1), summary, details.`,
		symbol, quote.Price, quote.Change, quote.ChangePct,
		ti.RSI, ti.MACD, ti.SMA20, ti.SMA50, ti.SMA200,
		ti.BollingerUp, ti.BollingerLo, ti.ATR)

	resp, err := c.llm.ChatJSON(ctx, c.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		return nil, err
	}

	var report AnalysisReport
	json.Unmarshal([]byte(resp.Content), &report)
	report.Agent = "technical_analyst"
	report.Symbol = symbol
	return &report, nil
}

func (c *Committee) runFundamentalAnalyst(ctx context.Context, symbol string) (*AnalysisReport, error) {
	fund, err := c.dataProvider.GetFundamentals(ctx, symbol)
	if err != nil {
		return nil, fmt.Errorf("getting fundamentals: %w", err)
	}

	prompt := fmt.Sprintf(`You are a Fundamental Analyst. Analyze the following fundamental data and provide a trading signal.

Symbol: %s
Market Cap: $%.0f
P/E Ratio: %.2f
EPS: $%.2f
Revenue Growth: %.2f%%
Profit Margin: %.2f%%
Debt/Equity: %.2f
ROE: %.2f%%
Dividend Yield: %.2f%%

Provide your analysis as JSON with: signal (BUY/SELL/HOLD), confidence (0-1), summary, details.`,
		symbol, fund.MarketCap, fund.PERatio, fund.EPS,
		fund.RevenueGrowth*100, fund.ProfitMargin*100,
		fund.DebtToEquity, fund.ROE*100, fund.DividendYield*100)

	resp, err := c.llm.ChatJSON(ctx, c.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = c.llm.ChatJSON(ctx, "", "", []llm.Message{{Role: "user", Content: prompt}}, nil)
		if err != nil {
			return nil, err
		}
	}

	var report AnalysisReport
	json.Unmarshal([]byte(resp.Content), &report)
	report.Agent = "fundamental_analyst"
	report.Symbol = symbol
	return &report, nil
}

func (c *Committee) runSentimentAnalyst(ctx context.Context, symbol string) (*AnalysisReport, error) {
	var newsContext strings.Builder

	if c.newsProvider != nil {
		news, err := c.newsProvider.GetNews(ctx, []string{symbol}, 10)
		if err == nil && len(news) > 0 {
			newsContext.WriteString("\nRecent News:\n")
			for i, n := range news {
				if i >= 5 {
					break
				}
				newsContext.WriteString(fmt.Sprintf("- [%s] %s: %s\n", n.Source, n.Title, n.Summary))
			}
		}
	}

	prompt := fmt.Sprintf(`You are a Sentiment Analyst specializing in market psychology and news analysis.

Symbol: %s
%s

Based on the available information, analyze the current market sentiment and social media buzz.
Provide your analysis as JSON with: signal (BUY/SELL/HOLD), confidence (0-1), summary, details.`,
		symbol, newsContext.String())

	resp, err := c.llm.ChatJSON(ctx, c.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = c.llm.ChatJSON(ctx, "", "", []llm.Message{{Role: "user", Content: prompt}}, nil)
		if err != nil {
			return nil, err
		}
	}

	var report AnalysisReport
	json.Unmarshal([]byte(resp.Content), &report)
	report.Agent = "sentiment_analyst"
	report.Symbol = symbol
	return &report, nil
}

func (c *Committee) runRiskManager(ctx context.Context, symbol string) (*AnalysisReport, error) {
	quote, err := c.dataProvider.GetQuote(ctx, symbol)
	if err != nil {
		return nil, err
	}

	bars, err := c.dataProvider.GetHistorical(ctx, symbol, "1d", 30)
	if err != nil {
		return nil, err
	}

	var totalVolatility float64
	if len(bars) > 1 {
		for _, bar := range bars {
			dailyReturn := 0.0
			if bar.Open > 0 {
				dailyReturn = (bar.Close - bar.Open) / bar.Open
			}
			totalVolatility += dailyReturn * dailyReturn
		}
		totalVolatility /= float64(len(bars))
	}

	avgVolume := int64(0)
	for _, bar := range bars {
		avgVolume += bar.Volume
	}
	if len(bars) > 0 {
		avgVolume /= int64(len(bars))
	}

	prompt := fmt.Sprintf(`You are a Risk Manager. Assess the risk profile for this position.

Symbol: %s
Current Price: $%.2f
Daily Volatility (30d): %.4f
Average Volume (30d): %d
Current Volume: %d

Consider: volatility risk, liquidity risk, macro risk factors (interest rates, currency, geopolitical).
Provide your analysis as JSON with: signal (BUY/SELL/HOLD), confidence (0-1), summary, details.`,
		symbol, quote.Price, totalVolatility, avgVolume, quote.Volume)

	resp, err := c.llm.ChatJSON(ctx, c.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = c.llm.ChatJSON(ctx, "", "", []llm.Message{{Role: "user", Content: prompt}}, nil)
		if err != nil {
			return nil, err
		}
	}

	var report AnalysisReport
	json.Unmarshal([]byte(resp.Content), &report)
	report.Agent = "risk_manager"
	report.Symbol = symbol
	return &report, nil
}

func (c *Committee) runPortfolioManager(ctx context.Context, symbol string, reports []AnalysisReport) (*ConsensusDecision, error) {
	reportsJSON, _ := json.MarshalIndent(reports, "", "  ")

	prompt := fmt.Sprintf(`You are the Portfolio Manager (Lead Agent) of an investment committee. 
You have received analysis from four specialized agents about %s.

Here are their reports:
%s

As the Portfolio Manager, you must:
1. Weight each agent's input (technical 25%%, fundamental 30%%, sentiment 20%%, risk 25%%)
2. Consider confidence levels and potential conflicts
3. Make a final BUY/SELL/HOLD decision
4. Provide clear reasoning

Respond as JSON with: action (BUY/SELL/HOLD), confidence (0-1), reasoning, and include the original reports.`,
		symbol, string(reportsJSON))

	resp, err := c.llm.ChatJSON(ctx, c.provider, "", []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		return nil, err
	}

	var decision ConsensusDecision
	json.Unmarshal([]byte(resp.Content), &decision)
	decision.Symbol = symbol
	decision.Reports = reports
	return &decision, nil
}
