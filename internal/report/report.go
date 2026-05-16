package report

import (
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/go-pdf/fpdf"
)

const (
	pageW    = 210.0
	marginL  = 20.0
	marginR  = 20.0
	contentW = pageW - marginL - marginR
	labelW   = 55.0
	valueW   = contentW - labelW
)

type pdf struct {
	pdf *fpdf.Fpdf
}

func Generate(data *ReportData, outputPath string) error {
	p := buildPDF(data)
	return p.pdf.OutputFileAndClose(outputPath)
}

func GenerateWriter(data *ReportData, w io.Writer) error {
	p := buildPDF(data)
	return p.pdf.Output(w)
}

func buildPDF(data *ReportData) *pdf {
	p := &pdf{pdf: fpdf.New("P", "mm", "A4", "")}
	p.pdf.SetAutoPageBreak(true, 25)
	p.pdf.SetMargins(marginL, 20, marginR)

	p.coverPage(data)
	p.executiveSummary(data)
	p.marketOverview(data)
	p.technicalAnalysis(data)
	p.fundamentalAnalysis(data)
	p.hedgeFundAnalysis(data)
	p.devilsAdvocateAnalysis(data)
	p.finalVerdict(data)
	p.disclaimer(data.GeneratedAt)

	return p
}

func (p *pdf) resetX() {
	p.pdf.SetX(marginL)
}

func (p *pdf) addPage() {
	p.pdf.AddPage()
}

func (p *pdf) checkPageBreak(needed float64) {
	if p.pdf.GetY()+needed > 272 {
		p.addPage()
	}
}

func (p *pdf) sectionTitle(title string) {
	p.checkPageBreak(15)
	p.resetX()
	p.pdf.SetFont("Helvetica", "B", 16)
	p.pdf.SetTextColor(20, 60, 120)
	p.pdf.CellFormat(contentW, 10, title, "", 1, "L", false, 0, "")
	p.pdf.SetDrawColor(20, 60, 120)
	p.pdf.SetLineWidth(0.5)
	p.pdf.Line(marginL, p.pdf.GetY(), pageW-marginR, p.pdf.GetY())
	p.pdf.Ln(4)
	p.pdf.SetTextColor(0, 0, 0)
}

func (p *pdf) subTitle(title string) {
	p.checkPageBreak(15)
	p.resetX()
	p.pdf.SetFont("Helvetica", "B", 12)
	p.pdf.SetTextColor(40, 80, 140)
	p.pdf.CellFormat(contentW, 8, title, "", 1, "L", false, 0, "")
	p.pdf.Ln(1)
	p.pdf.SetTextColor(0, 0, 0)
}

func (p *pdf) labelValue(label, value string) {
	p.checkPageBreak(12)
	p.resetX()
	p.pdf.SetFont("Helvetica", "B", 10)
	p.pdf.CellFormat(labelW, 6, label+":", "", 0, "L", false, 0, "")

	p.pdf.SetFont("Helvetica", "", 10)
	y0 := p.pdf.GetY()
	x0 := p.pdf.GetX()
	p.pdf.MultiCell(valueW, 6, value, "", "L", false)

	newY := p.pdf.GetY()
	p.pdf.SetY(newY)
	_ = y0
	_ = x0
}

func (p *pdf) labelFloat(label string, value float64, suffix string) {
	p.labelValue(label, fmt.Sprintf("%.2f%s", value, suffix))
}

func (p *pdf) bodyText(text string) {
	text = cleanText(text)
	if text == "" {
		return
	}
	p.checkPageBreak(8)
	p.resetX()
	p.pdf.SetFont("Helvetica", "", 10)
	p.pdf.MultiCell(contentW, 5.5, text, "", "L", false)
	p.pdf.Ln(2)
}

func (p *pdf) bulletList(items []string) {
	for _, item := range items {
		item = cleanText(item)
		if item == "" {
			continue
		}
		p.checkPageBreak(8)
		p.resetX()
		p.pdf.SetFont("Helvetica", "", 10)
		p.pdf.CellFormat(6, 5.5, "-", "", 0, "L", false, 0, "")
		p.pdf.MultiCell(contentW-6, 5.5, item, "", "L", false)
	}
	p.pdf.Ln(2)
}

func (p *pdf) badge(text string) {
	r, g, b := actionColor(text)
	p.resetX()
	x := p.pdf.GetX()
	y := p.pdf.GetY()
	p.pdf.SetFillColor(r, g, b)
	p.pdf.SetTextColor(255, 255, 255)
	p.pdf.SetFont("Helvetica", "B", 11)
	w := p.pdf.GetStringWidth(text) + 12
	p.pdf.Rect(x, y, w, 8, "F")
	p.pdf.SetXY(x, y+1)
	p.pdf.CellFormat(w, 6, text, "", 0, "C", false, 0, "")
	p.pdf.SetXY(marginL, y+10)
	p.pdf.SetTextColor(0, 0, 0)
}

func cleanText(text string) string {
	text = strings.ReplaceAll(text, "**", "")
	text = strings.ReplaceAll(text, "__", "")

	re := regexp.MustCompile(`(?m)^#{1,6}\s*`)
	text = re.ReplaceAllString(text, "")

	text = strings.ReplaceAll(text, "* ", "- ")
	text = strings.ReplaceAll(text, "- - ", "- ")

	re = regexp.MustCompile(`\*([^*]+)\*`)
	text = re.ReplaceAllString(text, "$1")

	re = regexp.MustCompile("`([^`]+)`")
	text = re.ReplaceAllString(text, "$1")

	re = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	text = re.ReplaceAllString(text, "$1")

	lines := strings.Split(text, "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	return strings.Join(cleaned, "\n")
}

func summarizeText(text string, maxLines int) string {
	text = cleanText(text)
	if text == "" {
		return ""
	}

	lines := strings.Split(text, "\n")
	if len(lines) <= maxLines {
		return text
	}

	var selected []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if len(selected) >= maxLines {
			break
		}
		selected = append(selected, line)
	}

	result := strings.Join(selected, "\n")
	if len(lines) > len(selected) {
		result += fmt.Sprintf("\n\n[%d additional points omitted for brevity]", len(lines)-len(selected))
	}
	return result
}

func (p *pdf) coverPage(data *ReportData) {
	p.addPage()
	p.pdf.Ln(40)

	p.resetX()
	p.pdf.SetFont("Helvetica", "B", 36)
	p.pdf.SetTextColor(20, 60, 120)
	p.pdf.CellFormat(contentW, 20, "Investment Analysis Report", "", 1, "C", false, 0, "")

	p.pdf.Ln(10)
	p.pdf.SetDrawColor(20, 60, 120)
	p.pdf.SetLineWidth(0.8)
	p.pdf.Line(50, p.pdf.GetY(), 160, p.pdf.GetY())
	p.pdf.Ln(15)

	p.resetX()
	p.pdf.SetFont("Helvetica", "B", 48)
	p.pdf.SetTextColor(40, 40, 40)
	p.pdf.CellFormat(contentW, 25, data.Symbol, "", 1, "C", false, 0, "")

	if data.Quote != nil {
		p.resetX()
		p.pdf.SetFont("Helvetica", "", 18)
		changeStr := fmt.Sprintf("%.2f (%.2f%%)", data.Quote.Change, data.Quote.ChangePct)
		if data.Quote.ChangePct >= 0 {
			changeStr = "+" + changeStr
			p.pdf.SetTextColor(34, 139, 34)
		} else {
			p.pdf.SetTextColor(200, 50, 50)
		}
		p.pdf.CellFormat(contentW, 12, fmt.Sprintf("$%.2f  %s", data.Quote.Price, changeStr), "", 1, "C", false, 0, "")
	}

	p.pdf.Ln(30)
	p.resetX()
	p.pdf.SetTextColor(80, 80, 80)
	p.pdf.SetFont("Helvetica", "", 12)
	p.pdf.CellFormat(contentW, 8, data.GeneratedAt, "", 1, "C", false, 0, "")
	p.pdf.Ln(5)
	p.resetX()
	p.pdf.SetFont("Helvetica", "I", 10)
	p.pdf.CellFormat(contentW, 6, "Powered by MultiAgentFinanceBot - AI-Driven Multi-Agent Analysis", "", 1, "C", false, 0, "")
	p.resetX()
	p.pdf.CellFormat(contentW, 6, "Confidential - For Client Use Only", "", 1, "C", false, 0, "")
}

func (p *pdf) executiveSummary(data *ReportData) {
	p.addPage()
	p.sectionTitle("1. Executive Summary")

	if data.HedgeFund != nil {
		action := strings.ToUpper(data.HedgeFund.Action)
		confidence := data.HedgeFund.Confidence * 100

		p.subTitle("Hedge Fund Committee Recommendation")
		p.badge(action)
		p.labelFloat("Confidence", confidence, "%")
		p.pdf.Ln(2)
		p.bodyText(summarizeText(data.HedgeFund.Reasoning, 12))
	}

	if data.DevilsAdv != nil {
		p.checkPageBreak(40)
		p.subTitle("Devil's Advocate Verdict")
		action := strings.ToUpper(data.DevilsAdv.Action)
		p.badge(action)
		p.labelValue("Verdict", cleanText(data.DevilsAdv.Verdict))
		p.labelFloat("Confidence", data.DevilsAdv.Confidence*100, "%")
		if len(data.DevilsAdv.RiskFactors) > 0 {
			p.pdf.Ln(2)
			p.labelValue("Key Risk Factors", strings.Join(data.DevilsAdv.RiskFactors, "; "))
		}
	}

	if data.HedgeFundErr != "" || data.DevilsAdvErr != "" {
		p.checkPageBreak(15)
		p.pdf.SetFont("Helvetica", "I", 9)
		p.pdf.SetTextColor(150, 50, 50)
		if data.HedgeFundErr != "" {
			p.bodyText("Hedge Fund analysis partial: " + data.HedgeFundErr)
		}
		if data.DevilsAdvErr != "" {
			p.bodyText("Devil's Advocate analysis partial: " + data.DevilsAdvErr)
		}
		p.pdf.SetTextColor(0, 0, 0)
	}
}

func (p *pdf) marketOverview(data *ReportData) {
	p.addPage()
	p.sectionTitle("2. Market Overview")

	if data.Quote == nil {
		p.bodyText("Market data unavailable.")
		return
	}

	q := data.Quote
	p.subTitle("Current Price Data")
	p.labelValue("Symbol", q.Symbol)
	p.labelFloat("Price", q.Price, " USD")
	p.labelFloat("Change", q.Change, "")
	p.labelFloat("Change %", q.ChangePct, "%")
	p.labelFloat("Open", q.Open, "")
	p.labelFloat("High", q.High, "")
	p.labelFloat("Low", q.Low, "")
	p.labelFloat("Previous Close", q.PrevClose, "")
	p.labelValue("Volume", fmt.Sprintf("%d", q.Volume))
}

func (p *pdf) technicalAnalysis(data *ReportData) {
	p.addPage()
	p.sectionTitle("3. Technical Analysis")

	if data.Technicals == nil {
		p.bodyText("Technical indicators unavailable.")
		return
	}

	ti := data.Technicals
	p.subTitle("Technical Indicators")
	p.labelFloat("RSI (14)", ti.RSI, "")
	p.pdf.SetFont("Helvetica", "I", 9)
	p.pdf.SetTextColor(100, 100, 100)
	p.bodyText(interpretRSIText(ti.RSI))
	p.pdf.SetTextColor(0, 0, 0)

	p.labelFloat("MACD", ti.MACD, "")
	p.labelFloat("MACD Signal", ti.MACDSignal, "")
	p.pdf.Ln(2)

	p.subTitle("Moving Averages")
	p.labelFloat("SMA 20", ti.SMA20, " USD")
	p.labelFloat("SMA 50", ti.SMA50, " USD")
	p.labelFloat("SMA 200", ti.SMA200, " USD")
	p.labelFloat("EMA 12", ti.EMA12, " USD")
	p.labelFloat("EMA 26", ti.EMA26, " USD")
	p.pdf.Ln(2)

	p.subTitle("Bollinger Bands & Volatility")
	p.labelFloat("Upper Band", ti.BollingerUp, " USD")
	p.labelFloat("Lower Band", ti.BollingerLo, " USD")
	p.labelFloat("ATR (14)", ti.ATR, "")
	if ti.VWAP > 0 {
		p.labelFloat("VWAP", ti.VWAP, " USD")
	}

	if data.Quote != nil {
		p.pdf.Ln(4)
		p.subTitle("Position vs. Indicators")
		if data.Quote.Price > ti.SMA200 {
			p.bodyText("Price is ABOVE the 200-day SMA, indicating a long-term bullish trend.")
		} else {
			p.bodyText("Price is BELOW the 200-day SMA, indicating a long-term bearish trend.")
		}
		if data.Quote.Price > ti.SMA50 {
			p.bodyText("Price is ABOVE the 50-day SMA, indicating medium-term bullish momentum.")
		} else {
			p.bodyText("Price is BELOW the 50-day SMA, indicating medium-term bearish momentum.")
		}
	}
}

func (p *pdf) fundamentalAnalysis(data *ReportData) {
	p.addPage()
	p.sectionTitle("4. Fundamental Analysis")

	if data.Fundamentals == nil {
		p.bodyText("Fundamental data unavailable.")
		return
	}

	f := data.Fundamentals
	p.subTitle("Key Metrics")

	if f.MarketCap > 0 {
		p.labelValue("Market Cap", formatMarketCap(f.MarketCap))
	}
	p.labelFloat("P/E Ratio", f.PERatio, "")
	if f.PEGRatio > 0 {
		p.labelFloat("PEG Ratio", f.PEGRatio, "")
	}
	p.labelFloat("EPS", f.EPS, " USD")
	p.pdf.Ln(2)

	p.subTitle("Growth & Profitability")
	p.labelFloat("Revenue Growth", f.RevenueGrowth*100, "%")
	p.labelFloat("Profit Margin", f.ProfitMargin*100, "%")
	p.labelFloat("Return on Equity (ROE)", f.ROE*100, "%")
	p.pdf.Ln(2)

	p.subTitle("Financial Health")
	p.labelFloat("Debt-to-Equity", f.DebtToEquity, "")
	p.labelFloat("Dividend Yield", f.DividendYield*100, "%")

	if f.PERatio > 0 {
		p.pdf.Ln(4)
		p.subTitle("Valuation Assessment")
		switch {
		case f.PERatio < 15:
			p.bodyText("P/E ratio below 15 suggests the stock may be undervalued relative to earnings.")
		case f.PERatio < 25:
			p.bodyText("P/E ratio in the 15-25 range suggests a moderate valuation.")
		case f.PERatio < 40:
			p.bodyText("P/E ratio between 25-40 suggests a premium valuation, common for growth stocks.")
		default:
			p.bodyText("P/E ratio above 40 indicates a high valuation. Investors are pricing in significant future growth.")
		}
	}
}

func (p *pdf) hedgeFundAnalysis(data *ReportData) {
	p.addPage()
	p.sectionTitle("5. Hedge Fund Committee Analysis")

	if data.HedgeFund == nil {
		p.bodyText("Hedge Fund analysis unavailable: " + data.HedgeFundErr)
		return
	}

	hf := data.HedgeFund

	p.subTitle("Committee Decision")
	p.badge(strings.ToUpper(hf.Action))
	p.labelFloat("Overall Confidence", hf.Confidence*100, "%")
	p.pdf.Ln(2)
	p.bodyText(summarizeText(hf.Reasoning, 15))

	if len(hf.Reports) > 0 {
		p.checkPageBreak(30)
		p.subTitle("Individual Agent Reports")
		for _, r := range hf.Reports {
			p.checkPageBreak(40)
			p.resetX()
			p.pdf.SetFont("Helvetica", "B", 10)
			p.pdf.CellFormat(contentW, 7, formatAgentName(r.Agent), "", 1, "L", false, 0, "")

			if r.Signal != "" {
				p.labelValue("Signal", r.Signal)
				p.labelFloat("Confidence", r.Confidence*100, "%")
			}
			if r.Summary != "" {
				p.pdf.Ln(1)
				p.bodyText(summarizeText(r.Summary, 8))
			}
			p.pdf.Ln(3)
		}
	}
}

func (p *pdf) devilsAdvocateAnalysis(data *ReportData) {
	p.addPage()
	p.sectionTitle("6. Devil's Advocate Due Diligence")

	if data.DevilsAdv == nil {
		p.bodyText("Devil's Advocate analysis unavailable: " + data.DevilsAdvErr)
		return
	}

	da := data.DevilsAdv

	p.subTitle("Bull Case - Summary")
	p.bodyText(summarizeText(da.BullCase, 10))

	p.checkPageBreak(30)
	p.subTitle("Bear Case - Summary")
	p.bodyText(summarizeText(da.BearCase, 10))

	if len(da.FactChecks) > 0 {
		p.checkPageBreak(30)
		p.subTitle("Fact-Check Results")
		for _, fc := range da.FactChecks {
			p.checkPageBreak(25)
			claim := cleanText(fc.Claim)
			if len(claim) > 150 {
				claim = claim[:147] + "..."
			}
			p.labelValue("Claim", claim)
			p.labelValue("Verdict", fc.Verdict)
			p.labelFloat("Confidence", fc.Confidence*100, "%")
			if fc.Evidence != "" {
				evidence := cleanText(fc.Evidence)
				if len(evidence) > 200 {
					evidence = evidence[:197] + "..."
				}
				p.labelValue("Evidence", evidence)
			}
			p.pdf.Ln(3)
		}
	}

	p.checkPageBreak(30)
	p.subTitle("Referee Verdict")
	p.badge(strings.ToUpper(da.Action))
	p.labelValue("Verdict", cleanText(da.Verdict))
	p.labelFloat("Confidence", da.Confidence*100, "%")
	if len(da.RiskFactors) > 0 {
		p.pdf.Ln(2)
		p.subTitle("Key Risk Factors")
		p.bulletList(da.RiskFactors)
	}
}

func (p *pdf) finalVerdict(data *ReportData) {
	p.addPage()
	p.sectionTitle("7. Final Assessment")

	if data.HedgeFund != nil && data.DevilsAdv != nil {
		hfAction := strings.ToUpper(data.HedgeFund.Action)
		daAction := strings.ToUpper(data.DevilsAdv.Action)

		p.subTitle("Consensus Matrix")
		p.labelValue("Hedge Fund Committee", hfAction)
		p.labelFloat("  Confidence", data.HedgeFund.Confidence*100, "%")
		p.labelValue("Devil's Advocate", daAction)
		p.labelFloat("  Confidence", data.DevilsAdv.Confidence*100, "%")

		p.pdf.Ln(4)
		p.subTitle("Combined Assessment")
		if hfAction == daAction {
			p.bodyText(fmt.Sprintf(
				"Both analysis workflows align on a %s recommendation. This convergence strengthens the signal reliability.",
				hfAction,
			))
		} else {
			p.bodyText(fmt.Sprintf(
				"The Hedge Fund Committee recommends %s while the Devil's Advocate suggests %s. This divergence indicates uncertainty and warrants caution.",
				hfAction, daAction,
			))
		}

		avgConf := (data.HedgeFund.Confidence + data.DevilsAdv.Confidence) / 2 * 100
		p.labelFloat("Average Confidence", avgConf, "%")
	} else if data.HedgeFund != nil {
		p.badge(strings.ToUpper(data.HedgeFund.Action))
		p.bodyText(summarizeText(data.HedgeFund.Reasoning, 15))
	} else {
		p.bodyText("Insufficient data for final assessment.")
	}

	if data.Quote != nil && data.Technicals != nil {
		p.pdf.Ln(4)
		p.subTitle("Key Price Levels")
		p.labelFloat("Current Price", data.Quote.Price, " USD")
		p.labelFloat("Support (SMA 50)", data.Technicals.SMA50, " USD")
		p.labelFloat("Support (SMA 200)", data.Technicals.SMA200, " USD")
		p.labelFloat("Upper Resistance (BB)", data.Technicals.BollingerUp, " USD")
		p.labelFloat("Lower Support (BB)", data.Technicals.BollingerLo, " USD")
	}
}

func (p *pdf) disclaimer(generatedAt string) {
	p.addPage()
	p.sectionTitle("Disclaimer")

	p.bodyText("This report is generated by MultiAgentFinanceBot, an AI-powered multi-agent analysis system. The analysis is based on publicly available market data and AI-generated assessments.")
	p.pdf.Ln(2)
	p.bodyText("IMPORTANT:")
	p.bodyText("1. This is NOT financial advice. All investments carry risk of loss.")
	p.bodyText("2. Past performance is not indicative of future results.")
	p.bodyText("3. AI-generated analysis may contain errors or outdated information.")
	p.bodyText("4. Always consult a licensed financial advisor before making investment decisions.")
	p.bodyText("5. The information in this report should be used as one of many inputs for investment decisions, not as the sole basis.")
	p.pdf.Ln(4)
	p.pdf.SetFont("Helvetica", "I", 9)
	p.pdf.SetTextColor(120, 120, 120)
	p.bodyText(fmt.Sprintf("Report generated: %s | Analysis engine: MultiAgentFinanceBot v1.0", generatedAt))
}

func interpretRSIText(rsi float64) string {
	switch {
	case rsi > 70:
		return "RSI above 70 indicates overbought conditions - potential pullback risk."
	case rsi < 30:
		return "RSI below 30 indicates oversold conditions - potential rebound opportunity."
	case rsi > 55:
		return "RSI in neutral-bullish territory."
	case rsi < 45:
		return "RSI in neutral-bearish territory."
	default:
		return "RSI in neutral territory."
	}
}

func formatAgentName(agent string) string {
	names := map[string]string{
		"technical_analyst":   "Technical Analyst (Quant)",
		"fundamental_analyst": "Fundamental Analyst",
		"sentiment_analyst":   "Sentiment Analyst",
		"risk_manager":        "Risk Manager",
	}
	if name, ok := names[agent]; ok {
		return name
	}
	return agent
}

func actionColor(action string) (int, int, int) {
	switch strings.ToUpper(action) {
	case "BUY", "STRONG BUY", "BULLISH":
		return 34, 139, 34
	case "SELL", "STRONG SELL", "BEARISH":
		return 200, 50, 50
	default:
		return 180, 140, 20
	}
}

func formatMarketCap(cap float64) string {
	switch {
	case cap >= 1e12:
		return fmt.Sprintf("$%.2fT", cap/1e12)
	case cap >= 1e9:
		return fmt.Sprintf("$%.2fB", cap/1e9)
	case cap >= 1e6:
		return fmt.Sprintf("$%.2fM", cap/1e6)
	default:
		return fmt.Sprintf("$%.0f", cap)
	}
}
