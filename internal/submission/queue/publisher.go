package queue

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	SubmitExchange       = "leetgo.judge"
	SubmitQueue          = "judge.submit.normal"
	DeadLetterExchange   = "leetgo.dlx"
	DeadLetterQueue      = "judge.dead"
	DeadLetterRoutingKey = "dead.judge"
	SubmitDeliveryLimit  = 3
)

type JobMessage struct {
	JobID string `json:"job_id"`
}

type Publisher struct {
	sessions [2]publishSession
}

// 独立连接隔离 basic.return 和超时关闭 socket 的影响。
type publishSession struct {
	url      string             // RabbitMQ 连接 URL
	conn     *amqp.Connection   // RabbitMQ 连接
	socket   net.Conn           // RabbitMQ 连接的 socket
	channel  *amqp.Channel      // RabbitMQ 通道
	returned <-chan amqp.Return // RabbitMQ 返回的消息
}

func NewPublisher(url string) (*Publisher, error) {
	if url == "" {
		return nil, errors.New("rabbitmq URL required")
	}
	if _, err := amqp.ParseURI(url); err != nil {
		return nil, errors.New("invalid rabbitmq URL")
	}
	p := &Publisher{}
	for i := range p.sessions {
		p.sessions[i].url = url
	}
	return p, nil
}

func (p *Publisher) Close() {
	for i := range p.sessions {
		p.sessions[i].disconnect()
	}
}

// QueueSnapshot 描述 RabbitMQ 判题主队列与死信队列的被动快照。
type QueueSnapshot struct {
	SubmitMessages  int
	SubmitConsumers int
	DeadMessages    int
}

// InspectQueues 使用独立短连接被动查询判题队列深度与消费者数量，不干扰发布会话。
func (p *Publisher) InspectQueues(ctx context.Context) (QueueSnapshot, error) {
	url := p.sessions[0].url
	if url == "" {
		return QueueSnapshot{}, errors.New("rabbitmq URL required")
	}
	var socket net.Conn
	var stop func() bool
	conn, err := amqp.DialConfig(url, amqp.Config{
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
		return QueueSnapshot{}, err
	}
	defer func() { _ = conn.CloseDeadline(time.Now().Add(time.Second)) }()

	ch, err := conn.Channel()
	if err != nil {
		return QueueSnapshot{}, err
	}
	defer func() { _ = ch.Close() }()

	submitQ, err := ch.QueueDeclarePassive(SubmitQueue, true, false, false, false, nil)
	if err != nil {
		return QueueSnapshot{}, err
	}
	deadQ, err := ch.QueueDeclarePassive(DeadLetterQueue, true, false, false, false, nil)
	if err != nil {
		return QueueSnapshot{}, err
	}
	return QueueSnapshot{
		SubmitMessages:  submitQ.Messages,
		SubmitConsumers: submitQ.Consumers,
		DeadMessages:    deadQ.Messages,
	}, nil
}

// 将提交任务发布到队列中。
func (p *publishSession) publish(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(JobMessage{JobID: id})
	if err != nil {
		return err
	}
	if err := p.connect(ctx); err != nil {
		return err
	}
	socket := p.socket
	stop := context.AfterFunc(ctx, func() { _ = socket.Close() })
	confirmation, err := p.channel.PublishWithDeferredConfirmWithContext(ctx, SubmitExchange, SubmitQueue, true, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, ContentType: "application/json", MessageId: id, Body: body,
	})
	if err == nil {
		err = p.waitForConfirm(ctx, confirmation)
	}
	if !stop() && err == nil {
		err = ctx.Err()
	}
	if err != nil {
		p.disconnect()
	}
	return err
}

func (p *publishSession) waitForConfirm(ctx context.Context, confirmation *amqp.DeferredConfirmation) error {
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

func (p *publishSession) connect(ctx context.Context) error {
	if p.channel != nil && !p.channel.IsClosed() {
		return nil
	}
	p.disconnect()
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
			// 底层 AMQP 握手和拓扑声明不接收 context，超时后关闭 socket。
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
		err = DeclareSubmitQueue(ch)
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

// 声明判题死信与主任务直连交换机、quorum 队列及绑定关系。
func DeclareSubmitQueue(ch *amqp.Channel) error {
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

	if err := ch.ExchangeDeclare(SubmitExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(SubmitQueue, true, false, false, false, amqp.Table{
		"x-queue-type":              "quorum",
		"x-delivery-limit":          int64(SubmitDeliveryLimit),
		"x-dead-letter-exchange":    DeadLetterExchange,
		"x-dead-letter-routing-key": DeadLetterRoutingKey,
		"x-dead-letter-strategy":    "at-least-once",
		"x-overflow":                "reject-publish",
	}); err != nil {
		return err
	}
	return ch.QueueBind(SubmitQueue, SubmitQueue, SubmitExchange, false, nil)
}

func (p *publishSession) disconnect() {
	if p.conn != nil {
		_ = p.conn.CloseDeadline(time.Now().Add(time.Second))
	}
	p.conn, p.socket, p.channel, p.returned = nil, nil, nil, nil
}
