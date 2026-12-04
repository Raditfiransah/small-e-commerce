package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/model"
	"github.com/Raditfiransah/orderflow/catalog-service/internal/repository"
	"strings"
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrProductNotFound = errors.New("product not found")
)

type CatalogService struct{ repo *repository.ProductRepository }

func NewCatalogService(repo *repository.ProductRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) Create(ctx context.Context, product model.Product) (model.Product, error) {
	if err := validateProduct(&product); err != nil {
		return model.Product{}, err
	}
	return s.repo.Create(ctx, product)
}

func validateProduct(product *model.Product) error {
	if product.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if product.Price <= 0 {
		return fmt.Errorf("%w: price must be greater than zero", ErrInvalidInput)
	}
	if len(product.Variants) == 0 {
		return fmt.Errorf("%w: at least one variant is required", ErrInvalidInput)
	}
	seen := map[string]bool{}
	for i := range product.Variants {
		variant := &product.Variants[i]
		variant.SKU = strings.TrimSpace(variant.SKU)
		variant.Size = strings.ToUpper(strings.TrimSpace(variant.Size))
		if variant.SKU == "" || variant.Color == "" {
			return fmt.Errorf("%w: every variant needs a sku and color", ErrInvalidInput)
		}
		switch variant.Size {
		case "XS", "S", "M", "L", "XL", "XXL":
		default:
			return fmt.Errorf("%w: size must be XS, S, M, L, XL, or XXL", ErrInvalidInput)
		}
		if seen[variant.SKU] {
			return fmt.Errorf("%w: duplicate variant sku", ErrInvalidInput)
		}
		seen[variant.SKU] = true
		if variant.Price <= 0 {
			variant.Price = product.Price
		}
	}
	return nil
}

func (s *CatalogService) Update(ctx context.Context, product model.Product) (model.Product, error) {
	if product.ID == "" {
		return model.Product{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	if err := validateProduct(&product); err != nil {
		return model.Product{}, err
	}
	return s.repo.Update(ctx, product)
}

func (s *CatalogService) GetAll(ctx context.Context, limit, offset int) ([]model.Product, error) {
	return s.repo.GetAll(ctx, limit, offset)
}
func (s *CatalogService) GetByID(ctx context.Context, id string) (model.Product, error) {
	return s.repo.GetByID(ctx, id)
}
