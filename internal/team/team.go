package team

import (
	"context"
	"errors"

	"github.com/sana-ullah305/metagpt-go/internal/action"
	"github.com/sana-ullah305/metagpt-go/internal/env"
	"github.com/sana-ullah305/metagpt-go/internal/message"
	"github.com/sana-ullah305/metagpt-go/internal/role"
)

type Team struct {
	Env    *env.Environment
	Idea   string
	NRound int
}

func New() *Team {
	return &Team{Env: env.New(), NRound: 5}
}

func (t *Team) Hire(roles ...role.Role) {
	for _, r := range roles {
		t.Env.AddRole(r)
	}
}

func (t *Team) RunProject(idea string) {
	t.Idea = idea
	t.Env.Publish(message.New(idea).WithCause("UserRequirement").WithFrom("User"))
}

func (t *Team) Run(ctx context.Context, ac action.Context) error {
	if t.Idea == "" {
		return errors.New("no idea provided")
	}
	for i := 0; i < t.NRound; i++ {
		n, err := t.Env.RunRound(ctx, ac)
		if err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
	}
	return nil
}
