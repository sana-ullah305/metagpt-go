package action

import (
	"context"
	"encoding/json"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

var PrepareInterviewQuestionsNode = NewActionNode(
	"Questions",
	"list[str]",
	"Role: You are an interviewer of our company who is well-knonwn in frontend or backend develop;\nRequirement: Provide a list of questions for the interviewer to ask the interviewee, by reading the resume of the interviewee in the context.\nAttention: Provide as markdown block as the format above, at least 10 questions.",
	[]string{"1. What ...", "2. How ..."},
)

type PrepareInterview struct{}

func (a PrepareInterview) Name() string { return "PrepareInterview" }
func (a PrepareInterview) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	node, err := PrepareInterviewQuestionsNode.Fill(ctx, ac, LastContent(in), "json")
	if err != nil {
		return message.Message{}, err
	}
	b, _ := json.MarshalIndent(node.InstructContent, "", "  ")
	if len(b) == 0 || string(b) == "null" {
		b = []byte(node.Content)
	}
	return Result(string(b), a.Name()), nil
}
