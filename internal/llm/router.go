package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/config"
)

type Router struct {
	providers map[string]Provider
	defaultP  Provider
}

func NewRouter(cfg *config.Config) *Router {
	r := &Router{
		providers: make(map[string]Provider),
	}

	if cfg.GoogleAPIKey != "" {
		p := NewGeminiProvider(cfg.GoogleAPIKey)
		r.providers["gemini"] = p
		r.defaultP = p
	}
	if cfg.AnthropicAPIKey != "" {
		p := NewAnthropicProvider(cfg.AnthropicAPIKey)
		r.providers["anthropic"] = p
		r.providers["claude"] = p
		if r.defaultP == nil {
			r.defaultP = p
		}
	}
	if cfg.OpenAIAPIKey != "" {
		p := NewOpenAIProvider(cfg.OpenAIAPIKey)
		r.providers["openai"] = p
		if r.defaultP == nil {
			r.defaultP = p
		}
	}
	if cfg.DeepSeekAPIKey != "" {
		p := NewDeepSeekProvider(cfg.DeepSeekAPIKey)
		r.providers["deepseek"] = p
		if r.defaultP == nil {
			r.defaultP = p
		}
	}
	if cfg.GLMAPIKey != "" {
		p := NewGLMProvider(cfg.GLMAPIKey)
		r.providers["glm"] = p
		if r.defaultP == nil {
			r.defaultP = p
		}
	}

	return r
}

func (r *Router) Get(name string) (Provider, error) {
	if p, ok := r.providers[strings.ToLower(name)]; ok {
		return p, nil
	}
	if r.defaultP != nil {
		return r.defaultP, nil
	}
	return nil, fmt.Errorf("no LLM provider available (requested: %s)", name)
}

func (r *Router) Default() Provider {
	return r.defaultP
}

func (r *Router) Available() []string {
	var names []string
	seen := map[string]bool{}
	for k, p := range r.providers {
		n := p.Name()
		if !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
		_ = k
	}
	return names
}

func (r *Router) Chat(ctx context.Context, provider, systemPrompt string, messages []Message) (*ChatResponse, error) {
	p, err := r.Get(provider)
	if err != nil {
		return nil, err
	}
	return p.Chat(ctx, systemPrompt, messages)
}

func (r *Router) ChatJSON(ctx context.Context, provider, systemPrompt string, messages []Message, schema any) (*ChatResponse, error) {
	p, err := r.Get(provider)
	if err != nil {
		return nil, err
	}
	return p.ChatJSON(ctx, systemPrompt, messages, schema)
}
