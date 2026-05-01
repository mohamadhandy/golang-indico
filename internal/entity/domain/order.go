package domain

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
)

type Order struct {
	ID         uuid.UUID   `db:"id"`
	ProductID  uuid.UUID   `db:"product_id"`
	UserID     string      `db:"user_id"`
	Quantity   int         `db:"quantity"`
	TotalPrice float64     `db:"total_price"`
	Status     OrderStatus `db:"status"`
	CreatedAt  time.Time   `db:"created_at"`
	UpdatedAt  time.Time   `db:"updated_at"`
}
