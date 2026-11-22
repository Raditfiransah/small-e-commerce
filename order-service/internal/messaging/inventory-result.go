package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/Raditfiransah/orderflow/contracts/bus"
	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/order-service/internal/service"
)

func InventoryResultHandler(svc *service.OrderService) bus.Handler {
	return func(ctx context.Context, envelope events.Envelope) error {
		var payload events.InventoryResultPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return fmt.Errorf("decode %s payload: %w", envelope.EventType, err)
		}

		err := svc.ApplyInventoryResult(ctx, envelope.EventID, envelope.EventType, payload)
		if errors.Is(err, service.ErrOrderNotFound) {
			// Retrying cannot help a result for an order that does not exist, so drop it instead of looping.
			log.Printf("order_id=%s event_id=%s: order not found, dropping", payload.OrderID, envelope.EventID)
			return nil
		}

		return err
	}
}
