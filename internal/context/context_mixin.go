package context

import (
	"github.com/sana-ullah305/metagpt-go/internal/config"
	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// ContextMixin mirrors MetaGPT's ContextMixin, providing access to config,
// context, and LLM with private overrides.
type ContextMixin struct {
	PrivateContext *Context
	PrivateConfig  *config.Config
	PrivateLLM     llm.Provider
}

func (m *ContextMixin) SetContext(ctx *Context, override bool) {
	if override || m.PrivateContext == nil {
		m.PrivateContext = ctx
	}
}

func (m *ContextMixin) SetConfig(cfg *config.Config, override bool) {
	if override || m.PrivateConfig == nil {
		m.PrivateConfig = cfg
	}
}

func (m *ContextMixin) SetLLM(provider llm.Provider, override bool) {
	if override || m.PrivateLLM == nil {
		m.PrivateLLM = provider
	}
}

func (m *ContextMixin) GetContext() *Context {
	if m.PrivateContext != nil {
		return m.PrivateContext
	}
	return Default()
}

func (m *ContextMixin) GetConfig() config.Config {
	if m.PrivateConfig != nil {
		return *m.PrivateConfig
	}
	return m.GetContext().Config
}

func (m *ContextMixin) GetLLM() (llm.Provider, error) {
	if m.PrivateLLM != nil {
		return m.PrivateLLM, nil
	}
	ctx := m.GetContext()
	p, err := ctx.LLM()
	if err == nil {
		m.PrivateLLM = p
	}
	return p, err
}
