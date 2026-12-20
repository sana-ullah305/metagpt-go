package action

import (
	"context"
	"fmt"
	"strings"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// Skill models a callable skill (Python's Skill dataclass shape).
type Skill struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Arguments   map[string]string `json:"arguments,omitempty"`
	Examples    []SkillExample    `json:"examples,omitempty"`
}

type SkillExample struct {
	Ask    string `json:"ask"`
	Answer string `json:"answer"`
}

// ArgumentsParingAction asks the LLM to extract function args for a skill.
// Named to match the Python class name.
type ArgumentsParingAction struct {
	Skill Skill
	Ask   string
}

func (a ArgumentsParingAction) Name() string { return "ArgumentsParingAction" }
func (a ArgumentsParingAction) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	ask := a.Ask
	if ask == "" {
		ask = LastContent(in)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s function parameters description:\n", a.Skill.Name)
	for k, v := range a.Skill.Arguments {
		fmt.Fprintf(&b, "parameter `%s`: %s\n", k, v)
	}
	b.WriteString("\n---\nExamples:\n")
	for _, ex := range a.Skill.Examples {
		fmt.Fprintf(&b, "If want you to do `%s`, return `%s` brief and clear.\n", ex.Ask, ex.Answer)
	}
	b.WriteString("\n---\n")
	fmt.Fprintf(&b, "\nRefer to the `%s` function description, and fill in the function parameters according to the example \"I want you to do xx\" in the Examples section.", a.Skill.Name)
	fmt.Fprintf(&b, "\nNow I want you to do `%s`, return function parameters in Examples format above, brief and clear.", ask)
	_, req := Prompt(ac, "You are a function parser. You can convert spoken words into function parameters.", b.String())
	resp, err := ac.LLM.Chat(ctx, req)
	if err != nil {
		return message.Message{}, err
	}
	return Result(resp.Content, a.Name()), nil
}

// SkillAction is a best-effort Go equivalent of Python's SkillAction.
// In Python it calls `metagpt.learn.<skill.Name>`; Go has no such module, so we
// return the planned invocation as structured text.
type SkillAction struct {
	Skill Skill
	Args  map[string]any
}

func (a SkillAction) Name() string { return "SkillAction" }
func (a SkillAction) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	_ = ctx
	_ = ac
	_ = in
	return Result(fmt.Sprintf("skill=%s args=%v (skill execution not migrated; implement provider-specific skills in Go)", a.Skill.Name, a.Args), a.Name()), nil
}
