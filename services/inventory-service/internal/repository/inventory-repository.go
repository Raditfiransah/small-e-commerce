package repository

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/model"
)

var (
	ErrStockBelowZero  = errors.New("stock cannot go below zero")
	ErrVariantRequired = errors.New("variant is required for this product")
	ErrVariantNotFound = errors.New("variant not found")
)

const productColumns = `id::text, name, price::float8, stock_quantity, unallocated_stock, COALESCE(catalog_product_id::text, ''), created_at`
const variantColumns = `id::text, product_id::text, sku, size, color, price::float8, stock_quantity, COALESCE(catalog_variant_id::text, ''), archived_at, created_at`

type InventoryRepository struct {
	db *pgxpool.Pool
}

func NewInventoryRepository(db *pgxpool.Pool) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) Create(ctx context.Context, product model.Product) (model.Product, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO products (name, price, stock_quantity, catalog_product_id) VALUES ($1, $2, $3, NULLIF($4, '')::uuid)
		 RETURNING `+productColumns,
		product.Name, product.Price, product.StockQuantity, product.CatalogProductID,
	).Scan(&product.ID, &product.Name, &product.Price, &product.StockQuantity, &product.UnallocatedStock, &product.CatalogProductID, &product.CreatedAt)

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
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.StockQuantity, &p.UnallocatedStock, &p.CatalogProductID, &p.CreatedAt); err != nil {
			return nil, err
		}
		if p.Variants, err = r.getVariants(ctx, p.ID, false); err != nil {
			return nil, err
		}
		if len(p.Variants) > 0 {
			p.StockQuantity = 0
			for _, variant := range p.Variants {
				p.StockQuantity += variant.StockQuantity
			}
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

func (r *InventoryRepository) GetByID(ctx context.Context, id string) (model.Product, error) {
	var p model.Product
	err := r.db.QueryRow(ctx,
		`SELECT `+productColumns+` FROM products WHERE id = $1`, id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.StockQuantity, &p.UnallocatedStock, &p.CatalogProductID, &p.CreatedAt)
	if err != nil {
		return model.Product{}, err
	}
	if p.Variants, err = r.getVariants(ctx, p.ID, false); err != nil {
		return model.Product{}, err
	}
	if len(p.Variants) > 0 {
		p.StockQuantity = 0
		for _, variant := range p.Variants {
			p.StockQuantity += variant.StockQuantity
		}
	}
	return p, nil
}

// getVariants lists variants. includeArchived is used only where historical rows must still be shown;
// sellable paths (listing, reservation, pricing) filter archived variants out.
func (r *InventoryRepository) getVariants(ctx context.Context, productID string, includeArchived bool) ([]model.Variant, error) {
	query := `SELECT ` + variantColumns + ` FROM product_variants WHERE product_id = $1`
	if !includeArchived {
		query += ` AND archived_at IS NULL`
	}
	query += ` ORDER BY sku`

	rows, err := r.db.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	variants := []model.Variant{}
	for rows.Next() {
		var variant model.Variant
		if err := rows.Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.StockQuantity, &variant.CatalogVariantID, &variant.ArchivedAt, &variant.CreatedAt); err != nil {
			return nil, err
		}
		variants = append(variants, variant)
	}
	return variants, rows.Err()
}

// CreateVariant moves any legacy product-level stock into unallocated_stock the first time a variant is
// added, so the old quantity is preserved instead of disappearing from the sellable total.
func (r *InventoryRepository) CreateVariant(ctx context.Context, variant model.Variant) (model.Variant, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Variant{}, err
	}
	defer tx.Rollback(ctx)

	var hasVariants bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM product_variants WHERE product_id = $1)`, variant.ProductID,
	).Scan(&hasVariants); err != nil {
		return model.Variant{}, err
	}
	if !hasVariants {
		if _, err := tx.Exec(ctx,
			`UPDATE products SET unallocated_stock = unallocated_stock + stock_quantity, stock_quantity = 0
			 WHERE id = $1 AND stock_quantity > 0`, variant.ProductID); err != nil {
			return model.Variant{}, err
		}
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO product_variants (product_id, sku, size, color, price, stock_quantity, catalog_variant_id)
		 VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::uuid) RETURNING `+variantColumns,
		variant.ProductID, variant.SKU, variant.Size, variant.Color, variant.Price, variant.StockQuantity, variant.CatalogVariantID,
	).Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.StockQuantity, &variant.CatalogVariantID, &variant.ArchivedAt, &variant.CreatedAt)
	if err != nil {
		return model.Variant{}, err
	}

	return variant, tx.Commit(ctx)
}

func (r *InventoryRepository) GetVariant(ctx context.Context, id string) (model.Variant, error) {
	var variant model.Variant
	err := r.db.QueryRow(ctx, `SELECT `+variantColumns+` FROM product_variants WHERE id = $1`, id).
		Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.StockQuantity, &variant.CatalogVariantID, &variant.ArchivedAt, &variant.CreatedAt)
	return variant, err
}

func (r *InventoryRepository) AdjustVariantStock(ctx context.Context, id string, delta int) (model.Variant, error) {
	var variant model.Variant
	err := r.db.QueryRow(ctx, `UPDATE product_variants SET stock_quantity = stock_quantity + $2
		WHERE id = $1 AND stock_quantity + $2 >= 0 RETURNING `+variantColumns, id, delta).
		Scan(&variant.ID, &variant.ProductID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.StockQuantity, &variant.CatalogVariantID, &variant.ArchivedAt, &variant.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, getErr := r.GetVariant(ctx, id); getErr != nil {
			return model.Variant{}, getErr
		}
		return model.Variant{}, ErrStockBelowZero
	}
	return variant, err
}

// AllocateStock moves quantity from unallocated_stock into a variant. Unallocated stock is legacy stock
// that existed before the product gained variants, so it must be allocated explicitly.
func (r *InventoryRepository) AllocateStock(ctx context.Context, productID, variantID string, quantity int) (model.Variant, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Variant{}, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx,
		`UPDATE products SET unallocated_stock = unallocated_stock - $2
		 WHERE id = $1 AND unallocated_stock >= $2`, productID, quantity)
	if err != nil {
		return model.Variant{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.Variant{}, ErrStockBelowZero
	}

	tag, err = tx.Exec(ctx,
		`UPDATE product_variants SET stock_quantity = stock_quantity + $3
		 WHERE id = $1 AND product_id = $2 AND archived_at IS NULL`, variantID, productID, quantity)
	if err != nil {
		return model.Variant{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.Variant{}, ErrVariantNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Variant{}, err
	}
	return r.GetVariant(ctx, variantID)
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
	).Scan(&p.ID, &p.Name, &p.Price, &p.StockQuantity, &p.UnallocatedStock, &p.CatalogProductID, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, getErr := r.GetByID(ctx, id); getErr != nil {
			return model.Product{}, getErr
		}
		return model.Product{}, ErrStockBelowZero
	}

	return p, err
}

func (r *InventoryRepository) GetItemPrice(ctx context.Context, productID, variantID string) (float64, string, error) {
	if variantID != "" {
		var actualProductID string
		var price float64
		err := r.db.QueryRow(ctx,
			`SELECT v.product_id::text, COALESCE(v.price, p.price)::float8
			 FROM product_variants v JOIN products p ON p.id = v.product_id
			 WHERE v.id = $1 AND v.archived_at IS NULL`, variantID,
		).Scan(&actualProductID, &price)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, "", ErrVariantNotFound
		}
		if err != nil {
			return 0, "", err
		}
		if actualProductID != productID {
			return 0, "", ErrVariantNotFound
		}
		return price, "IDR", nil
	}

	var hasVariants bool
	if err := r.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM product_variants WHERE product_id = $1 AND archived_at IS NULL)`, productID,
	).Scan(&hasVariants); err != nil {
		return 0, "", err
	}
	if hasVariants {
		return 0, "", ErrVariantRequired
	}

	var price float64
	if err := r.db.QueryRow(ctx, `SELECT price::float8 FROM products WHERE id = $1`, productID).Scan(&price); err != nil {
		return 0, "", err
	}
	return price, "IDR", nil
}

// SyncProduct upserts a catalog product and its variants. A per-product advisory lock serialises
// concurrent syncs of the same catalog product, and the stable catalog ids are the conflict target so
// re-running a sync never duplicates rows. SKU is only used to attach legacy rows without a catalog id.
func (r *InventoryRepository) SyncProduct(ctx context.Context, product model.Product) (model.Product, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Product{}, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1)::bigint)`, product.CatalogProductID); err != nil {
		return model.Product{}, err
	}

	var productID string
	err = tx.QueryRow(ctx,
		`INSERT INTO products (name, price, stock_quantity, catalog_product_id)
		 VALUES ($1, $2, 0, $3)
		 ON CONFLICT (catalog_product_id) WHERE catalog_product_id IS NOT NULL
		 DO UPDATE SET name = EXCLUDED.name, price = EXCLUDED.price
		 RETURNING id::text`,
		product.Name, product.Price, product.CatalogProductID,
	).Scan(&productID)
	if err != nil {
		return model.Product{}, err
	}

	keep := make([]string, 0, len(product.Variants))
	for _, variant := range product.Variants {
		// Attach a legacy row that has the same SKU but no catalog id yet.
		tag, err := tx.Exec(ctx,
			`UPDATE product_variants
			 SET catalog_variant_id = $2, product_id = $3, size = $4, color = $5, price = $6, archived_at = NULL
			 WHERE sku = $1 AND catalog_variant_id IS NULL`,
			variant.SKU, variant.CatalogVariantID, productID, variant.Size, variant.Color, variant.Price)
		if err != nil {
			return model.Product{}, err
		}

		if tag.RowsAffected() == 0 {
			_, err = tx.Exec(ctx,
				`INSERT INTO product_variants (product_id, sku, size, color, price, stock_quantity, catalog_variant_id)
				 VALUES ($1, $2, $3, $4, $5, 0, $6)
				 ON CONFLICT (catalog_variant_id) WHERE catalog_variant_id IS NOT NULL
				 DO UPDATE SET product_id = EXCLUDED.product_id, sku = EXCLUDED.sku, size = EXCLUDED.size,
				               color = EXCLUDED.color, price = EXCLUDED.price, archived_at = NULL`,
				productID, variant.SKU, variant.Size, variant.Color, variant.Price, variant.CatalogVariantID)
			if err != nil {
				return model.Product{}, err
			}
		}

		keep = append(keep, variant.CatalogVariantID)
	}

	// Preserve legacy product-level stock the first time variants appear.
	if _, err := tx.Exec(ctx,
		`UPDATE products SET unallocated_stock = unallocated_stock + stock_quantity, stock_quantity = 0
		 WHERE id = $1 AND stock_quantity > 0
		   AND EXISTS (SELECT 1 FROM product_variants WHERE product_id = $1)`, productID); err != nil {
		return model.Product{}, err
	}

	// Archive variants that disappeared from the catalog instead of deleting them, so historical orders
	// keep their variant rows.
	if _, err := tx.Exec(ctx,
		`UPDATE product_variants SET archived_at = now()
		 WHERE product_id = $1 AND archived_at IS NULL
		   AND (catalog_variant_id IS NULL OR NOT (catalog_variant_id::text = ANY($2::text[])))`,
		productID, keep); err != nil {
		return model.Product{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Product{}, err
	}
	return r.GetByID(ctx, productID)
}

// ReserveItems records the event, locks and validates every item, then decrements all of them in one
// transaction. Validation happens before any write, so a rejection never needs a second transaction.
func (r *InventoryRepository) ReserveItems(ctx context.Context, eventID, orderID string, items []model.ReserveItem) (eventType string, duplicate bool, err error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, events.InventoryReserved)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			tx.Rollback(ctx)
			var recorded string
			if err := r.db.QueryRow(ctx, `SELECT event_type FROM processed_events WHERE event_id = $1`, eventID).Scan(&recorded); err != nil {
				return "", false, err
			}
			return recorded, true, nil
		}
		return "", false, err
	}

	ordered := append([]model.ReserveItem(nil), items...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].ProductID != ordered[j].ProductID {
			return ordered[i].ProductID < ordered[j].ProductID
		}
		return ordered[i].VariantID < ordered[j].VariantID
	})

	success := true
	for _, item := range ordered {
		if item.VariantID != "" {
			var stock int
			err := tx.QueryRow(ctx,
				`SELECT stock_quantity FROM product_variants
				 WHERE id = $1 AND product_id = $2 AND archived_at IS NULL
				 FOR UPDATE`, item.VariantID, item.ProductID).Scan(&stock)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && stock < item.Quantity) {
				success = false
				break
			}
			if err != nil {
				return "", false, err
			}
			continue
		}

		var hasVariants bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM product_variants WHERE product_id = $1 AND archived_at IS NULL)`, item.ProductID,
		).Scan(&hasVariants); err != nil {
			return "", false, err
		}
		if hasVariants {
			success = false
			break
		}

		var stock int
		err := tx.QueryRow(ctx,
			`SELECT stock_quantity FROM products WHERE id = $1 FOR UPDATE`, item.ProductID).Scan(&stock)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && stock < item.Quantity) {
			success = false
			break
		}
		if err != nil {
			return "", false, err
		}
	}

	eventType = events.InventoryReserved
	if !success {
		eventType = events.InventoryRejected
		if _, err := tx.Exec(ctx, `UPDATE processed_events SET event_type = $2 WHERE event_id = $1`, eventID, eventType); err != nil {
			return "", false, err
		}
		return eventType, false, tx.Commit(ctx)
	}

	for _, item := range ordered {
		if item.VariantID != "" {
			if _, err := tx.Exec(ctx,
				`UPDATE product_variants SET stock_quantity = stock_quantity - $3
				 WHERE id = $1 AND product_id = $2`, item.VariantID, item.ProductID, item.Quantity); err != nil {
				return "", false, err
			}
			continue
		}
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock_quantity = stock_quantity - $2 WHERE id = $1`, item.ProductID, item.Quantity); err != nil {
			return "", false, err
		}
	}

	payload, err := json.Marshal(ordered)
	if err != nil {
		return "", false, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO order_reservations (order_id, status, items) VALUES ($1, 'RESERVED', $2)
		 ON CONFLICT (order_id) DO NOTHING`, orderID, payload); err != nil {
		return "", false, err
	}

	return eventType, false, tx.Commit(ctx)
}

// ReleaseOrderStock returns stock exactly once. It only restocks when a matching reservation exists, so
// an order that never reserved stock (for example a PENDING order that expired) does not inflate it.
func (r *InventoryRepository) ReleaseOrderStock(ctx context.Context, eventID, eventType, orderID string, items []model.ReserveItem) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, eventType)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return true, nil
		}
		return false, err
	}

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM order_reservations WHERE order_id = $1 FOR UPDATE`, orderID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, tx.Commit(ctx)
	}
	if err != nil {
		return false, err
	}
	if status == "RELEASED" {
		return false, tx.Commit(ctx)
	}

	for _, item := range items {
		if item.VariantID != "" {
			tag, err := tx.Exec(ctx,
				`UPDATE product_variants SET stock_quantity = stock_quantity + $2 WHERE id = $1`,
				item.VariantID, item.Quantity)
			if err != nil {
				return false, err
			}
			if tag.RowsAffected() == 0 {
				return false, ErrVariantNotFound
			}
			continue
		}

		var hasVariants bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM product_variants WHERE product_id = $1)`, item.ProductID,
		).Scan(&hasVariants); err != nil {
			return false, err
		}
		if hasVariants {
			if _, err := tx.Exec(ctx,
				`UPDATE products SET unallocated_stock = unallocated_stock + $2 WHERE id = $1`,
				item.ProductID, item.Quantity); err != nil {
				return false, err
			}
			continue
		}
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock_quantity = stock_quantity + $2 WHERE id = $1`,
			item.ProductID, item.Quantity); err != nil {
			return false, err
		}
	}

	if _, err := tx.Exec(ctx,
		`UPDATE order_reservations SET status = 'RELEASED', released_at = now() WHERE order_id = $1`, orderID); err != nil {
		return false, err
	}

	return false, tx.Commit(ctx)
}
