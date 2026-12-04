package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/cart-service/internal/model"
)

type CartRepository struct {
	db *pgxpool.Pool
}

func NewCartRepository(db *pgxpool.Pool) *CartRepository { return &CartRepository{db: db} }

func (r *CartRepository) Get(ctx context.Context, customerID string) (model.Cart, error) {
	var cart model.Cart
	if err := r.db.QueryRow(ctx,
		`SELECT customer_id::text, updated_at FROM carts WHERE customer_id = $1`, customerID,
	).Scan(&cart.CustomerID, &cart.UpdatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return model.Cart{CustomerID: customerID, Items: []model.CartItem{}}, nil
		}
		return model.Cart{}, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT product_id::text, COALESCE(variant_id::text, ''), quantity FROM cart_items WHERE customer_id = $1 ORDER BY product_id, variant_id`, customerID)
	if err != nil {
		return model.Cart{}, err
	}
	defer rows.Close()
	cart.Items = []model.CartItem{}
	for rows.Next() {
		var item model.CartItem
		if err := rows.Scan(&item.ProductID, &item.VariantID, &item.Quantity); err != nil {
			return model.Cart{}, err
		}
		cart.Items = append(cart.Items, item)
	}
	return cart, rows.Err()
}

func (r *CartRepository) SetItem(ctx context.Context, customerID, productID, variantID string, quantity int) (model.Cart, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Cart{}, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `INSERT INTO carts (customer_id) VALUES ($1) ON CONFLICT DO NOTHING`, customerID); err != nil {
		return model.Cart{}, err
	}
	if quantity == 0 {
		_, err = tx.Exec(ctx,
			`DELETE FROM cart_items WHERE customer_id = $1 AND product_id = $2 AND variant_id IS NOT DISTINCT FROM NULLIF($3, '')::uuid`,
			customerID, productID, variantID)
	} else {
		tag, updateErr := tx.Exec(ctx,
			`UPDATE cart_items SET quantity = $4
			 WHERE customer_id = $1 AND product_id = $2 AND variant_id IS NOT DISTINCT FROM NULLIF($3, '')::uuid`,
			customerID, productID, variantID, quantity)
		if updateErr != nil {
			return model.Cart{}, updateErr
		}
		if tag.RowsAffected() == 0 {
			_, err = tx.Exec(ctx,
				`INSERT INTO cart_items (customer_id, product_id, variant_id, quantity) VALUES ($1, $2, NULLIF($3, '')::uuid, $4)`,
				customerID, productID, variantID, quantity)
		}
	}
	if err != nil {
		return model.Cart{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE carts SET updated_at = now() WHERE customer_id = $1`, customerID); err != nil {
		return model.Cart{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Cart{}, err
	}
	return r.Get(ctx, customerID)
}

func (r *CartRepository) Clear(ctx context.Context, customerID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM carts WHERE customer_id = $1`, customerID)
	return err
}
