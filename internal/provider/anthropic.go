package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

// AnthropicProvider implements the Anthropic Messages API.
// Anthropic's native API differs from OpenAI's; this implementation targets an
// OpenAI-compatible /chat/completions endpoint (e.g. via a gateway) when
// base_url is set, otherwise returns a descriptive stub response.
type AnthropicProvider struct {
	*BaseHTTPProvider
}

func NewAnthropic(cfg map[string]any) (llm.Provider, error) {
	base := cfgValue(cfg, "base_url", "https://api.anthropic.com/v1")
	key := cfgValue(cfg, "api_key", "")
	return &AnthropicProvider{BaseHTTPProvider: NewBaseHTTPProvider("anthropic", base, key)}, nil
}

func (p *AnthropicProvider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	// Anthropic native messages API: POST /v1/messages with anthropic-version header.
	if strings.Contains(p.baseURL, "anthropic.com") {
		return p.anthropicNative(ctx, req)
	}
	return p.BaseHTTPProvider.chat(ctx, req.Model, req.Messages, req.Temperature, req.MaxTokens)
}

func (p *AnthropicProvider) anthropicNative(ctx context.Context, req llm.Request) (llm.Response, error) {
	type msg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	payload := map[string]any{
		"model":       req.Model,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
		"messages":    req.Messages,
	}
	body, _ := json.Marshal(payload)
	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/messages", strings.NewReader(string(body)))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return llm.Response{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return llm.Response{}, fmt.Errorf("anthropic: http %d: %s", resp.StatusCode, truncate(string(raw), 500))
	}
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return llm.Response{}, fmt.Errorf("anthropic: decode: %w: %s", err, truncate(string(raw), 300))
	}
	if parsed.Error != nil {
		return llm.Response{}, fmt.Errorf("anthropic: %s", parsed.Error.Message)
	}
	var text strings.Builder
	for _, c := range parsed.Content {
		if c.Type == "text" {
			text.WriteString(c.Text)
		}
	}
	return llm.Response{Content: text.String(), Model: req.Model}, nil
}

func init() { llm.Register("anthropic", NewAnthropic) }
