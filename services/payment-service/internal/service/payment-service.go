package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/Raditfiransah/orderflow/contracts/events"
	"github.com/Raditfiransah/orderflow/payment-service/internal/client"
	"github.com/Raditfiransah/orderflow/payment-service/internal/model"
	"github.com/Raditfiransah/orderflow/payment-service/internal/repository"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrAlreadyRefunded    = errors.New("payment is already refunded")
	ErrForbidden          = errors.New("forbidden")
	ErrOrderNotPayable    = errors.New("order is not awaiting payment")
	ErrOrderNotRefundable = errors.New("order has no approved refund request")
	ErrAmountMismatch     = errors.New("payment amount does not match order")
	ErrCurrencyMismatch   = errors.New("payment currency does not match order")
	ErrPaymentDeclined    = errors.New("payment was declined")
)

type EventPublisher interface {
	Publish(ctx context.Context, envelope events.Envelope) error
}

type OrderClient interface {
	PaymentContext(ctx context.Context, orderID string) (client.OrderContext, error)
}

type PaymentService struct {
	repo      *repository.PaymentRepository
	publisher EventPublisher
	orders    OrderClient
}

func NewPaymentService(repo *repository.PaymentRepository, publisher EventPublisher, orders OrderClient) *PaymentService {
	return &PaymentService{repo: repo, publisher: publisher, orders: orders}
}

func (s *PaymentService) Create(ctx context.Context, req model.CreatePaymentRequest) (model.Payment, error) {
	if req.OrderID == "" || req.CustomerID == "" || req.IdempotencyKey == "" {
		return model.Payment{}, fmt.Errorf("%w: order_id, customer_id, and idempotency_key are required", ErrInvalidInput)
	}

	if existing, err := s.repo.GetByIdempotencyKey(ctx, req.IdempotencyKey); err == nil {
		return s.reuseExisting(ctx, existing, req)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, err
	}
	if existing, err := s.repo.GetByOrderID(ctx, req.OrderID); err == nil {
		return s.reuseExisting(ctx, existing, req)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, err
	}

	order, err := s.orders.PaymentContext(ctx, req.OrderID)
	if err != nil {
		return model.Payment{}, err
	}
	if order.CustomerID != req.CustomerID {
		return model.Payment{}, ErrForbidden
	}
	if order.Status != "STOCK_RESERVED" {
		return model.Payment{}, ErrOrderNotPayable
	}
	if req.Amount > 0 && math.Abs(req.Amount-order.Amount) > 0.01 {
		return model.Payment{}, ErrAmountMismatch
	}
	if req.Currency != "" && !strings.EqualFold(req.Currency, order.Currency) {
		return model.Payment{}, ErrCurrencyMismatch
	}

	// Simulated decline: nothing is charged, but the order is told so it can cancel and release stock.
	if req.SimulateFailure {
		if err := s.publishResult(ctx, events.PaymentFailed, events.PaymentResultPayload{
			OrderID:    order.OrderID,
			CustomerID: order.CustomerID,
			Amount:     order.Amount,
			Currency:   order.Currency,
			Reason:     "SIMULATED_DECLINE",
		}); err != nil {
			return model.Payment{}, err
		}
		return model.Payment{}, ErrPaymentDeclined
	}

	payment, err := s.repo.Create(ctx, model.Payment{
		OrderID:        order.OrderID,
		CustomerID:     order.CustomerID,
		Amount:         order.Amount,
		Currency:       order.Currency,
		Status:         model.StatusPaid,
		IdempotencyKey: req.IdempotencyKey,
	})
	if repository.IsUniqueViolation(err) {
		existing, lookupErr := s.repo.GetByOrderID(ctx, req.OrderID)
		if lookupErr != nil {
			return model.Payment{}, err
		}
		return s.reuseExisting(ctx, existing, req)
	}
	if err != nil {
		return model.Payment{}, err
	}

	if err := s.publishResult(ctx, events.PaymentVerified, paymentPayload(payment)); err != nil {
		return model.Payment{}, err
	}
	return payment, nil
}

func (s *PaymentService) reuseExisting(ctx context.Context, existing model.Payment, req model.CreatePaymentRequest) (model.Payment, error) {
	if existing.OrderID != req.OrderID {
		return model.Payment{}, fmt.Errorf("%w: idempotency key was used for a different order", ErrInvalidInput)
	}
	if req.Amount > 0 && math.Abs(existing.Amount-req.Amount) > 0.01 {
		return model.Payment{}, ErrAmountMismatch
	}
	if req.Currency != "" && !strings.EqualFold(existing.Currency, req.Currency) {
		return model.Payment{}, ErrCurrencyMismatch
	}
	if existing.Status == model.StatusPaid {
		if err := s.publishResult(ctx, events.PaymentVerified, paymentPayload(existing)); err != nil {
			return model.Payment{}, err
		}
	}
	return existing, nil
}

func paymentPayload(payment model.Payment) events.PaymentResultPayload {
	return events.PaymentResultPayload{
		PaymentID:    payment.ID,
		OrderID:      payment.OrderID,
		CustomerID:   payment.CustomerID,
		Amount:       payment.Amount,
		Currency:     payment.Currency,
		RestockItems: payment.RestockItems,
	}
}

func (s *PaymentService) publishResult(ctx context.Context, eventType string, payload events.PaymentResultPayload) error {
	envelope, err := events.New(eventType, payload)
	if err != nil {
		return err
	}
	return s.publisher.Publish(ctx, envelope)
}

func (s *PaymentService) Get(ctx context.Context, id string) (model.Payment, error) {
	if id == "" {
		return model.Payment{}, fmt.Errorf("%w: payment id is required", ErrInvalidInput)
	}
	return s.repo.Get(ctx, id)
}

func (s *PaymentService) GetByOrder(ctx context.Context, orderID string) (model.Payment, error) {
	if orderID == "" {
		return model.Payment{}, fmt.Errorf("%w: order_id is required", ErrInvalidInput)
	}
	payment, err := s.repo.GetByOrderID(ctx, orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrPaymentNotFound
	}
	return payment, err
}

// Refund refunds a payment only after the customer's in-app refund request. The admin decides whether
// the goods go back to stock. A repeated call republishes the event instead of failing, so a lost
// payment.refunded message can still reach the order service.
func (s *PaymentService) Refund(ctx context.Context, id string, restock bool) (model.Payment, error) {
	payment, err := s.Get(ctx, id)
	if err != nil {
		return model.Payment{}, err
	}

	if payment.Status == model.StatusRefunded {
		if err := s.publishResult(ctx, events.PaymentRefunded, paymentPayload(payment)); err != nil {
			return model.Payment{}, err
		}
		return payment, nil
	}

	order, err := s.orders.PaymentContext(ctx, payment.OrderID)
	if err != nil {
		return model.Payment{}, err
	}
	if order.Status != "REFUND_REQUESTED" {
		return model.Payment{}, ErrOrderNotRefundable
	}

	refunded, err := s.repo.Refund(ctx, id, restock)
	if err != nil {
		return model.Payment{}, err
	}
	if refunded.Status != model.StatusRefunded {
		return model.Payment{}, ErrAlreadyRefunded
	}

	if err := s.publishResult(ctx, events.PaymentRefunded, paymentPayload(refunded)); err != nil {
		return model.Payment{}, err
	}
	return refunded, nil
}
