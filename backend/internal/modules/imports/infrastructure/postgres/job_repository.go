// Package postgres is the PostgreSQL adapter for import jobs.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/imports/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type JobRepository struct{ pool *pgxpool.Pool }

func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{pool: pool}
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *JobRepository) Create(ctx context.Context, job domain.Job) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO import_jobs (id, tenant_id, created_by, filename, csv_content, status)
		VALUES ($1,$2,$3,$4,$5,$6)`,
		job.ID, job.TenantID, nullable(job.CreatedBy), job.Filename,
		job.CSVContent, job.Status)
	if err != nil {
		return apperr.Internal("tạo import job thất bại", err)
	}
	return nil
}

const jobColumns = `id, tenant_id, COALESCE(created_by,''), filename, csv_content,
	status, total_rows, success_rows, duplicate_rows, error_rows, attempts,
	created_at, completed_at`

func scanJob(row pgx.Row) (domain.Job, error) {
	var job domain.Job
	err := row.Scan(&job.ID, &job.TenantID, &job.CreatedBy, &job.Filename,
		&job.CSVContent, &job.Status, &job.TotalRows, &job.SuccessRows,
		&job.DuplicateRows, &job.ErrorRows, &job.Attempts,
		&job.CreatedAt, &job.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return job, apperr.NotFound("import job không tồn tại")
	}
	if err != nil {
		return job, apperr.Internal("đọc import job thất bại", err)
	}
	return job, nil
}

func (r *JobRepository) Get(ctx context.Context, tenantID, id string) (domain.Job, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanJob(q.QueryRow(ctx,
		"SELECT "+jobColumns+" FROM import_jobs WHERE tenant_id=$1 AND id=$2",
		tenantID, id))
}

func (r *JobRepository) List(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.Job], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var total int
	if err := q.QueryRow(ctx,
		"SELECT count(*) FROM import_jobs WHERE tenant_id=$1", tenantID).Scan(&total); err != nil {
		return kernel.PageResult[domain.Job]{}, apperr.Internal("đếm import job thất bại", err)
	}
	rows, err := q.Query(ctx, "SELECT "+jobColumns+`
		FROM import_jobs WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, page.Size, page.Offset())
	if err != nil {
		return kernel.PageResult[domain.Job]{}, apperr.Internal("liệt kê import job thất bại", err)
	}
	defer rows.Close()
	items := []domain.Job{}
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return kernel.PageResult[domain.Job]{}, err
		}
		job.CSVContent = ""
		items = append(items, job)
	}
	return kernel.PageResult[domain.Job]{Items: items, Total: total, Page: page}, rows.Err()
}

func (r *JobRepository) ListRows(ctx context.Context, jobID string) ([]domain.RowResult, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT row_number, status, message FROM import_rows
		WHERE job_id=$1 ORDER BY row_number LIMIT 1000`, jobID)
	if err != nil {
		return nil, apperr.Internal("đọc báo cáo import thất bại", err)
	}
	defer rows.Close()
	items := []domain.RowResult{}
	for rows.Next() {
		var row domain.RowResult
		if err := rows.Scan(&row.RowNumber, &row.Status, &row.Message); err != nil {
			return nil, apperr.Internal("đọc dòng import thất bại", err)
		}
		items = append(items, row)
	}
	return items, rows.Err()
}

// ClaimNext atomically claims the oldest pending job with SKIP LOCKED.
func (r *JobRepository) ClaimNext(ctx context.Context) (domain.Job, bool, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	job, err := scanJob(q.QueryRow(ctx, `
		UPDATE import_jobs SET status='processing', attempts=attempts+1
		WHERE id = (
			SELECT id FROM import_jobs WHERE status='pending'
			ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1
		)
		RETURNING `+jobColumns))
	if err != nil {
		var appErr *apperr.Error
		if errors.As(err, &appErr) && appErr.Kind == apperr.KindNotFound {
			return domain.Job{}, false, nil
		}
		return domain.Job{}, false, err
	}
	return job, true, nil
}

func (r *JobRepository) SaveProgress(ctx context.Context, job domain.Job) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		UPDATE import_jobs SET total_rows=$2, success_rows=$3,
			duplicate_rows=$4, error_rows=$5 WHERE id=$1`,
		job.ID, job.TotalRows, job.SuccessRows, job.DuplicateRows, job.ErrorRows)
	if err != nil {
		return apperr.Internal("lưu tiến độ import thất bại", err)
	}
	return nil
}

func (r *JobRepository) SaveRow(ctx context.Context, jobID string, row domain.RowResult) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO import_rows (id, job_id, row_number, status, message)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (job_id, row_number) DO UPDATE SET status=EXCLUDED.status, message=EXCLUDED.message`,
		kernel.NewID("irow"), jobID, row.RowNumber, row.Status, row.Message)
	if err != nil {
		return apperr.Internal("lưu báo cáo dòng import thất bại", err)
	}
	return nil
}

func (r *JobRepository) Complete(ctx context.Context, job domain.Job) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		UPDATE import_jobs SET status=$2, total_rows=$3, success_rows=$4,
			duplicate_rows=$5, error_rows=$6, completed_at=now()
		WHERE id=$1`,
		job.ID, job.Status, job.TotalRows, job.SuccessRows,
		job.DuplicateRows, job.ErrorRows)
	if err != nil {
		return apperr.Internal("hoàn tất import job thất bại", err)
	}
	return nil
}

func (r *JobRepository) Fail(ctx context.Context, jobID string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx,
		"UPDATE import_jobs SET status='failed', completed_at=now() WHERE id=$1", jobID)
	return err
}
