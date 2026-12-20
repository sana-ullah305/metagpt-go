package provider

import (
	"context"
	"fmt"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// BedrockProvider wraps AWS Bedrock. The AWS SDK is not a direct dependency of
// this module, so this is a compilable integration stub preserving the
// MetaGPT bedrock_api.py surface. Wire the AWS SDK here when Bedrock is needed.
type BedrockProvider struct{}

func NewBedrock(cfg map[string]any) (llm.Provider, error) { return &BedrockProvider{}, nil }
func (p *BedrockProvider) Name() string                   { return "bedrock" }
func (p *BedrockProvider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	return llm.Response{}, fmt.Errorf("bedrock: AWS SDK not wired; set provider=openai/ollama or implement bedrock Chat")
}

func init() { llm.Register("bedrock", NewBedrock) }
