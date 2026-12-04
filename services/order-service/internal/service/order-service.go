package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/order-service/internal/model"
	"github.com/Raditfiransah/orderflow/order-service/internal/repository"
)

var (
	ErrOrderNotFound   = errors.New("order not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidState    = errors.New("invalid order state")
	ErrPaymentMismatch = errors.New("payment does not match order")
)

func invalid(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, msg)
}

type EventPublisher interface {
	Publish(ctx context.Context, envelope events.Envelope) error
}

type PriceLookup interface {
	Price(ctx context.Context, productID, variantID string) (float64, error)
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
		Currency:   "IDR",
	}
	for _, item := range req.Items {
		if item.ProductID == "" {
			return model.Order{}, invalid("product_id is required")
		}
		if item.Quantity <= 0 {
			return model.Order{}, invalid("quantity must be greater than zero")
		}

		price, err := s.prices.Price(ctx, item.ProductID, item.VariantID)
		if err != nil {
			return model.Order{}, err
		}

		order.Items = append(order.Items, model.OrderItem{
			ProductID: item.ProductID,
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
			UnitPrice: price,
		})
		order.SubtotalAmount += float64(item.Quantity) * price
	}
	if order.SubtotalAmount < 1_000_000 {
		order.ShippingAmount = 25_000
	}
	order.TotalAmount = order.SubtotalAmount + order.ShippingAmount

	created, err := s.repo.Create(ctx, order)
	if err != nil {
		return model.Order{}, err
	}

	s.publishOrderCreated(ctx, created)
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

// ApplyInventoryResult records the reservation outcome. Stock reservation is not completion: payment
// must still be accepted before the order becomes COMPLETED.
func (s *OrderService) ApplyInventoryResult(ctx context.Context, eventID, eventType string, result events.InventoryResultPayload) error {
	status := model.StatusFailed
	if result.Success {
		status = model.StatusStockReserved
	}

	current, applied, duplicate, err := s.repo.ApplyEventStatus(ctx, eventID, eventType, result.OrderID, []string{model.StatusPending}, status)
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
	if !applied {
		log.Printf("order_id=%s event_id=%s: stale inventory result, order is %s", result.OrderID, eventID, current)
		return nil
	}

	return s.publishStatusUpdated(ctx, result.OrderID, current)
}

// ApplyPaymentVerified completes the order only after the payment payload matches the stored order.
func (s *OrderService) ApplyPaymentVerified(ctx context.Context, eventID, eventType string, payment events.PaymentResultPayload) error {
	order, err := s.repo.GetByID(ctx, payment.OrderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}
	if order.CustomerID != payment.CustomerID ||
		math.Abs(order.TotalAmount-payment.Amount) > 0.01 ||
		!strings.EqualFold(order.Currency, payment.Currency) {
		return ErrPaymentMismatch
	}

	current, applied, duplicate, err := s.repo.ApplyEventStatus(ctx, eventID, eventType, payment.OrderID, []string{model.StatusStockReserved}, model.StatusCompleted)
	if err != nil {
		return err
	}
	if duplicate {
		log.Printf("order_id=%s event_id=%s: payment already applied, skipping", payment.OrderID, eventID)
		return nil
	}
	if !applied {
		log.Printf("order_id=%s event_id=%s: stale payment result, order is %s", payment.OrderID, eventID, current)
		return nil
	}

	return s.publishStatusUpdated(ctx, payment.OrderID, current)
}

// ApplyPaymentFailed cancels an order whose payment failed and releases the reserved stock.
func (s *OrderService) ApplyPaymentFailed(ctx context.Context, eventID, eventType string, payment events.PaymentResultPayload) error {
	order, err := s.repo.GetByID(ctx, payment.OrderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}

	current, applied, duplicate, err := s.repo.ApplyEventStatus(ctx, eventID, eventType, payment.OrderID, []string{model.StatusStockReserved}, model.StatusCancelled)
	if err != nil {
		return err
	}
	if duplicate {
		log.Printf("order_id=%s event_id=%s: payment failure already applied, skipping", payment.OrderID, eventID)
		return nil
	}
	if !applied {
		log.Printf("order_id=%s event_id=%s: stale payment failure, order is %s", payment.OrderID, eventID, current)
		return nil
	}

	if err := s.publishStatusUpdated(ctx, payment.OrderID, current); err != nil {
		return err
	}
	return s.publishStockRelease(ctx, order, "PAYMENT_FAILED")
}

func (s *OrderService) RequestRefund(ctx context.Context, orderID, customerID, reason string) (model.Order, error) {
	order, err := s.repo.GetByID(ctx, orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	if customerID != "" && order.CustomerID != customerID {
		return model.Order{}, ErrForbidden
	}
	if order.Status != model.StatusCompleted {
		return model.Order{}, fmt.Errorf("%w: only completed orders can be refunded", ErrInvalidState)
	}
	if strings.TrimSpace(reason) == "" {
		reason = "Customer request"
	}

	if _, err := s.repo.RequestRefund(ctx, orderID, order.CustomerID, reason); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Order{}, fmt.Errorf("%w: order is no longer refundable", ErrInvalidState)
		}
		return model.Order{}, err
	}
	if err := s.publishStatusUpdated(ctx, orderID, model.StatusRefundRequested); err != nil {
		return model.Order{}, err
	}
	return s.repo.GetByID(ctx, orderID)
}

// CancelOrder closes an unpaid order for the owning customer (or an admin) and releases its stock.
func (s *OrderService) CancelOrder(ctx context.Context, orderID, userID string, isAdmin bool) (model.Order, error) {
	order, err := s.repo.GetByID(ctx, orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}
	if !isAdmin && order.CustomerID != userID {
		return model.Order{}, ErrForbidden
	}
	if order.Status != model.StatusPending && order.Status != model.StatusStockReserved {
		return model.Order{}, fmt.Errorf("%w: only unpaid orders can be cancelled", ErrInvalidState)
	}

	status, err := s.repo.Cancel(ctx, orderID, "CANCELLED_BY_CUSTOMER")
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, fmt.Errorf("%w: order is no longer cancellable", ErrInvalidState)
	}
	if err != nil {
		return model.Order{}, err
	}

	if err := s.publishStatusUpdated(ctx, orderID, status); err != nil {
		return model.Order{}, err
	}
	if err := s.publishStockRelease(ctx, order, "CANCELLED"); err != nil {
		return model.Order{}, err
	}
	return s.repo.GetByID(ctx, orderID)
}

// ExpireOrders moves unpaid orders past their TTL to EXPIRED and releases their stock.
func (s *OrderService) ExpireOrders(ctx context.Context) error {
	ids, err := s.repo.ExpireBatch(ctx, 50)
	if err != nil {
		return err
	}

	for _, id := range ids {
		order, err := s.repo.GetByID(ctx, id)
		if err != nil {
			log.Printf("order_id=%s: load expired order: %v", id, err)
			continue
		}
		if err := s.publishStatusUpdated(ctx, id, model.StatusExpired); err != nil {
			log.Printf("order_id=%s: publish expired status: %v", id, err)
		}
		if err := s.publishStockRelease(ctx, order, "EXPIRED"); err != nil {
			log.Printf("order_id=%s: publish expiry release: %v", id, err)
		}
	}
	return nil
}

// MarkReturnReceived releases stock for a refunded order whose goods arrived after the refund.
func (s *OrderService) MarkReturnReceived(ctx context.Context, orderID string) (model.Order, error) {
	order, err := s.repo.GetByID(ctx, orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return model.Order{}, err
	}

	applied, err := s.repo.SetReturnReceived(ctx, orderID)
	if err != nil {
		return model.Order{}, err
	}
	if !applied {
		return model.Order{}, fmt.Errorf("%w: order is not awaiting a returned shipment", ErrInvalidState)
	}

	if err := s.publishStockRelease(ctx, order, "REFUND_RETURNED"); err != nil {
		return model.Order{}, err
	}
	return s.repo.GetByID(ctx, orderID)
}

func (s *OrderService) ApplyPaymentRefunded(ctx context.Context, eventID, eventType string, payment events.PaymentResultPayload) error {
	order, err := s.repo.GetByID(ctx, payment.OrderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}

	current, applied, duplicate, err := s.repo.ApplyPaymentRefundedEvent(ctx, eventID, eventType, payment.OrderID, payment.RestockItems)
	if err != nil {
		return err
	}
	if duplicate {
		log.Printf("order_id=%s event_id=%s: refund already applied, skipping", payment.OrderID, eventID)
		return nil
	}
	if !applied {
		log.Printf("order_id=%s event_id=%s: stale refund result, order is %s", payment.OrderID, eventID, current)
		return nil
	}

	if err := s.publishStatusUpdated(ctx, payment.OrderID, current); err != nil {
		return err
	}
	if payment.RestockItems {
		return s.publishStockRelease(ctx, order, "REFUND")
	}
	return nil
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

func (s *OrderService) publishStockRelease(ctx context.Context, order model.Order, reason string) error {
	payload := events.OrderStockReleasePayload{OrderID: order.ID, Reason: reason}
	for _, item := range order.Items {
		payload.Items = append(payload.Items, events.OrderItem{
			ProductID: item.ProductID,
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
		})
	}
	envelope, err := events.New(events.OrderStockRelease, payload)
	if err != nil {
		return err
	}
	if err := s.publisher.Publish(ctx, envelope); err != nil {
		return err
	}
	log.Printf("order_id=%s event_id=%s: published order.stock_release reason=%s", order.ID, envelope.EventID, reason)
	return nil
}

func (s *OrderService) GetPaymentContext(ctx context.Context, id string) (model.PaymentContext, error) {
	order, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PaymentContext{}, ErrOrderNotFound
	}
	if err != nil {
		return model.PaymentContext{}, err
	}
	return model.PaymentContext{
		OrderID:    order.ID,
		CustomerID: order.CustomerID,
		Amount:     order.TotalAmount,
		Currency:   order.Currency,
		Status:     order.Status,
	}, nil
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
