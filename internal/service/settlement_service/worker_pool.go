package settlement_service

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/rs/zerolog/log"
	"golang-indico/internal/interfaces/settlement_interface"
)

// runWorkerPool fans out batches to numWorkers goroutines.
// Each worker aggregates its batch and upserts settlements.
// Returns total processed rows or error.
func runWorkerPool(
	ctx context.Context,
	numWorkers int,
	jobQueue <-chan Batch,
	settlementRepo settlement_interface.SettlementRepository,
	progressFn func(processed int64),
) error {
	var (
		wg      sync.WaitGroup
		firstErr atomic.Value
		processed int64
	)

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case batch, ok := <-jobQueue:
					if !ok {
						return
					}

					result := aggregateBatch(batch)

					if err := settlementRepo.UpsertBatch(ctx, result.Settlements); err != nil {
						if ctx.Err() == nil {
							log.Error().Err(err).Int("worker", workerID).Msg("upsert failed")
							firstErr.Store(err)
						}
						return
					}

					count := atomic.AddInt64(&processed, result.Count)
					progressFn(count)
				}
			}
		}(i)
	}

	wg.Wait()

	if v := firstErr.Load(); v != nil {
		return v.(error)
	}
	return nil
}
