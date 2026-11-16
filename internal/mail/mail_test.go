package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSimulatedSenderDeliversAfterDelay(t *testing.T) {
	var output bytes.Buffer
	sender := SimulatedSender{delay: 40 * time.Millisecond, output: &output}
	message := Message{Email: "user@example.com", Purpose: "register", Code: "004219"}
	start := time.Now()
	if err := sender.Send(context.Background(), message); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < sender.delay {
		t.Fatalf("delivered after %v, before the configured delay", elapsed)
	}
	var delivered struct {
		Event string `json:"event"`
		Message
	}
	if err := json.Unmarshal(output.Bytes(), &delivered); err != nil {
		t.Fatal(err)
	}
	if delivered.Event != "simulated_email_delivered" || delivered.Message != message {
		t.Fatalf("unexpected delivery: %+v", delivered)
	}
}

func TestSimulatedSenderDoesNotDeliverAfterCancellation(t *testing.T) {
	var output bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := (SimulatedSender{output: &output}).Send(ctx, Message{Code: "004219"})
	if !errors.Is(err, context.Canceled) || output.Len() != 0 {
		t.Fatalf("canceled delivery: output=%q err=%v", output.String(), err)
	}
}

type recordingSender struct{ received chan Message }

func (s recordingSender) Send(ctx context.Context, m Message) error {
	select {
	case s.received <- m:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type tcpProxy struct {
	listener    net.Listener
	target      string
	mu          sync.Mutex
	connections map[net.Conn]struct{}
	down        bool
}

func newTCPProxy(t *testing.T, target string) *tcpProxy {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &tcpProxy{listener: l, target: target, connections: map[net.Conn]struct{}{}}
	go p.serve()
	t.Cleanup(func() { p.setDown(true); l.Close() })
	return p
}
func (p *tcpProxy) serve() {
	for {
		client, err := p.listener.Accept()
		if err != nil {
			return
		}
		p.mu.Lock()
		if p.down {
			p.mu.Unlock()
			client.Close()
			continue
		}
		backend, err := net.DialTimeout("tcp", p.target, time.Second)
		if err != nil {
			p.mu.Unlock()
			client.Close()
			continue
		}
		p.connections[client] = struct{}{}
		p.connections[backend] = struct{}{}
		p.mu.Unlock()
		go func() {
			defer func() {
				client.Close()
				backend.Close()
				p.mu.Lock()
				delete(p.connections, client)
				delete(p.connections, backend)
				p.mu.Unlock()
			}()
			go io.Copy(backend, client)
			io.Copy(client, backend)
		}()
	}
}
func (p *tcpProxy) setDown(down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = down
	if down {
		for conn := range p.connections {
			conn.Close()
		}
	}
}
func TestReconnectPublisherAndConsumer(t *testing.T) {
	broker := os.Getenv("LEETGO_TEST_RABBITMQ")
	if broker == "" {
		t.Skip("LEETGO_TEST_RABBITMQ not set; use a disposable broker")
	}
	u, err := url.Parse(broker)
	if err != nil {
		t.Fatal(err)
	}
	proxy := newTCPProxy(t, u.Host)
	u.Host = proxy.listener.Addr().String()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	received := make(chan Message, 4)
	done := make(chan error, 1)
	go func() { done <- Consume(ctx, u.String(), recordingSender{received}) }()
	pub, err := NewPublisher(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer pub.Close()
	publish := func(email string) {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		for {
			c, stop := context.WithTimeout(ctx, 2*time.Second)
			err := pub.Enqueue(c, email, "test", "code")
			stop()
			if err == nil {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("publish %s: %v", email, err)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	receive := func(want string) {
		t.Helper()
		deadline := time.NewTimer(15 * time.Second)
		defer deadline.Stop()
		for {
			select {
			case m := <-received:
				if m.Email == want {
					return
				} // A lost ack can redeliver an earlier message.
			case <-deadline.C:
				t.Fatal("timeout waiting for " + want)
			}
		}
	}
	before, after := uuid.NewString()+"@example.com", uuid.NewString()+"@example.com"
	publish(before)
	receive(before)
	proxy.setDown(true)
	// All open TCP connections are closed; the broker remains untouched.
	time.Sleep(300 * time.Millisecond)
	proxy.setDown(false)
	publish(after)
	receive(after)
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("consumer did not stop")
	}
}
