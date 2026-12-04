package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	OrderCreated       = "order.created"
	InventoryReserved  = "inventory.reserved"
	InventoryRejected  = "inventory.rejected"
	OrderStatusUpdated = "order.status_updated"
	PaymentVerified    = "payment.verified"
	PaymentRefunded    = "payment.refunded"
	PaymentFailed      = "payment.failed"
	OrderStockRelease  = "order.stock_release"
	OrderRefunded      = "order.refunded"
)

const Exchange = "orderflow.events"

// Envelope wraps every message on the bus; payload stays raw so each consumer decodes its own shape.
type Envelope struct {
	EventID   string          `json:"event_id"`
	EventType string          `json:"event_type"`
	Timestamp time.Time       `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

func New(eventType string, payload any) (Envelope, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, err
	}

	return Envelope{
		EventID:   uuid.NewString(),
		EventType: eventType,
		Timestamp: time.Now().UTC(),
		Payload:   body,
	}, nil
}

type OrderItem struct {
	ProductID string `json:"product_id"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity"`
}

type OrderCreatedPayload struct {
	OrderID string      `json:"order_id"`
	Items   []OrderItem `json:"items"`
}

type InventoryResultPayload struct {
	OrderID string `json:"order_id"`
	Success bool   `json:"success"`
	Reason  string `json:"reason,omitempty"`
}

type OrderStatusUpdatedPayload struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

type PaymentResultPayload struct {
	PaymentID    string  `json:"payment_id"`
	OrderID      string  `json:"order_id"`
	CustomerID   string  `json:"customer_id"`
	Amount       float64 `json:"amount"`
	Currency     string  `json:"currency"`
	RestockItems bool    `json:"restock_items,omitempty"`
	Reason       string  `json:"reason,omitempty"`
}

type OrderStockReleasePayload struct {
	OrderID string      `json:"order_id"`
	Reason  string      `json:"reason"`
	Items   []OrderItem `json:"items"`
}

type OrderRefundedPayload struct {
	OrderID string      `json:"order_id"`
	Items   []OrderItem `json:"items"`
}
