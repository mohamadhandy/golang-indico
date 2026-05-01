package domain

import "time"

type Settlement struct {
	ID          int64     `db:"id"`
	MerchantID  string    `db:"merchant_id"`
	Date        time.Time `db:"date"`
	GrossCents  int64     `db:"gross_cents"`
	FeeCents    int64     `db:"fee_cents"`
	NetCents    int64     `db:"net_cents"`
	TxnCount    int64     `db:"txn_count"`
	GeneratedAt time.Time `db:"generated_at"`
	UniqueRunID string    `db:"unique_run_id"`
}
