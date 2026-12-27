package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

// ActionEffects implements the automation effects port with SQL. Each effect
// is tenant-scoped.
type ActionEffects struct {
	pool  *pgxpool.Pool
	clock kernel.Clock
}

func NewActionEffects(pool *pgxpool.Pool, clock kernel.Clock) *ActionEffects {
	return &ActionEffects{pool: pool, clock: clock}
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (e *ActionEffects) CreateTask(ctx context.Context, tenantID, ownerID, subject, relatedType, relatedID string) error {
	q := database.QuerierFromContext(ctx, e.pool)
	due := e.clock.Now().Add(24 * time.Hour)
	_, err := q.Exec(ctx, `
		INSERT INTO activities (id, tenant_id, type, subject, body, related_type,
			related_id, owner_id, due_at, status)
		VALUES ($1,$2,'task',$3,'Tạo tự động bởi automation',$4,$5,$6,$7,'open')`,
		kernel.NewID("act"), tenantID, subject, relatedType, relatedID,
		nullable(ownerID), due)
	if err != nil {
		return apperr.Internal("automation tạo task thất bại", err)
	}
	return nil
}

// SendEmail records a simulated email; no real mail leaves the system.
func (e *ActionEffects) SendEmail(ctx context.Context, tenantID, to, subject, body string) error {
	q := database.QuerierFromContext(ctx, e.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO simulated_emails (id, tenant_id, to_address, subject, body)
		VALUES ($1,$2,$3,$4,$5)`,
		kernel.NewID("mail"), tenantID, to, subject, body)
	if err != nil {
		return apperr.Internal("automation gửi email giả lập thất bại", err)
	}
	return nil
}

func (e *ActionEffects) AddTagToContact(ctx context.Context, tenantID, contactID, tag string) error {
	q := database.QuerierFromContext(ctx, e.pool)
	_, err := q.Exec(ctx, `
		UPDATE contacts
		SET tags = CASE WHEN tags @> jsonb_build_array($3::text)
			THEN tags ELSE tags || jsonb_build_array($3::text) END,
			updated_at = now()
		WHERE tenant_id=$1 AND id=$2`, tenantID, contactID, tag)
	if err != nil {
		return apperr.Internal("automation gắn tag thất bại", err)
	}
	return nil
}

func (e *ActionEffects) AssignOwner(ctx context.Context, tenantID, aggregateType, aggregateID, ownerEmail string) (string, error) {
	q := database.QuerierFromContext(ctx, e.pool)
	var userID, fullName string
	err := q.QueryRow(ctx,
		"SELECT id, full_name FROM users WHERE tenant_id=$1 AND lower(email)=lower($2) AND active",
		tenantID, ownerEmail).Scan(&userID, &fullName)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperr.Validation("không tìm thấy người dùng " + ownerEmail + " trong tenant")
	}
	if err != nil {
		return "", apperr.Internal("tìm người dùng thất bại", err)
	}
	var sql string
	switch aggregateType {
	case "lead":
		sql = "UPDATE leads SET assigned_to=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2"
	case "deal":
		sql = "UPDATE deals SET owner_id=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2"
	case "ticket":
		sql = "UPDATE tickets SET assignee_id=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2"
	case "contact":
		sql = "UPDATE contacts SET owner_id=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2"
	default:
		return "", apperr.Validation("không gán được cho loại " + aggregateType)
	}
	if _, err := q.Exec(ctx, sql, tenantID, aggregateID, userID); err != nil {
		return "", apperr.Internal("automation gán người phụ trách thất bại", err)
	}
	return fullName, nil
}
