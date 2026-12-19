package action

import (
	"context"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
	"github.com/sana-ullah305/metagpt-go/internal/message"
)

type Context struct {
	LLM       llm.Provider
	Model     string
	Temp      float64
	MaxTokens int
	Project   string
	Workspace string
}

type Action interface {
	Name() string
	Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error)
}

func Prompt(llmCtx Context, system string, user string) ([]llm.Message, llm.Request) {
	msgs := []llm.Message{{Role: "system", Content: system}, {Role: "user", Content: user}}
	return msgs, llm.Request{Model: llmCtx.Model, Messages: msgs, Temperature: llmCtx.Temp, MaxTokens: llmCtx.MaxTokens}
}
