package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Raditfiransah/orderflow/contracts/events"
)

type Handler func(ctx context.Context, envelope events.Envelope) error

const (
	// DeadLetterExchange fans out messages a consumer gave up on, one queue per consumer.
	DeadLetterExchange = "orderflow.dlx"

	maxAttempts = 5
)

type Consumer struct {
	rabbitURL string
	queue     string
	bindings  []string
	handle    Handler
	// attempts counts failures per event_id. In memory only: a restart forgets the count and the
	// message gets a fresh set of retries.
	attempts map[string]int
}

func NewConsumer(rabbitURL, queue string, bindings []string, handle Handler) *Consumer {
	return &Consumer{
		rabbitURL: rabbitURL,
		queue:     queue,
		bindings:  bindings,
		handle:    handle,
		attempts:  map[string]int{},
	}
}

// Run keeps consuming until ctx is cancelled, reconnecting with backoff when the broker drops.
func (c *Consumer) Run(ctx context.Context) {
	for ctx.Err() == nil {
		if err := c.consume(ctx); err != nil {
			log.Printf("consumer %s: %v", c.queue, err)
		}
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func (c *Consumer) consume(ctx context.Context) error {
	conn, err := amqp.Dial(c.rabbitURL)
	if err != nil {
		return fmt.Errorf("dial rabbitmq: %w", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open channel: %w", err)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(events.Exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange: %w", err)
	}

	queue, err := ch.QueueDeclare(c.queue, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare queue: %w", err)
	}

	for _, key := range c.bindings {
		if err := ch.QueueBind(queue.Name, key, events.Exchange, false, nil); err != nil {
			return fmt.Errorf("bind %s: %w", key, err)
		}
	}

	if err := declareDeadLetter(ch, c.queue); err != nil {
		return err
	}

	deliveries, err := ch.Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}
			c.dispatch(ctx, ch, delivery)
		}
	}
}

func declareDeadLetter(ch *amqp.Channel, queue string) error {
	if err := ch.ExchangeDeclare(DeadLetterExchange, "fanout", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare dead-letter exchange: %w", err)
	}

	dlq, err := ch.QueueDeclare(queue+".dlq", true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare dead-letter queue: %w", err)
	}

	if err := ch.QueueBind(dlq.Name, "", DeadLetterExchange, false, nil); err != nil {
		return fmt.Errorf("bind dead-letter queue: %w", err)
	}

	return nil
}

func (c *Consumer) dispatch(ctx context.Context, ch *amqp.Channel, delivery amqp.Delivery) {
	var envelope events.Envelope
	if err := json.Unmarshal(delivery.Body, &envelope); err != nil {
		log.Printf("consumer %s: undecodable message: %v", c.queue, err)
		c.deadLetter(ch, delivery, "", "undecodable")
		return
	}

	log.Printf("consumer %s: event_id=%s event_type=%s", c.queue, envelope.EventID, envelope.EventType)

	if err := c.handle(ctx, envelope); err != nil {
		c.retryOrDeadLetter(ctx, ch, delivery, envelope.EventID, err)
		return
	}

	delete(c.attempts, envelope.EventID)
	delivery.Ack(false)
}

func (c *Consumer) retryOrDeadLetter(ctx context.Context, ch *amqp.Channel, delivery amqp.Delivery, eventID string, cause error) {
	c.attempts[eventID]++
	attempt := c.attempts[eventID]

	delay, retry := retryDelay(attempt)
	if !retry {
		log.Printf("consumer %s: event_id=%s failed %d times, dead-lettering: %v", c.queue, eventID, attempt, cause)
		c.deadLetter(ch, delivery, eventID, cause.Error())
		return
	}

	log.Printf("consumer %s: event_id=%s attempt %d failed in %s, retrying: %v", c.queue, eventID, attempt, delay, cause)

	// Sleeping here is the backoff: this consumer handles one delivery at a time, so nothing else
	// is picked up while the failing message waits.
	select {
	case <-ctx.Done():
	case <-time.After(delay):
	}
	delivery.Nack(false, true)
}

// deadLetter republishes the message to the shared dead-letter queue and acks it, so a message this
// consumer can never handle stops looping. If the republish fails the message is requeued instead of
// lost.
func (c *Consumer) deadLetter(ch *amqp.Channel, delivery amqp.Delivery, eventID, reason string) {
	delete(c.attempts, eventID)

	err := ch.PublishWithContext(context.Background(), DeadLetterExchange, "", false, false, amqp.Publishing{
		ContentType:  delivery.ContentType,
		DeliveryMode: amqp.Persistent,
		MessageId:    delivery.MessageId,
		Body:         delivery.Body,
		Headers: amqp.Table{
			"x-origin-queue":       c.queue,
			"x-dead-letter-reason": reason,
		},
	})
	if err != nil {
		log.Printf("consumer %s: event_id=%s dead-letter publish failed, requeueing: %v", c.queue, eventID, err)
		delivery.Nack(false, true)
		return
	}

	log.Printf("consumer %s: event_id=%s dead-lettered to %s.dlq", c.queue, eventID, c.queue)
	delivery.Ack(false)
}

// retryDelay is the wait before redelivery attempt n (1-based); retry is false once the message has
// failed too often and belongs in the dead-letter queue.
func retryDelay(attempt int) (time.Duration, bool) {
	if attempt >= maxAttempts {
		return 0, false
	}

	delay := time.Duration(1<<(attempt-1)) * time.Second
	if delay > 8*time.Second {
		delay = 8 * time.Second
	}

	return delay, true
}
