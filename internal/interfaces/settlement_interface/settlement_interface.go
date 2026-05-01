package settlement_interface

import (
	"context"
	"time"

	"golang-indico/internal/entity/domain"
	"golang-indico/internal/entity/web"
)

type TransactionRepository interface {
	CountByDateRange(ctx context.Context, from, to time.Time) (int64, error)
	FetchBatch(ctx context.Context, from, to time.Time, offset, limit int64) ([]domain.Transaction, error)
}

type SettlementRepository interface {
	UpsertBatch(ctx context.Context, settlements []domain.Settlement) error
	FetchByRunID(ctx context.Context, runID string) ([]domain.Settlement, error)
}

type JobRepository interface {
	Create(ctx context.Context, job *domain.Job) error
	GetByID(ctx context.Context, id string) (*domain.Job, error)
	UpdateStatus(ctx context.Context, id string, status domain.JobStatus) error
	UpdateProgress(ctx context.Context, id string, processed, total int64) error
	SetResult(ctx context.Context, id string, status domain.JobStatus, resultPath string) error
}

type SettlementService interface {
	EnqueueJob(ctx context.Context, req web.CreateSettlementJobRequest) (*web.JobResponse, error)
	GetJob(ctx context.Context, id string) (*web.JobResponse, error)
	CancelJob(ctx context.Context, id string) error
}
