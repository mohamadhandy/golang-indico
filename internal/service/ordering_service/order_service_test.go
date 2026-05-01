package ordering_service

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang-indico/global"
	"golang-indico/internal/entity/domain"
	"golang-indico/internal/entity/web"
	"golang-indico/internal/mocks"
	"golang-indico/internal/repository/ordering_repository"
)

func TestCreateOrder_Success(t *testing.T) {
	productRepo := new(mocks.ProductRepository)
	orderRepo := new(mocks.OrderRepository)
	svc := NewOrderService(orderRepo, productRepo)

	productID := uuid.New()
	product := &domain.Product{ID: productID, Name: "Test Product", Stock: 100, Price: 50000}

	req := web.CreateOrderRequest{ProductID: productID, UserID: "user-1", Quantity: 1}

	productRepo.On("GetProductByID", mock.Anything, productID).Return(product, nil)
	productRepo.On("DeductStock", mock.Anything, productID, 1).Return(nil)
	orderRepo.On("CreateOrder", mock.Anything, mock.AnythingOfType("*domain.Order")).Return(nil)

	resp, err := svc.CreateOrder(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "confirmed", resp.Status)
	assert.Equal(t, float64(50000), resp.TotalPrice)
}

func TestCreateOrder_OutOfStock(t *testing.T) {
	productRepo := new(mocks.ProductRepository)
	orderRepo := new(mocks.OrderRepository)
	svc := NewOrderService(orderRepo, productRepo)

	productID := uuid.New()
	product := &domain.Product{ID: productID, Name: "Test Product", Stock: 0, Price: 50000}

	req := web.CreateOrderRequest{ProductID: productID, UserID: "user-1", Quantity: 1}

	productRepo.On("GetProductByID", mock.Anything, productID).Return(product, nil)
	productRepo.On("DeductStock", mock.Anything, productID, 1).Return(ordering_repository.ErrOutOfStock)

	resp, err := svc.CreateOrder(context.Background(), req)

	assert.Nil(t, resp)
	assert.EqualError(t, err, global.ErrOutOfStock)
}

func TestCreateOrder_ProductNotFound(t *testing.T) {
	productRepo := new(mocks.ProductRepository)
	orderRepo := new(mocks.OrderRepository)
	svc := NewOrderService(orderRepo, productRepo)

	productID := uuid.New()
	req := web.CreateOrderRequest{ProductID: productID, UserID: "user-1", Quantity: 1}

	productRepo.On("GetProductByID", mock.Anything, productID).Return(nil, nil)

	resp, err := svc.CreateOrder(context.Background(), req)

	assert.Nil(t, resp)
	assert.EqualError(t, err, global.ErrProductNotFound)
}

func TestGetOrderByID_NotFound(t *testing.T) {
	productRepo := new(mocks.ProductRepository)
	orderRepo := new(mocks.OrderRepository)
	svc := NewOrderService(orderRepo, productRepo)

	id := uuid.New()
	orderRepo.On("GetOrderByID", mock.Anything, id).Return(nil, nil)

	resp, err := svc.GetOrderByID(context.Background(), id)

	assert.Nil(t, resp)
	assert.EqualError(t, err, global.ErrOrderNotFound)
}

func TestGetOrderByID_Success(t *testing.T) {
	productRepo := new(mocks.ProductRepository)
	orderRepo := new(mocks.OrderRepository)
	svc := NewOrderService(orderRepo, productRepo)

	id := uuid.New()
	productID := uuid.New()
	order := &domain.Order{
		ID:         id,
		ProductID:  productID,
		UserID:     "user-1",
		Quantity:   2,
		TotalPrice: 100000,
		Status:     domain.OrderStatusConfirmed,
	}

	orderRepo.On("GetOrderByID", mock.Anything, id).Return(order, nil)

	resp, err := svc.GetOrderByID(context.Background(), id)

	assert.NoError(t, err)
	assert.Equal(t, id, resp.ID)
	assert.Equal(t, "confirmed", resp.Status)
}

func TestCreateOrder_InternalError(t *testing.T) {
	productRepo := new(mocks.ProductRepository)
	orderRepo := new(mocks.OrderRepository)
	svc := NewOrderService(orderRepo, productRepo)

	productID := uuid.New()
	req := web.CreateOrderRequest{ProductID: productID, UserID: "user-1", Quantity: 1}

	productRepo.On("GetProductByID", mock.Anything, productID).Return(nil, fmt.Errorf("db error"))

	resp, err := svc.CreateOrder(context.Background(), req)

	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), global.ErrInternalServer)
}
