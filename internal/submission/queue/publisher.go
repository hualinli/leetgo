package queue

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	submitExchange = "leetgo.judge"
	submitQueue    = "judge.submit.normal"
)

type jobMessage struct {
	JobID string `json:"job_id"`
}

type Publisher struct {
	url      string
	conn     *amqp.Connection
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

// publish 由同一个 dispatcher 串行调用，channel 上只保留一条待确认的消息。
func (p *Publisher) publish(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(jobMessage{JobID: id})
	if err != nil {
		return err
	}
	if err := p.connect(); err != nil {
		return err
	}
	confirmation, err := p.channel.PublishWithDeferredConfirmWithContext(ctx, submitExchange, submitQueue, true, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json", MessageId: id, Body: body,
	})
	if err == nil {
		err = p.waitForConfirm(ctx, confirmation)
	}
	if err != nil {
		p.disconnect()
	}
	return err
}

func (p *Publisher) waitForConfirm(ctx context.Context, confirmation *amqp.DeferredConfirmation) error {
	accepted, err := confirmation.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !accepted {
		return errors.New("rabbitmq did not confirm submission job")
	}
	// 无法路由的 mandatory 消息先收到 basic.return，再收到确认。
	select {
	case _, ok := <-p.returned:
		if ok {
			return errors.New("rabbitmq returned unroutable submission job")
		}
	default:
	}
	return nil
}

func (p *Publisher) connect() error {
	if p.channel != nil && !p.channel.IsClosed() {
		return nil
	}
	p.disconnect()
	conn, err := amqp.DialConfig(p.url, amqp.Config{Heartbeat: 10 * time.Second, Dial: amqp.DefaultDial(3 * time.Second)})
	if err != nil {
		return err
	}
	p.conn = conn
	ch, err := conn.Channel()
	if err == nil {
		err = declareSubmitQueue(ch)
	}
	if err == nil {
		err = ch.Confirm(false)
	}
	if err != nil {
		p.disconnect()
		return err
	}
	p.channel, p.returned = ch, ch.NotifyReturn(make(chan amqp.Return, 1))
	return nil
}

func declareSubmitQueue(ch *amqp.Channel) error {
	if err := ch.ExchangeDeclare(submitExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(submitQueue, true, false, false, false, amqp.Table{"x-queue-type": "quorum"}); err != nil {
		return err
	}
	return ch.QueueBind(submitQueue, submitQueue, submitExchange, false, nil)
}

func (p *Publisher) disconnect() {
	if p.conn != nil {
		_ = p.conn.CloseDeadline(time.Now().Add(time.Second))
	}
	p.conn, p.channel, p.returned = nil, nil, nil
}
