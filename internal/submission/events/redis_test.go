package events

import (
	"context"
	"fmt"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestMissingRedisClientReturnsErrors(t *testing.T) {
	for name, client := range map[string]*Redis{
		"zero value":   {},
		"nil receiver": nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Run("publish", func(t *testing.T) {
				if err := client.PublishTerminal(t.Context(), "test"); err == nil {
					t.Fatal("missing error")
				}
			})
			t.Run("subscribe", func(t *testing.T) {
				if _, _, err := client.SubscribeTerminal(t.Context(), "test"); err == nil {
					t.Fatal("missing error")
				}
			})
		})
	}
}

func TestSubscriptionClosesOnRedisDisconnect(t *testing.T) {
	addr := os.Getenv("LEETGO_TEST_REDIS")
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS not set")
	}
	connections := make(chan net.Conn, 1)
	client := redis.NewClient(&redis.Options{
		Addr: addr,
		Dialer: func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := (&net.Dialer{}).DialContext(ctx, network, address)
			if err == nil {
				select {
				case connections <- conn:
				default:
				}
			}
			return conn, err
		},
	})
	t.Cleanup(func() { _ = client.Close() })
	hub := NewRedis(client)
	t.Cleanup(func() { _ = hub.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	notices, unsubscribe, err := hub.SubscribeTerminal(ctx, "disconnect-test")
	if err != nil {
		t.Fatal(err)
	}
	defer unsubscribe()
	if err := (<-connections).Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case _, open := <-notices:
		if open {
			t.Fatal("unexpected notification")
		}
	case <-time.After(time.Second):
		t.Fatal("Redis socket disconnected but notification channel remained open")
	}
}

func TestMultipleSubscribersShareSingleRedisConnection(t *testing.T) {
	addr := os.Getenv("LEETGO_TEST_REDIS")
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS not set")
	}
	var dialCount atomic.Int64
	var connMu sync.Mutex
	var conns []net.Conn
	subClient := redis.NewClient(&redis.Options{
		Addr: addr,
		Dialer: func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := (&net.Dialer{}).DialContext(ctx, network, address)
			if err == nil {
				dialCount.Add(1)
				connMu.Lock()
				conns = append(conns, conn)
				connMu.Unlock()
			}
			return conn, err
		},
	})
	pubClient := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() {
		_ = subClient.Close()
		_ = pubClient.Close()
	})
	hub := NewRedis(subClient)
	t.Cleanup(func() { _ = hub.Close() })

	const count = 20
	type subEntry struct {
		id      string
		notices <-chan *redis.Message
		unsub   func()
	}
	entries := make([]subEntry, count)
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for i := range count {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("fanout-test-%d-%d", time.Now().UnixNano(), i)
			ch, unsub, err := hub.SubscribeTerminal(ctx, id)
			if err != nil {
				t.Errorf("subscribe %d: %v", i, err)
				return
			}
			entries[i] = subEntry{id: id, notices: ch, unsub: unsub}
		}(i)
	}
	wg.Wait()
	for _, e := range entries {
		if e.unsub != nil {
			defer e.unsub()
		}
	}
	if got := dialCount.Load(); got != 1 {
		t.Fatalf("expected exactly 1 Redis connection for %d subscribers, got %d", count, got)
	}

	// 只向第 7 个 ID 发布，验证精准路由且无串消息。
	const target = 7
	if err := NewRedis(pubClient).PublishTerminal(ctx, entries[target].id); err != nil {
		t.Fatal(err)
	}
	select {
	case msg := <-entries[target].notices:
		if msg == nil || msg.Payload != entries[target].id {
			t.Fatalf("unexpected payload: %+v", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("target subscriber did not receive terminal notification")
	}
	for i, e := range entries {
		if i == target {
			continue
		}
		select {
		case msg := <-e.notices:
			t.Fatalf("subscriber %d received unexpected cross-talk message: %+v", i, msg)
		default:
		}
	}

	// 断开唯一订阅连接后，其余 19 个活跃通道必须全部关闭。
	connMu.Lock()
	c := conns[0]
	connMu.Unlock()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	for i, e := range entries {
		if i == target {
			continue
		}
		select {
		case _, open := <-e.notices:
			if open {
				t.Fatalf("subscriber %d received unexpected message on disconnect", i)
			}
		case <-time.After(time.Second):
			t.Fatalf("subscriber %d remained open after shared Redis disconnect", i)
		}
	}
}
