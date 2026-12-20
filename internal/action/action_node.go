package action

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const (
	ContentTag         = "CONTENT"
	LanguageConstraint = "Language: Please use the same language as Human INPUT."
	FormatConstraint   = "Format: output wrapped inside [CONTENT][/CONTENT] like format example, nothing else."
)

const SimpleTemplate = `
## context
%s

-----

## format example
%s

## nodes: "<node>: <type>  # <instruction>"
%s

## constraint
%s

## action
Follow instructions of nodes, generate output and make sure it follows the format example.
`

// ActionNode is a lightweight schema/prompt node inspired by MetaGPT's
// ActionNode. It is intentionally simpler than the Python dynamic-pydantic
// version, but preserves the key pieces: key/instruction/example, child
// composition, prompt compilation, and JSON/XML/raw fill.
type ActionNode struct {
	Key             string
	ExpectedType    string
	Instruction     string
	Example         any
	Content         string
	Schema          string // json, markdown, raw, xml
	Children        []*ActionNode
	InstructContent map[string]any
	Prev            []*ActionNode
	Next            []*ActionNode
}

func NewActionNode(key, expectedType, instruction string, example any) *ActionNode {
	return &ActionNode{Key: key, ExpectedType: expectedType, Instruction: instruction, Example: example}
}

func ActionNodeFromChildren(key string, children []*ActionNode) *ActionNode {
	return &ActionNode{Key: key, Children: children}
}

func (n *ActionNode) AddChild(c *ActionNode)        { n.Children = append(n.Children, c) }
func (n *ActionNode) AddChildren(cs ...*ActionNode) { n.Children = append(n.Children, cs...) }
func (n *ActionNode) AddPrev(node *ActionNode) {
	if node != nil {
		n.Prev = append(n.Prev, node)
	}
}
func (n *ActionNode) AddNext(node *ActionNode) {
	if node != nil {
		n.Next = append(n.Next, node)
	}
}

// Compile builds the prompt for this node.
func (n *ActionNode) Compile(context string, schema string) string {
	if schema == "" {
		schema = n.Schema
	}
	if schema == "raw" {
		return fmt.Sprintf("%s\n\n## Actions\n%s\n%s", context, LanguageConstraint, n.Instruction)
	}
	instruction := n.compileInstruction()
	example := n.compileExample(schema)
	constraint := LanguageConstraint + "\n" + FormatConstraint
	return fmt.Sprintf(SimpleTemplate, context, example, instruction, constraint)
}

func (n *ActionNode) compileInstruction() string {
	if len(n.Children) > 0 {
		var parts []string
		for _, c := range n.Children {
			parts = append(parts, fmt.Sprintf("- %s: %s  # %s", c.Key, c.ExpectedType, c.Instruction))
		}
		return strings.Join(parts, "\n")
	}
	return fmt.Sprintf("- %s: %s  # %s", n.Key, n.ExpectedType, n.Instruction)
}

func (n *ActionNode) compileExample(schema string) string {
	if schema == "xml" {
		return n.compileXMLExample()
	}
	ex := n.exampleMap()
	b, err := json.MarshalIndent(ex, "", "  ")
	if err != nil {
		b, _ = json.Marshal(ex)
	}
	return fmt.Sprintf("[%s]\n%s\n[/%s]", ContentTag, string(b), ContentTag)
}

func (n *ActionNode) compileXMLExample() string {
	if len(n.Children) > 0 {
		var b strings.Builder
		for _, c := range n.Children {
			fmt.Fprintf(&b, "<%s>%v</%s>\n", c.Key, c.Example, c.Key)
		}
		return b.String()
	}
	return fmt.Sprintf("<%s>%v</%s>", n.Key, n.Example, n.Key)
}

func (n *ActionNode) exampleMap() any {
	if len(n.Children) == 0 {
		return map[string]any{n.Key: n.Example}
	}
	m := map[string]any{}
	for _, c := range n.Children {
		m[c.Key] = c.Example
	}
	return m
}

// Fill asks the LLM to populate the node. It stores the raw content and parsed
// instruct content (best-effort) and returns the node.
func (n *ActionNode) Fill(ctx context.Context, ac Context, reqContext string, schema string) (*ActionNode, error) {
	if schema == "" {
		schema = n.Schema
	}
	if schema == "" {
		schema = "json"
	}
	prompt := n.Compile(reqContext, schema)
	_, llmReq := Prompt(ac, "You are a precise structured-output assistant. Follow the format exactly.", prompt)
	resp, err := ac.LLM.Chat(ctx, llmReq)
	if err != nil {
		return nil, err
	}
	n.Content = strings.TrimSpace(resp.Content)
	n.InstructContent = n.parseContent(n.Content, schema)
	return n, nil
}

func (n *ActionNode) parseContent(content string, schema string) map[string]any {
	if schema == "raw" {
		return map[string]any{n.Key: content}
	}
	if schema == "xml" {
		out := map[string]any{}
		children := n.Children
		if len(children) == 0 {
			children = []*ActionNode{n}
		}
		for _, c := range children {
			re := regexp.MustCompile("(?s)<" + regexp.QuoteMeta(c.Key) + ">(.*?)</" + regexp.QuoteMeta(c.Key) + ">")
			if m := re.FindStringSubmatch(content); len(m) > 1 {
				out[c.Key] = strings.TrimSpace(m[1])
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	if m, err := ExtractJSON[map[string]any](content); err == nil {
		return m
	}
	if len(n.Children) == 0 {
		if v, err := ExtractJSON[any](content); err == nil {
			return map[string]any{n.Key: v}
		}
	}
	return map[string]any{}
}

func (n *ActionNode) Get(key string) (any, bool) {
	if n.InstructContent == nil {
		return nil, false
	}
	v, ok := n.InstructContent[key]
	return v, ok
}

func (n *ActionNode) GetString(key string) string {
	v, ok := n.Get(key)
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}
