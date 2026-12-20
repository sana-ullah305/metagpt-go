package mock

import (
	"context"
	"fmt"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

type Provider struct{}

func (p *Provider) Name() string { return "mock" }
func (p *Provider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	_ = ctx
	last := llm.LastUserContent(req.Messages)
	// deterministic small response useful for tests
	if strings.TrimSpace(last) == "" {
		last = "ok"
	}
	return llm.Response{Content: fmt.Sprintf("[mock:%s] %s", req.Model, truncate(last, 400)), Model: req.Model}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func init() {
	llm.Register("mock", func(cfg map[string]any) (llm.Provider, error) { return &Provider{}, nil })
}
