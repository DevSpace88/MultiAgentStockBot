package report

import "github.com/DevSpace88/multiagentfinancebot/internal/marketdata"

type ReportData struct {
	Symbol       string
	GeneratedAt  string
	Quote        *marketdata.Quote
	Fundamentals *marketdata.FundamentalData
	Technicals   *marketdata.TechnicalIndicators
	HedgeFund    *HedgeFundResult
	DevilsAdv    *DevilsAdvResult
	HedgeFundErr string
	DevilsAdvErr string
}

type HedgeFundResult struct {
	Symbol     string
	Action     string
	Confidence float64
	Reasoning  string
	Reports    []AgentReport
}

type AgentReport struct {
	Agent      string
	Symbol     string
	Signal     string
	Confidence float64
	Summary    string
	Details    string
}

type DevilsAdvResult struct {
	Symbol      string
	BullCase    string
	BearCase    string
	FactChecks  []FactCheckResult
	Verdict     string
	Confidence  float64
	RiskFactors []string
	Action      string
}

type FactCheckResult struct {
	Claim      string
	Verdict    string
	Evidence   string
	Confidence float64
}
