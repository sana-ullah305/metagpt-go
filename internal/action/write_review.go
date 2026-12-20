package action

import (
	"context"
	"encoding/json"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

var WriteReviewNode = ActionNodeFromChildren("WRITE_REVIEW_NODE", []*ActionNode{
	NewActionNode("Review", "List[str]", "Act as an experienced Reviewer and review the given output. Ask a series of critical questions, concisely and clearly, to help the writer improve their work.", []string{"This is a good PRD, but I think it can be improved by adding more details."}),
	NewActionNode("LGTM", "str", "LGTM/LBTM. If the output is good enough, give a LGTM (Looks Good To Me) to the writer, else LBTM (Looks Bad To Me).", "LGTM"),
})

type WriteReview struct{}

func (a WriteReview) Name() string { return "WriteReview" }
func (a WriteReview) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	node, err := WriteReviewNode.Fill(ctx, ac, LastContent(in), "json")
	if err != nil {
		return message.Message{}, err
	}
	b, _ := json.MarshalIndent(node.InstructContent, "", "  ")
	if len(b) == 0 || string(b) == "null" {
		b = []byte(node.Content)
	}
	return Result(string(b), a.Name()), nil
}
