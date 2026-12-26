package events

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const terminalChannel = "leetgo:submission:terminal"

var (
	errRedisUnavailable = errors.New("submission event Redis client is unavailable")
	errHubClosed        = errors.New("submission event hub closed")
)

type terminalHub struct {
	sub    *redis.PubSub
	ready  chan struct{}
	err    error
	closed bool
	subs   map[string]map[chan *redis.Message]struct{}
}

type Redis struct {
	client *redis.Client
	mu     sync.Mutex
	hub    *terminalHub
}

func NewRedis(client *redis.Client) *Redis {
	return &Redis{client: client}
}

func (r *Redis) PublishTerminal(ctx context.Context, id string) error {
	if r == nil || r.client == nil {
		return errRedisUnavailable
	}
	return r.client.Publish(ctx, terminalChannel, id).Err()
}

// SubscribeTerminal 在当前进程内复用一条 Redis Pub/Sub 订阅连接，按提交 ID 在内存中扇出终态通知。
func (r *Redis) SubscribeTerminal(ctx context.Context, id string) (<-chan *redis.Message, func(), error) {
	if r == nil || r.client == nil {
		return nil, nil, errRedisUnavailable
	}

	hub, err := r.ensureHub(ctx)
	if err != nil {
		return nil, nil, err
	}

	notices := make(chan *redis.Message, 1)
	r.mu.Lock()
	if hub.closed {
		r.mu.Unlock()
		return nil, nil, errHubClosed
	}
	set := hub.subs[id]
	if set == nil {
		set = make(map[chan *redis.Message]struct{})
		hub.subs[id] = set
	}
	set[notices] = struct{}{}
	r.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			r.mu.Lock()
			if set, ok := hub.subs[id]; ok {
				delete(set, notices)
				if len(set) == 0 {
					delete(hub.subs, id)
				}
			}
			r.mu.Unlock()
		})
	}
	return notices, unsubscribe, nil
}

// Close 关闭共享订阅连接并通知所有在途订阅者结束（触发上层重查数据库终态）。
func (r *Redis) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	hub := r.hub
	r.hub = nil
	if hub != nil && !hub.closed {
		hub.closed = true
		r.closeAllLocked(hub)
	}
	r.mu.Unlock()
	if hub != nil && hub.sub != nil {
		return hub.sub.Close()
	}
	return nil
}

func (r *Redis) ensureHub(ctx context.Context) (*terminalHub, error) {
	for {
		r.mu.Lock()
		hub := r.hub
		if hub != nil && !hub.closed {
			r.mu.Unlock()
			select {
			case <-hub.ready:
				if hub.err != nil {
					return nil, hub.err
				}
				r.mu.Lock()
				closed := hub.closed
				r.mu.Unlock()
				if closed {
					continue
				}
				return hub, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		// 由当前调用负责建立进程级唯一订阅连接，其余并发调用等待 ready 信号。
		hub = &terminalHub{
			ready: make(chan struct{}),
			subs:  make(map[string]map[chan *redis.Message]struct{}),
		}
		r.hub = hub
		client := r.client
		r.mu.Unlock()

		initCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		sub := client.Subscribe(initCtx, terminalChannel)
		confirmation, err := sub.ReceiveTimeout(initCtx, 2*time.Second)
		cancel()
		if err == nil {
			if ack, ok := confirmation.(*redis.Subscription); !ok || ack.Kind != "subscribe" {
				err = fmt.Errorf("unexpected submission subscription confirmation: %T", confirmation)
			}
		}

		r.mu.Lock()
		if err != nil {
			hub.err = err
			hub.closed = true
			if r.hub == hub {
				r.hub = nil
			}
			close(hub.ready)
			r.mu.Unlock()
			_ = sub.Close()
			return nil, err
		}
		if hub.closed {
			err := errHubClosed
			hub.err = err
			close(hub.ready)
			r.mu.Unlock()
			_ = sub.Close()
			return nil, err
		}
		hub.sub = sub
		close(hub.ready)
		r.mu.Unlock()

		go r.readLoop(hub)
		return hub, nil
	}
}

func (r *Redis) readLoop(hub *terminalHub) {
	// 不使用自动重订阅的 Channel()，以便 Redis 断连时立刻关闭全部本地订阅者，触发上层重查终态。
	for {
		message, err := hub.sub.ReceiveMessage(context.Background())
		if err != nil {
			r.mu.Lock()
			if r.hub == hub {
				r.hub = nil
			}
			if !hub.closed {
				hub.closed = true
				r.closeAllLocked(hub)
			}
			r.mu.Unlock()
			_ = hub.sub.Close()
			return
		}
		r.mu.Lock()
		if !hub.closed {
			for ch := range hub.subs[message.Payload] {
				select {
				case ch <- message:
				default:
				}
			}
		}
		r.mu.Unlock()
	}
}

func (r *Redis) closeAllLocked(hub *terminalHub) {
	for id, set := range hub.subs {
		for ch := range set {
			close(ch)
		}
		delete(hub.subs, id)
	}
}
