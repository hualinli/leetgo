package events

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var errRedisUnavailable = errors.New("submission event Redis client is unavailable")

type Redis struct {
	client *redis.Client
}

func NewRedis(client *redis.Client) *Redis {
	return &Redis{client: client}
}

func submissionChannel(id string) string { return "leetgo:submission:terminal:" + id }

func (r *Redis) PublishTerminal(ctx context.Context, id string) error {
	if r == nil || r.client == nil {
		return errRedisUnavailable
	}
	return r.client.Publish(ctx, submissionChannel(id), id).Err()
}

func (r *Redis) SubscribeTerminal(ctx context.Context, id string) (<-chan *redis.Message, func(), error) {
	if r == nil || r.client == nil {
		return nil, nil, errRedisUnavailable
	}
	sub := r.client.Subscribe(ctx, submissionChannel(id))
	// 等待 Redis 确认订阅，调用方随后读取数据库快照。
	confirmation, err := sub.ReceiveTimeout(ctx, 2*time.Second)
	if err != nil {
		_ = sub.Close()
		return nil, nil, err
	}
	if ack, ok := confirmation.(*redis.Subscription); !ok || ack.Kind != "subscribe" {
		_ = sub.Close()
		return nil, nil, fmt.Errorf("unexpected submission subscription confirmation: %T", confirmation)
	}
	readCtx, cancel := context.WithCancel(ctx)
	notices := make(chan *redis.Message, 1)
	go func() {
		defer close(notices)
		// Channel 会在 Redis 断线时自动重订阅，无法通知上层重查终态。
		for {
			message, err := sub.ReceiveMessage(readCtx)
			if err != nil {
				return
			}
			select {
			case notices <- message:
			case <-readCtx.Done():
				return
			}
		}
	}()
	return notices, func() {
		cancel()
		_ = sub.Close()
	}, nil
}
