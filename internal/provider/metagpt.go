package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// MetaGPTProvider wraps the MetaGPT inference endpoint (OpenAI-compatible).
type MetaGPTProvider struct{ *BaseHTTPProvider }

func NewMetaGPT(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://api.metagpt.org/v1")
	key := cfgValue(cfg, "api_key", "")
	return &MetaGPTProvider{NewBaseHTTPProvider("metagpt", base, key)}, nil
}

func init() { llm.Register("metagpt", NewMetaGPT) }
