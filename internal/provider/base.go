package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// BaseHTTPProvider is a shared OpenAI-compatible chat client used by providers
// whose API is OpenAI-compatible (openai, azure, ollama, dashscope, gemini, etc.).
type BaseHTTPProvider struct {
	name    string
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewBaseHTTPProvider(name, baseURL, apiKey string) *BaseHTTPProvider {
	return &BaseHTTPProvider{
		name:    name,
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		client:  &http.Client{Timeout: 120 * time.Second},
	}
}

func (p *BaseHTTPProvider) Name() string { return p.name }

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []llm.Message `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type,omitempty"`
		Code    any    `json:"code,omitempty"`
	} `json:"error,omitempty"`
}

func (p *BaseHTTPProvider) chat(ctx context.Context, model string, messages []llm.Message, temp float64, maxTokens int) (llm.Response, error) {
	payload := chatRequest{Model: model, Messages: messages, Temperature: temp, MaxTokens: maxTokens, Stream: false}
	body, err := json.Marshal(payload)
	if err != nil {
		return llm.Response{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", strings.NewReader(string(body)))
	if err != nil {
		return llm.Response{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return llm.Response{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return llm.Response{}, fmt.Errorf("%s: http %d: %s", p.name, resp.StatusCode, truncate(string(raw), 500))
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return llm.Response{}, fmt.Errorf("%s: decode response: %w: %s", p.name, err, truncate(string(raw), 300))
	}
	if cr.Error != nil {
		return llm.Response{}, fmt.Errorf("%s: %s", p.name, cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return llm.Response{}, fmt.Errorf("%s: no choices returned", p.name)
	}
	return llm.Response{Content: cr.Choices[0].Message.Content, Model: model}, nil
}

func (p *BaseHTTPProvider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	return p.chat(ctx, req.Model, req.Messages, req.Temperature, req.MaxTokens)
}

func cfgValue(cfg map[string]any, key, def string) string {
	if v, ok := cfg[key].(string); ok && v != "" {
		return v
	}
	return def
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
