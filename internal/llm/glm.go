package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type GLMProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewGLMProvider(apiKey string) *GLMProvider {
	return &GLMProvider{
		apiKey:  apiKey,
		model:   "glm-4-flash",
		baseURL: "https://open.bigmodel.cn/api/paas/v4",
	}
}

func (p *GLMProvider) Name() string { return "glm" }

func (p *GLMProvider) Chat(ctx context.Context, systemPrompt string, messages []Message) (*ChatResponse, error) {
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
		return nil, fmt.Errorf("glm request: %w", err)
	}
	if status != 200 {
		return nil, fmt.Errorf("glm API error (status %d): %s", status, string(data))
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
		Provider:  "glm",
		TokensIn:  result.Usage.PromptTokens,
		TokensOut: result.Usage.CompletionTokens,
	}, nil
}

func (p *GLMProvider) ChatJSON(ctx context.Context, systemPrompt string, messages []Message, schema any) (*ChatResponse, error) {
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
