package action

import (
	"context"
	"fmt"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// WritePRDReview provides feedback on a PRD.
type WritePRDReview struct{}

func (a WritePRDReview) Name() string { return "WritePRDReview" }
func (a WritePRDReview) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	prd := FindByCause(in, "WritePRD")
	if prd == "" {
		prd = LastContent(in)
	}
	prompt := fmt.Sprintf("\nGiven the following Product Requirement Document (PRD):\n%s\n\nAs a project manager, please review it and provide your feedback and suggestions.\n", prd)
	rsp, err := Chat(ctx, ac, "You are a project manager reviewing a PRD.", prompt)
	if err != nil {
		return message.Message{}, err
	}
	return Result(rsp, a.Name()), nil
}
