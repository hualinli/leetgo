package queue

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestSubmissionPublisherRabbitMQ(t *testing.T) {
	url := os.Getenv("LEETGO_TEST_RABBITMQ")
	if url == "" {
		t.Skip("LEETGO_TEST_RABBITMQ not set; use a disposable vhost")
	}
	pub, err := NewPublisher(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pub.disconnect()
	if err := pub.connect(); err != nil {
		t.Fatal(err)
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	id := strings.Repeat("A", 26)
	if err := ch.QueueUnbind(submitQueue, submitQueue, submitExchange, nil); err != nil {
		t.Fatal(err)
	}
	if err := pub.publish(ctx, id); err == nil || !strings.Contains(err.Error(), "unroutable") {
		t.Fatalf("unbound queue: got %v, want unroutable message error", err)
	}
	if err := pub.publish(ctx, id); err != nil {
		t.Fatal(err)
	}
	msg, ok, err := ch.Get(submitQueue, true)
	if err != nil || !ok {
		t.Fatalf("read queue: delivered = %t, error = %v", ok, err)
	}
	var body jobMessage
	if err := json.Unmarshal(msg.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body.JobID != id || msg.MessageId != id || msg.DeliveryMode != amqp.Persistent {
		t.Fatalf("unexpected job message: %+v", msg)
	}
}
