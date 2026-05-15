package news

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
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

func (p *FinnhubProvider) GetNews(ctx context.Context, symbols []string, limit int) ([]marketdata.NewsItem, error) {
	now := time.Now()
	from := now.AddDate(0, 0, -7).Format("2006-01-02")
	to := now.Format("2006-01-02")

	url := fmt.Sprintf("%s/company-news?symbol=%s&from=%s&to=%s&token=%s",
		p.baseURL, symbols[0], from, to, p.apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var articles []struct {
		Category string `json:"category"`
		Datetime int64  `json:"datetime"`
		Headline string `json:"headline"`
		ID       int    `json:"id"`
		Image    string `json:"image"`
		Related  string `json:"related"`
		Source   string `json:"source"`
		Summary  string `json:"summary"`
		URL      string `json:"url"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&articles); err != nil {
		return nil, err
	}

	var items []marketdata.NewsItem
	for i, a := range articles {
		if i >= limit {
			break
		}
		items = append(items, marketdata.NewsItem{
			Title:       a.Headline,
			Summary:     a.Summary,
			URL:         a.URL,
			Source:      a.Source,
			PublishedAt: time.Unix(a.Datetime, 0),
			Symbols:     parseSymbols(a.Related),
			Category:    a.Category,
		})
	}

	return items, nil
}

func (p *FinnhubProvider) StreamNews(ctx context.Context, symbols []string) (<-chan marketdata.NewsItem, error) {
	ch := make(chan marketdata.NewsItem, 100)

	go func() {
		defer close(ch)
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		var lastTimestamp int64
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				items, err := p.GetNews(ctx, symbols, 20)
				if err != nil {
					continue
				}
				for _, item := range items {
					if item.PublishedAt.Unix() > lastTimestamp {
						lastTimestamp = item.PublishedAt.Unix()
						select {
						case ch <- item:
						default:
						}
					}
				}
			}
		}
	}()

	return ch, nil
}

func parseSymbols(related string) []string {
	parts := strings.Split(related, ",")
	var symbols []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			symbols = append(symbols, p)
		}
	}
	return symbols
}
