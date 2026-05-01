package web

import "github.com/google/uuid"

type CreateOrderRequest struct {
	ProductID uuid.UUID `json:"product_id" binding:"required"`
	UserID    string    `json:"user_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required,min=1"`
}

type OrderResponse struct {
	ID         uuid.UUID `json:"id"`
	ProductID  uuid.UUID `json:"product_id"`
	UserID     string    `json:"user_id"`
	Quantity   int       `json:"quantity"`
	TotalPrice float64   `json:"total_price"`
	Status     string    `json:"status"`
	CreatedAt  string    `json:"created_at"`
}

type ProductResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Stock int       `json:"stock"`
	Price float64   `json:"price"`
}

type BaseResponse struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
