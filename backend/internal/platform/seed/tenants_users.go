package seed

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seedTenantsUsers(ctx context.Context, pool *pgxpool.Pool, hash string) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO tenants (id, slug, name, assignment_strategy) VALUES
			($1,'forgetech','ForgeTech Việt Nam','round_robin'),
			($2,'lotus','Lotus Retail','least_loaded')
		ON CONFLICT (id) DO NOTHING`, TenantForge, TenantLotus)
	if err != nil {
		return fmt.Errorf("seed tenants: %w", err)
	}
	users := []struct {
		id, tenant, email, name, role, territory string
	}{
		{AdminID, TenantForge, "admin@forgecrm.vn", "Nguyễn Khánh Sơn", "admin", ""},
		{ManagerID, TenantForge, "manager@forgecrm.vn", "Trần Thu Hà", "manager", ""},
		{Sales1ID, TenantForge, "sales1@forgecrm.vn", "Lê Minh Tuấn", "sales", "Hà Nội"},
		{Sales2ID, TenantForge, "sales2@forgecrm.vn", "Phạm Ngọc Anh", "sales", "TP.HCM"},
		{SupportID, TenantForge, "support@forgecrm.vn", "Vũ Đức Long", "support", ""},
		{LotusAdmin, TenantLotus, "admin@lotus.vn", "Hoàng Mai Linh", "admin", ""},
	}
	for _, user := range users {
		_, err := pool.Exec(ctx, `
			INSERT INTO users (id, tenant_id, email, password_hash, full_name, role, territory)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (id) DO NOTHING`,
			user.id, user.tenant, user.email, hash, user.name, user.role, user.territory)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", user.email, err)
		}
	}
	return nil
}
