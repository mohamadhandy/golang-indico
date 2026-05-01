package ordering_service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang-indico/global"
	"golang-indico/internal/entity/domain"
	"golang-indico/internal/entity/web"
	"golang-indico/internal/interfaces/ordering_interface"
	"golang-indico/internal/repository/ordering_repository"
)

type orderService struct {
	orderRepo   ordering_interface.OrderRepository
	productRepo ordering_interface.ProductRepository
}

func NewOrderService(
	orderRepo ordering_interface.OrderRepository,
	productRepo ordering_interface.ProductRepository,
) ordering_interface.OrderService {
	return &orderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, req web.CreateOrderRequest) (*web.OrderResponse, error) {
	product, err := s.productRepo.GetProductByID(ctx, req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}
	if product == nil {
		return nil, fmt.Errorf(global.ErrProductNotFound)
	}

	// Deduct stock atomically using SELECT FOR UPDATE in the repository layer.
	// This is the concurrency-safe path — only 1 DB transaction succeeds per stock unit.
	if err := s.productRepo.DeductStock(ctx, req.ProductID, req.Quantity); err != nil {
		if err == ordering_repository.ErrOutOfStock {
			return nil, fmt.Errorf(global.ErrOutOfStock)
		}
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}

	now := time.Now()
	order := &domain.Order{
		ID:         uuid.New(),
		ProductID:  req.ProductID,
		UserID:     req.UserID,
		Quantity:   req.Quantity,
		TotalPrice: product.Price * float64(req.Quantity),
		Status:     domain.OrderStatusConfirmed,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.orderRepo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}

	return mapOrderToResponse(order), nil
}

func (s *orderService) GetOrderByID(ctx context.Context, id uuid.UUID) (*web.OrderResponse, error) {
	order, err := s.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}
	if order == nil {
		return nil, fmt.Errorf(global.ErrOrderNotFound)
	}
	return mapOrderToResponse(order), nil
}

func mapOrderToResponse(o *domain.Order) *web.OrderResponse {
	return &web.OrderResponse{
		ID:         o.ID,
		ProductID:  o.ProductID,
		UserID:     o.UserID,
		Quantity:   o.Quantity,
		TotalPrice: o.TotalPrice,
		Status:     string(o.Status),
		CreatedAt:  o.CreatedAt.Format(time.RFC3339),
	}
}
