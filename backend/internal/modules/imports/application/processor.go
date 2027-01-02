package application

import (
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"strings"

	"forgecrm/internal/modules/imports/application/pipeline"
	"forgecrm/internal/modules/imports/domain"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

// Processor is the worker-side import runner. It claims one job at a time
// (SKIP LOCKED in the repository), processes rows through the pipeline in
// chunks and records a per-row report.
type Processor struct {
	jobs     JobRepository
	contacts ContactWriter
	events   event.Writer
	audit    audit.Writer
	clock    kernel.Clock
	log      *slog.Logger
}

func NewProcessor(jobs JobRepository, contacts ContactWriter,
	events event.Writer, auditWriter audit.Writer, clock kernel.Clock,
	log *slog.Logger) *Processor {
	return &Processor{jobs: jobs, contacts: contacts, events: events,
		audit: auditWriter, clock: clock, log: log}
}

const chunkSize = 500

// ProcessNext claims and runs one pending job. Returns false when idle.
func (p *Processor) ProcessNext(ctx context.Context) (bool, error) {
	job, claimed, err := p.jobs.ClaimNext(ctx)
	if err != nil || !claimed {
		return claimed, err
	}
	if err := p.run(ctx, job); err != nil {
		_ = p.jobs.Fail(ctx, job.ID)
		return true, err
	}
	return true, nil
}

func (p *Processor) run(ctx context.Context, job domain.Job) error {
	records, err := readCSV(job.CSVContent)
	if err != nil {
		job.Status = "failed"
		return p.jobs.Complete(ctx, job)
	}
	if len(records) < 1 {
		job.Status = "failed"
		return p.jobs.Complete(ctx, job)
	}
	header := normalizeHeader(records[0])
	rows := records[1:]
	job.TotalRows = len(rows)

	pipe := pipeline.New(
		pipeline.ValidateStep{},
		pipeline.NormalizeStep{},
		pipeline.DedupeStep{Store: p.contacts},
		pipeline.EnrichStep{Store: p.contacts},
		pipeline.PersistStep{Store: p.contacts},
	)

	for start := 0; start < len(rows); start += chunkSize {
		end := min(start+chunkSize, len(rows))
		for i := start; i < end; i++ {
			rowCtx := &pipeline.RowContext{
				TenantID: job.TenantID, OwnerID: job.CreatedBy,
				RowNumber: i + 2, Fields: mapFields(header, rows[i]),
			}
			result, err := pipe.Run(ctx, rowCtx)
			if err != nil {
				return fmt.Errorf("import row %d: %w", i+2, err)
			}
			switch result.Status {
			case "success":
				job.SuccessRows++
			case "duplicate":
				job.DuplicateRows++
			default:
				job.ErrorRows++
			}
			if err := p.jobs.SaveRow(ctx, job.ID, result); err != nil {
				return err
			}
		}
		if err := p.jobs.SaveProgress(ctx, job); err != nil {
			return err
		}
	}

	job.Status = "completed"
	if err := p.jobs.Complete(ctx, job); err != nil {
		return err
	}
	_ = p.events.Append(ctx, event.Event{
		ID: kernel.NewID("evt"), TenantID: job.TenantID,
		Type: event.ImportCompleted, AggregateType: "import_job", AggregateID: job.ID,
		OccurredAt: p.clock.Now(),
		Payload: map[string]any{
			"job_id": job.ID, "success_rows": job.SuccessRows,
			"duplicate_rows": job.DuplicateRows, "error_rows": job.ErrorRows,
		},
	})
	_ = p.audit.Record(ctx, audit.Entry{
		TenantID: job.TenantID, ActorID: job.CreatedBy,
		Action: "import.completed", EntityType: "import_job", EntityID: job.ID,
		Detail: fmt.Sprintf("success=%d duplicate=%d error=%d",
			job.SuccessRows, job.DuplicateRows, job.ErrorRows),
	})
	p.log.InfoContext(ctx, "import completed", "job_id", job.ID,
		"success", job.SuccessRows, "duplicate", job.DuplicateRows, "error", job.ErrorRows)
	return nil
}

func readCSV(content string) ([][]string, error) {
	reader := csv.NewReader(strings.NewReader(content))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	return reader.ReadAll()
}

func normalizeHeader(header []string) []string {
	out := make([]string, len(header))
	for i, name := range header {
		out[i] = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
	}
	return out
}

func mapFields(header, record []string) map[string]string {
	fields := map[string]string{}
	for i, name := range header {
		if i < len(record) {
			fields[name] = strings.TrimSpace(record[i])
		}
	}
	return fields
}
