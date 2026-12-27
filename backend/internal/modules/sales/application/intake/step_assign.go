package intake

import (
	"context"

	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/kernel"
)

// AssignStep picks the owner through the configured Strategy. Sales users
// creating their own lead keep it; managers/admins trigger distribution.
type AssignStep struct {
	Source CandidateSource
}

func (AssignStep) Name() string { return "assign" }

func (s AssignStep) Process(ctx context.Context, intake *Context) error {
	if intake.Lead.AssignedTo != "" {
		return nil
	}
	if intake.Actor.Role == kernel.RoleSales {
		intake.Lead.AssignedTo = intake.Actor.UserID
		intake.AssignedName = intake.Actor.FullName
		return nil
	}
	strategyName := intake.StrategyName
	if strategyName == "" {
		var err error
		strategyName, err = s.Source.TenantStrategy(ctx, intake.Lead.TenantID)
		if err != nil {
			return err
		}
	}
	strategy, err := domain.StrategyByName(strategyName)
	if err != nil {
		return err
	}
	candidates, err := s.Source.Candidates(ctx, intake.Lead.TenantID)
	if err != nil {
		return err
	}
	picked, err := strategy.Pick(intake.Lead, candidates)
	if err != nil {
		return err
	}
	intake.Lead.AssignedTo = picked.UserID
	intake.AssignedName = picked.FullName
	intake.StrategyName = strategy.Name()
	return nil
}
