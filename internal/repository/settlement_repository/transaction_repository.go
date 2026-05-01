package settlement_repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang-indico/internal/entity/domain"
)

type transactionRepository struct {
	db *pgxpool.Pool
}

func NewTransactionRepository(db *pgxpool.Pool) *transactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) CountByDateRange(ctx context.Context, from, to time.Time) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM transactions WHERE status = 'paid' AND paid_at >= $1 AND paid_at < $2`,
		from, to,
	).Scan(&count)
	return count, err
}

func (r *transactionRepository) FetchBatch(ctx context.Context, from, to time.Time, offset, limit int64) ([]domain.Transaction, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, merchant_id, amount_cents, fee_cents, status, paid_at
		 FROM transactions
		 WHERE status = 'paid' AND paid_at >= $1 AND paid_at < $2
		 ORDER BY id
		 LIMIT $3 OFFSET $4`,
		from, to, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txns []domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.MerchantID, &t.AmountCents, &t.FeeCents, &t.Status, &t.PaidAt); err != nil {
			return nil, err
		}
		txns = append(txns, t)
	}
	return txns, rows.Err()
}
