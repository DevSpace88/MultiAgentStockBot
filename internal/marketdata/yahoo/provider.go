package yahoo

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
)

type Provider struct {
	httpClient *http.Client
}

func NewProvider() *Provider {
	return &Provider{
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (p *Provider) Name() string { return "yahoo_finance" }

func (p *Provider) GetQuote(ctx context.Context, symbol string) (*marketdata.Quote, error) {
	url := fmt.Sprintf("https://query1.finance.yahoo.com/v8/finance/chart/%s?interval=1d&range=1d", symbol)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "MultiAgentFinanceBot/1.0")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching quote: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yahoo API returned status %d", resp.StatusCode)
	}

	var data chartResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if len(data.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data returned for symbol %s", symbol)
	}

	result := data.Chart.Result[0]
	meta := result.Meta

	return &marketdata.Quote{
		Symbol:    symbol,
		Price:     meta.RegularMarketPrice,
		Change:    meta.RegularMarketPrice - meta.PreviousClose,
		ChangePct: safePercent(meta.RegularMarketPrice-meta.PreviousClose, meta.PreviousClose),
		PrevClose: meta.PreviousClose,
		Open:      safeFloatIndex(result.Indicators.Quote, 0, "open"),
		High:      safeFloatIndex(result.Indicators.Quote, 0, "high"),
		Low:       safeFloatIndex(result.Indicators.Quote, 0, "low"),
		Volume:    safeInt64Index(result.Indicators.Quote, 0, "volume"),
		Timestamp: time.Now(),
	}, nil
}

func (p *Provider) GetHistorical(ctx context.Context, symbol string, interval string, days int) ([]marketdata.HistoricalBar, error) {
	rangeStr := fmt.Sprintf("%dd", days)
	url := fmt.Sprintf("https://query1.finance.yahoo.com/v8/finance/chart/%s?interval=%s&range=%s", symbol, interval, rangeStr)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "MultiAgentFinanceBot/1.0")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching historical data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yahoo API returned status %d", resp.StatusCode)
	}

	var data chartResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if len(data.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data returned for symbol %s", symbol)
	}

	result := data.Chart.Result[0]
	timestamps := result.Timestamp
	quotes := result.Indicators.Quote
	if len(quotes) == 0 {
		return nil, fmt.Errorf("no quote data in response")
	}

	q := quotes[0]
	var bars []marketdata.HistoricalBar
	for i, ts := range timestamps {
		if i >= len(q.Open) || i >= len(q.High) || i >= len(q.Low) || i >= len(q.Close) || i >= len(q.Volume) {
			break
		}
		bars = append(bars, marketdata.HistoricalBar{
			Date:   time.Unix(ts, 0),
			Open:   q.Open[i],
			High:   q.High[i],
			Low:    q.Low[i],
			Close:  q.Close[i],
			Volume: int64(q.Volume[i]),
		})
	}

	return bars, nil
}

func (p *Provider) GetFundamentals(ctx context.Context, symbol string) (*marketdata.FundamentalData, error) {
	url := fmt.Sprintf("https://query1.finance.yahoo.com/v10/finance/quoteSummary/%s?modules=defaultKeyStatistics,financialData,earnings", symbol)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "MultiAgentFinanceBot/1.0")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching fundamentals: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yahoo API returned status %d for fundamentals", resp.StatusCode)
	}

	var summary map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&summary); err != nil {
		return nil, fmt.Errorf("decoding fundamentals: %w", err)
	}

	fd := &marketdata.FundamentalData{Symbol: symbol}
	extractFloat(summary, &fd.MarketCap, "quoteSummary", "result", 0, "defaultKeyStatistics", "marketCap", "raw")
	extractFloat(summary, &fd.PERatio, "quoteSummary", "result", 0, "defaultKeyStatistics", "forwardPE", "raw")
	extractFloat(summary, &fd.EPS, "quoteSummary", "result", 0, "defaultKeyStatistics", "forwardEps", "raw")
	extractFloat(summary, &fd.DebtToEquity, "quoteSummary", "result", 0, "financialData", "debtToEquity", "raw")
	extractFloat(summary, &fd.ROE, "quoteSummary", "result", 0, "financialData", "returnOnEquity", "raw")
	extractFloat(summary, &fd.ProfitMargin, "quoteSummary", "result", 0, "financialData", "profitMargins", "raw")

	return fd, nil
}

func (p *Provider) GetTechnicalIndicators(ctx context.Context, symbol string) (*marketdata.TechnicalIndicators, error) {
	bars, err := p.GetHistorical(ctx, symbol, "1d", 200)
	if err != nil {
		return nil, err
	}
	if len(bars) < 26 {
		return nil, fmt.Errorf("not enough historical data for technical analysis (need >= 26, got %d)", len(bars))
	}

	closes := make([]float64, len(bars))
	for i, b := range bars {
		closes[i] = b.Close
	}

	ti := &marketdata.TechnicalIndicators{Symbol: symbol}
	ti.SMA20 = sma(closes, 20)
	ti.SMA50 = sma(closes, 50)
	ti.SMA200 = sma(closes, 200)
	ti.EMA12 = ema(closes, 12)
	ti.EMA26 = ema(closes, 26)
	ti.MACD = ti.EMA12 - ti.EMA26
	ti.RSI = rsi(closes, 14)
	ti.ATR = atr(bars, 14)

	stdDev := bollingerStdDev(closes, 20)
	ti.BollingerUp = ti.SMA20 + 2*stdDev
	ti.BollingerLo = ti.SMA20 - 2*stdDev

	return ti, nil
}

func sma(data []float64, period int) float64 {
	if len(data) < period {
		return 0
	}
	sum := 0.0
	for i := len(data) - period; i < len(data); i++ {
		sum += data[i]
	}
	return sum / float64(period)
}

func ema(data []float64, period int) float64 {
	if len(data) < period {
		return 0
	}
	k := 2.0 / float64(period+1)
	ema := sma(data[:period], period)
	for i := period; i < len(data); i++ {
		ema = data[i]*k + ema*(1-k)
	}
	return ema
}

func rsi(data []float64, period int) float64 {
	if len(data) < period+1 {
		return 50
	}
	var gains, losses float64
	for i := len(data) - period; i < len(data); i++ {
		change := data[i] - data[i-1]
		if change > 0 {
			gains += change
		} else {
			losses -= change
		}
	}
	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)
	if avgLoss == 0 {
		return 100
	}
	rs := avgGain / avgLoss
	return 100 - 100/(1+rs)
}

func atr(bars []marketdata.HistoricalBar, period int) float64 {
	if len(bars) < period+1 {
		return 0
	}
	var sum float64
	for i := len(bars) - period; i < len(bars); i++ {
		tr := trueRange(bars[i], bars[i-1])
		sum += tr
	}
	return sum / float64(period)
}

func trueRange(current, previous marketdata.HistoricalBar) float64 {
	tr1 := current.High - current.Low
	tr2 := math.Abs(current.High - previous.Close)
	tr3 := math.Abs(current.Low - previous.Close)
	return math.Max(tr1, math.Max(tr2, tr3))
}

func bollingerStdDev(data []float64, period int) float64 {
	if len(data) < period {
		return 0
	}
	subset := data[len(data)-period:]
	mean := sma(data, period)
	var sum float64
	for _, v := range subset {
		sum += (v - mean) * (v - mean)
	}
	return math.Sqrt(sum / float64(period))
}

func safePercent(change, base float64) float64 {
	if base == 0 {
		return 0
	}
	return math.Round(change/base*10000) / 100
}

func safeFloatIndex(quotes []quoteData, idx int, field string) float64 {
	if len(quotes) == 0 {
		return 0
	}
	q := quotes[0]
	var slice []float64
	switch field {
	case "open":
		slice = q.Open
	case "high":
		slice = q.High
	case "low":
		slice = q.Low
	case "close":
		slice = q.Close
	default:
		return 0
	}
	if len(slice) == 0 {
		return 0
	}
	return slice[len(slice)-1]
}

func safeInt64Index(quotes []quoteData, idx int, field string) int64 {
	return int64(safeFloatIndex(quotes, idx, field))
}

func extractFloat(data map[string]any, target *float64, path ...any) {
	current := any(data)
	for _, p := range path {
		switch v := current.(type) {
		case map[string]any:
			key, ok := p.(string)
			if !ok {
				return
			}
			current, ok = v[key]
			if !ok {
				return
			}
		case []any:
			var idx int
			switch pi := p.(type) {
			case int:
				idx = pi
			case string:
				var err error
				idx, err = strconv.Atoi(pi)
				if err != nil {
					return
				}
			default:
				return
			}
			if idx >= len(v) {
				return
			}
			current = v[idx]
		default:
			return
		}
	}
	if f, ok := current.(float64); ok {
		*target = f
	}
}

type chartResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				RegularMarketPrice float64 `json:"regularMarketPrice"`
				PreviousClose      float64 `json:"previousClose"`
			} `json:"meta"`
			Timestamp   []int64      `json:"timestamp"`
			Indicators  struct {
				Quote []quoteData `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
	} `json:"chart"`
}

type quoteData struct {
	Open   []float64 `json:"open"`
	High   []float64 `json:"high"`
	Low    []float64 `json:"low"`
	Close  []float64 `json:"close"`
	Volume []float64 `json:"volume"`
}

func SanitizeSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}
