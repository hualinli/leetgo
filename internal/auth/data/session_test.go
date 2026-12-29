package data

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/auth/biz"
)

func TestJWTValidation(t *testing.T) {
	jwt, err := NewJWT("01234567890123456789012345678901")
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := jwt.Sign("user-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := jwt.Verify(token); err != nil || id != "user-1" {
		t.Fatalf("valid token: %q, %v", id, err)
	}
	other, _ := NewJWT("another-secret-with-32-characters")
	if _, err = other.Verify(token); err == nil {
		t.Fatal("accepted invalid signature")
	}
	expired, _, err := jwt.Sign("user-1", -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = jwt.Verify(expired); err == nil {
		t.Fatal("accepted expired token")
	}
}
func TestSessionRotationAndReplay(t *testing.T) {
	addr := os.Getenv("LEETGO_TEST_REDIS")
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS is not set")
	}
	client := NewRedis(addr)
	defer client.Close()
	store := NewStore(client)
	ctx := context.Background()
	id := uuid.NewString()
	sid := uuid.NewString()
	if err := store.Create(ctx, sid, id, "original", 2, time.Minute); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.RevokeAll(ctx, id) })
	if got, version, err := store.Lookup(ctx, sid); err != nil || got != id || version != 2 {
		t.Fatalf("lookup: %q %v", got, err)
	}
	if got, version, err := store.Rotate(ctx, sid, "original", "next", time.Minute); err != nil || got != id || version != 2 {
		t.Fatalf("rotate: %q %v", got, err)
	}
	// Repeating the same rotation is a retry, not a replay.
	if got, _, err := store.Rotate(ctx, sid, "original", "next", time.Minute); err != nil || got != id {
		t.Fatalf("idempotent rotate: %q %v", got, err)
	}
	// A secret the session never issued does not become a retry just because the
	// requested next secret happens to be the current one: that would mint access
	// tokens without rotating.
	if _, _, err := store.Rotate(ctx, sid, "never-issued", "next", time.Minute); !errors.Is(err, biz.ErrInvalidSession) {
		t.Fatalf("forged rotation: %v", err)
	}
	if _, _, err := store.Lookup(ctx, sid); err != nil {
		t.Fatalf("forged rotation ended the session: %v", err)
	}
	if _, _, err := store.Rotate(ctx, sid, "original", "attack", time.Minute); !errors.Is(err, biz.ErrInvalidSession) {
		t.Fatalf("replay: %v", err)
	}
	if _, _, err := store.Rotate(ctx, sid, "next", "later", time.Minute); !errors.Is(err, biz.ErrInvalidSession) {
		t.Fatalf("replay did not revoke session: %v", err)
	}
	if _, err := store.PutCode(ctx, id, "123456", time.Minute); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := store.ConsumeCode(ctx, id, "123456")
			if err != nil {
				t.Error(err)
			}
			results <- ok != nil
		}()
	}
	wg.Wait()
	close(results)
	n := 0
	for ok := range results {
		if ok {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("code succeeded %d times, want once", n)
	}
}

func TestLoginReservationsAreAtomicPerPeerAndAccount(t *testing.T) {
	addr := os.Getenv("LEETGO_TEST_REDIS")
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS is not set")
	}
	client := NewRedis(addr)
	t.Cleanup(func() { client.Close() })
	store := NewStore(client)
	ctx := context.Background()
	source := uuid.NewString()
	other := uuid.NewString()
	account := "user@example.com"
	t.Cleanup(func() {
		_ = store.RefundLogin(ctx, source, account)
		_ = store.RefundLogin(ctx, other, account)
	})

	// Twelve concurrent requests may only spend the account budget once each.
	const attempts = 12
	var allowed int32
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := store.ReserveLogin(ctx, source, account, 20, 5, time.Minute)
			if err != nil {
				t.Error(err)
				return
			}
			if ok {
				atomic.AddInt32(&allowed, 1)
			}
		}()
	}
	wg.Wait()
	if allowed != 5 {
		t.Fatalf("concurrent reservations allowed %d, want 5", allowed)
	}
	// Sibling accounts and other peers have their own budgets.
	if ok, err := store.ReserveLogin(ctx, source, "another@example.com", 20, 5, time.Minute); err != nil || !ok {
		t.Fatalf("sibling account: %v %v", ok, err)
	}
	if ok, err := store.ReserveLogin(ctx, other, account, 20, 5, time.Minute); err != nil || !ok {
		t.Fatalf("other peer: %v %v", ok, err)
	}
	// A successful login refunds its own attempt and the account budget, but the
	// peer budget keeps the 12 spent attempts.
	if err := store.RefundLogin(ctx, source, account); err != nil {
		t.Fatal(err)
	}
	if ok, err := store.ReserveLogin(ctx, source, account, 20, 5, time.Minute); err != nil || !ok {
		t.Fatalf("after refund: %v %v", ok, err)
	}
	for i := 0; i < 10; i++ {
		if _, err := store.ReserveLogin(ctx, source, uuid.NewString()+"@example.com", 20, 5, time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	if ok, err := store.ReserveLogin(ctx, source, "third@example.com", 20, 5, time.Minute); err != nil || ok {
		t.Fatalf("peer budget: %v %v", ok, err)
	}
	if ok, err := store.ReserveLogin(ctx, other, "third@example.com", 20, 5, time.Minute); err != nil || !ok {
		t.Fatalf("other peer budget: %v %v", ok, err)
	}
}

func TestVerificationRollbackRedis(t *testing.T) {
	addr := os.Getenv("LEETGO_TEST_REDIS")
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS not set")
	}
	c := NewRedis(addr)
	defer c.Close()
	s := NewStore(c)
	ctx := t.Context()
	key := uuid.NewString()
	defer c.Del(context.Background(), "auth:code:"+key)
	if _, err := s.PutCode(ctx, key, "111111", time.Minute); err != nil {
		t.Fatal(err)
	}
	deadline := c.PExpireTime(ctx, "auth:code:"+key).Val()
	undo, err := s.PutCode(ctx, key, "222222", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err = undo(ctx); err != nil {
		t.Fatal(err)
	}
	if got := c.PExpireTime(ctx, "auth:code:"+key).Val(); got != deadline || got <= 0 {
		t.Fatalf("deadline changed %v -> %v", deadline, got)
	}
	restore, err := s.ConsumeCode(ctx, key, "111111")
	if err != nil || restore == nil {
		t.Fatalf("previous code not restored: %v", err)
	}
	if _, err = s.PutCode(ctx, key, "111111", time.Minute); err != nil {
		t.Fatal(err)
	}
	if next, err := s.ConsumeCode(ctx, key, "111111"); err != nil || next == nil {
		t.Fatalf("new code unavailable: %v", err)
	}
	if err = restore(ctx); err != nil {
		t.Fatal(err)
	}
	if stale, err := s.ConsumeCode(ctx, key, "111111"); err != nil || stale != nil {
		t.Fatalf("stale rollback revived consumed code: %v", err)
	}
}
