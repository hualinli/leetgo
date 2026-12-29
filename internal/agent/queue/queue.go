package queue

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	AuthoringExchange       = "leetgo.agent"
	AuthoringQueue          = "agent.authoring"
	DeadLetterExchange      = "leetgo.dlx"
	DeadLetterQueue         = "agent.authoring.dead"
	DeadLetterRoutingKey    = "dead.agent.authoring"
	AuthoringDeliveryLimit  = 3
)

type JobMessage struct {
	JobID string `json:"job_id"`
}

// Publisher 将出题任务可靠投递至 RabbitMQ agent.authoring 队列。
type Publisher struct {
	mu       sync.Mutex
	url      string
	conn     *amqp.Connection
	socket   net.Conn
	channel  *amqp.Channel
	returned <-chan amqp.Return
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

func (p *Publisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.disconnectLocked()
}

func (p *Publisher) Publish(ctx context.Context, jobID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(JobMessage{JobID: jobID})
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if err := p.connectLocked(ctx); err != nil {
		return err
	}
	socket := p.socket
	stop := context.AfterFunc(ctx, func() { _ = socket.Close() })
	confirm, err := p.channel.PublishWithDeferredConfirmWithContext(ctx, AuthoringExchange, AuthoringQueue, true, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		MessageId:    jobID,
		Body:         body,
	})
	if err == nil {
		err = p.waitConfirmLocked(ctx, confirm)
	}
	if !stop() && err == nil {
		err = ctx.Err()
	}
	if err != nil {
		p.disconnectLocked()
	}
	return err
}

func (p *Publisher) waitConfirmLocked(ctx context.Context, confirm *amqp.DeferredConfirmation) error {
	accepted, err := confirm.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !accepted {
		return errors.New("rabbitmq did not confirm authoring job")
	}
	select {
	case _, ok := <-p.returned:
		if ok {
			return errors.New("rabbitmq returned unroutable authoring job")
		}
	default:
	}
	return nil
}

func (p *Publisher) connectLocked(ctx context.Context) error {
	if p.channel != nil && !p.channel.IsClosed() {
		return nil
	}
	p.disconnectLocked()
	var socket net.Conn
	var stop func() bool
	conn, err := amqp.DialConfig(p.url, amqp.Config{
		Heartbeat: 10 * time.Second,
		Dial: func(network, addr string) (net.Conn, error) {
			var dialer net.Dialer
			opened, err := dialer.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			socket = opened
			stop = context.AfterFunc(ctx, func() { _ = opened.Close() })
			return opened, nil
		},
	})
	if stop != nil {
		defer stop()
	}
	if err != nil {
		if socket != nil {
			_ = socket.Close()
		}
		return err
	}
	p.conn, p.socket = conn, socket
	ch, err := conn.Channel()
	if err == nil {
		err = DeclareAuthoringQueue(ch)
	}
	if err == nil {
		err = ch.Confirm(false)
	}
	if err != nil {
		p.disconnectLocked()
		return err
	}
	p.channel, p.returned = ch, ch.NotifyReturn(make(chan amqp.Return, 1))
	return nil
}

func (p *Publisher) disconnectLocked() {
	if p.conn != nil {
		_ = p.conn.CloseDeadline(time.Now().Add(time.Second))
	}
	p.conn, p.socket, p.channel, p.returned = nil, nil, nil, nil
}

// DeclareAuthoringQueue 声明 AI 出题主队列与死信队列拓扑。
func DeclareAuthoringQueue(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(DeadLetterExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(DeadLetterQueue, true, false, false, false, amqp.Table{
		"x-queue-type":     "quorum",
		"x-delivery-limit": int64(-1),
	}); err != nil {
		return err
	}
	if err := ch.QueueBind(DeadLetterQueue, DeadLetterRoutingKey, DeadLetterExchange, false, nil); err != nil {
		return err
	}

	if err := ch.ExchangeDeclare(AuthoringExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(AuthoringQueue, true, false, false, false, amqp.Table{
		"x-queue-type":              "quorum",
		"x-delivery-limit":          int64(AuthoringDeliveryLimit),
		"x-dead-letter-exchange":    DeadLetterExchange,
		"x-dead-letter-routing-key": DeadLetterRoutingKey,
		"x-dead-letter-strategy":    "at-least-once",
		"x-overflow":                "reject-publish",
	}); err != nil {
		return err
	}
	return ch.QueueBind(AuthoringQueue, AuthoringQueue, AuthoringExchange, false, nil)
}

// Outcome 描述单条出题消息的处理结果。
type Outcome int

const (
	OutcomeAck Outcome = iota
	OutcomeRetry
	OutcomeReject
)

// Handler 处理主队列与死信队列的出题消息。
type Handler interface {
	ProcessMessage(ctx context.Context, body []byte) Outcome
	ProcessDeadLetter(ctx context.Context, body []byte) Outcome
}

// ConsumerOptions 配置出题消费者并发度与就绪回调。
type ConsumerOptions struct {
	Concurrency int
	OnReady     func(bool)
}

// Consume 持久消费 agent.authoring 与 agent.authoring.dead，支持断线重连与优雅停机。
func Consume(ctx context.Context, rabbitURL string, handler Handler, opts ConsumerOptions) error {
	if opts.Concurrency <= 0 {
		opts.Concurrency = 1
	}
	setReady := func(ok bool) {
		if opts.OnReady != nil {
			opts.OnReady(ok)
		}
	}
	backoff := time.Second
	for ctx.Err() == nil {
		err := consumeSession(ctx, rabbitURL, handler, opts.Concurrency, setReady)
		setReady(false)
		if ctx.Err() != nil {
			return nil
		}
		slog.Warn("authoring consumer session ended, reconnecting", "err", err, "backoff", backoff)
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
		backoff = min(backoff*2, 15*time.Second)
	}
	return nil
}

func consumeSession(ctx context.Context, rabbitURL string, handler Handler, concurrency int, setReady func(bool)) error {
	conn, err := amqp.DialConfig(rabbitURL, amqp.Config{Heartbeat: 15 * time.Second})
	if err != nil {
		return err
	}
	defer func() { _ = conn.CloseDeadline(time.Now().Add(2 * time.Second)) }()

	mainCh, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() { _ = mainCh.Close() }()
	if err := DeclareAuthoringQueue(mainCh); err != nil {
		return err
	}
	if err := mainCh.Qos(concurrency, 0, false); err != nil {
		return err
	}
	mainDeliveries, err := mainCh.Consume(AuthoringQueue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	dlqCh, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() { _ = dlqCh.Close() }()
	if err := dlqCh.Qos(1, 0, false); err != nil {
		return err
	}
	dlqDeliveries, err := dlqCh.Consume(DeadLetterQueue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	setReady(true)

	var wg sync.WaitGroup
	sessionCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	for range concurrency {
		wg.Go(func() {
			for {
				select {
				case <-sessionCtx.Done():
					return
				case msg, ok := <-mainDeliveries:
					if !ok {
						cancel()
						return
					}
					switch handler.ProcessMessage(sessionCtx, msg.Body) {
					case OutcomeAck:
						_ = msg.Ack(false)
					case OutcomeRetry:
						_ = msg.Reject(true)
					default:
						_ = msg.Reject(false)
					}
				}
			}
		})
	}

	wg.Go(func() {
		for {
			select {
			case <-sessionCtx.Done():
				return
			case msg, ok := <-dlqDeliveries:
				if !ok {
					cancel()
					return
				}
				switch handler.ProcessDeadLetter(sessionCtx, msg.Body) {
				case OutcomeAck:
					_ = msg.Ack(false)
				case OutcomeRetry:
					_ = msg.Reject(true)
				default:
					_ = msg.Reject(false)
				}
			}
		}
	})

	connClosed := conn.NotifyClose(make(chan *amqp.Error, 1))
	select {
	case <-ctx.Done():
		cancel()
		wg.Wait()
		return nil
	case err := <-connClosed:
		cancel()
		wg.Wait()
		if err != nil {
			return err
		}
		return errors.New("rabbitmq connection closed")
	}
}
