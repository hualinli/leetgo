package agent

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
)

func TestRedisQuotaNilClientFailsClosed(t *testing.T) {
	q := NewRedisQuota(nil, 20)
	if _, err := q.Consume(t.Context(), uuid.New().String()); !errors.Is(err, ErrAgentUnavailable) {
		t.Fatalf("nil client: got err = %v, want ErrAgentUnavailable", err)
	}
}

func TestRedisQuotaIntegration(t *testing.T) {
	addr := strings.TrimSpace(os.Getenv("LEETGO_TEST_REDIS"))
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS not set")
	}
	client := authdata.NewRedis(addr)
	t.Cleanup(func() { _ = client.Close() })

	userID := uuid.New().String()
	day := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	q := NewRedisQuota(client, 2)
	q.now = func() time.Time { return day }
	key := "agent:quota:wa_diag:" + userID + ":2026-12-27"
	t.Cleanup(func() { _ = client.Del(t.Context(), key).Err() })

	rem, err := q.Consume(t.Context(), userID)
	if err != nil || rem != 1 {
		t.Fatalf("1st consume: rem=%d err=%v, want 1/nil", rem, err)
	}
	rem, err = q.Consume(t.Context(), userID)
	if err != nil || rem != 0 {
		t.Fatalf("2nd consume: rem=%d err=%v, want 0/nil", rem, err)
	}
	if _, err := q.Consume(t.Context(), userID); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("3rd consume: got err = %v, want ErrQuotaExceeded", err)
	}
}
