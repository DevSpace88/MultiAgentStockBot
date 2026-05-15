package devilsadvocate

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/llm"
	"github.com/sergejbarboskin/multiagentfinancebot/internal/marketdata"
)

type DebateTurn struct {
	Round     int    `json:"round"`
	Speaker   string `json:"speaker"`
	Arguments string `json:"arguments"`
}

type FactCheck struct {
	Claim      string `json:"claim"`
	Verdict    string `json:"verdict"`
	Evidence   string `json:"evidence"`
	Confidence float64 `json:"confidence"`
}

type DueDiligenceReport struct {
	Symbol      string       `json:"symbol"`
	BullCase    string       `json:"bull_case"`
	BearCase    string       `json:"bear_case"`
	FactChecks  []FactCheck  `json:"fact_checks"`
	DebateLog   []DebateTurn `json:"debate_log"`
	Verdict     string       `json:"verdict"`
	Confidence  float64      `json:"confidence"`
	RiskFactors []string     `json:"risk_factors"`
	Action      string       `json:"action"`
}

type DevilsAdvocate struct {
	llm          *llm.Router
	dataProvider marketdata.Provider
	maxRounds    int
	provider     string
}

func New(llmRouter *llm.Router, dataProvider marketdata.Provider, maxRounds int, provider string) *DevilsAdvocate {
	if maxRounds <= 0 {
		maxRounds = 3
	}
	return &DevilsAdvocate{
		llm:          llmRouter,
		dataProvider: dataProvider,
		maxRounds:    maxRounds,
		provider:     provider,
	}
}

func (d *DevilsAdvocate) Analyze(ctx context.Context, symbol string) (*DueDiligenceReport, error) {
	quote, err := d.dataProvider.GetQuote(ctx, symbol)
	if err != nil {
		return nil, err
	}

	fundamentals, _ := d.dataProvider.GetFundamentals(ctx, symbol)
	news, _ := d.dataProvider.GetHistorical(ctx, symbol, "1d", 30)

	fundJSON, _ := json.Marshal(fundamentals)
	newsSummary := fmt.Sprintf("Last 30 days: %d data points, current price $%.2f", len(news), quote.Price)

	bullSystem := `You are the BULL Agent. Your job is to find EVERY possible reason why this stock will go UP over the next 12 months.
Be passionate, thorough, and creative. Cite growth catalysts, competitive advantages, market trends, and positive signals.
Even if the stock looks bad, find the silver lining. You MUST make a compelling bull case.`

	bearSystem := `You are the BEAR Agent. Your job is to DESTROY the bull case and find EVERY reason why this stock will CRASH.
Look for: declining margins, increasing competition, regulatory risks, overvaluation, insider selling, accounting red flags.
Be ruthless and thorough. Challenge every bullish claim with counter-evidence.`

	factCheckSystem := `You are a Fact-Checker. Given a claim about a stock, verify it using the available data.
Return JSON with: claim, verdict (TRUE/PARTIALLY_TRUE/FALSE/UNVERIFIABLE), evidence, confidence (0-1).`

	refereeSystem := `You are the Referee/Schiedsrichter. You have watched a debate between a Bull and Bear analyst.
Evaluate the arguments objectively. Who made stronger points? Which arguments held up under scrutiny?
Produce a balanced, fair Due Diligence report.

Respond with JSON containing: symbol, bull_case (summary), bear_case (summary), verdict, confidence (0-1), risk_factors (array), action (BUY/SELL/HOLD).`

	var debateLog []DebateTurn

	contextData := fmt.Sprintf(`Symbol: %s
Current Price: $%.2f (Change: %.2f%%)
Fundamentals: %s
Technical Summary: %s`, symbol, quote.Price, quote.ChangePct, string(fundJSON), newsSummary)

	var bullArgs, bearArgs string

	for round := 1; round <= d.maxRounds; round++ {
		bullPrompt := fmt.Sprintf(`Round %d of %d.

Context: %s

%s

Make your bullish case. Be specific with numbers and catalysts.`, round, d.maxRounds, contextData, func() string {
			if bearArgs != "" {
				return fmt.Sprintf("The Bear Agent argued:\n%s\n\nNow counter their points.", bearArgs)
			}
			return "Open with your strongest bull arguments."
		}())

		bullResp, err := d.llm.Chat(ctx, d.provider, bullSystem, []llm.Message{{Role: "user", Content: bullPrompt}})
		if err != nil {
			bullResp = &llm.ChatResponse{Content: "Unable to generate bull case."}
		}
		bullArgs = bullResp.Content
		debateLog = append(debateLog, DebateTurn{Round: round, Speaker: "bull", Arguments: bullArgs})

		bearPrompt := fmt.Sprintf(`Round %d of %d.

Context: %s

The Bull Agent argues:
%s

Destroy their arguments. Find every flaw, risk, and counter-argument.`, round, d.maxRounds, contextData, bullArgs)

		bearResp, err := d.llm.Chat(ctx, d.provider, bearSystem, []llm.Message{{Role: "user", Content: bearPrompt}})
		if err != nil {
			bearResp, err = d.llm.Chat(ctx, "", bearSystem, []llm.Message{{Role: "user", Content: bearPrompt}})
			if err != nil {
				bearResp = &llm.ChatResponse{Content: "Unable to generate bear case."}
			}
		}
		bearArgs = bearResp.Content
		debateLog = append(debateLog, DebateTurn{Round: round, Speaker: "bear", Arguments: bearArgs})
	}

	var factChecks []FactCheck
	claims := extractClaims(bullArgs + "\n" + bearArgs)
	for _, claim := range claims {
		fcPrompt := fmt.Sprintf(`Verify this claim about %s (current price: $%.2f):
"%s"

Use available data to assess validity.`, symbol, quote.Price, claim)

		fcResp, err := d.llm.ChatJSON(ctx, d.provider, factCheckSystem, []llm.Message{{Role: "user", Content: fcPrompt}}, nil)
		if err != nil {
			continue
		}
		var fc FactCheck
		json.Unmarshal([]byte(fcResp.Content), &fc)
		factChecks = append(factChecks, fc)
	}

	refPrompt := fmt.Sprintf(`Here is the complete debate and fact-check for %s:

BULL ARGUMENTS:
%s

BEAR ARGUMENTS:
%s

FACT CHECKS:
%s

Now render your verdict.`, symbol, bullArgs, bearArgs, func() string {
		var fcStrs []string
		for _, fc := range factChecks {
			fcStrs = append(fcStrs, fmt.Sprintf("- [%s] %s (confidence: %.0f%%)", fc.Verdict, fc.Claim, fc.Confidence*100))
		}
		return strings.Join(fcStrs, "\n")
	}())

	refResp, err := d.llm.ChatJSON(ctx, d.provider, refereeSystem, []llm.Message{{Role: "user", Content: refPrompt}}, nil)
	if err != nil {
		return nil, fmt.Errorf("referee failed: %w", err)
	}

	var report DueDiligenceReport
	json.Unmarshal([]byte(refResp.Content), &report)
	report.Symbol = symbol
	report.DebateLog = debateLog
	report.FactChecks = factChecks
	report.BullCase = bullArgs
	report.BearCase = bearArgs

	return &report, nil
}

func extractClaims(text string) []string {
	sentences := strings.Split(text, ". ")
	var claims []string
	for i, s := range sentences {
		s = strings.TrimSpace(s)
		if len(s) > 30 && len(s) < 200 && i < 4 {
			claims = append(claims, s)
		}
	}
	if len(claims) > 3 {
		claims = claims[:3]
	}
	return claims
}
