package llm

import "context"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type Response struct {
	Content string `json:"content"`
	Model   string `json:"model,omitempty"`
}

type Provider interface {
	Name() string
	Chat(ctx context.Context, req Request) (Response, error)
}

type Factory func(cfg map[string]any) (Provider, error)

var registry = map[string]Factory{}

func Register(name string, f Factory) { registry[name] = f }

func New(name string, cfg map[string]any) (Provider, error) {
	f, ok := registry[name]
	if !ok {
		return nil, &UnknownProviderError{Name: name}
	}
	return f(cfg)
}

type UnknownProviderError struct{ Name string }

func (e *UnknownProviderError) Error() string { return "unknown llm provider: " + e.Name }
