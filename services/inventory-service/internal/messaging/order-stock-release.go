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

func OrderStockReleaseHandler(svc *service.InventoryService) bus.Handler {
	return func(ctx context.Context, envelope events.Envelope) error {
		var payload events.OrderStockReleasePayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return fmt.Errorf("decode %s payload: %w", events.OrderStockRelease, err)
		}

		items := make([]model.ReserveItem, 0, len(payload.Items))
		for _, item := range payload.Items {
			items = append(items, model.ReserveItem{ProductID: item.ProductID, VariantID: item.VariantID, Quantity: item.Quantity})
		}

		duplicate, err := svc.ReleaseOrderStock(ctx, envelope.EventID, envelope.EventType, payload.OrderID, items)
		if err != nil {
			return err
		}
		if duplicate {
			log.Printf("order_id=%s event_id=%s: stock release already processed, skipping", payload.OrderID, envelope.EventID)
			return nil
		}

		log.Printf("order_id=%s event_id=%s: released stock reason=%s", payload.OrderID, envelope.EventID, payload.Reason)
		return nil
	}
}
