package provider

import (
	"context"
	"fmt"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// HumanProvider is a non-LLM provider that surfaces human input (MetaGPT
// HumanProvider equivalent). Returns a placeholder prompting for human input.
type HumanProvider struct{}

func NewHuman(cfg map[string]any) (llm.Provider, error) { return &HumanProvider{}, nil }
func (p *HumanProvider) Name() string                   { return "human" }
func (p *HumanProvider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	last := ""
	if len(req.Messages) > 0 {
		last = req.Messages[len(req.Messages)-1].Content
	}
	return llm.Response{Content: fmt.Sprintf("[human-provider] awaiting human input for: %s", truncate(last, 200)), Model: "human"}, nil
}

func init() { llm.Register("human", NewHuman) }
