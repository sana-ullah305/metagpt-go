package role

import (
	"context"
	"fmt"

	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/memory"
	"github.com/sana-ullah305/metagpt-go/internal/message"
)

type Role interface {
	Name() string
	Profile() string
	Watch() []string // action causes to react to; empty means react to user requirement
	// Observe selects messages from history this role should react to.
	Observe(history []message.Message) []message.Message
	Act(ctx context.Context, ac action.Context, in []message.Message) ([]message.Message, error)
	Memory() *memory.Memory
}

type Base struct {
	name    string
	profile string
	watch   []string
	mem     *memory.Memory
}

func NewBase(name, profile string, watch []string) Base {
	return Base{name: name, profile: profile, watch: append([]string{}, watch...), mem: memory.New()}
}
func (b *Base) Name() string           { return b.name }
func (b *Base) Profile() string        { return b.profile }
func (b *Base) Watch() []string        { return append([]string{}, b.watch...) }
func (b *Base) Memory() *memory.Memory { return b.mem }

func (b *Base) Observe(history []message.Message) []message.Message {
	if len(b.watch) == 0 {
		// default: only user requirement
		var out []message.Message
		for _, m := range history {
			if m.CauseBy == "UserRequirement" || m.CauseBy == "" {
				out = append(out, m)
			}
		}
		return out
	}
	set := map[string]bool{}
	for _, w := range b.watch {
		set[w] = true
	}
	var out []message.Message
	for _, m := range history {
		if set[m.CauseBy] {
			out = append(out, m)
		}
	}
	return out
}

type Simple struct {
	Base
	actions []action.Action
}

func NewSimple(name, profile string, watch []string, actions ...action.Action) *Simple {
	return &Simple{Base: NewBase(name, profile, watch), actions: actions}
}

func (r *Simple) Act(ctx context.Context, ac action.Context, in []message.Message) ([]message.Message, error) {
	if len(r.actions) == 0 {
		return nil, nil
	}
	var inputID, triggerCause string
	if len(in) > 0 {
		inputID = in[len(in)-1].ID
		triggerCause = in[len(in)-1].CauseBy
	}
	var out []message.Message
	curIn := in
	for _, a := range r.actions {
		msg, err := a.Run(ctx, ac, curIn)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", r.Name(), a.Name(), err)
		}
		msg.SentFrom = r.Name()
		if msg.Meta == nil {
			msg.Meta = map[string]string{}
		}
		if inputID != "" {
			msg.Meta["input_id"] = inputID
			msg.Meta["trigger_cause"] = triggerCause
		}
		r.mem.Add(msg)
		out = append(out, msg)
		curIn = append(curIn, msg)
	}
	return out, nil
}
