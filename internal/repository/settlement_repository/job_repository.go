package settlement_repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang-indico/internal/entity/domain"
)

type jobRepository struct {
	db *pgxpool.Pool
}

func NewJobRepository(db *pgxpool.Pool) *jobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(ctx context.Context, job *domain.Job) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO jobs (id, status, from_date, to_date, total, processed, result_path, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		job.ID, job.Status,
		job.FromDate.Format("2006-01-02"), job.ToDate.Format("2006-01-02"),
		job.Total, job.Processed, job.ResultPath,
		job.CreatedAt, job.UpdatedAt,
	)
	return err
}

func (r *jobRepository) GetByID(ctx context.Context, id string) (*domain.Job, error) {
	var j domain.Job
	err := r.db.QueryRow(ctx,
		`SELECT id, status, from_date, to_date, total, processed, result_path, created_at, updated_at
		 FROM jobs WHERE id = $1`, id,
	).Scan(&j.ID, &j.Status, &j.FromDate, &j.ToDate, &j.Total, &j.Processed, &j.ResultPath, &j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &j, nil
}

func (r *jobRepository) UpdateStatus(ctx context.Context, id string, status domain.JobStatus) error {
	_, err := r.db.Exec(ctx,
		`UPDATE jobs SET status = $1, updated_at = $2 WHERE id = $3`,
		status, time.Now(), id,
	)
	return err
}

func (r *jobRepository) UpdateProgress(ctx context.Context, id string, processed, total int64) error {
	_, err := r.db.Exec(ctx,
		`UPDATE jobs SET processed = $1, total = $2, updated_at = $3 WHERE id = $4`,
		processed, total, time.Now(), id,
	)
	return err
}

func (r *jobRepository) SetResult(ctx context.Context, id string, status domain.JobStatus, resultPath string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE jobs SET status = $1, result_path = $2, updated_at = $3 WHERE id = $4`,
		status, resultPath, time.Now(), id,
	)
	return err
}
