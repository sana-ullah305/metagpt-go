package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// DashScopeProvider wraps Alibaba DashScope (OpenAI-compatible endpoint).
type DashScopeProvider struct{ *BaseHTTPProvider }

func NewDashScope(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://dashscope.aliyuncs.com/compatible-mode/v1")
	key := cfgValue(cfg, "api_key", "")
	return &DashScopeProvider{NewBaseHTTPProvider("dashscope", base, key)}, nil
}

func init() { llm.Register("dashscope", NewDashScope) }
