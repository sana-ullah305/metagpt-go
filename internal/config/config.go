package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type LLMConfig struct {
	Provider    string  `json:"provider" yaml:"provider"`
	Model       string  `json:"model" yaml:"model"`
	BaseURL     string  `json:"base_url" yaml:"base_url"`
	APIKey      string  `json:"api_key" yaml:"api_key"`
	Temperature float64 `json:"temperature" yaml:"temperature"`
	MaxTokens   int     `json:"max_tokens" yaml:"max_tokens"`
}

type Config struct {
	LLM LLMConfig `json:"llm" yaml:"llm"`
}

func Default() Config {
	return Config{LLM: LLMConfig{
		Provider:    envOr("METAGPT_PROVIDER", "openai"),
		Model:       envOr("METAGPT_MODEL", "gpt-4o-mini"),
		BaseURL:     envOr("METAGPT_BASE_URL", "https://api.openai.com/v1"),
		APIKey:      os.Getenv("OPENAI_API_KEY"),
		Temperature: 0.2,
		MaxTokens:   2048,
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
	}
}

func discover() string {
	candidates := []string{"./config.json", "./metagpt-go.json"}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, ".config", "metagpt-go", "config.json"),
		)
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
