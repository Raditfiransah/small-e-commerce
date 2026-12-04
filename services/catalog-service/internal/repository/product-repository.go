package repository

import (
	"context"

	"github.com/Raditfiransah/orderflow/catalog-service/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

const productColumns = `id::text, name, description, material, brand, categories, collections, tags, images, price::float8, created_at`

type ProductRepository struct{ db *pgxpool.Pool }

func NewProductRepository(db *pgxpool.Pool) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) Create(ctx context.Context, product model.Product) (model.Product, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Product{}, err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `INSERT INTO products (name, description, material, brand, categories, collections, tags, images, price)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING `+productColumns,
		product.Name, product.Description, product.Material, product.Brand, product.Categories, product.Collections, product.Tags, product.Images, product.Price,
	).Scan(&product.ID, &product.Name, &product.Description, &product.Material, &product.Brand, &product.Categories, &product.Collections, &product.Tags, &product.Images, &product.Price, &product.CreatedAt)
	if err != nil {
		return model.Product{}, err
	}
	for i := range product.Variants {
		variant := &product.Variants[i]
		err = tx.QueryRow(ctx, `INSERT INTO product_variants (product_id, sku, size, color, price, images)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text, sku, size, color, price::float8, images, created_at`,
			product.ID, variant.SKU, variant.Size, variant.Color, variant.Price, variant.Images,
		).Scan(&variant.ID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.Images, &variant.CreatedAt)
		if err != nil {
			return model.Product{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Product{}, err
	}
	return product, nil
}

// Update serialises concurrent edits of the same product with a row lock. Variants are matched by id
// when the client sends one (stable across SKU renames), otherwise by SKU for older clients. Variants
// missing from the payload are archived, never deleted, so historical orders keep their rows.
func (r *ProductRepository) Update(ctx context.Context, product model.Product) (model.Product, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Product{}, err
	}
	defer tx.Rollback(ctx)

	var lockedID string
	if err := tx.QueryRow(ctx, `SELECT id::text FROM products WHERE id = $1 FOR UPDATE`, product.ID).Scan(&lockedID); err != nil {
		return model.Product{}, err
	}

	err = tx.QueryRow(ctx,
		`UPDATE products SET name=$2, description=$3, material=$4, brand=$5, categories=$6, collections=$7, tags=$8, images=$9, price=$10
		 WHERE id=$1 RETURNING `+productColumns,
		product.ID, product.Name, product.Description, product.Material, product.Brand, product.Categories, product.Collections, product.Tags, product.Images, product.Price,
	).Scan(&product.ID, &product.Name, &product.Description, &product.Material, &product.Brand, &product.Categories, &product.Collections, &product.Tags, &product.Images, &product.Price, &product.CreatedAt)
	if err != nil {
		return model.Product{}, err
	}

	keep := make([]string, 0, len(product.Variants))
	for i := range product.Variants {
		variant := &product.Variants[i]

		if variant.ID != "" {
			tag, err := tx.Exec(ctx,
				`UPDATE product_variants SET sku=$3, size=$4, color=$5, price=$6, images=$7, archived_at=NULL
				 WHERE id=$1 AND product_id=$2`,
				variant.ID, product.ID, variant.SKU, variant.Size, variant.Color, variant.Price, variant.Images)
			if err != nil {
				return model.Product{}, err
			}
			if tag.RowsAffected() > 0 {
				keep = append(keep, variant.ID)
				continue
			}
		}

		err = tx.QueryRow(ctx,
			`INSERT INTO product_variants (product_id, sku, size, color, price, images)
			 VALUES ($1,$2,$3,$4,$5,$6)
			 ON CONFLICT (sku) DO UPDATE SET size=EXCLUDED.size, color=EXCLUDED.color, price=EXCLUDED.price, images=EXCLUDED.images, archived_at=NULL
			 RETURNING id::text, sku, size, color, price::float8, images, created_at`,
			product.ID, variant.SKU, variant.Size, variant.Color, variant.Price, variant.Images,
		).Scan(&variant.ID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.Images, &variant.CreatedAt)
		if err != nil {
			return model.Product{}, err
		}
		keep = append(keep, variant.ID)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE product_variants SET archived_at = now()
		 WHERE product_id = $1 AND archived_at IS NULL AND NOT (id::text = ANY($2::text[]))`,
		product.ID, keep); err != nil {
		return model.Product{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Product{}, err
	}
	return product, nil
}

func (r *ProductRepository) GetAll(ctx context.Context, limit, offset int) ([]model.Product, error) {
	rows, err := r.db.Query(ctx, `SELECT `+productColumns+` FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := []model.Product{}
	for rows.Next() {
		var product model.Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Material, &product.Brand, &product.Categories, &product.Collections, &product.Tags, &product.Images, &product.Price, &product.CreatedAt); err != nil {
			return nil, err
		}
		product.Variants, err = r.getVariants(ctx, product.ID)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (model.Product, error) {
	var product model.Product
	err := r.db.QueryRow(ctx, `SELECT `+productColumns+` FROM products WHERE id = $1`, id).Scan(&product.ID, &product.Name, &product.Description, &product.Material, &product.Brand, &product.Categories, &product.Collections, &product.Tags, &product.Images, &product.Price, &product.CreatedAt)
	if err == nil {
		product.Variants, err = r.getVariants(ctx, product.ID)
	}
	return product, err
}

func (r *ProductRepository) getVariants(ctx context.Context, productID string) ([]model.Variant, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, sku, size, color, price::float8, images, created_at FROM product_variants WHERE product_id = $1 AND archived_at IS NULL ORDER BY sku`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	variants := []model.Variant{}
	for rows.Next() {
		var variant model.Variant
		if err := rows.Scan(&variant.ID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.Images, &variant.CreatedAt); err != nil {
			return nil, err
		}
		variants = append(variants, variant)
	}
	return variants, rows.Err()
}

func (r *ProductRepository) GetVariant(ctx context.Context, id string) (model.Variant, error) {
	var variant model.Variant
	err := r.db.QueryRow(ctx, `SELECT id::text, sku, size, color, price::float8, images, created_at FROM product_variants WHERE id = $1`, id).Scan(&variant.ID, &variant.SKU, &variant.Size, &variant.Color, &variant.Price, &variant.Images, &variant.CreatedAt)
	return variant, err
}
