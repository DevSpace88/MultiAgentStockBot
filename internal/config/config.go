package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	GoogleAPIKey           string
	AnthropicAPIKey        string
	OpenAIAPIKey           string
	DeepSeekAPIKey         string
	GLMAPIKey              string
	AlphaVantageAPIKey     string
	FinnhubAPIKey          string
	DefaultModel           string
	DefaultProvider        string
	PortfolioInitialCash   float64
	MaxDebateRounds        int
	NewsWebSocketURL       string
	TelegramBotToken       string
	TelegramChatID         string
	AlertSlackWebhook      string
	Port                   int
	APIKeys                []string
}


func Load() (*Config, error) {
	cfg := &Config{
		GoogleAPIKey:         getEnv("GOOGLE_API_KEY", ""),
		AnthropicAPIKey:      getEnv("ANTHROPIC_API_KEY", ""),
		OpenAIAPIKey:         getEnv("OPENAI_API_KEY", ""),
		DeepSeekAPIKey:       getEnv("DEEPSEEK_API_KEY", ""),
		GLMAPIKey:            getEnv("GLM_API_KEY", ""),
		AlphaVantageAPIKey:   getEnv("ALPHA_VANTAGE_API_KEY", ""),
		FinnhubAPIKey:        getEnv("FINNHUB_API_KEY", ""),
		DefaultModel:         getEnv("DEFAULT_MODEL", "gemini-2.5-flash"),
		DefaultProvider:      getEnv("DEFAULT_PROVIDER", ""),
		PortfolioInitialCash: getEnvFloat("PORTFOLIO_INITIAL_CASH", 100000),
		MaxDebateRounds:      getEnvInt("MAX_DEBATE_ROUNDS", 3),
		NewsWebSocketURL:     getEnv("NEWS_WEBSOCKET_URL", "wss://ws.finnhub.io"),
		TelegramBotToken:     getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatID:       getEnv("TELEGRAM_CHAT_ID", ""),
		AlertSlackWebhook:    getEnv("SLACK_WEBHOOK_URL", ""),
		Port:                 getEnvInt("PORT", 8080),
		APIKeys:              getEnvSlice("API_KEYS", ","),
	}

	if cfg.GoogleAPIKey == "" && cfg.AnthropicAPIKey == "" && cfg.OpenAIAPIKey == "" && cfg.DeepSeekAPIKey == "" && cfg.GLMAPIKey == "" {
		return nil, fmt.Errorf("at least one LLM API key must be set (GOOGLE_API_KEY, ANTHROPIC_API_KEY, OPENAI_API_KEY, or DEEPSEEK_API_KEY)")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func getEnvFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return f
}

func getEnvSlice(key, sep string) []string {
	v := os.Getenv(key)
	if v == "" {
		return nil
	}
	var result []string
	for _, s := range strings.Split(v, sep) {
		s = strings.TrimSpace(s)
		if s != "" {
			result = append(result, s)
		}
	}
	return result
}
