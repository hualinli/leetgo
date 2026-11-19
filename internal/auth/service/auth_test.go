package service

import (
	"net"
	"testing"

	v1 "github.com/hualinli/leetgo/api/auth/v1"
	"github.com/hualinli/leetgo/internal/auth/biz"
)

func cidrs(t *testing.T, raw ...string) []*net.IPNet {
	t.Helper()
	networks := make([]*net.IPNet, 0, len(raw))
	for _, c := range raw {
		_, network, err := net.ParseCIDR(c)
		if err != nil {
			t.Fatal(err)
		}
		networks = append(networks, network)
	}
	return networks
}

// loopbackProxy is the shipped configuration: one proxy on loopback that appends
// the client address to X-Forwarded-For.
func loopbackProxy(t *testing.T, hops int) ProxyPolicy {
	t.Helper()
	return ProxyPolicy{Trusted: cidrs(t, "127.0.0.1/32", "::1/128"), Hops: hops}
}

func TestClientIPIgnoresForwardedHeadersWithoutTrustedProxy(t *testing.T) {
	policy := ProxyPolicy{Hops: 1}
	if got := clientIP("192.0.2.1:52311", []string{"203.0.113.7"}, policy); got != "192.0.2.1" {
		t.Fatalf("no trusted proxies: %q", got)
	}
	// Trusted ranges only matter for the peer, never for the header alone.
	policy = ProxyPolicy{Trusted: cidrs(t, "10.0.0.0/8"), Hops: 1}
	if got := clientIP("203.0.113.9:443", []string{"198.51.100.7"}, policy); got != "203.0.113.9" {
		t.Fatalf("peer outside trusted range: %q", got)
	}
	// Hops = 0 disables header trust even for a trusted peer.
	if got := clientIP("127.0.0.1:51234", []string{"198.51.100.7"}, loopbackProxy(t, 0)); got != "127.0.0.1" {
		t.Fatalf("hops disabled: %q", got)
	}
}

func TestClientIPResolvesForwardedClientBehindProxy(t *testing.T) {
	policy := loopbackProxy(t, 1)

	// Vite/nginx appends the address it accepted the connection from.
	if got := clientIP("127.0.0.1:51234", []string{"198.51.100.7"}, policy); got != "198.51.100.7" {
		t.Fatalf("single hop: %q", got)
	}
	// A client-supplied value sits to the left of the appended one and must
	// never win: a proxy that appends cannot be spoofed.
	if got := clientIP("127.0.0.1:51234", []string{"1.2.3.4, 198.51.100.7"}, policy); got != "198.51.100.7" {
		t.Fatalf("spoofed prefix: %q", got)
	}
	if got := clientIP("127.0.0.1:51234", []string{"1.2.3.4", "198.51.100.7"}, policy); got != "198.51.100.7" {
		t.Fatalf("repeated header: %q", got)
	}
	// Two proxies (CDN -> nginx): the client is two hops from the right.
	if got := clientIP("127.0.0.1:51234", []string{"1.2.3.4, 198.51.100.7, 10.1.2.3"}, loopbackProxy(t, 2)); got != "198.51.100.7" {
		t.Fatalf("two hops: %q", got)
	}
	// A chain shorter than configured falls back to the peer instead of trusting
	// whatever the client sent.
	if got := clientIP("127.0.0.1:51234", []string{"1.2.3.4"}, loopbackProxy(t, 2)); got != "127.0.0.1" {
		t.Fatalf("short chain: %q", got)
	}
	// No header at all: the peer is the client.
	if got := clientIP("127.0.0.1:51234", nil, policy); got != "127.0.0.1" {
		t.Fatalf("missing header: %q", got)
	}
	// Garbage entries do not become the rate-limit key.
	if got := clientIP("127.0.0.1:51234", []string{"not-an-ip"}, policy); got != "127.0.0.1" {
		t.Fatalf("garbage: %q", got)
	}
	// A malformed right-most hop must fail closed: skipping it would hand the
	// caller-controlled left entry to the rate limiter.
	if got := clientIP("127.0.0.1:51234", []string{"1.2.3.4, not-an-ip"}, policy); got != "127.0.0.1" {
		t.Fatalf("malformed appended hop: %q", got)
	}
	// Proxies that append ip:port are still understood.
	if got := clientIP("127.0.0.1:51234", []string{"1.2.3.4, 198.51.100.7:1234"}, policy); got != "198.51.100.7" {
		t.Fatalf("host:port hop: %q", got)
	}
	if got := clientIP("127.0.0.1:51234", []string{"::ffff:198.51.100.7"}, policy); got != "198.51.100.7" {
		t.Fatalf("mapped v4: %q", got)
	}
	if got := clientIP("", nil, policy); got != "unknown" {
		t.Fatalf("missing peer: %q", got)
	}
}

func TestLoginReturnsAdminDestination(t *testing.T) {
	for _, tc := range []struct {
		role       string
		redirectTo string
	}{
		{role: "admin", redirectTo: "/admin"},
		{role: "user"},
	} {
		t.Run(tc.role, func(t *testing.T) {
			const email, password = "ada@example.com", "correct horse"
			users := &limiterUsers{users: map[string]*biz.User{
				email: {ID: "ada", Role: tc.role, PasswordHash: limiterPassword(t, password)},
			}}
			svc := NewAuthService(biz.New(users, newLimiterStore(), nil, limiterTokens{}), ProxyPolicy{})
			response, err := svc.Login(t.Context(), &v1.LoginRequest{Email: email, Password: password})
			if err != nil {
				t.Fatal(err)
			}
			if response.GetAccessToken() == "" || response.GetRefreshToken() == "" {
				t.Fatal("login response has no credentials")
			}
			if response.GetRedirectTo() != tc.redirectTo || (tc.redirectTo == "" && response.RedirectTo != nil) {
				t.Fatalf("redirect = %q, want %q", response.GetRedirectTo(), tc.redirectTo)
			}
		})
	}
}
