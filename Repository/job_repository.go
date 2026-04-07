package repository

import (
	"context"
	"fmt"

	"swiggy-assignment/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JobRepository interface {
	EnsureSchema(ctx context.Context) error
	CreateQueuedJob(ctx context.Context, sourceType string, originalURL, originalText *string, contentHash string) (models.Job, error)
	CreateCompletedJobFromCache(ctx context.Context, sourceType string, originalURL, originalText *string, contentHash, summary string) (models.Job, error)
	GetByID(ctx context.Context, id string) (models.Job, error)
	UpdateStatusProcessing(ctx context.Context, id string) error
	UpdateCompleted(ctx context.Context, id, summary string, processingTimeMS int, cached bool) error
	UpdateFailed(ctx context.Context, id, errMsg string) error
}

type jobRepo struct {
	pool *pgxpool.Pool
}

func NewJobRepository(pool *pgxpool.Pool) JobRepository {
	return &jobRepo{pool: pool}
}

func (r *jobRepo) EnsureSchema(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS jobs (
		id UUID PRIMARY KEY,
		source_type TEXT NOT NULL,
		original_url TEXT,
		original_text TEXT,
		content_hash TEXT NOT NULL,
		summary TEXT,
		status TEXT NOT NULL,
		cached BOOLEAN NOT NULL DEFAULT FALSE,
		error_message TEXT,
		processing_time_ms INTEGER,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
	CREATE INDEX IF NOT EXISTS idx_jobs_content_hash ON jobs(content_hash);
	`
	_, err := r.pool.Exec(ctx, query)
	return err
}

func (r *jobRepo) CreateQueuedJob(ctx context.Context, sourceType string, originalURL, originalText *string, contentHash string) (models.Job, error) {
	id := uuid.NewString()
	query := `
		INSERT INTO jobs (id, source_type, original_url, original_text, content_hash, status, cached)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, source_type, original_url, original_text, content_hash, summary, status, cached, error_message, processing_time_ms, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query, id, sourceType, originalURL, originalText, contentHash, models.StatusQueued, false)
	return scanJob(row)
}

func (r *jobRepo) CreateCompletedJobFromCache(ctx context.Context, sourceType string, originalURL, originalText *string, contentHash, summary string) (models.Job, error) {
	id := uuid.NewString()
	processingTime := 0
	query := `
		INSERT INTO jobs (id, source_type, original_url, original_text, content_hash, summary, status, cached, processing_time_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, source_type, original_url, original_text, content_hash, summary, status, cached, error_message, processing_time_ms, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query, id, sourceType, originalURL, originalText, contentHash, summary, models.StatusCompleted, true, processingTime)
	return scanJob(row)
}

func (r *jobRepo) GetByID(ctx context.Context, id string) (models.Job, error) {
	query := `
		SELECT id, source_type, original_url, original_text, content_hash, summary, status, cached, error_message, processing_time_ms, created_at, updated_at
		FROM jobs WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	return scanJob(row)
}

func (r *jobRepo) UpdateStatusProcessing(ctx context.Context, id string) error {
	query := `
		UPDATE jobs SET status = $2, updated_at = NOW() WHERE id = $1
	`
	cmd, err := r.pool.Exec(ctx, query, id, models.StatusProcessing)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("job not found")
	}
	return nil
}

func (r *jobRepo) UpdateCompleted(ctx context.Context, id, summary string, processingTimeMS int, cached bool) error {
	query := `
		UPDATE jobs
		SET summary = $2,
			status = $3,
			cached = $4,
			processing_time_ms = $5,
			error_message = NULL,
			updated_at = NOW()
		WHERE id = $1
	`
	cmd, err := r.pool.Exec(ctx, query, id, summary, models.StatusCompleted, cached, processingTimeMS)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("job not found")
	}
	return nil
}

func (r *jobRepo) UpdateFailed(ctx context.Context, id, errMsg string) error {
	query := `
		UPDATE jobs
		SET status = $2,
			error_message = $3,
			updated_at = NOW()
		WHERE id = $1
	`
	cmd, err := r.pool.Exec(ctx, query, id, models.StatusFailed, errMsg)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return fmt.Errorf("job not found")
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanJob(row scanner) (models.Job, error) {
	var job models.Job
	err := row.Scan(
		&job.ID,
		&job.SourceType,
		&job.OriginalURL,
		&job.OriginalText,
		&job.ContentHash,
		&job.Summary,
		&job.Status,
		&job.Cached,
		&job.ErrorMessage,
		&job.ProcessingTimeMS,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	return job, err
}
