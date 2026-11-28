package service

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"

	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/order-service/internal/model"
	"github.com/Raditfiransah/orderflow/order-service/internal/repository"
)

var (
	ErrOrderNotFound = errors.New("order not found")
	ErrInvalidInput  = errors.New("invalid input")
)

func invalid(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, msg)
}

type EventPublisher interface {
	Publish(ctx context.Context, envelope events.Envelope) error
}

type PriceLookup interface {
	Price(ctx context.Context, productID string) (float64, error)
}

type OrderService struct {
	repo      *repository.OrderRepository
	publisher EventPublisher
	prices    PriceLookup
}

func NewOrderService(repo *repository.OrderRepository, publisher EventPublisher, prices PriceLookup) *OrderService {
	return &OrderService{repo: repo, publisher: publisher, prices: prices}
}

func (s *OrderService) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (model.Order, error) {
	if req.CustomerID == "" {
		return model.Order{}, invalid("customer_id is required")
	}
	if len(req.Items) == 0 {
		return model.Order{}, invalid("at least one item is required")
	}

	order := model.Order{
		CustomerID: req.CustomerID,
		Status:     model.StatusPending,
	}
	for _, item := range req.Items {
		if item.ProductID == "" {
			return model.Order{}, invalid("product_id is required")
		}
		if item.Quantity <= 0 {
			return model.Order{}, invalid("quantity must be greater than zero")
		}

		price, err := s.prices.Price(ctx, item.ProductID)
		if err != nil {
			return model.Order{}, err
		}

		order.Items = append(order.Items, model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: price,
		})
		order.TotalAmount += float64(item.Quantity) * price
	}

	created, err := s.repo.Create(ctx, order)
	if err != nil {
		return model.Order{}, err
	}

	s.publishOrderCreated(ctx, created)

	status, err := s.repo.UpdateStatus(ctx, created.ID, model.StatusProcessing)
	if err != nil {
		log.Printf("order_id=%s: set PROCESSING: %v", created.ID, err)
	}
	created.Status = status

	return created, nil
}

// Publish happens after the commit, so a broker failure loses the event instead of the order.
// shortcut: replace with a transactional outbox when delivery must be guaranteed.
func (s *OrderService) publishOrderCreated(ctx context.Context, order model.Order) {
	payload := events.OrderCreatedPayload{OrderID: order.ID}
	for _, item := range order.Items {
		payload.Items = append(payload.Items, events.OrderItem{
			ProductID: item.ProductID,
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
		})
	}

	envelope, err := events.New(events.OrderCreated, payload)
	if err != nil {
		log.Printf("order_id=%s: build order.created: %v", order.ID, err)
		return
	}

	if err := s.publisher.Publish(ctx, envelope); err != nil {
		log.Printf("order_id=%s event_id=%s: publish order.created: %v", order.ID, envelope.EventID, err)
		return
	}

	log.Printf("order_id=%s event_id=%s: published order.created", order.ID, envelope.EventID)
}

// ApplyInventoryResult closes the loop: the reserved/rejected event decides the final status.
// The event_id is recorded with the status change, so a redelivery publishes nothing new.
// An error is returned so the delivery is retried.
func (s *OrderService) ApplyInventoryResult(ctx context.Context, eventID, eventType string, result events.InventoryResultPayload) error {
	status := model.StatusFailed
	if result.Success {
		status = model.StatusCompleted
	}

	current, duplicate, err := s.repo.ApplyInventoryResult(ctx, eventID, eventType, result.OrderID, status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}
	if duplicate {
		log.Printf("order_id=%s event_id=%s: already applied, skipping", result.OrderID, eventID)
		return nil
	}

	return s.publishStatusUpdated(ctx, result.OrderID, current)
}

func (s *OrderService) publishStatusUpdated(ctx context.Context, orderID, status string) error {
	envelope, err := events.New(events.OrderStatusUpdated, events.OrderStatusUpdatedPayload{
		OrderID: orderID,
		Status:  status,
	})
	if err != nil {
		return err
	}

	if err := s.publisher.Publish(ctx, envelope); err != nil {
		return err
	}

	log.Printf("order_id=%s event_id=%s: published order.status_updated status=%s", orderID, envelope.EventID, status)

	return nil
}

func (s *OrderService) GetAllOrders(ctx context.Context, limit, offset int) ([]model.Order, error) {
	return s.repo.GetAll(ctx, limit, offset)
}

func (s *OrderService) GetCustomerOrders(ctx context.Context, customerID string, limit, offset int) ([]model.Order, error) {
	return s.repo.GetAllByCustomer(ctx, customerID, limit, offset)
}

func (s *OrderService) GetOrderByID(ctx context.Context, id string) (model.Order, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *OrderService) GetOrderStatus(ctx context.Context, id string) (string, error) {
	return s.repo.GetStatus(ctx, id)
}
