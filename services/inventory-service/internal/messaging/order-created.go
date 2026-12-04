package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/Raditfiransah/orderflow/contracts/bus"
	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/inventory-service/internal/model"
	"github.com/Raditfiransah/orderflow/inventory-service/internal/service"
)

func OrderCreatedHandler(svc *service.InventoryService, publisher *bus.Publisher) bus.Handler {
	return func(ctx context.Context, envelope events.Envelope) error {
		var payload events.OrderCreatedPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return fmt.Errorf("decode %s payload: %w", events.OrderCreated, err)
		}

		items := make([]model.ReserveItem, 0, len(payload.Items))
		for _, item := range payload.Items {
			items = append(items, model.ReserveItem{ProductID: item.ProductID, VariantID: item.VariantID, Quantity: item.Quantity})
		}

		eventType, duplicate, err := svc.ReserveOrderItems(ctx, envelope.EventID, payload.OrderID, items)
		if err != nil {
			return err
		}
		if duplicate {
			// The reservation already committed but the result was never published; publish it now.
			log.Printf("order_id=%s event_id=%s: already processed, republishing %s", payload.OrderID, envelope.EventID, eventType)
		}

		result := events.InventoryResultPayload{OrderID: payload.OrderID, Success: eventType == events.InventoryReserved}
		if !result.Success {
			result.Reason = "INSUFFICIENT_STOCK"
		}

		out, err := events.New(eventType, result)
		if err != nil {
			return err
		}
		if err := publisher.Publish(ctx, out); err != nil {
			return fmt.Errorf("publish %s: %w", eventType, err)
		}

		log.Printf("order_id=%s event_id=%s: published %s", payload.OrderID, out.EventID, eventType)

		return nil
	}
}
