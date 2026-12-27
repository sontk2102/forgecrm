// Package postgres is the PostgreSQL adapter for identity ports.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/identity/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
)

type UserRepository struct{ pool *pgxpool.Pool }

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const userColumns = `u.id, u.tenant_id, t.name, u.email, u.password_hash,
	u.full_name, u.role, u.territory, u.active, u.created_at`

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	row := q.QueryRow(ctx, `SELECT `+userColumns+`
		FROM users u JOIN tenants t ON t.id = u.tenant_id
		WHERE lower(u.email) = $1`, email)
	return scanUser(row)
}

func (r *UserRepository) FindByID(ctx context.Context, tenantID, userID string) (domain.User, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	row := q.QueryRow(ctx, `SELECT `+userColumns+`
		FROM users u JOIN tenants t ON t.id = u.tenant_id
		WHERE u.tenant_id = $1 AND u.id = $2`, tenantID, userID)
	return scanUser(row)
}

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.TenantID, &u.TenantName, &u.Email, &u.PasswordHash,
		&u.FullName, &u.Role, &u.Territory, &u.Active, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, apperr.NotFound("người dùng không tồn tại")
	}
	if err != nil {
		return domain.User{}, apperr.Internal("đọc người dùng thất bại", fmt.Errorf("scan user: %w", err))
	}
	return u, nil
}
