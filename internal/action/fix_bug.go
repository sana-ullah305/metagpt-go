package action

import (
	"context"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// FixBug is a marker action in Python (no implementation). In Go it returns the
// latest input so pipelines remain runnable.
type FixBug struct{}

func (a FixBug) Name() string { return "FixBug" }
func (a FixBug) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	_ = ctx
	_ = ac
	return Result(LastContent(in), a.Name()), nil
}
