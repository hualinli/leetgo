package events

import (
	"context"
	"net"
	"os"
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
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	notices, unsubscribe, err := NewRedis(client).SubscribeTerminal(ctx, "disconnect-test")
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
