package model

import "time"

const (
	StatusPaid     = "PAID"
	StatusRefunded = "REFUNDED"
)

type Payment struct {
	ID             string    `json:"id"`
	OrderID        string    `json:"order_id"`
	CustomerID     string    `json:"customer_id"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	RestockItems   bool      `json:"restock_items"`
	IdempotencyKey string    `json:"idempotency_key"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreatePaymentRequest struct {
	OrderID         string  `json:"order_id"`
	CustomerID      string  `json:"customer_id"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	IdempotencyKey  string  `json:"idempotency_key"`
	SimulateFailure bool    `json:"simulate_failure"`
}

type RefundRequest struct {
	RestockItems bool `json:"restock_items"`
}
