package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/model"
)

// ErrStockBelowZero means the adjustment was refused because stock would have gone negative.
var ErrStockBelowZero = errors.New("stock cannot go below zero")

const productColumns = `id::text, name, price::float8, stock_quantity, created_at`
const variantColumns = `id::text, product_id::text, sku, size, color, stock_quantity, created_at`

type InventoryRepository struct {
	db *pgxpool.Pool
}

func NewInventoryRepository(db *pgxpool.Pool) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) Create(ctx context.Context, product model.Product) (model.Product, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO products (name, price, stock_quantity) VALUES ($1, $2, $3)
		 RETURNING `+productColumns,
		product.Name, product.Price, product.StockQuantity,
	).Scan(&product.ID, &product.Name, &product.Price, &product.StockQuantity, &product.CreatedAt)

	return product, err
}

func (r *InventoryRepository) GetAll(ctx context.Context, limit, offset int) ([]model.Product, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+productColumns+` FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.StockQuantity, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

func (r *InventoryRepository) GetByID(ctx context.Context, id string) (model.Product, error) {
	var p model.Product
	err := r.db.QueryRow(ctx,
		`SELECT `+productColumns+` FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.StockQuantity, &p.CreatedAt)

	return p, err
}

func (r *InventoryRepository) CreateVariant(ctx context.Context, variant model.Variant) (model.Variant, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO product_variants (product_id, sku, size, color, stock_quantity)
		VALUES ($1, $2, $3, $4, $5) RETURNING `+variantColumns,
		variant.ProductID, variant.SKU, variant.Size, variant.Color, variant.StockQuantity,
	).Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.StockQuantity, &variant.CreatedAt)
	return variant, err
}

func (r *InventoryRepository) GetVariant(ctx context.Context, id string) (model.Variant, error) {
	var variant model.Variant
	err := r.db.QueryRow(ctx, `SELECT `+variantColumns+` FROM product_variants WHERE id = $1`, id).
		Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.StockQuantity, &variant.CreatedAt)
	return variant, err
}

func (r *InventoryRepository) AdjustVariantStock(ctx context.Context, id string, delta int) (model.Variant, error) {
	var variant model.Variant
	err := r.db.QueryRow(ctx, `UPDATE product_variants SET stock_quantity = stock_quantity + $2
		WHERE id = $1 AND stock_quantity + $2 >= 0 RETURNING `+variantColumns, id, delta).
		Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.StockQuantity, &variant.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, getErr := r.GetVariant(ctx, id); getErr != nil {
			return model.Variant{}, getErr
		}
		return model.Variant{}, ErrStockBelowZero
	}
	return variant, err
}

// AdjustStock applies a signed delta in one statement. The guard makes the update a no-op when the
// result would be negative, so a reservation landing at the same time is never overwritten.
func (r *InventoryRepository) AdjustStock(ctx context.Context, id string, delta int) (model.Product, error) {
	var p model.Product
	err := r.db.QueryRow(ctx,
		`UPDATE products SET stock_quantity = stock_quantity + $2
		 WHERE id = $1 AND stock_quantity + $2 >= 0
		 RETURNING `+productColumns,
		id, delta,
	).Scan(&p.ID, &p.Name, &p.Price, &p.StockQuantity, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, getErr := r.GetByID(ctx, id); getErr != nil {
			return model.Product{}, getErr
		}
		return model.Product{}, ErrStockBelowZero
	}

	return p, err
}

// ReserveItems decrements every item or none of them, so a partially available order cannot be reserved.
// The event and its outcome are recorded in the same transaction. On a redelivery the deduction is rolled
// back and the recorded outcome is returned, so the caller can republish a result lost after the commit.
func (r *InventoryRepository) ReserveItems(ctx context.Context, eventID string, items []model.ReserveItem) (eventType string, duplicate bool, err error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, err
	}
	defer func() { tx.Rollback(ctx) }()

	eventType = events.InventoryReserved
	for _, item := range items {
		stockTable := "products"
		if item.VariantID != "" {
			stockTable = "product_variants"
		}
		stockID := item.ProductID
		if item.VariantID != "" {
			stockID = item.VariantID
		}
		stockColumn := "id"
		if item.VariantID != "" {
			stockColumn = "id"
		}
		tag, err := tx.Exec(ctx, `UPDATE `+stockTable+` SET stock_quantity = stock_quantity - $2
			WHERE `+stockColumn+` = $1 AND stock_quantity >= $2`, stockID, item.Quantity)
		if err != nil {
			return "", false, err
		}
		if tag.RowsAffected() == 0 {
			eventType = events.InventoryRejected
			// Undo the items already deducted, then record the rejection on its own.
			tx.Rollback(ctx)
			if tx, err = r.db.Begin(ctx); err != nil {
				return "", false, err
			}
			break
		}
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, eventType)
	if err != nil {
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
			return "", false, err
		}
		tx.Rollback(ctx)

		var recorded string
		err = r.db.QueryRow(ctx,
			`SELECT event_type FROM processed_events WHERE event_id = $1`, eventID).Scan(&recorded)
		return recorded, true, err
	}

	return eventType, false, tx.Commit(ctx)
}
