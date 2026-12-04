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

func PaymentResultHandler(svc *service.OrderService) bus.Handler {
	return func(ctx context.Context, envelope events.Envelope) error {
		var payload events.PaymentResultPayload
		if err := json.Unmarshal(envelope.Payload, &payload); err != nil {
			return fmt.Errorf("decode %s payload: %w", envelope.EventType, err)
		}

		var err error
		switch envelope.EventType {
		case events.PaymentVerified:
			err = svc.ApplyPaymentVerified(ctx, envelope.EventID, envelope.EventType, payload)
		case events.PaymentRefunded:
			err = svc.ApplyPaymentRefunded(ctx, envelope.EventID, envelope.EventType, payload)
		case events.PaymentFailed:
			err = svc.ApplyPaymentFailed(ctx, envelope.EventID, envelope.EventType, payload)
		default:
			return nil
		}

		if errors.Is(err, service.ErrOrderNotFound) {
			log.Printf("order_id=%s event_id=%s: order not found, dropping", payload.OrderID, envelope.EventID)
			return nil
		}
		return err
	}
}
