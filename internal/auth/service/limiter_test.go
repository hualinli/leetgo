package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	khttp "github.com/go-kratos/kratos/v3/transport/http"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	"github.com/hualinli/leetgo/internal/auth/biz"
	"golang.org/x/crypto/bcrypt"
)

// limiterStore keeps the two login counters and hands out sessions.
type limiterStore struct {
	mu       sync.Mutex
	failures map[string]int
}

func newLimiterStore() *limiterStore { return &limiterStore{failures: map[string]int{}} }
func (s *limiterStore) Create(context.Context, string, string, string, int64, time.Duration) error {
	return nil
}
func (s *limiterStore) Lookup(context.Context, string) (string, int64, error) {
	return "", 0, biz.ErrInvalidSession
}
func (s *limiterStore) Rotate(context.Context, string, string, string, time.Duration) (string, int64, error) {
	return "", 0, biz.ErrInvalidSession
}
func (s *limiterStore) RevokeSession(context.Context, string, string) error { return nil }
func (s *limiterStore) RevokeAll(context.Context, string) error             { return nil }
func (s *limiterStore) PutCode(context.Context, string, string, time.Duration) (biz.CodeRollback, error) {
	return func(context.Context) error { return nil }, nil
}
func (s *limiterStore) ConsumeCode(context.Context, string, string) (biz.CodeRollback, error) {
	return func(context.Context) error { return nil }, nil
}
func (s *limiterStore) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return true, nil
}
func (s *limiterStore) RefundAllow(context.Context, string) error { return nil }
func (s *limiterStore) ClearLoginFailures(_ context.Context, source, account string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.failures, "account:"+source+"|"+account)
	return nil
}
func (s *limiterStore) ReserveLogin(_ context.Context, source, account string, sourceMax, accountMax int, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures["source:"+source]++
	s.failures["account:"+source+"|"+account]++
	return s.failures["source:"+source] <= sourceMax && s.failures["account:"+source+"|"+account] <= accountMax, nil
}
func (s *limiterStore) RefundLogin(_ context.Context, source, account string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failures["source:"+source]--; s.failures["source:"+source] <= 0 {
		delete(s.failures, "source:"+source)
	}
	delete(s.failures, "account:"+source+"|"+account)
	return nil
}

type limiterUsers struct{ users map[string]*biz.User }

func (u *limiterUsers) Create(context.Context, biz.User) (*biz.User, error) {
	return nil, businessError
}
func (u *limiterUsers) ByEmail(_ context.Context, email string) (*biz.User, error) {
	if user, ok := u.users[email]; ok {
		return user, nil
	}
	return nil, biz.ErrNotFound
}
func (u *limiterUsers) ByID(context.Context, string) (*biz.User, error) {
	return nil, biz.ErrNotFound
}
func (u *limiterUsers) Update(context.Context, string, biz.UserUpdate) (*biz.User, error) {
	return nil, businessError
}
func (u *limiterUsers) SetPassword(context.Context, string, string) error { return nil }

var businessError = fmt.Errorf("unused")

func limiterPassword(t *testing.T, plain string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(hash)
}

// newLimiterServer exposes the real login handler so peer resolution and the
// rate limit are exercised end to end.
func newLimiterServer(t *testing.T, store *limiterStore) (*http.Client, string) {
	t.Helper()
	uc := biz.New(&limiterUsers{users: map[string]*biz.User{
		"victim@example.com": {ID: "victim", Email: "victim@example.com", PasswordHash: limiterPassword(t, "victim-pass"), CredentialVersion: 1},
		"other@example.com":  {ID: "other", Email: "other@example.com", PasswordHash: limiterPassword(t, "other-pass"), CredentialVersion: 1},
	}}, store, nil, limiterTokens{})
	svc := NewAuthService(uc, ProxyPolicy{Trusted: cidrs(t, "127.0.0.1/32", "::1/128"), Hops: 1})

	srv := khttp.NewServer()
	v1.RegisterAuthServiceHTTPServer(srv, svc)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(func() { _ = srv.Stop(context.Background()) })
	return &http.Client{}, "http://" + listener.Addr().String()
}

type limiterTokens struct{}

func (limiterTokens) Sign(string, time.Duration) (string, time.Time, error) {
	return "access", time.Now(), nil
}
func (limiterTokens) Verify(string) (string, error) { return "user", nil }

func loginStatus(t *testing.T, client *http.Client, base, email, password, forwarded string) int {
	t.Helper()
	body := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
	req, err := http.NewRequest("POST", base+"/v1/auth/login", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if forwarded != "" {
		req.Header.Set("X-Forwarded-For", forwarded)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var payload map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	return resp.StatusCode
}

// TestLoginLimitIsPerForwardedClient keeps one proxied user from spending the
// budget of everybody who shares the proxy.
func TestLoginLimitIsPerForwardedClient(t *testing.T) {
	store := newLimiterStore()
	client, base := newLimiterServer(t, store)

	for i := 0; i < 5; i++ {
		if status := loginStatus(t, client, base, "victim@example.com", "bad", "198.51.100.7"); status != 401 {
			t.Fatalf("attempt %d: %d", i+1, status)
		}
	}
	if status := loginStatus(t, client, base, "victim@example.com", "victim-pass", "198.51.100.7"); status != 429 {
		t.Fatalf("exhausted client: %d", status)
	}
	// A different client behind the same proxy is unaffected.
	if status := loginStatus(t, client, base, "other@example.com", "other-pass", "198.51.100.8"); status != 200 {
		t.Fatalf("innocent proxied client: %d", status)
	}
}

// TestLoginLimitIgnoresSpoofedForwardedPrefix covers a proxy that appends the
// address it accepted the connection from: the appended hop is right-most, so a
// client cannot buy extra attempts by inventing prefixes.
func TestLoginLimitIgnoresSpoofedForwardedPrefix(t *testing.T) {
	store := newLimiterStore()
	client, base := newLimiterServer(t, store)

	// Real client is the loopback hop the proxy appends; only the prefix rotates.
	for i := 0; i < 5; i++ {
		forwarded := fmt.Sprintf("203.0.113.%d, 127.0.0.1", i+1)
		if status := loginStatus(t, client, base, "victim@example.com", "bad", forwarded); status != 401 {
			t.Fatalf("attempt %d: %d", i+1, status)
		}
	}
	if status := loginStatus(t, client, base, "victim@example.com", "victim-pass", "198.51.100.99, 127.0.0.1"); status != 429 {
		t.Fatalf("spoofed prefix bypassed the limit: %d", status)
	}
}

// TestLoginLimitUsesPeerWithoutTrustedProxy documents the safe default: nobody
// can spoof another client's budget with a header when the peer is not a proxy.
func TestLoginLimitUsesPeerWithoutTrustedProxy(t *testing.T) {
	store := newLimiterStore()
	uc := biz.New(&limiterUsers{users: map[string]*biz.User{
		"victim@example.com": {ID: "victim", Email: "victim@example.com", PasswordHash: limiterPassword(t, "victim-pass"), CredentialVersion: 1},
	}}, store, nil, limiterTokens{})
	svc := NewAuthService(uc, ProxyPolicy{}) // no trusted proxies configured

	srv := khttp.NewServer()
	v1.RegisterAuthServiceHTTPServer(srv, svc)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(listener) }()
	t.Cleanup(func() { _ = srv.Stop(context.Background()) })
	base := "http://" + listener.Addr().String()

	for i := 0; i < 5; i++ {
		// Rotating forwarded identities buys nothing: they are ignored.
		if status := loginStatus(t, &http.Client{}, base, "victim@example.com", "bad", fmt.Sprintf("203.0.113.%d", i+1)); status != 401 {
			t.Fatalf("attempt %d: %d", i+1, status)
		}
	}
	if status := loginStatus(t, &http.Client{}, base, "victim@example.com", "victim-pass", "203.0.113.99"); status != 429 {
		t.Fatalf("header spoofing bypassed the limit: %d", status)
	}
}
