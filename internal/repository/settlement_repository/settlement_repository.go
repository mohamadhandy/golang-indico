package settlement_repository

import (
	"context"
	"sort"
	"time"

	"golang-indico/internal/entity/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type settlementRepository struct {
	db *pgxpool.Pool
}

func NewSettlementRepository(db *pgxpool.Pool) *settlementRepository {
	return &settlementRepository{db: db}
}

// UpsertBatch does an idempotent upsert on (merchant_id, date).
// On conflict it accumulates totals — safe to re-run with same unique_run_id or overwrite.
func (r *settlementRepository) UpsertBatch(ctx context.Context, settlements []domain.Settlement) error {
	if len(settlements) == 0 {
		return nil
	}

	// Sort by (merchant_id, date) for consistent lock ordering — prevents deadlocks
	// when multiple workers upsert overlapping (merchant_id, date) keys concurrently.
	sort.Slice(settlements, func(i, j int) bool {
		if settlements[i].MerchantID != settlements[j].MerchantID {
			return settlements[i].MerchantID < settlements[j].MerchantID
		}
		return settlements[i].Date.Before(settlements[j].Date)
	})

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, s := range settlements {
		batch.Queue(
			`INSERT INTO settlements (merchant_id, date, gross_cents, fee_cents, net_cents, txn_count, generated_at, unique_run_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT (merchant_id, date) DO UPDATE SET
			   gross_cents   = EXCLUDED.gross_cents,
			   fee_cents     = EXCLUDED.fee_cents,
			   net_cents     = EXCLUDED.net_cents,
			   txn_count     = EXCLUDED.txn_count,
			   generated_at  = EXCLUDED.generated_at,
			   unique_run_id = EXCLUDED.unique_run_id`,
			s.MerchantID, s.Date.Format("2006-01-02"),
			s.GrossCents, s.FeeCents, s.NetCents, s.TxnCount,
			time.Now(), s.UniqueRunID,
		)
	}

	br := tx.SendBatch(ctx, batch)
	for range settlements {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return err
		}
	}
	br.Close()

	return tx.Commit(ctx)
}

func (r *settlementRepository) FetchByRunID(ctx context.Context, runID string) ([]domain.Settlement, error) {
	rows, err := r.db.Query(ctx,
		`SELECT merchant_id, date, gross_cents, fee_cents, net_cents, txn_count
		 FROM settlements WHERE unique_run_id = $1
		 ORDER BY merchant_id, date`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Settlement
	for rows.Next() {
		var s domain.Settlement
		if err := rows.Scan(&s.MerchantID, &s.Date, &s.GrossCents, &s.FeeCents, &s.NetCents, &s.TxnCount); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}
