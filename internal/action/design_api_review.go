package action

import (
	"context"
	"fmt"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// DesignReview reviews an API/system design against a PRD.
type DesignReview struct{}

func (a DesignReview) Name() string { return "DesignReview" }
func (a DesignReview) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	prd := FindByCause(in, "WritePRD")
	design := FindByCause(in, "WriteDesign")
	if prd == "" {
		prd = LastContent(in)
	}
	if design == "" {
		design = LastContent(in)
	}
	prompt := fmt.Sprintf("Here is the Product Requirement Document (PRD):\n\n%s\n\nHere is the list of APIs designed based on this PRD:\n\n%s\n\nPlease review whether this API design meets the requirements of the PRD, and whether it complies with good design practices.", prd, design)
	rsp, err := Chat(ctx, ac, "You are an experienced software architect reviewer.", prompt)
	if err != nil {
		return message.Message{}, err
	}
	return Result(rsp, a.Name()), nil
}
