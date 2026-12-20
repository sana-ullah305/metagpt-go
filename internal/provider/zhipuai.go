package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// ZhipuAIProvider wraps ZhipuAI (OpenAI-compatible endpoint).
type ZhipuAIProvider struct{ *BaseHTTPProvider }

func NewZhipuAI(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://open.bigmodel.cn/api/paas/v4")
	key := cfgValue(cfg, "api_key", "")
	return &ZhipuAIProvider{NewBaseHTTPProvider("zhipuai", base, key)}, nil
}

func init() { llm.Register("zhipuai", NewZhipuAI) }
