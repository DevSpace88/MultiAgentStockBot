package alphavantage

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
)

type Provider struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

func NewProvider(apiKey string) *Provider {
	return &Provider{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    "https://www.alphavantage.co/query",
	}
}

func (p *Provider) Name() string { return "alpha_vantage" }

func (p *Provider) GetQuote(ctx context.Context, symbol string) (*marketdata.Quote, error) {
	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", p.baseURL, symbol, p.apiKey)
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
		GlobalQuote struct {
			Symbol        string `json:"01. symbol"`
			Open          string `json:"02. open"`
			High          string `json:"03. high"`
			Low           string `json:"04. low"`
			Price         string `json:"05. price"`
			Volume        string `json:"06. volume"`
			PrevClose     string `json:"08. previous close"`
			Change        string `json:"09. change"`
			ChangePercent string `json:"10. change percent"`
		} `json:"Global Quote"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	gq := result.GlobalQuote
	return &marketdata.Quote{
		Symbol:    symbol,
		Price:     parseFloat(gq.Price),
		Change:    parseFloat(gq.Change),
		ChangePct: parseFloat(strings.TrimSuffix(gq.ChangePercent, "%")),
		Open:      parseFloat(gq.Open),
		High:      parseFloat(gq.High),
		Low:       parseFloat(gq.Low),
		Volume:    int64(parseFloat(gq.Volume)),
		PrevClose: parseFloat(gq.PrevClose),
		Timestamp: time.Now(),
	}, nil
}

func (p *Provider) GetHistorical(ctx context.Context, symbol string, interval string, days int) ([]marketdata.HistoricalBar, error) {
	function := "TIME_SERIES_DAILY"
	url := fmt.Sprintf("%s?function=%s&symbol=%s&outputsize=compact&apikey=%s", p.baseURL, function, symbol, p.apiKey)
	if interval == "1h" || interval == "15m" {
		function = "TIME_SERIES_INTRADAY"
		url = fmt.Sprintf("%s?function=%s&symbol=%s&interval=%s&outputsize=compact&apikey=%s", p.baseURL, function, symbol, interval, p.apiKey)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	var timeSeriesKey string
	for k := range raw {
		if k != "Meta Data" {
			timeSeriesKey = k
			break
		}
	}
	if timeSeriesKey == "" {
		return nil, fmt.Errorf("no time series data in response")
	}

	ts, ok := raw[timeSeriesKey].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid time series format")
	}

	var bars []marketdata.HistoricalBar
	for dateStr, entry := range ts {
		entryMap, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		t, _ := time.Parse("2006-01-02", dateStr)
		bars = append(bars, marketdata.HistoricalBar{
			Date:   t,
			Open:   getFloat(entryMap, "1. open"),
			High:   getFloat(entryMap, "2. high"),
			Low:    getFloat(entryMap, "3. low"),
			Close:  getFloat(entryMap, "4. close"),
			Volume: int64(getFloat(entryMap, "5. volume")),
		})
	}

	return bars, nil
}

func (p *Provider) GetFundamentals(ctx context.Context, symbol string) (*marketdata.FundamentalData, error) {
	url := fmt.Sprintf("%s?function=OVERVIEW&symbol=%s&apikey=%s", p.baseURL, symbol, p.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	fd := &marketdata.FundamentalData{Symbol: symbol}
	fd.MarketCap = getFloat(data, "MarketCapitalization")
	fd.PERatio = getFloat(data, "PERatio")
	fd.PEGRatio = getFloat(data, "PEGRatio")
	fd.EPS = getFloat(data, "EPS")
	fd.DividendYield = getFloat(data, "DividendYield")
	fd.ProfitMargin = getFloat(data, "ProfitMargin")
	fd.ROE = getFloat(data, "ReturnOnEquityTTM")
	fd.DebtToEquity = getFloat(data, "DebtToEquityRatio")

	return fd, nil
}

func (p *Provider) GetTechnicalIndicators(ctx context.Context, symbol string) (*marketdata.TechnicalIndicators, error) {
	rsiURL := fmt.Sprintf("%s?function=RSI&symbol=%s&interval=daily&time_period=14&series_type=close&apikey=%s", p.baseURL, symbol, p.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, rsiURL, nil)
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rsiData map[string]any
	json.NewDecoder(resp.Body).Decode(&rsiData)

	ti := &marketdata.TechnicalIndicators{Symbol: symbol}
	for k, v := range rsiData {
		if strings.Contains(k, "Technical Analysis") {
			if ts, ok := v.(map[string]any); ok {
				for _, entry := range ts {
					if em, ok := entry.(map[string]any); ok {
						ti.RSI = getFloat(em, "RSI")
						break
					}
				}
			}
		}
	}

	return ti, nil
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func getFloat(m map[string]any, key string) float64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case string:
		return parseFloat(val)
	default:
		return 0
	}
}
