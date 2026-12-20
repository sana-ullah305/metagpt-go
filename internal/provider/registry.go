// Package provider bundles concrete LLM provider implementations for MetaGPT-Go.
// Each concrete provider registers itself with the llm.Registry via init(),
// keyed by provider name (e.g. "openai", "anthropic", "azure", "ollama", ...).
// The llm.Registry (internal/llm) is the single registration point used by
// internal/llm.New(name, cfg).
package provider
