package ordering_service

import (
	"context"
	"fmt"

	"golang-indico/global"
	"golang-indico/internal/entity/web"
	"golang-indico/internal/interfaces/ordering_interface"
)

type productService struct {
	productRepo ordering_interface.ProductRepository
}

func NewProductService(productRepo ordering_interface.ProductRepository) ordering_interface.ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) ListProducts(ctx context.Context) ([]*web.ProductResponse, error) {
	products, err := s.productRepo.ListProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", global.ErrInternalServer, err)
	}

	var result []*web.ProductResponse
	for _, p := range products {
		result = append(result, &web.ProductResponse{
			ID:    p.ID,
			Name:  p.Name,
			Stock: p.Stock,
			Price: p.Price,
		})
	}
	return result, nil
}
