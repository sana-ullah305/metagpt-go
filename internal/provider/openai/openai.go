package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

type Provider struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func (p *Provider) Name() string { return "openai" }

type chatReq struct {
	Model       string        `json:"model"`
	Messages    []llm.Message `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}
type chatResp struct {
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
	if p.APIKey == "" {
		return llm.Response{}, fmt.Errorf("openai api key is empty")
	}
	body, _ := json.Marshal(chatReq{Model: req.Model, Messages: req.Messages, Temperature: req.Temperature, MaxTokens: req.MaxTokens})
	url := strings.TrimRight(p.BaseURL, "/") + "/chat/completions"
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return llm.Response{}, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	hreq.Header.Set("Authorization", "Bearer "+p.APIKey)
	resp, err := p.Client.Do(hreq)
	if err != nil {
		return llm.Response{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var cr chatResp
	if err := json.Unmarshal(b, &cr); err != nil {
		return llm.Response{}, fmt.Errorf("openai decode: %w: %s", err, string(b))
	}
	if cr.Error != nil {
		return llm.Response{}, fmt.Errorf("openai: %s", cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return llm.Response{}, fmt.Errorf("openai: no choices")
	}
	return llm.Response{Content: cr.Choices[0].Message.Content, Model: req.Model}, nil
}

func init() {
	llm.Register("openai", func(cfg map[string]any) (llm.Provider, error) {
		base, _ := cfg["base_url"].(string)
		if base == "" {
			base = os.Getenv("METAGPT_BASE_URL")
		}
		if base == "" {
			base = "https://api.openai.com/v1"
		}
		key, _ := cfg["api_key"].(string)
		if key == "" {
			key = os.Getenv("OPENAI_API_KEY")
		}
		return &Provider{BaseURL: base, APIKey: key, Client: &http.Client{Timeout: 120 * time.Second}}, nil
	})
}
