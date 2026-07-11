package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"logger-manager/internal/models"
)

// CollectionJobRepository handles collection_jobs table operations.
type CollectionJobRepository struct {
	pool *pgxpool.Pool
}

// NewCollectionJobRepository creates a new CollectionJobRepository.
func NewCollectionJobRepository(pool *pgxpool.Pool) *CollectionJobRepository {
	return &CollectionJobRepository{pool: pool}
}

// Create inserts a new collection job.
func (r *CollectionJobRepository) Create(ctx context.Context, job *models.CollectionJob) error {
	query := `INSERT INTO collection_jobs
		(id, status, services, output_path, include_from, include_to, compress_output, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`

	var from, to interface{}
	if !job.IncludeFrom.IsZero() {
		from = job.IncludeFrom
	}
	if !job.IncludeTo.IsZero() {
		to = job.IncludeTo
	}

	_, err := r.pool.Exec(ctx, query,
		job.ID, job.Status, job.Services, job.OutputPath,
		from, to, job.CompressOutput, job.CreatedAt)
	return err
}

// GetByID returns a collection job by ID.
func (r *CollectionJobRepository) GetByID(ctx context.Context, id string) (*models.CollectionJob, error) {
	var job models.CollectionJob
	err := r.pool.QueryRow(ctx,
		`SELECT id, status, services, output_path, include_from, include_to,
		 compress_output, created_at, completed_at, error_message, total_size
		 FROM collection_jobs WHERE id = $1`, id,
	).Scan(&job.ID, &job.Status, &job.Services, &job.OutputPath,
		&job.IncludeFrom, &job.IncludeTo, &job.CompressOutput,
		&job.CreatedAt, &job.CompletedAt, &job.ErrorMessage, &job.TotalSize)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// List returns recent collection jobs.
func (r *CollectionJobRepository) List(ctx context.Context, limit int) ([]models.CollectionJob, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, status, services, output_path, include_from, include_to,
		 compress_output, created_at, completed_at, error_message, total_size
		 FROM collection_jobs ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []models.CollectionJob
	for rows.Next() {
		var job models.CollectionJob
		if err := rows.Scan(&job.ID, &job.Status, &job.Services, &job.OutputPath,
			&job.IncludeFrom, &job.IncludeTo, &job.CompressOutput,
			&job.CreatedAt, &job.CompletedAt, &job.ErrorMessage, &job.TotalSize); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}

// UpdateStatus updates a job's status and optional fields.
func (r *CollectionJobRepository) UpdateStatus(ctx context.Context, id, status string, errMsg string, totalSize int64) error {
	var completedAt interface{}
	if status == "completed" || status == "failed" {
		now := time.Now().UTC()
		completedAt = now
	}

	tag, err := r.pool.Exec(ctx,
		`UPDATE collection_jobs SET status=$1, completed_at=$2, error_message=$3, total_size=$4
		 WHERE id=$5`,
		status, completedAt, errMsg, totalSize, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("job not found: %s", id)
	}
	return nil
}
