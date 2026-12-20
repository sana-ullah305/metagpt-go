package action

import (
	"context"
	"encoding/json"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

var GenerateQuestionsNode = NewActionNode(
	"Questions",
	"list[str]",
	"Task: Refer to the context to further inquire about the details that interest you, within a word limit of 150 words. Please provide the specific details you would like to inquire about here",
	[]string{"1. What ...", "2. How ...", "3. ..."},
)

type GenerateQuestions struct{}

func (a GenerateQuestions) Name() string { return "GenerateQuestions" }
func (a GenerateQuestions) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	node, err := GenerateQuestionsNode.Fill(ctx, ac, LastContent(in), "json")
	if err != nil {
		return message.Message{}, err
	}
	b, _ := json.MarshalIndent(node.InstructContent, "", "  ")
	if len(b) == 0 || string(b) == "null" {
		b = []byte(node.Content)
	}
	return Result(string(b), a.Name()), nil
}
