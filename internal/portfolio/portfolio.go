package portfolio

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sync"
	"time"
)

type Position struct {
	Symbol    string    `json:"symbol"`
	Shares    float64   `json:"shares"`
	AvgCost   float64   `json:"avg_cost"`
	OpenDate  time.Time `json:"open_date"`
	Side      string    `json:"side"`
}

type Trade struct {
	ID        string    `json:"id"`
	Symbol    string    `json:"symbol"`
	Side      string    `json:"side"`
	Shares    float64   `json:"shares"`
	Price     float64   `json:"price"`
	Timestamp time.Time `json:"timestamp"`
	PnL       float64   `json:"pnl,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Strategy  string    `json:"strategy,omitempty"`
}

type Portfolio struct {
	mu          sync.RWMutex
	Cash        float64            `json:"cash"`
	Positions   map[string]*Position `json:"positions"`
	Trades      []Trade            `json:"trades"`
	InitialCash float64            `json:"initial_cash"`
	CreatedAt   time.Time          `json:"created_at"`
	filePath    string
}

func New(initialCash float64, filePath string) *Portfolio {
	p := &Portfolio{
		Cash:        initialCash,
		InitialCash: initialCash,
		Positions:   make(map[string]*Position),
		Trades:      []Trade{},
		CreatedAt:   time.Now(),
		filePath:    filePath,
	}
	if filePath != "" {
		p.load()
	}
	return p
}

func (p *Portfolio) Buy(symbol string, shares, price float64, reason, strategy string) (*Trade, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	cost := shares * price
	if cost > p.Cash {
		return nil, fmt.Errorf("insufficient funds: need %.2f, have %.2f", cost, p.Cash)
	}

	p.Cash -= cost

	pos, exists := p.Positions[symbol]
	if exists {
		totalShares := pos.Shares + shares
		pos.AvgCost = (pos.AvgCost*pos.Shares + price*shares) / totalShares
		pos.Shares = totalShares
	} else {
		p.Positions[symbol] = &Position{
			Symbol:   symbol,
			Shares:   shares,
			AvgCost:  price,
			OpenDate: time.Now(),
			Side:     "long",
		}
	}

	trade := Trade{
		ID:        fmt.Sprintf("T%d", time.Now().UnixNano()),
		Symbol:    symbol,
		Side:      "buy",
		Shares:    shares,
		Price:     price,
		Timestamp: time.Now(),
		Reason:    reason,
		Strategy:  strategy,
	}
	p.Trades = append(p.Trades, trade)
	p.save()

	return &trade, nil
}

func (p *Portfolio) Sell(symbol string, shares, price float64, reason, strategy string) (*Trade, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	pos, exists := p.Positions[symbol]
	if !exists || pos.Shares < shares {
		return nil, fmt.Errorf("insufficient shares: have %.2f of %s, want to sell %.2f", pos.Shares, symbol, shares)
	}

	pnl := (price - pos.AvgCost) * shares
	p.Cash += shares * price
	pos.Shares -= shares

	if pos.Shares < 0.0001 {
		delete(p.Positions, symbol)
	}

	trade := Trade{
		ID:        fmt.Sprintf("T%d", time.Now().UnixNano()),
		Symbol:    symbol,
		Side:      "sell",
		Shares:    shares,
		Price:     price,
		Timestamp: time.Now(),
		PnL:       math.Round(pnl*100) / 100,
		Reason:    reason,
		Strategy:  strategy,
	}
	p.Trades = append(p.Trades, trade)
	p.save()

	return &trade, nil
}

func (p *Portfolio) Short(symbol string, shares, price float64, reason, strategy string) (*Trade, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	margin := shares * price * 0.5
	if margin > p.Cash {
		return nil, fmt.Errorf("insufficient margin: need %.2f, have %.2f", margin, p.Cash)
	}

	p.Cash -= margin

	p.Positions[symbol] = &Position{
		Symbol:   symbol,
		Shares:   shares,
		AvgCost:  price,
		OpenDate: time.Now(),
		Side:     "short",
	}

	trade := Trade{
		ID:        fmt.Sprintf("T%d", time.Now().UnixNano()),
		Symbol:    symbol,
		Side:      "short",
		Shares:    shares,
		Price:     price,
		Timestamp: time.Now(),
		Reason:    reason,
		Strategy:  strategy,
	}
	p.Trades = append(p.Trades, trade)
	p.save()

	return &trade, nil
}

func (p *Portfolio) Cover(symbol string, shares, price float64, reason, strategy string) (*Trade, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	pos, exists := p.Positions[symbol]
	if !exists || pos.Side != "short" {
		return nil, fmt.Errorf("no short position for %s", symbol)
	}

	pnl := (pos.AvgCost - price) * shares
	margin := pos.AvgCost * math.Min(shares, pos.Shares) * 0.5
	p.Cash += margin + pnl
	pos.Shares -= shares

	if pos.Shares < 0.0001 {
		delete(p.Positions, symbol)
	}

	trade := Trade{
		ID:        fmt.Sprintf("T%d", time.Now().UnixNano()),
		Symbol:    symbol,
		Side:      "cover",
		Shares:    shares,
		Price:     price,
		Timestamp: time.Now(),
		PnL:       math.Round(pnl*100) / 100,
		Reason:    reason,
		Strategy:  strategy,
	}
	p.Trades = append(p.Trades, trade)
	p.save()

	return &trade, nil
}

func (p *Portfolio) GetPositions() map[string]*Position {
	p.mu.RLock()
	defer p.mu.RUnlock()
	result := make(map[string]*Position, len(p.Positions))
	for k, v := range p.Positions {
		cp := *v
		result[k] = &cp
	}
	return result
}

func (p *Portfolio) GetTrades() []Trade {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return append([]Trade{}, p.Trades...)
}

func (p *Portfolio) GetCash() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash
}

func (p *Portfolio) GetTotalValue(currentPrices map[string]float64) float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	total := p.Cash
	for symbol, pos := range p.Positions {
		if price, ok := currentPrices[symbol]; ok {
			if pos.Side == "long" {
				total += pos.Shares * price
			} else {
				total += pos.AvgCost*pos.Shares - (price-pos.AvgCost)*pos.Shares
			}
		} else {
			total += pos.Shares * pos.AvgCost
		}
	}
	return total
}

func (p *Portfolio) GetPnL(currentPrices map[string]float64) float64 {
	return p.GetTotalValue(currentPrices) - p.InitialCash
}

func (p *Portfolio) Summary(currentPrices map[string]float64) string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	totalValue := p.Cash
	result := fmt.Sprintf("=== Portfolio Summary ===\n")
	result += fmt.Sprintf("Cash:      $%.2f\n", p.Cash)

	if len(p.Positions) > 0 {
		result += "\nPositions:\n"
		for symbol, pos := range p.Positions {
			currentPrice := pos.AvgCost
			if price, ok := currentPrices[symbol]; ok {
				currentPrice = price
			}
			marketVal := pos.Shares * currentPrice
			var pnl float64
			if pos.Side == "long" {
				pnl = (currentPrice - pos.AvgCost) * pos.Shares
			} else {
				pnl = (pos.AvgCost - currentPrice) * pos.Shares
			}
			totalValue += marketVal
			result += fmt.Sprintf("  %s: %.2f shares @ $%.2f (avg) | MV: $%.2f | P&L: $%.2f [%s]\n",
				symbol, pos.Shares, pos.AvgCost, marketVal, pnl, pos.Side)
		}
	}

	totalPnL := totalValue - p.InitialCash
	pctReturn := totalPnL / p.InitialCash * 100
	result += fmt.Sprintf("\nTotal Value:  $%.2f\n", totalValue)
	result += fmt.Sprintf("Total P&L:    $%.2f (%.2f%%)\n", totalPnL, pctReturn)
	result += fmt.Sprintf("Trades:       %d\n", len(p.Trades))

	return result
}

func (p *Portfolio) save() {
	if p.filePath == "" {
		return
	}
	data, _ := json.MarshalIndent(p, "", "  ")
	os.WriteFile(p.filePath, data, 0600)
}

func (p *Portfolio) load() {
	data, err := os.ReadFile(p.filePath)
	if err != nil {
		return
	}
	json.Unmarshal(data, p)
}
