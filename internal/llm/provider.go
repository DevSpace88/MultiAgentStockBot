package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatResponse struct {
	Content    string
	Model      string
	Provider   string
	TokensIn   int
	TokensOut  int
}

type Provider interface {
	Name() string
	Chat(ctx context.Context, systemPrompt string, messages []Message) (*ChatResponse, error)
	ChatJSON(ctx context.Context, systemPrompt string, messages []Message, schema any) (*ChatResponse, error)
}

func NewProvider(providerName, apiKey string) Provider {
	switch strings.ToLower(providerName) {
	case "gemini":
		return NewGeminiProvider(apiKey)
	case "anthropic", "claude":
		return NewAnthropicProvider(apiKey)
	case "openai":
		return NewOpenAIProvider(apiKey)
	case "deepseek":
		return NewDeepSeekProvider(apiKey)
	case "glm":
		return NewGLMProvider(apiKey)
	default:
		return NewGeminiProvider(apiKey)
	}
}

func doHTTP(ctx context.Context, method, url string, headers map[string]string, body io.Reader) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, 0, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return data, resp.StatusCode, err
}

func extractJSON(raw string) string {
	start := strings.Index(raw, "{")
	if start == -1 {
		start = strings.Index(raw, "[")
	}
	if start == -1 {
		return raw
	}
	end := strings.LastIndex(raw, "}")
	if end == -1 {
		end = strings.LastIndex(raw, "]")
	}
	if end == -1 || end < start {
		return raw
	}
	return raw[start : end+1]
}

func marshalClean(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(data)
}
