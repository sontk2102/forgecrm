// Package seed inserts idempotent Vietnamese demo data: two tenants so
// isolation is visible, rich pipeline/tickets/automation so every screen
// has content. Safe to run on every startup.
package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/platform/security"
)

// Demo tenant and user ids are deterministic for smoke tests.
const (
	TenantForge = "tenant_forgetech"
	TenantLotus = "tenant_lotus"
	AdminID     = "user_admin"
	ManagerID   = "user_manager"
	Sales1ID    = "user_sales1"
	Sales2ID    = "user_sales2"
	SupportID   = "user_support"
	LotusAdmin  = "user_lotus_admin"
)

func Run(ctx context.Context, pool *pgxpool.Pool, demoPassword string) error {
	hash, err := security.HashPassword(demoPassword)
	if err != nil {
		return fmt.Errorf("hash seed password: %w", err)
	}
	steps := []func(context.Context, *pgxpool.Pool, string) error{
		seedTenantsUsers,
		seedCompaniesContacts,
		seedLeadsDeals,
		seedActivitiesTickets,
		seedAutomation,
	}
	for _, step := range steps {
		if err := step(ctx, pool, hash); err != nil {
			return err
		}
	}
	return nil
}
