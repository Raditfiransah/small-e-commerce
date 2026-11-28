package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/Raditfiransah/orderflow/notification-service/internal/model"
	"github.com/Raditfiransah/orderflow/notification-service/internal/repository"
)

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrInvalidInput         = errors.New("invalid input")
)

func invalid(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, msg)
}

type NotificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// RecordStatusChanged is called by the order.status_updated consumer.
func (s *NotificationService) RecordStatusChanged(ctx context.Context, eventID, orderID, status string) (model.Notification, error) {
	if orderID == "" {
		return model.Notification{}, invalid("order_id is required")
	}

	return s.repo.Create(ctx, eventID, model.Notification{
		OrderID:   orderID,
		EventType: "order.status_updated",
		Message:   fmt.Sprintf("Order %s is now %s", orderID, status),
	})
}

func (s *NotificationService) GetAll(ctx context.Context, limit, offset int) ([]model.Notification, error) {
	return s.repo.GetAll(ctx, limit, offset)
}

func (s *NotificationService) GetByID(ctx context.Context, id string) (model.Notification, error) {
	return s.repo.GetByID(ctx, id)
}
