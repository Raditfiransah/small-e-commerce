package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/payment-service/internal/model"
)

const paymentColumns = `id::text, order_id::text, customer_id::text, amount::float8, currency, status, idempotency_key, created_at, updated_at`

type PaymentRepository struct{ db *pgxpool.Pool }

func NewPaymentRepository(db *pgxpool.Pool) *PaymentRepository { return &PaymentRepository{db: db} }

func (r *PaymentRepository) Create(ctx context.Context, payment model.Payment) (model.Payment, error) {
	var result model.Payment
	err := r.db.QueryRow(ctx, `INSERT INTO payments (order_id, customer_id, amount, currency, status, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+paymentColumns,
		payment.OrderID, payment.CustomerID, payment.Amount, payment.Currency, payment.Status, payment.IdempotencyKey,
	).Scan(&result.ID, &result.OrderID, &result.CustomerID, &result.Amount, &result.Currency, &result.Status, &result.IdempotencyKey, &result.CreatedAt, &result.UpdatedAt)
	return result, err
}

func (r *PaymentRepository) Get(ctx context.Context, id string) (model.Payment, error) {
	var payment model.Payment
	err := r.db.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE id = $1`, id).Scan(
		&payment.ID, &payment.OrderID, &payment.CustomerID, &payment.Amount, &payment.Currency,
		&payment.Status, &payment.IdempotencyKey, &payment.CreatedAt, &payment.UpdatedAt,
	)
	return payment, err
}

func (r *PaymentRepository) GetByIdempotencyKey(ctx context.Context, key string) (model.Payment, error) {
	var payment model.Payment
	err := r.db.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE idempotency_key = $1`, key).Scan(
		&payment.ID, &payment.OrderID, &payment.CustomerID, &payment.Amount, &payment.Currency,
		&payment.Status, &payment.IdempotencyKey, &payment.CreatedAt, &payment.UpdatedAt,
	)
	return payment, err
}

func (r *PaymentRepository) Refund(ctx context.Context, id string) (model.Payment, error) {
	var payment model.Payment
	err := r.db.QueryRow(ctx, `UPDATE payments SET status = $2, updated_at = now()
		WHERE id = $1 AND status = $3 RETURNING `+paymentColumns,
		id, model.StatusRefunded, model.StatusPaid,
	).Scan(&payment.ID, &payment.OrderID, &payment.CustomerID, &payment.Amount, &payment.Currency,
		&payment.Status, &payment.IdempotencyKey, &payment.CreatedAt, &payment.UpdatedAt)
	if err == nil {
		return payment, nil
	}
	if err != pgx.ErrNoRows {
		return model.Payment{}, err
	}
	return r.Get(ctx, id)
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return err != pgx.ErrNoRows && errors.As(err, &pgErr) && pgErr.Code == "23505"
}
