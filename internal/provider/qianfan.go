package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// QianFanProvider wraps Baidu QianFan (OpenAI-compatible endpoint).
type QianFanProvider struct{ *BaseHTTPProvider }

func NewQianFan(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://qianfan.baidubce.com/v2")
	key := cfgValue(cfg, "api_key", "")
	return &QianFanProvider{NewBaseHTTPProvider("qianfan", base, key)}, nil
}

func init() { llm.Register("qianfan", NewQianFan) }
