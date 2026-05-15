package earningscall

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/llm"
)

type TranscriptSegment struct {
	Speaker    string `json:"speaker"`
	Text       string `json:"text"`
	Timestamp  string `json:"timestamp"`
	SegmentType string `json:"segment_type"`
}

type BSFilterResult struct {
	Quote         string  `json:"quote"`
	FilterLevel   string  `json:"filter_level"`
	WhatWasSaid   string  `json:"what_was_said"`
	WhatItMeans   string  `json:"what_it_means"`
	EvasionScore  float64 `json:"evasion_score"`
	Category      string  `json:"category"`
}

type GuidanceData struct {
	Metric    string  `json:"metric"`
	Value     string  `json:"value"`
	Period    string  `json:"period"`
	Confidence float64 `json:"confidence"`
}

type LiveAlert struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Symbol    string    `json:"symbol"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
}

type EarningsAnalysis struct {
	Symbol         string           `json:"symbol"`
	BSFilters      []BSFilterResult `json:"bs_filters"`
	Guidance       []GuidanceData   `json:"guidance"`
	Alerts         []LiveAlert      `json:"alerts"`
	OverallTone    string           `json:"overall_tone"`
	CEOConfidence  float64          `json:"ceo_confidence"`
	KeyTakeaways   []string         `json:"key_takeaways"`
	SentimentScore float64          `json:"sentiment_score"`
}

type Analyzer struct {
	llm      *llm.Router
	provider string
}

func NewAnalyzer(llmRouter *llm.Router, provider string) *Analyzer {
	return &Analyzer{llm: llmRouter, provider: provider}
}

func (a *Analyzer) AnalyzeTranscript(ctx context.Context, symbol string, transcript string) (*EarningsAnalysis, error) {
	segments := a.chunkTranscript(transcript)

	bsCh := make(chan []BSFilterResult, 1)
	guidanceCh := make(chan []GuidanceData, 1)
	alertCh := make(chan []LiveAlert, 1)

	go func() {
		filters, _ := a.runBSFilter(ctx, symbol, segments)
		bsCh <- filters
	}()

	go func() {
		guidance, _ := a.extractGuidance(ctx, symbol, transcript)
		guidanceCh <- guidance
	}()

	go func() {
		alerts := a.generateAlerts(ctx, symbol, transcript)
		alertCh <- alerts
	}()

	analysis := &EarningsAnalysis{
		Symbol:    symbol,
		BSFilters: <-bsCh,
		Guidance:  <-guidanceCh,
		Alerts:    <-alertCh,
	}

	analysis.OverallTone, analysis.CEOConfidence, analysis.KeyTakeaways, analysis.SentimentScore = a.summarizeCall(ctx, symbol, transcript, analysis.BSFilters)

	return analysis, nil
}

func (a *Analyzer) ProcessLiveSegment(ctx context.Context, symbol string, segment TranscriptSegment) (*EarningsAnalysis, error) {
	var results []BSFilterResult
	var alerts []LiveAlert

	bsSystem := `You are a "Bullshit Filter" for earnings calls. The CEO or executive is answering questions.
Analyze their response for:
1. Evasive language (deflecting, pivoting, non-answers)
2. PR speak and corporate jargon that obscures meaning
3. Hesitation markers (qualifiers, hedging)
4. What they're NOT saying (omissions)

For each flagged statement, return JSON: { "quote": "...", "filter_level": "RED/YELLOW/GREEN", "what_was_said": "...", "what_it_means": "...", "evasion_score": 0.0-1.0, "category": "evasion/hedging/jargon/deflection/omission" }`

	prompt := fmt.Sprintf(`Analyze this earnings call segment:

Speaker: %s (%s)
Text: "%s"

Flag any suspicious or evasive statements. Return a JSON array of flagged items.`,
		segment.Speaker, segment.SegmentType, segment.Text)

	resp, err := a.llm.ChatJSON(ctx, a.provider, bsSystem, []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = a.llm.ChatJSON(ctx, "", bsSystem, []llm.Message{{Role: "user", Content: prompt}}, nil)
	}
	if err == nil {
		json.Unmarshal([]byte(resp.Content), &results)
	}

	for _, r := range results {
		if r.EvasionScore > 0.6 {
			alerts = append(alerts, LiveAlert{
				Type:      "evasion",
				Timestamp: time.Now(),
				Symbol:    symbol,
				Message:   fmt.Sprintf("CEO/Speaker appears evasive: %s\nTranslation: %s", r.WhatWasSaid, r.WhatItMeans),
				Severity:  "HIGH",
			})
		}
	}

	return &EarningsAnalysis{
		Symbol:    symbol,
		BSFilters: results,
		Alerts:    alerts,
	}, nil
}

func (a *Analyzer) chunkTranscript(transcript string) []TranscriptSegment {
	lines := strings.Split(transcript, "\n")
	var segments []TranscriptSegment
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		speaker := "Unknown"
		text := line
		if len(parts) == 2 {
			speaker = strings.TrimSpace(parts[0])
			text = strings.TrimSpace(parts[1])
		}
		segType := "statement"
		if strings.Contains(strings.ToLower(text), "?") {
			segType = "qa"
		}
		segments = append(segments, TranscriptSegment{
			Speaker:     speaker,
			Text:        text,
			SegmentType: segType,
		})
	}
	return segments
}

func (a *Analyzer) runBSFilter(ctx context.Context, symbol string, segments []TranscriptSegment) ([]BSFilterResult, error) {
	var qaSegments []TranscriptSegment
	for _, seg := range segments {
		if seg.SegmentType == "qa" || strings.Contains(strings.ToLower(seg.Speaker), "ceo") {
			qaSegments = append(qaSegments, seg)
		}
	}

	if len(qaSegments) == 0 {
		return nil, nil
	}

	var texts []string
	for _, seg := range qaSegments {
		texts = append(texts, fmt.Sprintf("[%s]: %s", seg.Speaker, seg.Text))
	}

	system := `You are the "Bullshit Filter Agent" for earnings calls. Analyze CEO/executive responses during Q&A for:
- Evasive language, deflecting, pivoting
- PR speak and corporate jargon
- Hesitation, hedging, qualifiers
- Omissions (what they're NOT saying)

Return a JSON array of flagged items, each with: quote, filter_level (RED/YELLOW/GREEN), what_was_said, what_it_means, evasion_score (0-1), category (evasion/hedging/jargon/deflection/omission).`

	prompt := fmt.Sprintf(`Analyze this earnings call Q&A for %s:

%s`, symbol, strings.Join(texts, "\n"))

	resp, err := a.llm.ChatJSON(ctx, a.provider, system, []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		return nil, err
	}

	var results []BSFilterResult
	json.Unmarshal([]byte(resp.Content), &results)
	return results, nil
}

func (a *Analyzer) extractGuidance(ctx context.Context, symbol, transcript string) ([]GuidanceData, error) {
	system := `You are a Guidance Extractor. Extract ONLY concrete numbers and guidance from this earnings call.
Look for: revenue guidance, EPS guidance, margin targets, capex plans, hiring plans, product timelines.
Return a JSON array with: metric, value, period, confidence (0-1).`

	prompt := fmt.Sprintf(`Extract forward guidance from this earnings call for %s:

%s`, symbol, transcript)

	resp, err := a.llm.ChatJSON(ctx, a.provider, system, []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = a.llm.ChatJSON(ctx, "", system, []llm.Message{{Role: "user", Content: prompt}}, nil)
		if err != nil {
			return nil, err
		}
	}

	var guidance []GuidanceData
	json.Unmarshal([]byte(resp.Content), &guidance)
	return guidance, nil
}

func (a *Analyzer) generateAlerts(ctx context.Context, symbol, transcript string) []LiveAlert {
	system := `You are an Alert Generator for an earnings call monitoring system.
Given the transcript, identify critical moments that warrant immediate alerts.
Return a JSON array with: type (evasion/miss/revenue_positive/guidance_change/risk_warning), message, severity (CRITICAL/HIGH/MEDIUM).`

	prompt := fmt.Sprintf(`Generate alerts from this earnings call for %s:

%s`, symbol, transcript)

	resp, err := a.llm.ChatJSON(ctx, a.provider, system, []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		resp, err = a.llm.ChatJSON(ctx, "", system, []llm.Message{{Role: "user", Content: prompt}}, nil)
		if err != nil {
			return nil
		}
	}

	var rawAlerts []struct {
		Type     string `json:"type"`
		Message  string `json:"message"`
		Severity string `json:"severity"`
	}
	json.Unmarshal([]byte(resp.Content), &rawAlerts)

	var alerts []LiveAlert
	for _, ra := range rawAlerts {
		alerts = append(alerts, LiveAlert{
			Type:      ra.Type,
			Timestamp: time.Now(),
			Symbol:    symbol,
			Message:   ra.Message,
			Severity:  ra.Severity,
		})
	}
	return alerts
}

func (a *Analyzer) summarizeCall(ctx context.Context, symbol, transcript string, bsFilters []BSFilterResult) (string, float64, []string, float64) {
	var bsSummary []string
	for _, f := range bsFilters {
		bsSummary = append(bsSummary, fmt.Sprintf("[%s] %s -> %s", f.FilterLevel, f.WhatWasSaid, f.WhatItMeans))
	}

	system := `You are an Earnings Call Summarizer. Provide:
1. Overall tone (BULLISH/NEUTRAL/BEARISH)
2. CEO confidence level (0-1)
3. Key takeaways (array of strings)
4. Overall sentiment score (0-1, where 1 = very bullish)

Return as JSON: { "tone": "...", "ceo_confidence": 0.0, "key_takeaways": [...], "sentiment_score": 0.0 }`

	prompt := fmt.Sprintf(`Summarize this earnings call for %s.

Transcript (first 3000 chars):
%.3000s

Bullshit Filter Results:
%s`, symbol, transcript, strings.Join(bsSummary, "\n"))

	resp, err := a.llm.ChatJSON(ctx, a.provider, system, []llm.Message{{Role: "user", Content: prompt}}, nil)
	if err != nil {
		return "NEUTRAL", 0.5, []string{"Summary unavailable"}, 0.5
	}

	var result struct {
		Tone           string   `json:"tone"`
		CEOConfidence  float64  `json:"ceo_confidence"`
		KeyTakeaways   []string `json:"key_takeaways"`
		SentimentScore float64  `json:"sentiment_score"`
	}
	json.Unmarshal([]byte(resp.Content), &result)
	return result.Tone, result.CEOConfidence, result.KeyTakeaways, result.SentimentScore
}
