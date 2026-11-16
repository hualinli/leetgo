package main

import (
	"context"
	"fmt"
	v1 "github.com/hualinli/leetgo/api/user/v1"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/mail"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"strings"
	"time"
)

func newCoreClient(c *conf.Auth) (v1.UserServiceClient, func(), error) {
	if c.GetCoreAddr() == "" {
		return nil, nil, fmt.Errorf("core address required")
	}
	conn, err := grpc.NewClient(c.GetCoreAddr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return v1.NewUserServiceClient(conn), func() { conn.Close() }, nil
}
func newRedis(c *conf.Auth) (*redis.Client, func(), error) {
	if c.GetRedisAddr() == "" {
		return nil, nil, fmt.Errorf("redis address required")
	}
	client := authdata.NewRedis(c.GetRedisAddr())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, nil, err
	}
	return client, func() { client.Close() }, nil
}
func newPublisher(c *conf.Auth) (*mail.Publisher, func(), error) {
	p, err := mail.NewPublisher(c.GetRabbitmqUrl())
	if err != nil {
		return nil, nil, err
	}
	return p, p.Close, nil
}
func newJWT(c *conf.Auth) (*authdata.JWT, error) { return authdata.NewJWT(c.GetJwtSecret()) }

// newProxyPolicy parses how the client address may be read from a reverse
// proxy. Bare IPs are accepted as /32 or /128.
func newProxyPolicy(c *conf.Server) (authservice.ProxyPolicy, error) {
	trusted, err := newTrustedProxies(c)
	if err != nil {
		return authservice.ProxyPolicy{}, err
	}
	return authservice.ProxyPolicy{
		Trusted: trusted,
		Hops:    int(c.GetHttp().GetTrustedProxyHops()),
	}, nil
}

// newTrustedProxies parses the reverse proxies whose X-Forwarded-For header may
// be trusted to identify the client.
func newTrustedProxies(c *conf.Server) ([]*net.IPNet, error) {
	var networks []*net.IPNet
	for _, raw := range c.GetHttp().GetTrustedProxies() {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if !strings.Contains(raw, "/") {
			bits := 32
			if strings.Contains(raw, ":") {
				bits = 128
			}
			raw = fmt.Sprintf("%s/%d", raw, bits)
		}
		_, network, err := net.ParseCIDR(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid trusted proxy %q: %w", raw, err)
		}
		networks = append(networks, network)
	}
	return networks, nil
}
