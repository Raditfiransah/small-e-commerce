package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/order-service/internal/model"
)

const orderColumns = `
	o.id::text, o.customer_id::text, o.status,
	o.subtotal_amount::float8, o.shipping_amount::float8, o.total_amount::float8, o.currency,
	o.refund_reason, o.refund_requested_at,
	o.restock_on_refund, o.return_received_at,
	o.cancel_reason, o.cancelled_at, o.expires_at,
	o.created_at, o.updated_at,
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
		`INSERT INTO orders (customer_id, status, subtotal_amount, shipping_amount, total_amount, currency)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id::text, expires_at, created_at, updated_at`,
		order.CustomerID, order.Status, order.SubtotalAmount, order.ShippingAmount, order.TotalAmount, order.Currency,
	).Scan(&order.ID, &order.ExpiresAt, &order.CreatedAt, &order.UpdatedAt)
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
	rows, err := r.db.Query(ctx, query, args...)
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

func (r *OrderRepository) RequestRefund(ctx context.Context, id, customerID, reason string) (string, error) {
	var status string
	err := r.db.QueryRow(ctx,
		`UPDATE orders SET status = 'REFUND_REQUESTED', refund_reason = $3, refund_requested_at = now(), updated_at = now()
		 WHERE id = $1 AND customer_id = $2 AND status = 'COMPLETED'
		 RETURNING status`, id, customerID, reason).Scan(&status)
	return status, err
}

// Cancel closes an unpaid order. The status guard means a completed or already-cancelled order cannot be
// cancelled; the current status is returned when the guard blocks the update.
func (r *OrderRepository) Cancel(ctx context.Context, id, reason string) (string, error) {
	var status string
	err := r.db.QueryRow(ctx,
		`UPDATE orders SET status = 'CANCELLED', cancel_reason = $2, cancelled_at = now(), updated_at = now()
		 WHERE id = $1 AND status IN ('PENDING', 'STOCK_RESERVED')
		 RETURNING status`, id, reason).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		if getErr := r.db.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, id).Scan(&status); getErr != nil {
			return "", getErr
		}
		return status, pgx.ErrNoRows
	}
	return status, err
}

// ExpireBatch claims expired unpaid orders with SKIP LOCKED so multiple workers do not expire the same
// order, then returns their ids for stock release.
func (r *OrderRepository) ExpireBatch(ctx context.Context, limit int) ([]string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx,
		`SELECT id::text FROM orders
		 WHERE status IN ('PENDING', 'STOCK_RESERVED') AND expires_at < now()
		 ORDER BY expires_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for _, id := range ids {
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'EXPIRED', cancel_reason = 'EXPIRED', cancelled_at = now(), updated_at = now()
			 WHERE id = $1`, id); err != nil {
			return nil, err
		}
	}

	return ids, tx.Commit(ctx)
}

// SetReturnReceived records that a refunded order's goods physically arrived, so stock can be released.
func (r *OrderRepository) SetReturnReceived(ctx context.Context, id string) (bool, error) {
	tag, err := r.db.Exec(ctx,
		`UPDATE orders SET return_received_at = now(), updated_at = now()
		 WHERE id = $1 AND status = 'REFUNDED' AND restock_on_refund = false AND return_received_at IS NULL`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ApplyEventStatus records the event_id and applies a guarded status transition in one transaction.
// duplicate reports the event was already applied. A new but stale event is recorded and ignored.
func (r *OrderRepository) ApplyEventStatus(ctx context.Context, eventID, eventType, orderID string, from []string, to string) (current string, applied bool, duplicate bool, err error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, eventType)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", false, true, nil
		}
		return "", false, false, err
	}

	err = tx.QueryRow(ctx,
		`UPDATE orders SET status = $2, updated_at = now()
		 WHERE id = $1 AND status = ANY($3::text[])
		 RETURNING status`, orderID, to, from).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		if err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, orderID).Scan(&current); err != nil {
			return "", false, false, err
		}
		return current, false, false, tx.Commit(ctx)
	}
	if err != nil {
		return "", false, false, err
	}

	return current, true, false, tx.Commit(ctx)
}

// ApplyPaymentRefundedEvent moves REFUND_REQUESTED to REFUNDED and records whether the admin chose to
// return the goods to stock. When restocking, the return is treated as received immediately.
func (r *OrderRepository) ApplyPaymentRefundedEvent(ctx context.Context, eventID, eventType, orderID string, restock bool) (current string, applied bool, duplicate bool, err error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", false, false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, eventType)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", false, true, nil
		}
		return "", false, false, err
	}

	err = tx.QueryRow(ctx,
		`UPDATE orders
		 SET status = 'REFUNDED', restock_on_refund = $2,
		     return_received_at = CASE WHEN $2 THEN now() ELSE return_received_at END,
		     updated_at = now()
		 WHERE id = $1 AND status = 'REFUND_REQUESTED'
		 RETURNING status`, orderID, restock).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		if err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1`, orderID).Scan(&current); err != nil {
			return "", false, false, err
		}
		return current, false, false, tx.Commit(ctx)
	}
	if err != nil {
		return "", false, false, err
	}

	return current, true, false, tx.Commit(ctx)
}

func scanOrders(rows pgx.Rows) ([]model.Order, error) {
	orders := []model.Order{}
	for rows.Next() {
		var o model.Order
		var refundRequestedAt, returnReceivedAt, cancelledAt sql.NullTime
		if err := rows.Scan(
			&o.ID, &o.CustomerID, &o.Status,
			&o.SubtotalAmount, &o.ShippingAmount, &o.TotalAmount, &o.Currency,
			&o.RefundReason, &refundRequestedAt,
			&o.RestockOnRefund, &returnReceivedAt,
			&o.CancelReason, &cancelledAt, &o.ExpiresAt,
			&o.CreatedAt, &o.UpdatedAt, &o.Items,
		); err != nil {
			return nil, err
		}
		if refundRequestedAt.Valid {
			o.RefundRequestedAt = &refundRequestedAt.Time
		}
		if returnReceivedAt.Valid {
			o.ReturnReceivedAt = &returnReceivedAt.Time
		}
		if cancelledAt.Valid {
			o.CancelledAt = &cancelledAt.Time
		}
		orders = append(orders, o)
	}

	return orders, rows.Err()
}
