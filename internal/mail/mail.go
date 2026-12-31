package mail

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const Queue = "leetgo.email"

type Message struct {
	Email   string `json:"email"`
	Purpose string `json:"purpose"`
	Code    string `json:"code"`
}

type Publisher struct {
	mu     sync.Mutex
	url    string
	conn   *amqp.Connection
	ch     *amqp.Channel
	closed bool
}

func NewPublisher(url string) (*Publisher, error) {
	if url == "" {
		return nil, errors.New("rabbitmq URL required")
	}
	if _, err := amqp.ParseURI(url); err != nil {
		return nil, errors.New("invalid rabbitmq URL")
	}
	return &Publisher{url: url}, nil
}
func dial(url string) (*amqp.Connection, error) {
	return amqp.DialConfig(url, amqp.Config{Heartbeat: 10 * time.Second, Dial: amqp.DefaultDial(5 * time.Second)})
}
func declare(ch *amqp.Channel) error {
	_, err := ch.QueueDeclare(Queue, true, false, false, false, amqp.Table{"x-queue-type": "quorum"})
	return err
}
func (p *Publisher) disconnect() {
	if p.ch != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
	}
}
func (p *Publisher) connect() error {
	if p.closed {
		return errors.New("email publisher closed")
	}
	if p.conn != nil && !p.conn.IsClosed() && p.ch != nil && !p.ch.IsClosed() {
		return nil
	}
	p.disconnect()
	conn, err := dial(p.url)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}
	if err = declare(ch); err == nil {
		err = ch.Confirm(false)
	}
	if err != nil {
		ch.Close()
		conn.Close()
		return err
	}
	p.conn, p.ch = conn, ch
	return nil
}
func (p *Publisher) Close() { p.mu.Lock(); defer p.mu.Unlock(); p.closed = true; p.disconnect() }

type uncertainDelivery struct{ error }

func (e uncertainDelivery) DeliveryUncertain() bool { return true }
func (e uncertainDelivery) Unwrap() error           { return e.error }

func (p *Publisher) Enqueue(ctx context.Context, email, purpose, code string) error {
	body, err := json.Marshal(Message{email, purpose, code})
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = p.connect(); err != nil {
		return err
	}
	confirm, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, "", Queue, false, false, amqp.Publishing{DeliveryMode: amqp.Persistent, ContentType: "application/json", Body: body})
	if err != nil {
		p.disconnect()
		return uncertainDelivery{err}
	}
	ok, err := confirm.WaitContext(ctx)
	if err != nil {
		p.disconnect()
		return uncertainDelivery{err}
	}
	if !ok {
		return errors.New("email queue rejected message")
	}
	return nil
}

// Sender implementations must tolerate redelivery after a lost acknowledgement.
type Sender interface {
	Send(context.Context, Message) error
}

// SimulatedSender delivers to the worker's local output instead of an inbox.
// Only this development sender writes verification codes to the log; a real
// sender can implement Sender without changing the API or queue consumer.
type SimulatedSender struct {
	delay  time.Duration
	output io.Writer
}

func (s SimulatedSender) Send(ctx context.Context, message Message) error {
	delay := s.delay
	if delay == 0 {
		delay = 10 * time.Second
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return err
		}
		output := s.output
		if output == nil {
			output = os.Stdout
		}
		return json.NewEncoder(output).Encode(struct {
			Event string `json:"event"`
			Message
		}{Event: "simulated_email_delivered", Message: message})
	}
}

// Consume reconnects after broker or channel failures with bounded backoff.
func Consume(ctx context.Context, url string, sender Sender) error {
	return ConsumeWithStatus(ctx, url, sender, nil)
}

// ConsumeWithStatus behaves like Consume and reports consumer readiness transitions.
func ConsumeWithStatus(ctx context.Context, url string, sender Sender, onReady func(bool)) error {
	if url == "" || sender == nil {
		return errors.New("email queue URL and sender required")
	}
	if _, err := amqp.ParseURI(url); err != nil {
		return errors.New("invalid rabbitmq URL")
	}
	delay := 250 * time.Millisecond
	for {
		progress, err := consumeConnection(ctx, url, sender, onReady)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			return nil
		}
		if progress {
			delay = 250 * time.Millisecond
		}
		slog.Warn("email worker disconnected; retrying", "error", err, "retry_in", delay)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		delay = min(delay*2, 10*time.Second)
	}
}
func consumeConnection(ctx context.Context, url string, sender Sender, onReady func(bool)) (bool, error) {
	conn, err := dial(url)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return false, err
	}
	defer ch.Close()
	if err = declare(ch); err != nil {
		return false, err
	}
	if err = ch.Qos(1, 0, false); err != nil {
		return false, err
	}
	deliveries, err := ch.Consume(Queue, "", false, false, false, false, nil)
	if err != nil {
		return false, err
	}
	if onReady != nil {
		onReady(true)
		defer onReady(false)
	}
	progress := false
	for {
		select {
		case <-ctx.Done():
			return progress, ctx.Err()
		case d, ok := <-deliveries:
			if !ok {
				return progress, errors.New("email queue connection closed")
			}
			var msg Message
			if err = json.Unmarshal(d.Body, &msg); err != nil {
				if err = d.Reject(false); err != nil {
					return progress, err
				}
				progress = true
				continue
			}
			if err = sender.Send(ctx, msg); err != nil {
				_ = d.Nack(false, true)
				return progress, err
			}
			if err = d.Ack(false); err != nil {
				return progress, err
			}
			progress = true
		}
	}
}
