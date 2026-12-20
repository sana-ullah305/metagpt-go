package action

// ActionOutput mirrors Python ActionOutput: holds raw LLM content and parsed
// structured content.
type ActionOutput struct {
	Content         string         `json:"content"`
	InstructContent map[string]any `json:"instruct_content,omitempty"`
}

func NewActionOutput(content string, instruct map[string]any) ActionOutput {
	return ActionOutput{Content: content, InstructContent: instruct}
}
