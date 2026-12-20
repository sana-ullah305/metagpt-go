package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// OpenRouterProvider wraps OpenRouter (OpenAI-compatible endpoint).
type OpenRouterProvider struct{ *BaseHTTPProvider }

func NewOpenRouter(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://openrouter.ai/api/v1")
	key := cfgValue(cfg, "api_key", "")
	return &OpenRouterProvider{NewBaseHTTPProvider("openrouter", base, key)}, nil
}

func init() { llm.Register("openrouter", NewOpenRouter) }
