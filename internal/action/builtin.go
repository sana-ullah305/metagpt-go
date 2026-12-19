package action

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

func lastContent(msgs []message.Message) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if strings.TrimSpace(msgs[i].Content) != "" {
			return msgs[i].Content
		}
	}
	return ""
}

func findByCause(msgs []message.Message, cause string) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].CauseBy == cause {
			return msgs[i].Content
		}
	}
	return ""
}

func writeFile(workspace, rel, content string) (string, error) {
	path := filepath.Join(workspace, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

type UserRequirement struct{ Content string }

func (a UserRequirement) Name() string { return "UserRequirement" }
func (a UserRequirement) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	return message.New(a.Content).WithCause(a.Name()), nil
}

type WritePRD struct{}

func (a WritePRD) Name() string { return "WritePRD" }
func (a WritePRD) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	req := lastContent(in)
	system := "You are a Product Manager. Produce a clear, structured Product Requirement Document (PRD) in Markdown. Include: Original Requirements, Product Goals, User Stories, Functional Requirements, Non-Functional Requirements, Acceptance Criteria. Be concrete but concise."
	user := "Write a PRD for the following requirement:\n\n" + req
	_, reqLLM := Prompt(ac, system, user)
	resp, err := ac.LLM.Chat(ctx, reqLLM)
	if err != nil {
		return message.Message{}, err
	}
	if ac.Workspace != "" {
		_, _ = writeFile(ac.Workspace, "docs/prd.md", resp.Content)
	}
	return message.New(resp.Content).WithCause(a.Name()), nil
}

type WriteDesign struct{}

func (a WriteDesign) Name() string { return "WriteDesign" }
func (a WriteDesign) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	prd := findByCause(in, "WritePRD")
	if prd == "" {
		prd = lastContent(in)
	}
	system := "You are a Software Architect. Produce a practical system design in Markdown based on the PRD. Include: Overview, Architecture, Components, Data Models/State, Key Flows, API/CLI (if any), Risks/Tradeoffs."
	user := "Create a system design for this PRD:\n\n" + prd
	_, reqLLM := Prompt(ac, system, user)
	resp, err := ac.LLM.Chat(ctx, reqLLM)
	if err != nil {
		return message.Message{}, err
	}
	if ac.Workspace != "" {
		_, _ = writeFile(ac.Workspace, "docs/design.md", resp.Content)
	}
	return message.New(resp.Content).WithCause(a.Name()), nil
}

type WriteTasks struct{}

func (a WriteTasks) Name() string { return "WriteTasks" }
func (a WriteTasks) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	prd := findByCause(in, "WritePRD")
	design := findByCause(in, "WriteDesign")
	system := "You are a Tech Lead. Produce an actionable task list in Markdown. Include milestones and concrete tasks with file/module hints. Keep it realistic for a small MVP."
	user := fmt.Sprintf("Based on the PRD and design, produce an implementation task list.\n\nPRD:\n%s\n\nDESIGN:\n%s", prd, design)
	_, reqLLM := Prompt(ac, system, user)
	resp, err := ac.LLM.Chat(ctx, reqLLM)
	if err != nil {
		return message.Message{}, err
	}
	if ac.Workspace != "" {
		_, _ = writeFile(ac.Workspace, "docs/tasks.md", resp.Content)
	}
	return message.New(resp.Content).WithCause(a.Name()), nil
}

type WriteCode struct{}

func (a WriteCode) Name() string { return "WriteCode" }
func (a WriteCode) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	prd := findByCause(in, "WritePRD")
	design := findByCause(in, "WriteDesign")
	tasks := findByCause(in, "WriteTasks")
	system := "You are a Senior Software Engineer. Generate a small, working MVP implementation as described. Output MUST be in the following format: for each file emit a line `=== FILE: relative/path ===` followed by the file content, then repeat. Include a README.md with run instructions. Prefer Go or Python standard library unless the requirement implies otherwise. Keep it minimal but runnable."
	user := fmt.Sprintf("Implement the project.\n\nPRD:\n%s\n\nDESIGN:\n%s\n\nTASKS:\n%s\n\nReturn files in the specified format.", prd, design, tasks)
	_, reqLLM := Prompt(ac, system, user)
	resp, err := ac.LLM.Chat(ctx, reqLLM)
	if err != nil {
		return message.Message{}, err
	}
	files := parseFiles(resp.Content)
	if len(files) == 0 {
		// fallback: save raw output
		if ac.Workspace != "" {
			_, _ = writeFile(ac.Workspace, "output.txt", resp.Content)
		}
		return message.New(resp.Content).WithCause(a.Name()), nil
	}
	if ac.Workspace != "" {
		for rel, content := range files {
			_, _ = writeFile(ac.Workspace, rel, content)
		}
	}
	var names []string
	for k := range files {
		names = append(names, k)
	}
	return message.New("Generated files:\n- " + strings.Join(names, "\n- ")).WithCause(a.Name()), nil
}

func parseFiles(s string) map[string]string {
	lines := strings.Split(s, "\n")
	out := map[string]string{}
	var cur string
	var buf []string
	flush := func() {
		if cur == "" {
			return
		}
		content := strings.TrimPrefix(strings.Join(buf, "\n"), "\n")
		out[cur] = content
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "=== FILE:") && strings.HasSuffix(strings.TrimSpace(line), "===") {
			flush()
			name := strings.TrimSpace(strings.TrimPrefix(line, "=== FILE:"))
			name = strings.TrimSpace(strings.TrimSuffix(name, "==="))
			name = strings.TrimSpace(name)
			name = strings.TrimPrefix(name, "./")
			cur = name
			buf = nil
			continue
		}
		if cur != "" {
			buf = append(buf, line)
		}
	}
	flush()
	// basic safety: drop absolute/parent paths
	for k := range out {
		clean := filepath.Clean(k)
		if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) || clean == "." {
			delete(out, k)
		}
	}
	return out
}
