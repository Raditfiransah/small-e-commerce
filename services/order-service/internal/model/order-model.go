package model

import "time"

const (
	StatusPending         = "PENDING"
	StatusStockReserved   = "STOCK_RESERVED"
	StatusCompleted       = "COMPLETED"
	StatusFailed          = "FAILED"
	StatusRefundRequested = "REFUND_REQUESTED"
	StatusRefunded        = "REFUNDED"
	StatusCancelled       = "CANCELLED"
	StatusExpired         = "EXPIRED"
)

const OrderTTL = 30 * time.Minute

type Order struct {
	ID                string      `json:"id"`
	CustomerID        string      `json:"customer_id"`
	Status            string      `json:"status"`
	SubtotalAmount    float64     `json:"subtotal_amount"`
	ShippingAmount    float64     `json:"shipping_amount"`
	TotalAmount       float64     `json:"total_amount"`
	Currency          string      `json:"currency"`
	RefundReason      string      `json:"refund_reason,omitempty"`
	RefundRequestedAt *time.Time  `json:"refund_requested_at,omitempty"`
	RestockOnRefund   bool        `json:"restock_on_refund"`
	ReturnReceivedAt  *time.Time  `json:"return_received_at,omitempty"`
	CancelReason      string      `json:"cancel_reason,omitempty"`
	CancelledAt       *time.Time  `json:"cancelled_at,omitempty"`
	ExpiresAt         time.Time   `json:"expires_at"`
	Items             []OrderItem `json:"items"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

type CreateOrderRequest struct {
	CustomerID string            `json:"customer_id"`
	Items      []CreateOrderItem `json:"items"`
}

type CreateOrderItem struct {
	ProductID string `json:"product_id"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity"`
}

type OrderItem struct {
	ProductID string  `json:"product_id"`
	VariantID string  `json:"variant_id,omitempty"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

type RefundRequest struct {
	Reason string `json:"reason"`
}

type PaymentContext struct {
	OrderID    string  `json:"order_id"`
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
	Status     string  `json:"status"`
}
