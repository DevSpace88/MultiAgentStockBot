package llm

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/sergejbarboskin/multiagentfinancebot/internal/config"
)

var placeholderPatterns = []string{
	"your-", "example", "insert", "replace", "xxx", "test", "dummy",
}

func looksLikePlaceholder(key string) bool {
	lower := strings.ToLower(key)
	for _, p := range placeholderPatterns {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

type Router struct {
	providers map[string]Provider
	order     []string
	defaultP  Provider
}

func NewRouter(cfg *config.Config) *Router {
	r := &Router{
		providers: make(map[string]Provider),
	}

	register := func(name string, p Provider) {
		r.providers[name] = p
		r.order = append(r.order, name)
		if r.defaultP == nil {
			r.defaultP = p
		}
	}

	if cfg.GoogleAPIKey != "" && !looksLikePlaceholder(cfg.GoogleAPIKey) {
		register("gemini", NewGeminiProvider(cfg.GoogleAPIKey))
	}
	if cfg.AnthropicAPIKey != "" && !looksLikePlaceholder(cfg.AnthropicAPIKey) {
		p := NewAnthropicProvider(cfg.AnthropicAPIKey)
		register("anthropic", p)
		r.providers["claude"] = p
	}
	if cfg.OpenAIAPIKey != "" && !looksLikePlaceholder(cfg.OpenAIAPIKey) {
		register("openai", NewOpenAIProvider(cfg.OpenAIAPIKey))
	}
	if cfg.DeepSeekAPIKey != "" && !looksLikePlaceholder(cfg.DeepSeekAPIKey) {
		register("deepseek", NewDeepSeekProvider(cfg.DeepSeekAPIKey))
	}
	if cfg.GLMAPIKey != "" && !looksLikePlaceholder(cfg.GLMAPIKey) {
		register("glm", NewGLMProvider(cfg.GLMAPIKey))
	}

	if cfg.DefaultProvider != "" {
		if p, ok := r.providers[strings.ToLower(cfg.DefaultProvider)]; ok {
			r.defaultP = p
		}
	}

	return r
}

func (r *Router) Get(name string) (Provider, error) {
	name = strings.ToLower(name)
	if name != "" {
		if p, ok := r.providers[name]; ok {
			return p, nil
		}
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
	seen := map[string]bool{}
	var names []string
	for _, k := range r.order {
		if p, ok := r.providers[k]; ok {
			n := p.Name()
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	return names
}

func (r *Router) Chat(ctx context.Context, provider, systemPrompt string, messages []Message) (*ChatResponse, error) {
	return r.withFallback(ctx, provider, func(p Provider) (*ChatResponse, error) {
		return p.Chat(ctx, systemPrompt, messages)
	})
}

func (r *Router) ChatJSON(ctx context.Context, provider, systemPrompt string, messages []Message, schema any) (*ChatResponse, error) {
	return r.withFallback(ctx, provider, func(p Provider) (*ChatResponse, error) {
		return p.ChatJSON(ctx, systemPrompt, messages, schema)
	})
}

func (r *Router) withFallback(ctx context.Context, preferred string, fn func(Provider) (*ChatResponse, error)) (*ChatResponse, error) {
	providers := r.orderedProviders(preferred)

	var lastErr error
	for _, name := range providers {
		p := r.providers[name]
		resp, err := fn(p)
		if err == nil {
			if name != preferred && preferred != "" {
				log.Printf("Provider %s failed, fell back to %s", preferred, name)
			}
			return resp, nil
		}
		lastErr = err
		log.Printf("Provider %s failed: %v", name, err)
	}

	return nil, fmt.Errorf("all providers failed (last: %w)", lastErr)
}

func (r *Router) orderedProviders(preferred string) []string {
	preferred = strings.ToLower(preferred)
	seen := map[string]bool{}
	var result []string

	if preferred != "" {
		if _, ok := r.providers[preferred]; ok {
			result = append(result, preferred)
			seen[preferred] = true
		}
	}

	if r.defaultP != nil {
		for _, name := range r.order {
			if !seen[name] {
				result = append(result, name)
				seen[name] = true
			}
		}
	}

	return result
}
