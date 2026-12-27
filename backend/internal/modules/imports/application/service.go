package application

import (
	"context"
	"strings"

	"forgecrm/internal/modules/imports/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Service struct {
	jobs JobRepository
}

func NewService(jobs JobRepository) *Service { return &Service{jobs: jobs} }

const maxCSVBytes = 5 << 20

// CreateImport stores the CSV and queues a job; the worker processes it in
// chunks so the HTTP request never blocks on a large file.
func (s *Service) CreateImport(ctx context.Context, actor kernel.Actor, filename, csvContent string) (domain.Job, error) {
	if actor.Role == kernel.RoleSupport {
		return domain.Job{}, apperr.Forbidden("support không import dữ liệu")
	}
	if strings.TrimSpace(csvContent) == "" {
		return domain.Job{}, apperr.Validation("nội dung CSV trống")
	}
	if len(csvContent) > maxCSVBytes {
		return domain.Job{}, apperr.Validation("file CSV vượt quá 5MB")
	}
	if filename == "" {
		filename = "contacts.csv"
	}
	job := domain.Job{
		ID: kernel.NewID("imp"), TenantID: actor.TenantID,
		CreatedBy: actor.UserID, Filename: filename,
		CSVContent: csvContent, Status: "pending",
	}
	if err := s.jobs.Create(ctx, job); err != nil {
		return domain.Job{}, err
	}
	return s.jobs.Get(ctx, actor.TenantID, job.ID)
}

func (s *Service) List(ctx context.Context, actor kernel.Actor, page kernel.Page) (kernel.PageResult[domain.Job], error) {
	return s.jobs.List(ctx, actor.TenantID, page)
}

type JobDetail struct {
	Job  domain.Job
	Rows []domain.RowResult
}

func (s *Service) Get(ctx context.Context, actor kernel.Actor, id string) (JobDetail, error) {
	job, err := s.jobs.Get(ctx, actor.TenantID, id)
	if err != nil {
		return JobDetail{}, err
	}
	rows, err := s.jobs.ListRows(ctx, id)
	if err != nil {
		return JobDetail{}, err
	}
	return JobDetail{Job: job, Rows: rows}, nil
}
