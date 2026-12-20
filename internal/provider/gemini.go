package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// GeminiProvider wraps Google Gemini via an OpenAI-compatible gateway endpoint.
type GeminiProvider struct{ *BaseHTTPProvider }

func NewGemini(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://generativelanguage.googleapis.com/v1")
	key := cfgValue(cfg, "api_key", "")
	return &GeminiProvider{NewBaseHTTPProvider("gemini", base, key)}, nil
}

func init() { llm.Register("gemini", NewGemini) }
