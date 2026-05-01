package migration

import (
	"context"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

const (
	totalTransactions = 1_000_000
	batchSize         = 5_000
)

var merchants = []string{
	"merchant-001", "merchant-002", "merchant-003", "merchant-004",
	"merchant-005", "merchant-006", "merchant-007", "merchant-008",
}

// SeedTransactions inserts ~1M transactions spanning multiple merchants and days.
// Skips if transactions already exist.
func SeedTransactions(ctx context.Context, pool *pgxpool.Pool) error {
	var count int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM transactions`).Scan(&count); err != nil {
		return err
	}
	if count >= totalTransactions {
		log.Info().Msgf("transactions already seeded (%d rows), skipping", count)
		return nil
	}

	log.Info().Msgf("seeding %d transactions (this may take a moment)...", totalTransactions)

	rng := rand.New(rand.NewSource(42))
	baseDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	type row struct {
		merchantID  string
		amountCents int64
		feeCents    int64
		status      string
		paidAt      time.Time
	}

	inserted := 0
	for inserted < totalTransactions {
		batch := make([][]interface{}, 0, batchSize)
		for i := 0; i < batchSize && inserted < totalTransactions; i++ {
			amount := int64(rng.Intn(500_000) + 1_000) // 10–5,000,000 IDR in cents
			fee := amount * 2 / 100                     // 2% fee
			daysOffset := rng.Intn(90)                  // spread over 90 days
			paidAt := baseDate.Add(time.Duration(daysOffset) * 24 * time.Hour)
			merchant := merchants[rng.Intn(len(merchants))]

			batch = append(batch, []interface{}{merchant, amount, fee, "paid", paidAt})
			inserted++
		}

		rows := make([][]interface{}, len(batch))
		copy(rows, batch)

		_, err := pool.CopyFrom(
			ctx,
			pgx.Identifier{"transactions"},
			[]string{"merchant_id", "amount_cents", "fee_cents", "status", "paid_at"},
			pgx.CopyFromRows(rows),
		)
		if err != nil {
			return err
		}

		if inserted%100_000 == 0 {
			log.Info().Msgf("  seeded %d / %d transactions", inserted, totalTransactions)
		}
	}

	log.Info().Msgf("seeded %d transactions", totalTransactions)
	return nil
}
