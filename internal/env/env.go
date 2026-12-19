package env

import (
	"context"
	"fmt"

	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/message"
	"github.com/sana-ullah305/metagpt-go/internal/role"
)

type Environment struct {
	roles   []role.Role
	history []message.Message
}

func New() *Environment { return &Environment{} }

func (e *Environment) AddRole(r role.Role)         { e.roles = append(e.roles, r) }
func (e *Environment) Roles() []role.Role          { return append([]role.Role{}, e.roles...) }
func (e *Environment) History() []message.Message  { return append([]message.Message{}, e.history...) }
func (e *Environment) Publish(msg message.Message) { e.history = append(e.history, msg) }

// RunRound lets each role observe and act once. Returns number of messages produced.
func (e *Environment) RunRound(ctx context.Context, ac action.Context) (int, error) {
	produced := 0
	for _, r := range e.roles {
		observed := r.(*role.Simple).Observe(e.history)
		if len(observed) == 0 {
			continue
		}
		lastObs := observed[len(observed)-1]
		if hasProcessed(r, lastObs.ID) {
			continue
		}
		msgs, err := r.Act(ctx, ac, observed)
		if err != nil {
			return produced, err
		}
		for i := range msgs {
			if msgs[i].Meta == nil {
				msgs[i].Meta = map[string]string{}
			}
			msgs[i].Meta["input_id"] = lastObs.ID
			msgs[i].Meta["trigger_cause"] = lastObs.CauseBy
			e.Publish(msgs[i])
			produced++
			fmt.Printf("[%s] %s\n", r.Name(), msgs[i].CauseBy)
		}
	}
	return produced, nil
}

func hasProcessed(r role.Role, inputID string) bool {
	for _, m := range r.Memory().All() {
		if m.Meta != nil && m.Meta["input_id"] == inputID {
			return true
		}
	}
	return false
}
