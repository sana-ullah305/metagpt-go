package env

import (
	"context"
	"fmt"
	"sync"

	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/message"
	"github.com/sana-ullah305/metagpt-go/internal/role"
)

// Environment hosts roles and routes messages (MetaGPT Environment equivalent).
type Environment struct {
	mu      sync.RWMutex
	roles   map[string]role.Role
	history []message.Message
}

func New() *Environment {
	return &Environment{roles: map[string]role.Role{}, history: []message.Message{}}
}

func (e *Environment) AddRole(r role.Role) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.roles[r.Name()] = r
}

func (e *Environment) AddRoles(roles ...role.Role) {
	for _, r := range roles {
		e.AddRole(r)
	}
}

func (e *Environment) Roles() []role.Role {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]role.Role, 0, len(e.roles))
	for _, r := range e.roles {
		out = append(out, r)
	}
	return out
}

func (e *Environment) GetRole(name string) role.Role {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.roles[name]
}

func (e *Environment) RoleNames() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]string, 0, len(e.roles))
	for k := range e.roles {
		out = append(out, k)
	}
	return out
}

func (e *Environment) History() []message.Message {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]message.Message{}, e.history...)
}

func (e *Environment) Publish(msg message.Message) {
	e.mu.Lock()
	e.history = append(e.history, msg)
	e.mu.Unlock()
}

// isSendTo reports whether msg should be delivered to role name.
func isSendTo(msg message.Message, name string) bool {
	if len(msg.SendTo) == 0 {
		return true
	}
	for _, to := range msg.SendTo {
		if to == name || to == message.RouteAll {
			return true
		}
	}
	return false
}

// PublishTo routes msg to roles whose watch/subscription matches, returning roles notified.
func (e *Environment) PublishTo(msg message.Message) []role.Role {
	e.mu.RLock()
	roles := make([]role.Role, 0, len(e.roles))
	for _, r := range e.roles {
		roles = append(roles, r)
	}
	e.mu.RUnlock()

	notified := []role.Role{}
	for _, r := range roles {
		watch := r.Watch()
		// Deliver if broadcast/no SendTo, or role watches this message's cause, or explicitly addressed.
		matched := len(msg.SendTo) == 0 || isSendTo(msg, r.Name())
		if !matched {
			for _, w := range watch {
				if w == msg.CauseBy {
					matched = true
					break
				}
			}
		}
		if matched {
			notified = append(notified, r)
		}
	}
	return notified
}

// RunRound lets each role observe and act once. Returns number of messages produced.
func (e *Environment) RunRound(ctx context.Context, ac action.Context) (int, error) {
	produced := 0
	history := e.History()
	for _, r := range e.Roles() {
		observed := r.Observe(history)
		if len(observed) == 0 {
			continue
		}
		lastObs := observed[len(observed)-1]
		if hasProcessedRole(r, lastObs.ID) {
			continue
		}
		// Pass the FULL history as action context so downstream roles can
		// resolve upstream artifacts (PRD/design/tasks) via findByCause.
		// `observed` is only used for the react gate and trigger tracking.
		msgs, err := r.Act(ctx, ac, history)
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

func (e *Environment) Run(ctx context.Context, ac action.Context, k int) error {
	if k <= 0 {
		k = 1
	}
	for i := 0; i < k; i++ {
		n, err := e.RunRound(ctx, ac)
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
	}
	return nil
}

func hasProcessedRole(r role.Role, inputID string) bool {
	for _, m := range r.Memory().All() {
		if m.Meta != nil && m.Meta["input_id"] == inputID {
			return true
		}
	}
	return false
}
