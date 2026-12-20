package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// OllamaProvider wraps Ollama's OpenAI-compatible /chat/completions endpoint.
type OllamaProvider struct{ *BaseHTTPProvider }

func NewOllama(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "http://localhost:11434/v1")
	key := cfgValue(cfg, "api_key", "ollama")
	return &OllamaProvider{NewBaseHTTPProvider("ollama", base, key)}, nil
}

func init() { llm.Register("ollama", NewOllama) }
