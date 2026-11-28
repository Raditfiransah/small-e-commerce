package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Raditfiransah/orderflow/payment-service/internal/model"
	"github.com/Raditfiransah/orderflow/payment-service/internal/repository"
)

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrPaymentNotFound = errors.New("payment not found")
	ErrAlreadyRefunded = errors.New("payment is already refunded")
)

type PaymentService struct{ repo *repository.PaymentRepository }

func NewPaymentService(repo *repository.PaymentRepository) *PaymentService {
	return &PaymentService{repo: repo}
}

func (s *PaymentService) Create(ctx context.Context, req model.CreatePaymentRequest) (model.Payment, error) {
	if req.OrderID == "" || req.CustomerID == "" || req.IdempotencyKey == "" {
		return model.Payment{}, fmt.Errorf("%w: order_id, customer_id, and idempotency_key are required", ErrInvalidInput)
	}
	if req.Amount <= 0 {
		return model.Payment{}, fmt.Errorf("%w: amount must be greater than zero", ErrInvalidInput)
	}
	if req.Currency == "" {
		req.Currency = "USD"
	}
	req.Currency = strings.ToUpper(req.Currency)
	if len(req.Currency) != 3 {
		return model.Payment{}, fmt.Errorf("%w: currency must be a 3-letter code", ErrInvalidInput)
	}

	existing, err := s.repo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
	if err == nil {
		if existing.OrderID != req.OrderID || existing.Amount != req.Amount || existing.Currency != req.Currency {
			return model.Payment{}, fmt.Errorf("%w: idempotency key was used with different payment details", ErrInvalidInput)
		}
		return existing, nil
	}

	payment, err := s.repo.Create(ctx, model.Payment{
		OrderID: req.OrderID, CustomerID: req.CustomerID, Amount: req.Amount,
		Currency: req.Currency, Status: model.StatusPaid, IdempotencyKey: req.IdempotencyKey,
	})
	if repository.IsUniqueViolation(err) {
		existing, lookupErr := s.repo.GetByIdempotencyKey(ctx, req.IdempotencyKey)
		if lookupErr != nil {
			return model.Payment{}, err
		}
		return existing, nil
	}
	return payment, err
}

func (s *PaymentService) Get(ctx context.Context, id string) (model.Payment, error) {
	if id == "" {
		return model.Payment{}, fmt.Errorf("%w: payment id is required", ErrInvalidInput)
	}
	return s.repo.Get(ctx, id)
}

func (s *PaymentService) Refund(ctx context.Context, id string) (model.Payment, error) {
	payment, err := s.Get(ctx, id)
	if err != nil {
		return model.Payment{}, err
	}
	if payment.Status == model.StatusRefunded {
		return model.Payment{}, ErrAlreadyRefunded
	}
	return s.repo.Refund(ctx, id)
}
