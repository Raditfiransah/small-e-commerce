package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/model"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/repository"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrStockBelowZero  = repository.ErrStockBelowZero
	ErrVariantRequired = repository.ErrVariantRequired
	ErrVariantNotFound = repository.ErrVariantNotFound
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
	if variant.Price != nil && *variant.Price < 0 {
		return model.Variant{}, invalid("price cannot be negative")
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
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Product{}, err
	}
	if len(product.Variants) > 0 {
		return model.Product{}, invalid("adjust stock on the variant, not the product")
	}
	return s.repo.AdjustStock(ctx, id, delta)
}

func (s *InventoryService) AllocateStock(ctx context.Context, productID, variantID string, quantity int) (model.Variant, error) {
	if productID == "" || variantID == "" {
		return model.Variant{}, invalid("product_id and variant_id are required")
	}
	if quantity <= 0 {
		return model.Variant{}, invalid("quantity must be greater than zero")
	}
	return s.repo.AllocateStock(ctx, productID, variantID, quantity)
}

func (s *InventoryService) GetItemPrice(ctx context.Context, productID, variantID string) (float64, string, error) {
	if productID == "" {
		return 0, "", invalid("product_id is required")
	}
	return s.repo.GetItemPrice(ctx, productID, variantID)
}

func (s *InventoryService) SyncProduct(ctx context.Context, product model.Product) (model.Product, error) {
	if product.CatalogProductID == "" {
		return model.Product{}, invalid("catalog_product_id is required")
	}
	if product.Name == "" {
		return model.Product{}, invalid("name is required")
	}
	if product.Price < 0 {
		return model.Product{}, invalid("price cannot be negative")
	}
	seen := map[string]bool{}
	for i := range product.Variants {
		variant := &product.Variants[i]
		variant.SKU = strings.TrimSpace(variant.SKU)
		variant.Size = strings.ToUpper(strings.TrimSpace(variant.Size))
		if variant.SKU == "" || variant.Size == "" || variant.Color == "" {
			return model.Product{}, invalid("every variant needs a sku, size, and color")
		}
		if variant.CatalogVariantID == "" {
			return model.Product{}, invalid("catalog_variant_id is required")
		}
		if variant.Price != nil && *variant.Price < 0 {
			return model.Product{}, invalid("variant price cannot be negative")
		}
		if seen[variant.SKU] {
			return model.Product{}, invalid("duplicate variant sku")
		}
		seen[variant.SKU] = true
	}
	return s.repo.SyncProduct(ctx, product)
}

// ReserveOrderItems is called by the order.created consumer; the returned event type says whether the
// stock was reserved, and duplicate reports that the event was already applied on an earlier attempt.
func (s *InventoryService) ReserveOrderItems(ctx context.Context, eventID, orderID string, items []model.ReserveItem) (string, bool, error) {
	if orderID == "" {
		return "", false, invalid("order_id is required")
	}
	if len(items) == 0 {
		return "", false, invalid("order has no items")
	}

	for _, item := range items {
		if item.ProductID == "" || item.Quantity <= 0 {
			return "", false, invalid("invalid order item")
		}
	}

	return s.repo.ReserveItems(ctx, eventID, orderID, items)
}

// ReleaseOrderStock is called for cancellations, expiry, payment failure, and refunds. It restocks only
// when the order actually reserved stock, so releasing an order twice or releasing an unpaid order is safe.
func (s *InventoryService) ReleaseOrderStock(ctx context.Context, eventID, eventType, orderID string, items []model.ReserveItem) (bool, error) {
	if orderID == "" {
		return false, invalid("order_id is required")
	}
	if len(items) == 0 {
		return false, invalid("order has no items")
	}
	return s.repo.ReleaseOrderStock(ctx, eventID, eventType, orderID, items)
}
