package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Raditfiransah/orderflow/notification-service/internal/model"
)

var ErrDuplicateEvent = errors.New("event already processed")

const notificationColumns = `id::text, order_id::text, event_type, message, created_at`

type NotificationRepository struct {
	db *pgxpool.Pool
}

func NewNotificationRepository(db *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create records the event_id in the same transaction so a redelivery cannot store a duplicate notification.
func (r *NotificationRepository) Create(ctx context.Context, eventID string, n model.Notification) (model.Notification, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Notification{}, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO processed_events (event_id, event_type) VALUES ($1, $2)`, eventID, n.EventType)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Notification{}, ErrDuplicateEvent
		}
		return model.Notification{}, err
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO notifications (order_id, event_type, message) VALUES ($1, $2, $3)
		 RETURNING `+notificationColumns,
		n.OrderID, n.EventType, n.Message,
	).Scan(&n.ID, &n.OrderID, &n.EventType, &n.Message, &n.CreatedAt)
	if err != nil {
		return model.Notification{}, err
	}

	return n, tx.Commit(ctx)
}

func (r *NotificationRepository) GetAll(ctx context.Context, limit, offset int) ([]model.Notification, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+notificationColumns+` FROM notifications ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notifications := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.OrderID, &n.EventType, &n.Message, &n.CreatedAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}

	return notifications, rows.Err()
}

func (r *NotificationRepository) GetByID(ctx context.Context, id string) (model.Notification, error) {
	var n model.Notification
	err := r.db.QueryRow(ctx,
		`SELECT `+notificationColumns+` FROM notifications WHERE id = $1`, id,
	).Scan(&n.ID, &n.OrderID, &n.EventType, &n.Message, &n.CreatedAt)

	return n, err
}
