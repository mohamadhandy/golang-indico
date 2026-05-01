package settlement_service

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"golang-indico/global"
	"golang-indico/internal/entity/domain"
	"golang-indico/internal/entity/web"
	"golang-indico/internal/interfaces/settlement_interface"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

const (
	fetchBatchSize = 10_000
	defaultWorkers = 4
)

type cancelRegistry struct {
	mu      sync.RWMutex
	cancels map[string]context.CancelFunc
}

func newCancelRegistry() *cancelRegistry {
	return &cancelRegistry{cancels: make(map[string]context.CancelFunc)}
}

func (r *cancelRegistry) register(id string, cancel context.CancelFunc) {
	r.mu.Lock()
	r.cancels[id] = cancel
	r.mu.Unlock()
}

func (r *cancelRegistry) cancel(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if fn, ok := r.cancels[id]; ok {
		fn()
		delete(r.cancels, id)
		return true
	}
	return false
}

func (r *cancelRegistry) remove(id string) {
	r.mu.Lock()
	delete(r.cancels, id)
	r.mu.Unlock()
}

type settlementService struct {
	txnRepo        settlement_interface.TransactionRepository
	settlementRepo settlement_interface.SettlementRepository
	jobRepo        settlement_interface.JobRepository
	numWorkers     int
	registry       *cancelRegistry
}

func NewSettlementService(
	txnRepo settlement_interface.TransactionRepository,
	settlementRepo settlement_interface.SettlementRepository,
	jobRepo settlement_interface.JobRepository,
) settlement_interface.SettlementService {
	workers := defaultWorkers
	if v := os.Getenv("WORKERS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			workers = n
		}
	}
	return &settlementService{
		txnRepo:        txnRepo,
		settlementRepo: settlementRepo,
		jobRepo:        jobRepo,
		numWorkers:     workers,
		registry:       newCancelRegistry(),
	}
}

func (s *settlementService) EnqueueJob(ctx context.Context, req web.CreateSettlementJobRequest) (*web.JobResponse, error) {
	from, err := time.Parse("2006-01-02", req.From)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid from date", global.ErrInvalidRequest)
	}
	to, err := time.Parse("2006-01-02", req.To)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid to date", global.ErrInvalidRequest)
	}
	// to is exclusive end-of-day
	to = to.Add(24 * time.Hour)

	now := time.Now()
	job := &domain.Job{
		ID:        "job_" + uuid.New().String(),
		Status:    domain.JobStatusQueued,
		FromDate:  from,
		ToDate:    to,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}

	// Run in background — caller gets 202 immediately
	go s.runJob(job.ID, from, to)

	return &web.JobResponse{JobID: job.ID, Status: string(domain.JobStatusQueued)}, nil
}

func (s *settlementService) runJob(jobID string, from, to time.Time) {
	ctx, cancel := context.WithCancel(context.Background())
	s.registry.register(jobID, cancel)
	defer func() {
		cancel()
		s.registry.remove(jobID)
	}()

	bgCtx := ctx
	runID := uuid.New().String()

	if err := s.jobRepo.UpdateStatus(bgCtx, jobID, domain.JobStatusRunning); err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("failed to set RUNNING")
		return
	}

	total, err := s.txnRepo.CountByDateRange(bgCtx, from, to)
	if err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("count failed")
		s.jobRepo.UpdateStatus(bgCtx, jobID, domain.JobStatusFailed)
		return
	}
	s.jobRepo.UpdateProgress(bgCtx, jobID, 0, total)
	log.Info().Str("job_id", jobID).Int64("total", total).Msg("job started")

	// Channel-based job queue
	jobQueue := make(chan Batch, s.numWorkers*2)

	var processed int64
	progressFn := func(count int64) {
		atomic.StoreInt64(&processed, count)
		// Throttle DB progress updates: every 50k rows
		if count%50_000 == 0 || count == total {
			s.jobRepo.UpdateProgress(bgCtx, jobID, count, total)
		}
	}

	// Start worker pool
	poolDone := make(chan error, 1)
	go func() {
		poolDone <- runWorkerPool(bgCtx, s.numWorkers, jobQueue, s.settlementRepo, progressFn)
	}()

	// Feed batches into job queue
	var offset int64
	for {
		if bgCtx.Err() != nil {
			break
		}
		txns, err := s.txnRepo.FetchBatch(bgCtx, from, to, offset, fetchBatchSize)
		if err != nil {
			log.Error().Err(err).Str("job_id", jobID).Msg("fetch batch failed")
			break
		}
		if len(txns) == 0 {
			break
		}
		select {
		case <-bgCtx.Done():
			break
		case jobQueue <- Batch{Transactions: txns, RunID: runID}:
		}
		offset += int64(len(txns))
		if int64(len(txns)) < fetchBatchSize {
			break
		}
	}
	close(jobQueue)

	poolErr := <-poolDone

	if bgCtx.Err() != nil {
		s.jobRepo.UpdateStatus(context.Background(), jobID, domain.JobStatusCancelled)
		log.Info().Str("job_id", jobID).Msg("job cancelled")
		return
	}
	if poolErr != nil {
		s.jobRepo.SetResult(context.Background(), jobID, domain.JobStatusFailed, "")
		log.Error().Err(poolErr).Str("job_id", jobID).Msg("job failed")
		return
	}

	// Query final settled data from DB — source of truth, no in-memory duplicates
	finalSettlements, err := s.settlementRepo.FetchByRunID(context.Background(), runID)
	if err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("fetch settlements failed")
		s.jobRepo.SetResult(context.Background(), jobID, domain.JobStatusFailed, "")
		return
	}

	csvPath, err := writeCSV(jobID, finalSettlements)
	if err != nil {
		log.Error().Err(err).Str("job_id", jobID).Msg("csv write failed")
		s.jobRepo.SetResult(context.Background(), jobID, domain.JobStatusFailed, "")
		return
	}

	s.jobRepo.SetResult(context.Background(), jobID, domain.JobStatusDone, csvPath)
	log.Info().Str("job_id", jobID).Str("csv", csvPath).Msg("job done")
}

func (s *settlementService) GetJob(ctx context.Context, id string) (*web.JobResponse, error) {
	job, err := s.jobRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}
	if job == nil {
		return nil, fmt.Errorf(global.ErrJobNotFound)
	}

	resp := &web.JobResponse{
		JobID:     job.ID,
		Status:    string(job.Status),
		Processed: job.Processed,
		Total:     job.Total,
	}
	if job.Total > 0 {
		resp.Progress = int(job.Processed * 100 / job.Total)
	}
	if job.Status == domain.JobStatusDone && job.ResultPath != "" {
		resp.DownloadURL = "/downloads/" + job.ID + ".csv"
	}
	return resp, nil
}

func (s *settlementService) CancelJob(ctx context.Context, id string) error {
	job, err := s.jobRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}
	if job == nil {
		return fmt.Errorf(global.ErrJobNotFound)
	}
	s.registry.cancel(id)
	return nil
}
