package settlement_service

import (
	"time"

	"golang-indico/internal/entity/domain"
)

// aggregateKey groups transactions by (merchant_id, date).
type aggregateKey struct {
	merchantID string
	date       string // "2006-01-02"
}

type aggregateValue struct {
	grossCents int64
	feeCents   int64
	txnCount   int64
}

// Batch is a slice of transactions to be aggregated by a worker.
type Batch struct {
	Transactions []domain.Transaction
	RunID        string
}

// BatchResult is the aggregated output of one batch.
type BatchResult struct {
	Settlements []domain.Settlement
	Count       int64
}

// aggregateBatch aggregates a batch of transactions into settlements per (merchant, date).
func aggregateBatch(batch Batch) BatchResult {
	agg := make(map[aggregateKey]*aggregateValue)

	for _, t := range batch.Transactions {
		if t.PaidAt == nil {
			continue
		}
		key := aggregateKey{
			merchantID: t.MerchantID,
			date:       t.PaidAt.UTC().Format("2006-01-02"),
		}
		v, ok := agg[key]
		if !ok {
			v = &aggregateValue{}
			agg[key] = v
		}
		v.grossCents += t.AmountCents
		v.feeCents += t.FeeCents
		v.txnCount++
	}

	settlements := make([]domain.Settlement, 0, len(agg))
	for k, v := range agg {
		date, _ := time.Parse("2006-01-02", k.date)
		settlements = append(settlements, domain.Settlement{
			MerchantID:  k.merchantID,
			Date:        date,
			GrossCents:  v.grossCents,
			FeeCents:    v.feeCents,
			NetCents:    v.grossCents - v.feeCents,
			TxnCount:    v.txnCount,
			GeneratedAt: time.Now(),
			UniqueRunID: batch.RunID,
		})
	}

	return BatchResult{
		Settlements: settlements,
		Count:       int64(len(batch.Transactions)),
	}
}
