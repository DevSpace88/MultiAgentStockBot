package combined

import (
	"context"
	"log"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
)

type CombinedProvider struct {
	primary   marketdata.Provider
	secondary marketdata.Provider
}

func NewCombinedProvider(primary, secondary marketdata.Provider) *CombinedProvider {
	return &CombinedProvider{primary: primary, secondary: secondary}
}

func (c *CombinedProvider) Name() string {
	return c.primary.Name() + "+" + c.secondary.Name()
}

func (c *CombinedProvider) GetQuote(ctx context.Context, symbol string) (*marketdata.Quote, error) {
	q, err := c.primary.GetQuote(ctx, symbol)
	if err == nil {
		return q, nil
	}
	log.Printf("GetQuote: %s failed (%v), trying %s", c.primary.Name(), err, c.secondary.Name())
	return c.secondary.GetQuote(ctx, symbol)
}

func (c *CombinedProvider) GetHistorical(ctx context.Context, symbol string, interval string, days int) ([]marketdata.HistoricalBar, error) {
	bars, err := c.primary.GetHistorical(ctx, symbol, interval, days)
	if err == nil {
		return bars, nil
	}
	log.Printf("GetHistorical: %s failed (%v), trying %s", c.primary.Name(), err, c.secondary.Name())
	return c.secondary.GetHistorical(ctx, symbol, interval, days)
}

func (c *CombinedProvider) GetFundamentals(ctx context.Context, symbol string) (*marketdata.FundamentalData, error) {
	fd, err := c.primary.GetFundamentals(ctx, symbol)
	if err == nil {
		return fd, nil
	}
	log.Printf("GetFundamentals: %s failed (%v), trying %s", c.primary.Name(), err, c.secondary.Name())
	return c.secondary.GetFundamentals(ctx, symbol)
}

func (c *CombinedProvider) GetTechnicalIndicators(ctx context.Context, symbol string) (*marketdata.TechnicalIndicators, error) {
	ti, err := c.primary.GetTechnicalIndicators(ctx, symbol)
	if err == nil {
		return ti, nil
	}
	log.Printf("GetTechnicalIndicators: %s failed (%v), trying %s", c.primary.Name(), err, c.secondary.Name())
	return c.secondary.GetTechnicalIndicators(ctx, symbol)
}
