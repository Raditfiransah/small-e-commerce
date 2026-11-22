package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Raditfiransah/orderflow/contracts/events"
)

type Publisher struct {
	mu        sync.Mutex
	conn      *amqp.Connection
	channel   *amqp.Channel
	confirms  chan amqp.Confirmation
	rabbitURL string
}

func NewPublisher(rabbitURL string) (*Publisher, error) {
	p := &Publisher{rabbitURL: rabbitURL}
	if err := p.connect(); err != nil {
		return nil, err
	}

	return p, nil
}

func (p *Publisher) connect() error {
	conn, err := amqp.Dial(p.rabbitURL)
	if err != nil {
		return fmt.Errorf("dial rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("open channel: %w", err)
	}

	if err := ch.ExchangeDeclare(events.Exchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return fmt.Errorf("declare exchange: %w", err)
	}

	// Confirm mode makes Publish report the broker's ack, so a dropped message is a returned error
	// instead of a silent success.
	if err := ch.Confirm(false); err != nil {
		conn.Close()
		return fmt.Errorf("enable publisher confirms: %w", err)
	}

	p.conn = conn
	p.channel = ch
	p.confirms = ch.NotifyPublish(make(chan amqp.Confirmation, 1))

	return nil
}

func (p *Publisher) Publish(ctx context.Context, envelope events.Envelope) error {
	body, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	err = p.publishConfirmed(ctx, envelope, body)
	if err == nil {
		return nil
	}

	// A dropped connection is the common cause; reconnect once before giving up.
	p.conn.Close()
	if connErr := p.connect(); connErr != nil {
		return err
	}

	return p.publishConfirmed(ctx, envelope, body)
}

func (p *Publisher) publishConfirmed(ctx context.Context, envelope events.Envelope, body []byte) error {
	drainConfirms(p.confirms)

	if err := p.channel.PublishWithContext(ctx, events.Exchange, envelope.EventType, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    envelope.EventID,
		Body:         body,
	}); err != nil {
		return err
	}

	select {
	case confirmation, ok := <-p.confirms:
		if !ok {
			return fmt.Errorf("confirms channel closed")
		}
		if !confirmation.Ack {
			return fmt.Errorf("broker rejected message %s", envelope.EventID)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// drainConfirms drops a confirmation left behind by a publish that timed out, so the next publish
// does not mistake it for its own ack.
func drainConfirms(confirms chan amqp.Confirmation) {
	for {
		select {
		case <-confirms:
		default:
			return
		}
	}
}

func (p *Publisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.channel != nil {
		p.channel.Close()
	}
	if p.conn != nil {
		p.conn.Close()
	}
}
