package context

import (
	"context"
	"os"

	"github.com/sana-ullah305/metagpt-go/internal/config"
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// AttrDict is a loose key-value container similar to MetaGPT's AttrDict.
type AttrDict map[string]any

func NewAttrDict() AttrDict { return AttrDict{} }

func (a AttrDict) Get(key string, def any) any {
	if a == nil {
		return def
	}
	if v, ok := a[key]; ok {
		return v
	}
	return def
}

func (a AttrDict) Set(key string, val any) {
	if a == nil {
		return
	}
	a[key] = val
}

func (a AttrDict) Remove(key string) { delete(a, key) }

// CostManager is a minimal cost tracker placeholder.
type CostManager struct {
	TotalPromptTokens     int     `json:"total_prompt_tokens"`
	TotalCompletionTokens int     `json:"total_completion_tokens"`
	TotalCost             float64 `json:"total_cost"`
}

func (c *CostManager) Update(promptTokens, completionTokens int, cost float64) {
	c.TotalPromptTokens += promptTokens
	c.TotalCompletionTokens += completionTokens
	c.TotalCost += cost
}

// Context is the runtime environment context for MetaGPT-Go.
type Context struct {
	KWArgs      AttrDict
	Config      config.Config
	CostManager CostManager
	LLMProvider llm.Provider
}

func New(cfg config.Config) *Context {
	return &Context{KWArgs: NewAttrDict(), Config: cfg}
}

func Default() *Context {
	cfg, _ := config.Load("")
	return New(cfg)
}

func (c *Context) NewEnviron() []string {
	return os.Environ()
}

// LLM returns/initializes the configured LLM provider.
func (c *Context) LLM() (llm.Provider, error) {
	if c.LLMProvider != nil {
		return c.LLMProvider, nil
	}
	p, err := llm.New(c.Config.LLM.Provider, map[string]any{
		"api_key":    c.Config.LLM.APIKey,
		"base_url":   c.Config.LLM.BaseURL,
		"model":      c.Config.LLM.Model,
		"max_tokens": c.Config.LLM.MaxTokens,
	})
	if err != nil {
		return nil, err
	}
	c.LLMProvider = p
	return p, nil
}

func (c *Context) LLMWithConfig(llmCfg config.LLMConfig) (llm.Provider, error) {
	return llm.New(llmCfg.Provider, map[string]any{
		"api_key":    llmCfg.APIKey,
		"base_url":   llmCfg.BaseURL,
		"model":      llmCfg.Model,
		"max_tokens": llmCfg.MaxTokens,
	})
}

func (c *Context) ToContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxKey{}, c)
}

type ctxKey struct{}

func FromContext(ctx context.Context) (*Context, bool) {
	v, ok := ctx.Value(ctxKey{}).(*Context)
	return v, ok
}
