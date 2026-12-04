package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Raditfiransah/orderflow/cart-service/internal/model"
	"github.com/Raditfiransah/orderflow/cart-service/internal/repository"
)

var ErrInvalidInput = errors.New("invalid input")

type CartService struct {
	repo *repository.CartRepository
}

func NewCartService(repo *repository.CartRepository) *CartService { return &CartService{repo: repo} }

func (s *CartService) Get(ctx context.Context, customerID string) (model.Cart, error) {
	if customerID == "" {
		return model.Cart{}, fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}
	return s.repo.Get(ctx, customerID)
}

func (s *CartService) SetItem(ctx context.Context, customerID string, item model.CartItem) (model.Cart, error) {
	if customerID == "" || item.ProductID == "" {
		return model.Cart{}, fmt.Errorf("%w: customer_id and product_id are required", ErrInvalidInput)
	}
	if item.Quantity < 0 {
		return model.Cart{}, fmt.Errorf("%w: quantity cannot be negative", ErrInvalidInput)
	}
	return s.repo.SetItem(ctx, customerID, item.ProductID, item.VariantID, item.Quantity)
}

func (s *CartService) Clear(ctx context.Context, customerID string) error {
	if customerID == "" {
		return fmt.Errorf("%w: customer_id is required", ErrInvalidInput)
	}
	return s.repo.Clear(ctx, customerID)
}
