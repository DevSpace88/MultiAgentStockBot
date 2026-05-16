package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/DevSpace88/multiagentfinancebot/internal/llm"
	"github.com/DevSpace88/multiagentfinancebot/internal/marketdata/yahoo"
	"github.com/DevSpace88/multiagentfinancebot/internal/multiagent/orchestrator"
	"github.com/DevSpace88/multiagentfinancebot/internal/report"
)

type Handler struct {
	orch   *orchestrator.Orchestrator
	llm    *llm.Router
	ctx    context.Context
}

func NewHandler(orch *orchestrator.Orchestrator, llmRouter *llm.Router) *Handler {
	return &Handler{
		orch: orch,
		llm:  llmRouter,
		ctx:  context.Background(),
	}
}

type AnalyzeRequest struct {
	Symbol     string `json:"symbol"`
	Provider   string `json:"provider,omitempty"`
	MaxRounds  int    `json:"max_rounds,omitempty"`
	Transcript string `json:"transcript,omitempty"`
}

type TradeRequest struct {
	Symbol string  `json:"symbol"`
	Shares float64 `json:"shares"`
	Reason string  `json:"reason,omitempty"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
		"providers": h.llm.Available(),
	})
}

func (h *Handler) Providers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"providers": h.llm.Available(),
	})
}

func (h *Handler) HedgeFund(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}

	result, err := h.orch.RunStrategy(h.ctx, orchestrator.StrategyHedgeFund, yahoo.SanitizeSymbol(req.Symbol))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"strategy": "hedgefund",
		"symbol":   req.Symbol,
		"result":   json.RawMessage(result),
	})
}

func (h *Handler) DevilsAdvocate(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}

	result, err := h.orch.RunStrategy(h.ctx, orchestrator.StrategyDevilsAdv, yahoo.SanitizeSymbol(req.Symbol))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"strategy": "devilsadvocate",
		"symbol":   req.Symbol,
		"result":   json.RawMessage(result),
	})
}

func (h *Handler) SupplyChain(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}

	result, err := h.orch.RunStrategy(h.ctx, orchestrator.StrategySupplyChain, yahoo.SanitizeSymbol(req.Symbol))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"strategy": "supplychain",
		"symbol":   req.Symbol,
		"result":   json.RawMessage(result),
	})
}

func (h *Handler) Earnings(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}
	if req.Transcript == "" {
		writeError(w, http.StatusBadRequest, "transcript is required")
		return
	}

	result, err := h.orch.RunEarningsAnalysis(h.ctx, yahoo.SanitizeSymbol(req.Symbol), req.Transcript)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"strategy": "earnings",
		"symbol":   req.Symbol,
		"result":   json.RawMessage(result),
	})
}

func (h *Handler) Mega(w http.ResponseWriter, r *http.Request) {
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required")
		return
	}

	result, err := h.orch.RunStrategy(h.ctx, orchestrator.StrategyMega, yahoo.SanitizeSymbol(req.Symbol))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"strategy": "mega",
		"symbol":   req.Symbol,
		"result":   result,
	})
}

func (h *Handler) Quote(w http.ResponseWriter, r *http.Request) {
	symbol := extractSymbol(r.URL.Path, "/api/v1/market/quote/")
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required in path")
		return
	}

	dp := h.orch.GetDataProvider()
	quote, err := dp.GetQuote(h.ctx, symbol)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, quote)
}

func (h *Handler) Fundamentals(w http.ResponseWriter, r *http.Request) {
	symbol := extractSymbol(r.URL.Path, "/api/v1/market/fundamentals/")
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required in path")
		return
	}

	dp := h.orch.GetDataProvider()
	fd, err := dp.GetFundamentals(h.ctx, symbol)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, fd)
}

func (h *Handler) Technicals(w http.ResponseWriter, r *http.Request) {
	symbol := extractSymbol(r.URL.Path, "/api/v1/market/technicals/")
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required in path")
		return
	}

	dp := h.orch.GetDataProvider()
	ti, err := dp.GetTechnicalIndicators(h.ctx, symbol)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ti)
}

func (h *Handler) Portfolio(w http.ResponseWriter, r *http.Request) {
	port := h.orch.GetPortfolio()
	dp := h.orch.GetDataProvider()
	positions := port.GetPositions()
	prices := make(map[string]float64)
	for sym := range positions {
		if q, err := dp.GetQuote(h.ctx, sym); err == nil {
			prices[sym] = q.Price
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"cash":         port.GetCash(),
		"initial_cash": port.InitialCash,
		"positions":    port.GetPositions(),
		"trades":       port.GetTrades(),
		"total_value":  port.GetTotalValue(prices),
		"pnl":          port.GetPnL(prices),
		"summary":      port.Summary(prices),
	})
}

func (h *Handler) Buy(w http.ResponseWriter, r *http.Request) {
	var req TradeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" || req.Shares <= 0 {
		writeError(w, http.StatusBadRequest, "symbol and shares > 0 are required")
		return
	}

	port := h.orch.GetPortfolio()
	dp := h.orch.GetDataProvider()
	sym := yahoo.SanitizeSymbol(req.Symbol)

	quote, err := dp.GetQuote(h.ctx, sym)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("quote error: %v", err))
		return
	}

	reason := req.Reason
	if reason == "" {
		reason = "api trade"
	}

	trade, err := port.Buy(sym, req.Shares, quote.Price, reason, "api")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, trade)
}

func (h *Handler) Sell(w http.ResponseWriter, r *http.Request) {
	var req TradeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Symbol == "" || req.Shares <= 0 {
		writeError(w, http.StatusBadRequest, "symbol and shares > 0 are required")
		return
	}

	port := h.orch.GetPortfolio()
	dp := h.orch.GetDataProvider()
	sym := yahoo.SanitizeSymbol(req.Symbol)

	quote, err := dp.GetQuote(h.ctx, sym)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("quote error: %v", err))
		return
	}

	reason := req.Reason
	if reason == "" {
		reason = "api trade"
	}

	trade, err := port.Sell(sym, req.Shares, quote.Price, reason, "api")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, trade)
}

func (h *Handler) Report(w http.ResponseWriter, r *http.Request) {
	symbol := extractSymbol(r.URL.Path, "/api/v1/report/")
	if symbol == "" {
		writeError(w, http.StatusBadRequest, "symbol is required in path")
		return
	}

	data := h.orch.GenerateReportData(h.ctx, symbol)

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=report_%s.pdf", symbol))

	if err := report.GenerateWriter(data, w); err != nil {
		log.Printf("report generation failed for %s: %v", symbol, err)
	}
}

func extractSymbol(path, prefix string) string {
	symbol := strings.TrimPrefix(path, prefix)
	symbol = strings.TrimSuffix(symbol, "/")
	return yahoo.SanitizeSymbol(symbol)
}
