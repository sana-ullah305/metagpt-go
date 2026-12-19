package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

type Provider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

type config struct {
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
}

func New(cfg map[string]any) (llm.Provider, error) {
	// best-effort decode
	b, _ := json.Marshal(cfg)
	var c config
	_ = json.Unmarshal(b, &c)
	if c.BaseURL == "" {
		c.BaseURL = "https://api.openai.com/v1"
	}
	if c.APIKey == "" {
		return nil, errors.New("openai: api_key is required")
	}
	return &Provider{
		baseURL: strings.TrimRight(c.BaseURL, "/"),
		apiKey:  c.APIKey,
		client:  &http.Client{Timeout: 120 * time.Second},
	}, nil
}

func (p *Provider) Name() string { return "openai" }

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []llm.Message `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (p *Provider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	payload := chatRequest{Model: req.Model, Messages: req.Messages, Temperature: req.Temperature, MaxTokens: req.MaxTokens}
	body, err := json.Marshal(payload)
	if err != nil {
		return llm.Response{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return llm.Response{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return llm.Response{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return llm.Response{}, fmt.Errorf("openai: http %d: %s", resp.StatusCode, truncate(string(raw), 500))
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return llm.Response{}, fmt.Errorf("openai: decode response: %w: %s", err, truncate(string(raw), 300))
	}
	if cr.Error != nil {
		return llm.Response{}, errors.New("openai: " + cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return llm.Response{}, errors.New("openai: no choices returned")
	}
	return llm.Response{Content: cr.Choices[0].Message.Content, Model: req.Model}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func init() {
	llm.Register("openai", New)
}
