package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// SparkProvider wraps iFlytek Spark (OpenAI-compatible endpoint).
type SparkProvider struct{ *BaseHTTPProvider }

func NewSpark(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://spark-api-open.xf-yun.com/v1")
	key := cfgValue(cfg, "api_key", "")
	return &SparkProvider{NewBaseHTTPProvider("spark", base, key)}, nil
}

func init() { llm.Register("spark", NewSpark) }
