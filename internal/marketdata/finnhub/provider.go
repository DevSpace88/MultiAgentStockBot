package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
)

type FinnhubProvider struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

func NewFinnhubProvider(apiKey string) *FinnhubProvider {
	return &FinnhubProvider{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    "https://finnhub.io/api/v1",
	}
}

func (p *FinnhubProvider) Name() string { return "finnhub" }

func (p *FinnhubProvider) GetQuote(ctx context.Context, symbol string) (*marketdata.Quote, error) {
	url := fmt.Sprintf("%s/quote?symbol=%s&token=%s", p.baseURL, symbol, p.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data struct {
		CurrentPrice float64 `json:"c"`
		Change       float64 `json:"d"`
		ChangePct    float64 `json:"dp"`
		High         float64 `json:"h"`
		Low          float64 `json:"l"`
		Open         float64 `json:"o"`
		PrevClose    float64 `json:"pc"`
		Timestamp    int64   `json:"t"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("finnhub decode quote: %w", err)
	}

	if data.CurrentPrice == 0 {
		return nil, fmt.Errorf("finnhub: no quote data for %s", symbol)
	}

	return &marketdata.Quote{
		Symbol:    symbol,
		Price:     data.CurrentPrice,
		Change:    data.Change,
		ChangePct: data.ChangePct,
		Open:      data.Open,
		High:      data.High,
		Low:       data.Low,
		PrevClose: data.PrevClose,
		Timestamp: time.Now(),
	}, nil
}

func (p *FinnhubProvider) GetHistorical(ctx context.Context, symbol string, interval string, days int) ([]marketdata.HistoricalBar, error) {
	return nil, fmt.Errorf("finnhub: use yahoo for historical data")
}

func (p *FinnhubProvider) GetFundamentals(ctx context.Context, symbol string) (*marketdata.FundamentalData, error) {
	url := fmt.Sprintf("%s/stock/metric?symbol=%s&metric=all&token=%s", p.baseURL, symbol, p.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Metric struct {
			MarketCap            float64 `json:"marketCapitalization"`
			PERatio              float64 `json:"peNormalizedAnnual"`
			PEGRatio             float64 `json:"pegRatio"`
			EPS                  float64 `json:"epsNormalizedAnnual"`
			RevenueGrowthQoQ     float64 `json:"revenueGrowthQuarterlyYoy"`
			RevenueGrowthTTM     float64 `json:"revenueGrowthTTMYoy"`
			ProfitMargin         float64 `json:"netProfitMargin"`
			ROE                  float64 `json:"roeTTM"`
			DividendYield        float64 `json:"dividendYield"`
			DebtToEquity         float64 `json:"totalDebtToEquity"`
			GrossMargin          float64 `json:"grossMargin"`
			RevenueTTM           float64 `json:"revenueTTM"`
		} `json:"metric"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("finnhub decode fundamentals: %w", err)
	}

	m := result.Metric
	fd := &marketdata.FundamentalData{
		Symbol:        symbol,
		MarketCap:     m.MarketCap * 1e6,
		PERatio:       m.PERatio,
		PEGRatio:      m.PEGRatio,
		EPS:           m.EPS,
		RevenueGrowth: m.RevenueGrowthTTM / 100,
		ProfitMargin:  m.ProfitMargin / 100,
		ROE:           m.ROE / 100,
		DividendYield: m.DividendYield,
		DebtToEquity:  m.DebtToEquity,
	}

	return fd, nil
}

func (p *FinnhubProvider) GetTechnicalIndicators(ctx context.Context, symbol string) (*marketdata.TechnicalIndicators, error) {
	return nil, fmt.Errorf("finnhub: use yahoo for technical indicators")
}
