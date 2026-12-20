package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type LLMType string

type LLMConfig struct {
	APIType         LLMType `json:"api_type" yaml:"api_type"`
	Provider        string  `json:"provider" yaml:"provider"`
	Model           string  `json:"model" yaml:"model"`
	BaseURL         string  `json:"base_url" yaml:"base_url"`
	APIKey          string  `json:"api_key" yaml:"api_key"`
	Temperature     float64 `json:"temperature" yaml:"temperature"`
	MaxTokens       int     `json:"max_tokens" yaml:"max_tokens"`
	MaxToken        int     `json:"max_token" yaml:"max_token"`
	Timeout         int     `json:"timeout" yaml:"timeout"`
	CalcUsage       bool    `json:"calc_usage" yaml:"calc_usage"`
	UseSystemPrompt bool    `json:"use_system_prompt" yaml:"use_system_prompt"`
	PricingPlan     string  `json:"pricing_plan" yaml:"pricing_plan"`
}

func (c LLMConfig) ToMap() map[string]any {
	return map[string]any{
		"api_type": c.APIType, "provider": c.Provider, "model": c.Model, "base_url": c.BaseURL,
		"api_key": c.APIKey, "temperature": c.Temperature, "max_tokens": c.MaxTokens,
		"max_token": c.MaxToken, "timeout": c.Timeout, "calc_usage": c.CalcUsage,
		"use_system_prompt": c.UseSystemPrompt, "pricing_plan": c.PricingPlan,
	}
}

func LLMConfigFromMap(m map[string]any) LLMConfig {
	cfg := LLMConfig{}
	if m == nil {
		return cfg
	}
	getS := func(k string) string {
		if v, ok := m[k].(string); ok {
			return v
		}
		return ""
	}
	getI := func(k string) int {
		switch v := m[k].(type) {
		case float64:
			return int(v)
		case int:
			return v
		default:
			return 0
		}
	}
	getF := func(k string) float64 {
		switch v := m[k].(type) {
		case float64:
			return v
		case int:
			return float64(v)
		default:
			return 0
		}
	}
	getB := func(k string) bool {
		if v, ok := m[k].(bool); ok {
			return v
		}
		return false
	}
	cfg.APIType = LLMType(getS("api_type"))
	cfg.Provider = getS("provider")
	cfg.Model = getS("model")
	cfg.BaseURL = getS("base_url")
	cfg.APIKey = getS("api_key")
	cfg.Temperature = getF("temperature")
	cfg.MaxTokens = getI("max_tokens")
	cfg.MaxToken = getI("max_token")
	cfg.Timeout = getI("timeout")
	cfg.CalcUsage = getB("calc_usage")
	cfg.UseSystemPrompt = getB("use_system_prompt")
	cfg.PricingPlan = getS("pricing_plan")
	if cfg.Provider == "" && cfg.APIType != "" {
		cfg.Provider = string(cfg.APIType)
	}
	if cfg.APIType == "" && cfg.Provider != "" {
		cfg.APIType = LLMType(cfg.Provider)
	}
	return cfg
}

type Config struct {
	LLM          LLMConfig      `json:"llm" yaml:"llm"`
	ProjectPath  string         `json:"project_path,omitempty"`
	ProjectName  string         `json:"project_name,omitempty"`
	PromptSchema string         `json:"prompt_schema,omitempty"`
	Extra        map[string]any `json:"extra,omitempty"`
}

func Default() Config {
	return Config{LLM: LLMConfig{
		APIType:         LLMType(envOr("METAGPT_PROVIDER", "openai")),
		Provider:        envOr("METAGPT_PROVIDER", "openai"),
		Model:           envOr("METAGPT_MODEL", "gpt-4o-mini"),
		BaseURL:         envOr("METAGPT_BASE_URL", "https://api.openai.com/v1"),
		APIKey:          os.Getenv("OPENAI_API_KEY"),
		Temperature:     0.2,
		MaxTokens:       2048,
		UseSystemPrompt: true,
	}}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// Load loads config from a JSON file if provided/found. Environment variables override.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		path = discover()
	}
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return cfg, err
		}
		s := os.ExpandEnv(string(b))
		if err := json.Unmarshal([]byte(s), &cfg); err != nil {
			return cfg, err
		}
	}
	applyEnvOverrides(&cfg)
	if cfg.LLM.Provider == "" {
		cfg.LLM.Provider = string(cfg.LLM.APIType)
	}
	if cfg.LLM.APIType == "" {
		cfg.LLM.APIType = LLMType(cfg.LLM.Provider)
	}
	if cfg.LLM.Provider == "" {
		cfg.LLM.Provider = "openai"
	}
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("OPENAI_API_KEY"); v != "" && cfg.LLM.APIKey == "" {
		cfg.LLM.APIKey = v
	}
	if v := os.Getenv("METAGPT_MODEL"); v != "" {
		cfg.LLM.Model = v
	}
	if v := os.Getenv("METAGPT_BASE_URL"); v != "" {
		cfg.LLM.BaseURL = v
	}
	if v := os.Getenv("METAGPT_PROVIDER"); v != "" {
		cfg.LLM.Provider = v
		cfg.LLM.APIType = LLMType(v)
	}
}

func discover() string {
	candidates := []string{"./config.json", "./metagpt-go.json"}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".config", "metagpt-go", "config.json"))
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.LLM.Provider) == "" {
		return errors.New("llm.provider is required")
	}
	if strings.TrimSpace(c.LLM.Model) == "" {
		return errors.New("llm.model is required")
	}
	if c.LLM.Provider == "openai" && strings.TrimSpace(c.LLM.APIKey) == "" {
		return errors.New("llm.api_key is required for openai provider (set OPENAI_API_KEY) or use --provider mock")
	}
	return nil
}
