package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// GeneralProvider wraps a generic OpenAI-compatible LLM endpoint.
type GeneralProvider struct{ *BaseHTTPProvider }

func NewGeneral(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "http://localhost:8000/v1")
	key := cfgValue(cfg, "api_key", "")
	return &GeneralProvider{NewBaseHTTPProvider("general", base, key)}, nil
}

func init() { llm.Register("general", NewGeneral) }
