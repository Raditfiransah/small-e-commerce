package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/model"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/repository"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrStockBelowZero  = repository.ErrStockBelowZero
)

func invalid(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, msg)
}

type InventoryService struct {
	repo *repository.InventoryRepository
}

func NewInventoryService(repo *repository.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) Create(ctx context.Context, product model.Product) (model.Product, error) {
	if product.Name == "" {
		return model.Product{}, invalid("name is required")
	}
	if product.Price < 0 {
		return model.Product{}, invalid("price cannot be negative")
	}
	if product.StockQuantity < 0 {
		return model.Product{}, invalid("stock_quantity cannot be negative")
	}

	return s.repo.Create(ctx, product)
}

func (s *InventoryService) GetAll(ctx context.Context, limit, offset int) ([]model.Product, error) {
	return s.repo.GetAll(ctx, limit, offset)
}

func (s *InventoryService) GetByID(ctx context.Context, id string) (model.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *InventoryService) CreateVariant(ctx context.Context, variant model.Variant) (model.Variant, error) {
	if variant.ProductID == "" || variant.SKU == "" || variant.Size == "" || variant.Color == "" {
		return model.Variant{}, invalid("product_id, sku, size, and color are required")
	}
	if variant.StockQuantity < 0 {
		return model.Variant{}, invalid("stock_quantity cannot be negative")
	}
	return s.repo.CreateVariant(ctx, variant)
}

func (s *InventoryService) GetVariant(ctx context.Context, id string) (model.Variant, error) {
	return s.repo.GetVariant(ctx, id)
}

func (s *InventoryService) AdjustVariantStock(ctx context.Context, id string, delta int) (model.Variant, error) {
	return s.repo.AdjustVariantStock(ctx, id, delta)
}

// AdjustStock applies a signed delta so a concurrent reservation is never overwritten; the repository
// guard keeps the result non-negative.
func (s *InventoryService) AdjustStock(ctx context.Context, id string, delta int) (model.Product, error) {
	return s.repo.AdjustStock(ctx, id, delta)
}

// ReserveOrderItems is called by the order.created consumer; the returned event type says whether the
// stock was reserved, and duplicate reports that the event was already applied on an earlier attempt.
func (s *InventoryService) ReserveOrderItems(ctx context.Context, eventID string, items []model.ReserveItem) (string, bool, error) {
	if len(items) == 0 {
		return "", false, invalid("order has no items")
	}

	for _, item := range items {
		if item.ProductID == "" && item.VariantID == "" || item.Quantity <= 0 {
			return "", false, invalid("invalid order item")
		}
	}

	return s.repo.ReserveItems(ctx, eventID, items)
}
