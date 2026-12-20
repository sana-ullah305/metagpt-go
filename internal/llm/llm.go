package llm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Message represents a chat message. Content is text; multimodal parts can be
// carried in MultiContent for providers that support it.
type Message struct {
	Role         string         `json:"role"`
	Content      string         `json:"content"`
	MultiContent []ContentPart  `json:"multi_content,omitempty"`
	Name         string         `json:"name,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

type ContentPart struct {
	Type     string    `json:"type"` // text|image_url
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

type ImageURL struct {
	URL string `json:"url"`
}

type Request struct {
	Model       string         `json:"model"`
	Messages    []Message      `json:"messages"`
	Temperature float64        `json:"temperature,omitempty"`
	MaxTokens   int            `json:"max_tokens,omitempty"`
	TopP        float64        `json:"top_p,omitempty"`
	Stream      bool           `json:"stream,omitempty"`
	Stop        []string       `json:"stop,omitempty"`
	Timeout     time.Duration  `json:"-"`
	Extra       map[string]any `json:"extra,omitempty"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type Response struct {
	Content          string `json:"content"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
	Model            string `json:"model,omitempty"`
	FinishReason     string `json:"finish_reason,omitempty"`
	Usage            Usage  `json:"usage,omitempty"`
	Raw              any    `json:"-"`
}

// Provider is the core LLM provider interface.
type Provider interface {
	Name() string
	Chat(ctx context.Context, req Request) (Response, error)
}

// StreamProvider optionally supports streaming completion.
type StreamProvider interface {
	Provider
	ChatStream(ctx context.Context, req Request, onDelta func(delta string)) (Response, error)
}

type Factory func(cfg map[string]any) (Provider, error)

var registry = map[string]Factory{}

// Register registers a provider factory by name.
func Register(name string, f Factory) {
	if name == "" || f == nil {
		return
	}
	registry[normalizeName(name)] = f
}

// RegisterAlias registers an existing factory under another name.
func RegisterAlias(alias, target string) {
	f, ok := registry[normalizeName(target)]
	if !ok {
		return
	}
	registry[normalizeName(alias)] = f
}

func New(name string, cfg map[string]any) (Provider, error) {
	f, ok := registry[normalizeName(name)]
	if !ok {
		return nil, &UnknownProviderError{Name: name}
	}
	return f(cfg)
}

func MustNew(name string, cfg map[string]any) Provider {
	p, err := New(name, cfg)
	if err != nil {
		panic(err)
	}
	return p
}

func Providers() []string {
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	return out
}

type UnknownProviderError struct{ Name string }

func (e *UnknownProviderError) Error() string { return "unknown llm provider: " + e.Name }

func normalizeName(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// Simple helpers mirroring BaseLLM message formatting.
func SystemMsg(content string) Message { return Message{Role: "system", Content: content} }
func UserMsg(content string) Message   { return Message{Role: "user", Content: content} }
func AssistantMsg(content string) Message {
	return Message{Role: "assistant", Content: content}
}

func EnsureMessages(msgs []Message, systemPrompt string, useSystem bool) []Message {
	out := make([]Message, 0, len(msgs)+1)
	if useSystem && strings.TrimSpace(systemPrompt) != "" {
		// only add if not already present
		hasSystem := false
		for _, m := range msgs {
			if m.Role == "system" {
				hasSystem = true
				break
			}
		}
		if !hasSystem {
			out = append(out, SystemMsg(systemPrompt))
		}
	}
	out = append(out, msgs...)
	return out
}

func LastUserContent(msgs []Message) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "user" {
			return msgs[i].Content
		}
	}
	if len(msgs) > 0 {
		return msgs[len(msgs)-1].Content
	}
	return ""
}

var ErrNotSupported = errors.New("not supported")

func ValidateRequest(req Request) error {
	if strings.TrimSpace(req.Model) == "" {
		return fmt.Errorf("llm: model is required")
	}
	if len(req.Messages) == 0 {
		return fmt.Errorf("llm: messages are required")
	}
	return nil
}
