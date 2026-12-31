package main

import (
	"context"
	"fmt"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	v1 "github.com/hualinli/leetgo/api/user/v1"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/judge"
	"github.com/hualinli/leetgo/internal/mail"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"os"
	"strings"
	"time"
)

func newCoreClient(c *conf.Auth) (*grpc.ClientConn, func(), error) {
	if c.GetCoreAddr() == "" {
		return nil, nil, fmt.Errorf("core address required")
	}
	conn, err := grpc.NewClient(c.GetCoreAddr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return conn, func() { conn.Close() }, nil
}
func newUserClient(conn *grpc.ClientConn) v1.UserServiceClient {
	return v1.NewUserServiceClient(conn)
}

func newProblemClient(conn *grpc.ClientConn) problemv1.ProblemServiceClient {
	return problemv1.NewProblemServiceClient(conn)
}

func newInternalProblemClient(conn *grpc.ClientConn) problemv1.InternalProblemServiceClient {
	return problemv1.NewInternalProblemServiceClient(conn)
}

func newSubmissionClient(conn *grpc.ClientConn) submissionv1.InternalSubmissionServiceClient {
	return submissionv1.NewInternalSubmissionServiceClient(conn)
}

func newInternalAuthoringClient(conn *grpc.ClientConn) agentv1.InternalAuthoringServiceClient {
	return agentv1.NewInternalAuthoringServiceClient(conn)
}

func newInternalAgentCoreClient(conn *grpc.ClientConn) agentv1.InternalAgentCoreServiceClient {
	return agentv1.NewInternalAgentCoreServiceClient(conn)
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

func newJudgeRunner() (*judge.Runner, func(), error) {
	path := os.Getenv("GO_JUDGE_PYTHON")
	if path == "" {
		path = "/usr/bin/python3"
	}
	addr := strings.TrimSpace(os.Getenv("GO_JUDGE_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:5051"
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("configure go-judge client: %w", err)
	}
	return judge.NewRunner(conn, os.Getenv("GO_JUDGE_TOKEN"), path), func() { conn.Close() }, nil
}

// newAgentClient 按 AGENT_ADDR 懒连接内部 agent；未配置时返回 nil，保证刷题和判题完全不受影响。
func newAgentClient() (agentv1.AgentServiceClient, func(), error) {
	addr := strings.TrimSpace(os.Getenv("AGENT_ADDR"))
	if addr == "" {
		return nil, func() {}, nil
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("configure agent client: %w", err)
	}
	return agentv1.NewAgentServiceClient(conn), func() { conn.Close() }, nil
}
