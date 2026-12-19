package mock

import (
	"context"
	"fmt"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/llm"
)

type Provider struct{}

func New(cfg map[string]any) (llm.Provider, error) { return &Provider{}, nil }
func (p *Provider) Name() string                   { return "mock" }

func (p *Provider) Chat(ctx context.Context, req llm.Request) (llm.Response, error) {
	var user string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == "user" {
			user = req.Messages[i].Content
			break
		}
	}
	switch {
	case strings.Contains(user, "Product Requirement Document") || strings.Contains(user, "PRD"):
		return llm.Response{Content: mockPRD(user), Model: "mock"}, nil
	case strings.Contains(user, "system design") || strings.Contains(user, "Architecture"):
		return llm.Response{Content: mockDesign(), Model: "mock"}, nil
	case strings.Contains(user, "task list") || strings.Contains(user, "Tasks"):
		return llm.Response{Content: mockTasks(), Model: "mock"}, nil
	case strings.Contains(user, "Implement") || strings.Contains(user, "source code"):
		return llm.Response{Content: mockCode(), Model: "mock"}, nil
	default:
		return llm.Response{Content: "Mock response:\n" + truncate(user, 400), Model: "mock"}, nil
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
func extractIdea(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) == 0 {
		return "the project"
	}
	return strings.TrimSpace(lines[len(lines)-1])
}

func mockPRD(user string) string {
	idea := extractIdea(user)
	return fmt.Sprintf("# PRD\n\n## Original Requirements\n%s\n\n## Product Goals\n- Deliver a simple, working MVP\n- Keep the design easy to extend\n- Provide clear documentation\n\n## User Stories\n- As a user, I can run the product and achieve the core goal.\n- As a user, I can understand how to use it from the README.\n- As a developer, I can extend features with minimal changes.\n\n## Functional Requirements\n- Implement the core functionality described in the requirements\n- Provide a CLI or UI entry point as appropriate\n- Handle basic errors gracefully\n\n## Non-Functional Requirements\n- Simple, readable code\n- Minimal dependencies\n\n## Acceptance Criteria\n- Running the project demonstrates the core use case end-to-end\n- Basic instructions are included\n", idea)
}
func mockDesign() string {
	return "# System Design\n\n## Overview\nA small modular application implementing the requested product.\n\n## Architecture\n- CLI/Entry point: parses input and runs the app\n- Core module: business logic\n- State: in-memory (or simple files) as needed\n\n## Components\n- main: wiring and startup\n- core: domain logic\n- ui/cli: user interaction\n\n## Data Flow\nUser input -> CLI -> Core -> Output\n\n## Tradeoffs\n- Favor simplicity and portability over completeness.\n"
}
func mockTasks() string {
	return "# Tasks\n\n1. Initialize project structure and entry point\n2. Implement core domain logic\n3. Add user interface/CLI interaction\n4. Add basic error handling\n5. Write README with usage instructions\n"
}
func mockCode() string {
	return "```text\n// Mock provider cannot generate full source code.\n// Re-run with --provider openai (and API key) for real code generation.\n```\n"
}

func init() { llm.Register("mock", New) }
