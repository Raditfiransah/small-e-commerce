package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/order-service/internal/model"
)

const orderColumns = `
	o.id::text, o.customer_id::text, o.status, o.total_amount::float8, o.created_at, o.updated_at,
	COALESCE(json_agg(json_build_object(
		'product_id', i.product_id::text,
		'variant_id', i.variant_id::text,
		'quantity', i.quantity,
		'unit_price', i.unit_price::float8
	)) FILTER (WHERE i.id IS NOT NULL), '[]')`

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, order model.Order) (model.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Order{}, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO orders (customer_id, status, total_amount) VALUES ($1, $2, $3)
		 RETURNING id::text, created_at, updated_at`,
		order.CustomerID, order.Status, order.TotalAmount,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return model.Order{}, err
	}

	for _, item := range order.Items {
		_, err = tx.Exec(ctx,
			`INSERT INTO order_items (order_id, product_id, variant_id, quantity, unit_price) VALUES ($1, $2, $3, $4, $5)`,
			order.ID, item.ProductID, nullableUUID(item.VariantID), item.Quantity, item.UnitPrice,
		)
		if err != nil {
			return model.Order{}, err
		}
	}

	return order, tx.Commit(ctx)
}

func nullableUUID(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *OrderRepository) GetAll(ctx context.Context, limit, offset int) ([]model.Order, error) {
	return r.getAll(ctx, "", limit, offset)
}

func (r *OrderRepository) GetAllByCustomer(ctx context.Context, customerID string, limit, offset int) ([]model.Order, error) {
	return r.getAll(ctx, customerID, limit, offset)
}

func (r *OrderRepository) getAll(ctx context.Context, customerID string, limit, offset int) ([]model.Order, error) {
	query := `SELECT ` + orderColumns + ` FROM orders o LEFT JOIN order_items i ON i.order_id = o.id`
	args := []any{limit, offset}
	if customerID != "" {
		query += ` WHERE o.customer_id = $3`
		args = append(args, customerID)
	}
	query += ` GROUP BY o.id ORDER BY o.created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx,
		query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanOrders(rows)
}

func (r *OrderRepository) GetByID(ctx context.Context, id string) (model.Order, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+orderColumns+`
		 FROM orders o
		 LEFT JOIN order_items i ON i.order_id = o.id
		 WHERE o.id = $1
		 GROUP BY o.id`, id)
	if err != nil {
		return model.Order{}, err
	}
	defer rows.Close()

	orders, err := scanOrders(rows)
	if err != nil {
		return model.Order{}, err
	}
	if len(orders) == 0 {
		return model.Order{}, pgx.ErrNoRows
	}

	return orders[0], nil
}

func (r *OrderRepository) GetStatus(ctx context.Context, id string) (string, error) {
	var status string
	err := r.db.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, id).Scan(&status)

	return status, err
}

// UpdateStatus applies a status only while the order is not final, so a late event cannot move it
// backwards. It returns the status the order holds afterwards.
func (r *OrderRepository) UpdateStatus(ctx context.Context, id, status string) (string, error) {
	var current string
	err := r.db.QueryRow(ctx,
		`UPDATE orders SET status = $2, updated_at = now()
		 WHERE id = $1 AND status IN ('PENDING', 'PROCESSING')
		 RETURNING status`, id, status).Scan(&current)
	if err == nil {
		return current, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	err = r.db.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, id).Scan(&current)

	return current, err
}

// ApplyInventoryResult records the event_id and applies the status in one transaction, so a redelivered
// result cannot publish a second status event. duplicate reports the event was already applied.
// It returns the status the order holds afterwards.
func (r *OrderRepository) ApplyInventoryResult(ctx context.Context, eventID, eventType, orderID, status string) (current string, duplicate bool, err error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, eventType)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", true, nil
		}
		return "", false, err
	}

	err = tx.QueryRow(ctx,
		`UPDATE orders SET status = $2, updated_at = now()
		 WHERE id = $1 AND status IN ('PENDING', 'PROCESSING')
		 RETURNING status`, orderID, status).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, orderID).Scan(&current)
	}
	if err != nil {
		return "", false, err
	}

	return current, false, tx.Commit(ctx)
}

func scanOrders(rows pgx.Rows) ([]model.Order, error) {
	orders := []model.Order{}
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.CustomerID, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt, &o.Items); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	return orders, rows.Err()
}
