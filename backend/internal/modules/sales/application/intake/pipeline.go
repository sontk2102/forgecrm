// Package intake implements the lead-intake Chain of Responsibility:
// validate -> normalize -> dedupe -> assign -> score. Each step is a small
// type in its own file; steps can be reordered or extended without touching
// the others.
package intake

import (
	"context"

	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/kernel"
)

// Context flows through the chain and accumulates decisions.
type Context struct {
	Actor        kernel.Actor
	Lead         domain.Lead
	StrategyName string
	AssignedName string
}

// Step is one link in the chain.
type Step interface {
	Name() string
	Process(ctx context.Context, intake *Context) error
}

// Pipeline runs steps in order and stops at the first failure.
type Pipeline struct {
	steps []Step
}

func NewPipeline(steps ...Step) *Pipeline { return &Pipeline{steps: steps} }

func (p *Pipeline) Run(ctx context.Context, intake *Context) error {
	for _, step := range p.steps {
		if err := step.Process(ctx, intake); err != nil {
			return err
		}
	}
	return nil
}

// DuplicateChecker and CandidateSource are the ports steps depend on.
type DuplicateChecker interface {
	FindDuplicateLead(ctx context.Context, tenantID, email, phone string) (domain.Lead, bool, error)
	FindDuplicateContact(ctx context.Context, tenantID, email, phone string) (bool, error)
}

type CandidateSource interface {
	Candidates(ctx context.Context, tenantID string) ([]domain.Candidate, error)
	TenantStrategy(ctx context.Context, tenantID string) (string, error)
}
