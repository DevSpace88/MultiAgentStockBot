package marketdata

import (
	"context"
	"time"
)

type Quote struct {
	Symbol    string
	Price     float64
	Change    float64
	ChangePct float64
	Volume    int64
	High      float64
	Low       float64
	Open      float64
	PrevClose float64
	Timestamp time.Time
}

type HistoricalBar struct {
	Date     time.Time
	Open     float64
	High     float64
	Low      float64
	Close    float64
	Volume   int64
	AdjClose float64
}

type FundamentalData struct {
	Symbol          string
	MarketCap       float64
	PERatio         float64
	PEGRatio        float64
	EPS             float64
	RevenueGrowth   float64
	ProfitMargin    float64
	DebtToEquity    float64
	ROE             float64
	DividendYield   float64
	QuarterlyRevenue []float64
	QuarterlyEPS    []float64
}

type NewsItem struct {
	Title       string
	Summary     string
	URL         string
	Source      string
	PublishedAt time.Time
	Sentiment   float64
	Symbols     []string
	Category    string
}

type TechnicalIndicators struct {
	Symbol      string
	RSI         float64
	MACD        float64
	MACDSignal  float64
	SMA20       float64
	SMA50       float64
	SMA200      float64
	EMA12       float64
	EMA26       float64
	BollingerUp float64
	BollingerLo float64
	ATR         float64
	VWAP        float64
}

type Provider interface {
	Name() string
	GetQuote(ctx context.Context, symbol string) (*Quote, error)
	GetHistorical(ctx context.Context, symbol string, interval string, days int) ([]HistoricalBar, error)
	GetFundamentals(ctx context.Context, symbol string) (*FundamentalData, error)
	GetTechnicalIndicators(ctx context.Context, symbol string) (*TechnicalIndicators, error)
}

type NewsProvider interface {
	Name() string
	GetNews(ctx context.Context, symbols []string, limit int) ([]NewsItem, error)
	StreamNews(ctx context.Context, symbols []string) (<-chan NewsItem, error)
}
