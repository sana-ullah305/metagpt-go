package action

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

const (
	writePRDContextTemplate = "### Project Name\n%s\n\n### Original Requirements\n%s\n\n### Search Information\n-\n"
	writePRDNewReqTemplate  = "### Legacy Content\n%s\n\n### New Requirements\n%s\n"
)

// WritePRD generates or refines a PRD from requirements.
type WritePRD struct{}

func (a WritePRD) Name() string { return "WritePRD" }

func (a WritePRD) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	req := LastContent(in)
	legacy := FindByCause(in, "WritePRD")
	project := ac.Project
	if project == "" {
		project = "project"
	}
	var node *ActionNode
	var err error
	if stringsTrim(legacy) != "" && stringsTrim(legacy) != stringsTrim(req) {
		prompt := fmt.Sprintf(writePRDNewReqTemplate, legacy, req)
		node, err = RefinedPRDNode.Fill(ctx, ac, prompt, "json")
	} else {
		prompt := fmt.Sprintf(writePRDContextTemplate, project, req)
		node, err = WritePRDNode.Fill(ctx, ac, prompt, "json")
	}
	if err != nil {
		// fallback to plain PRD generation for robustness
		system := "You are a Product Manager. Produce a clear, structured Product Requirement Document (PRD) in Markdown. Include: Original Requirements, Product Goals, User Stories, Functional Requirements, Non-Functional Requirements, Acceptance Criteria. Be concrete but concise."
		rsp, ferr := Chat(ctx, ac, system, "Write a PRD for the following requirement:\n\n"+req)
		if ferr != nil {
			return message.Message{}, ferr
		}
		return SaveWorkspace(ac, "docs/prd.md", rsp, a.Name())
	}
	content := node.Content
	if b, mErr := json.MarshalIndent(node.InstructContent, "", "  "); mErr == nil && string(b) != "null" && string(b) != "{}" {
		content = string(b)
	}
	if ac.Workspace != "" {
		_, _ = WriteFile(ac.Workspace, "docs/prd.json", content)
		// also write a simple md view
		md := "# PRD\n\n```json\n" + content + "\n```\n"
		_, _ = WriteFile(ac.Workspace, "docs/prd.md", md)
	}
	return Result(content, a.Name()), nil
}

func stringsTrim(s string) string { return strings.TrimSpace(s) }
