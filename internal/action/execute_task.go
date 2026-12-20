package action

import (
	"context"

	"github.com/sana-ullah305/metagpt-go/internal/message"
)

// ExecuteTask is a stub action (Python run() is pass).
type ExecuteTask struct{}

func (a ExecuteTask) Name() string { return "ExecuteTask" }
func (a ExecuteTask) Run(ctx context.Context, ac Context, in []message.Message) (message.Message, error) {
	_ = ctx
	_ = ac
	return Result(LastContent(in), a.Name()), nil
}
