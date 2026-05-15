package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type GeminiProvider struct {
	apiKey string
	model  string
}

func NewGeminiProvider(apiKey string) *GeminiProvider {
	return &GeminiProvider{apiKey: apiKey, model: "gemini-2.5-flash"}
}

func (p *GeminiProvider) Name() string { return "gemini" }

func (p *GeminiProvider) Chat(ctx context.Context, systemPrompt string, messages []Message) (*ChatResponse, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", p.model, p.apiKey)

	contents := buildGeminiContents(systemPrompt, messages)
	payload := map[string]any{
		"contents": contents,
	}
	if systemPrompt != "" {
		payload["systemInstruction"] = map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		}
	}

	body, _ := json.Marshal(payload)
	data, status, err := doHTTP(ctx, "POST", url, map[string]string{
		"Content-Type": "application/json",
	}, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("gemini request: %w", err)
	}
	if status != 200 {
		return nil, fmt.Errorf("gemini API error (status %d): %s", status, string(data))
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("gemini unmarshal: %w", err)
	}

	text := extractGeminiText(result)
	return &ChatResponse{
		Content:  text,
		Model:    p.model,
		Provider: "gemini",
	}, nil
}

func (p *GeminiProvider) ChatJSON(ctx context.Context, systemPrompt string, messages []Message, schema any) (*ChatResponse, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", p.model, p.apiKey)

	if systemPrompt != "" {
		systemPrompt += "\n\nRespond ONLY with valid JSON."
	}

	contents := buildGeminiContents(systemPrompt, messages)
	payload := map[string]any{
		"contents": contents,
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	}
	if systemPrompt != "" {
		payload["systemInstruction"] = map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		}
	}

	body, _ := json.Marshal(payload)
	data, status, err := doHTTP(ctx, "POST", url, map[string]string{
		"Content-Type": "application/json",
	}, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, fmt.Errorf("gemini API error (status %d): %s", status, string(data))
	}

	var result map[string]any
	json.Unmarshal(data, &result)

	text := extractGeminiText(result)
	return &ChatResponse{
		Content:  extractJSON(text),
		Model:    p.model,
		Provider: "gemini",
	}, nil
}

func buildGeminiContents(systemPrompt string, messages []Message) []map[string]any {
	var contents []map[string]any
	for _, m := range messages {
		role := "user"
		if m.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role": role,
			"parts": []map[string]string{
				{"text": m.Content},
			},
		})
	}
	return contents
}

func extractGeminiText(result map[string]any) string {
	candidates, ok := result["candidates"].([]any)
	if !ok || len(candidates) == 0 {
		return ""
	}
	candidate, ok := candidates[0].(map[string]any)
	if !ok {
		return ""
	}
	content, ok := candidate["content"].(map[string]any)
	if !ok {
		return ""
	}
	parts, ok := content["parts"].([]any)
	if !ok || len(parts) == 0 {
		return ""
	}
	part, ok := parts[0].(map[string]any)
	if !ok {
		return ""
	}
	text, _ := part["text"].(string)
	return strings.TrimSpace(text)
}
