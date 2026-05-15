package alert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

type Alerter struct {
	slackWebhook string
	telegram     *telegramBot
}

type telegramBot struct {
	token  string
	chatID string
	client *http.Client
}

func New(slackWebhook, telegramToken, telegramChatID string) *Alerter {
	a := &Alerter{
		slackWebhook: slackWebhook,
	}
	if telegramToken != "" && telegramChatID != "" {
		a.telegram = &telegramBot{
			token:  telegramToken,
			chatID: telegramChatID,
			client: &http.Client{Timeout: 10 * time.Second},
		}
	}
	return a
}

type Level string

const (
	LevelInfo    Level = "INFO"
	LevelWarning Level = "WARNING"
	LevelCritical Level = "CRITICAL"
)

type Alert struct {
	Level     Level
	Title     string
	Message   string
	Symbol    string
	Strategy  string
	Timestamp time.Time
}

func (a *Alerter) Send(alert Alert) error {
	alert.Timestamp = time.Now()
	var errs []string

	if a.slackWebhook != "" {
		if err := a.sendSlack(alert); err != nil {
			errs = append(errs, fmt.Sprintf("slack: %v", err))
		}
	}

	if a.telegram != nil {
		if err := a.sendTelegram(alert); err != nil {
			errs = append(errs, fmt.Sprintf("telegram: %v", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("alert errors: %s", strings.Join(errs, "; "))
	}
	return nil
}

func (a *Alerter) sendSlack(alert Alert) error {
	emoji := ":information_source:"
	if alert.Level == LevelWarning {
		emoji = ":warning:"
	} else if alert.Level == LevelCritical {
		emoji = ":rotating_light:"
	}

	payload := map[string]any{
		"text": fmt.Sprintf("%s [%s] %s", emoji, alert.Level, alert.Title),
		"blocks": []map[string]any{
			{
				"type": "section",
				"text": map[string]string{
					"type": "mrkdwn",
					"text": fmt.Sprintf("%s *[%s]* %s\n\n%s\n_Symbol: %s | Strategy: %s | %s_",
						emoji, alert.Level, alert.Title, alert.Message,
						alert.Symbol, alert.Strategy, alert.Timestamp.Format(time.RFC3339)),
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(a.slackWebhook, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}
	return nil
}

func (a *Alerter) sendTelegram(alert Alert) error {
	text := fmt.Sprintf("🔔 *[%s]* %s\n\n%s\n\n_Symbol: %s | Strategy: %s_",
		alert.Level, alert.Title, alert.Message, alert.Symbol, alert.Strategy)

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", a.telegram.token)
	payload := map[string]any{
		"chat_id":    a.telegram.chatID,
		"text":       text,
		"parse_mode": "Markdown",
	}

	body, _ := json.Marshal(payload)
	resp, err := a.telegram.client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("telegram returned status %d", resp.StatusCode)
	}
	return nil
}

func (a *Alerter) Log(alert Alert) {
	log.Printf("[%s] %s: %s (symbol=%s strategy=%s)", alert.Level, alert.Title, alert.Message, alert.Symbol, alert.Strategy)
}
