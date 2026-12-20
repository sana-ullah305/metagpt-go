package action

import (
	"context"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// UserRequirement is a marker action representing an input requirement.
// In Python it has no run() implementation; in Go we make it a passthrough.
type AddRequirement struct{}

func (a AddRequirement) Name() string { return "UserRequirement" }
func (a AddRequirement) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	_ = ctx
	_ = ac
	return Result(LastContent(in), a.Name()), nil
}
