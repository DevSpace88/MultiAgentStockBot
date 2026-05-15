package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type DeepSeekProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewDeepSeekProvider(apiKey string) *DeepSeekProvider {
	return &DeepSeekProvider{
		apiKey:  apiKey,
		model:   "deepseek-chat",
		baseURL: "https://api.deepseek.com/v1",
	}
}

func (p *DeepSeekProvider) Name() string { return "deepseek" }

func (p *DeepSeekProvider) Chat(ctx context.Context, systemPrompt string, messages []Message) (*ChatResponse, error) {
	var msgs []map[string]string
	if systemPrompt != "" {
		msgs = append(msgs, map[string]string{"role": "system", "content": systemPrompt})
	}
	for _, m := range messages {
		msgs = append(msgs, map[string]string{"role": m.Role, "content": m.Content})
	}

	payload := map[string]any{
		"model":       p.model,
		"messages":    msgs,
		"max_tokens":  4096,
		"temperature": 0.7,
	}

	body, _ := json.Marshal(payload)
	data, status, err := doHTTP(ctx, "POST", p.baseURL+"/chat/completions", map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + p.apiKey,
	}, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("deepseek request: %w", err)
	}
	if status != 200 {
		return nil, fmt.Errorf("deepseek API error (status %d): %s", status, string(data))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Model string `json:"model"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	json.Unmarshal(data, &result)

	content := ""
	if len(result.Choices) > 0 {
		content = result.Choices[0].Message.Content
	}

	return &ChatResponse{
		Content:   strings.TrimSpace(content),
		Model:     result.Model,
		Provider:  "deepseek",
		TokensIn:  result.Usage.PromptTokens,
		TokensOut: result.Usage.CompletionTokens,
	}, nil
}

func (p *DeepSeekProvider) ChatJSON(ctx context.Context, systemPrompt string, messages []Message, schema any) (*ChatResponse, error) {
	if systemPrompt != "" {
		systemPrompt += "\n\nRespond ONLY with valid JSON. No markdown."
	}
	resp, err := p.Chat(ctx, systemPrompt, messages)
	if err != nil {
		return nil, err
	}
	resp.Content = extractJSON(resp.Content)
	return resp, nil
}
