package ordering_interface

import (
	"context"

	"golang-indico/internal/entity/domain"
	"golang-indico/internal/entity/web"

	"github.com/google/uuid"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *domain.Order) error
	GetOrderByID(ctx context.Context, id uuid.UUID) (*domain.Order, error)
}

type ProductRepository interface {
	GetProductByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	DeductStock(ctx context.Context, productID uuid.UUID, quantity int) error
	ListProducts(ctx context.Context) ([]*domain.Product, error)
}

type ProductService interface {
	ListProducts(ctx context.Context) ([]*web.ProductResponse, error)
}

type OrderService interface {
	CreateOrder(ctx context.Context, req web.CreateOrderRequest) (*web.OrderResponse, error)
	GetOrderByID(ctx context.Context, id uuid.UUID) (*web.OrderResponse, error)
}
