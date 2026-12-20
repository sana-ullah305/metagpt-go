package provider

import (
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// AzureOpenAIProvider wraps Azure OpenAI (OpenAI-compatible endpoint).
type AzureOpenAIProvider struct{ *BaseHTTPProvider }

func NewAzureOpenAI(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://<resource>.openai.azure.com/openai/deployments/<deployment>")
	key := cfgValue(cfg, "api_key", "")
	return &AzureOpenAIProvider{NewBaseHTTPProvider("azure", base, key)}, nil
}

func init() { llm.Register("azure", NewAzureOpenAI) }
