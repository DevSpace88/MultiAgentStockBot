package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type AnthropicProvider struct {
	apiKey string
	model  string
}

func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{apiKey: apiKey, model: "claude-sonnet-4-20250514"}
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) Chat(ctx context.Context, systemPrompt string, messages []Message) (*ChatResponse, error) {
	msgs := filterMessages(messages)
	payload := map[string]any{
		"model":      p.model,
		"max_tokens": 4096,
		"messages":   msgs,
	}
	if systemPrompt != "" {
		payload["system"] = systemPrompt
	}

	body, _ := json.Marshal(payload)
	data, status, err := doHTTP(ctx, "POST", "https://api.anthropic.com/v1/messages", map[string]string{
		"Content-Type":      "application/json",
		"x-api-key":         p.apiKey,
		"anthropic-version": "2023-06-01",
	}, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("anthropic request: %w", err)
	}
	if status != 200 {
		return nil, fmt.Errorf("anthropic API error (status %d): %s", status, string(data))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Model    string `json:"model"`
		Usage    struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	json.Unmarshal(data, &result)

	text := ""
	for _, c := range result.Content {
		text += c.Text
	}

	return &ChatResponse{
		Content:   strings.TrimSpace(text),
		Model:     result.Model,
		Provider:  "anthropic",
		TokensIn:  result.Usage.InputTokens,
		TokensOut: result.Usage.OutputTokens,
	}, nil
}

func (p *AnthropicProvider) ChatJSON(ctx context.Context, systemPrompt string, messages []Message, schema any) (*ChatResponse, error) {
	if systemPrompt != "" {
		systemPrompt += "\n\nRespond ONLY with valid JSON. No markdown code fences."
	}
	resp, err := p.Chat(ctx, systemPrompt, messages)
	if err != nil {
		return nil, err
	}
	resp.Content = extractJSON(resp.Content)
	return resp, nil
}

func filterMessages(messages []Message) []map[string]string {
	var result []map[string]string
	for _, m := range messages {
		if m.Role == "system" {
			continue
		}
		role := m.Role
		if role == "assistant" {
			role = "assistant"
		}
		result = append(result, map[string]string{
			"role":    role,
			"content": m.Content,
		})
	}
	return result
}
