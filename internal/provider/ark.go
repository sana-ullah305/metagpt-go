package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// ArkProvider wraps VolcEngine Ark (OpenAI-compatible endpoint).
type ArkProvider struct{ *BaseHTTPProvider }

func NewArk(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://ark.cn-beijing.volces.com/api/v3")
	key := cfgValue(cfg, "api_key", "")
	return &ArkProvider{NewBaseHTTPProvider("ark", base, key)}, nil
}

func init() { llm.Register("ark", NewArk) }
