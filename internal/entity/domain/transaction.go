package domain

import "time"

type TransactionStatus string

const (
	TransactionStatusPaid    TransactionStatus = "paid"
	TransactionStatusPending TransactionStatus = "pending"
)

type Transaction struct {
	ID         int64             `db:"id"`
	MerchantID string            `db:"merchant_id"`
	AmountCents int64            `db:"amount_cents"`
	FeeCents    int64            `db:"fee_cents"`
	Status      TransactionStatus `db:"status"`
	PaidAt      *time.Time        `db:"paid_at"`
}
