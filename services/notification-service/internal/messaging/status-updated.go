package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/Raditfiransah/orderflow/contracts/bus"
	"github.com/Raditfiransah/orderflow/contracts/events"

	"github.com/Raditfiransah/orderflow/notification-service/internal/repository"
	"github.com/Raditfiransah/orderflow/notification-service/internal/service"
)

func OrderStatusUpdatedHandler(svc *service.NotificationService) bus.Handler {
	return func(ctx context.Context, envelope events.Envelope) error {
		var payload events.OrderStatusUpdatedPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return fmt.Errorf("decode %s payload: %w", events.OrderStatusUpdated, err)
		}

		_, err := svc.RecordStatusChanged(ctx, envelope.EventID, payload.OrderID, payload.Status)
		if errors.Is(err, repository.ErrDuplicateEvent) {
			log.Printf("order_id=%s event_id=%s: already processed, skipping", payload.OrderID, envelope.EventID)
			return nil
		}
		if err != nil {
			return err
		}

		log.Printf("order_id=%s event_id=%s: notification saved", payload.OrderID, envelope.EventID)

		return nil
	}
}
