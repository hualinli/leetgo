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
	pool, err := NewPublisher(url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pub := &pool.sessions[0]
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := pub.connect(ctx); err != nil {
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

	if _, err := ch.QueuePurge(SubmitQueue, false); err != nil {
		t.Fatal(err)
	}
	if _, err := ch.QueuePurge(DeadLetterQueue, false); err != nil {
		t.Fatal(err)
	}

	id := strings.Repeat("A", 26)
	if err := ch.QueueUnbind(SubmitQueue, SubmitQueue, SubmitExchange, nil); err != nil {
		t.Fatal(err)
	}
	if err := pub.publish(ctx, id); err == nil || !strings.Contains(err.Error(), "unroutable") {
		t.Fatalf("unbound queue: got %v, want unroutable message error", err)
	}
	if err := pub.publish(ctx, id); err != nil {
		t.Fatal(err)
	}
	msg, ok, err := ch.Get(SubmitQueue, true)
	if err != nil || !ok {
		t.Fatalf("read queue: delivered = %t, error = %v", ok, err)
	}
	var body JobMessage
	if err := json.Unmarshal(msg.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body.JobID != id || msg.MessageId != id || msg.DeliveryMode != amqp.Persistent {
		t.Fatalf("unexpected job message: %+v", msg)
	}

	dlqID := strings.Repeat("B", 26)
	if err := pub.publish(ctx, dlqID); err != nil {
		t.Fatal(err)
	}
	rejectedMsg, ok, err := ch.Get(SubmitQueue, false)
	if err != nil || !ok {
		t.Fatalf("read submit queue for reject: delivered = %t, error = %v", ok, err)
	}
	if err := rejectedMsg.Reject(false); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		deadMsg, ok, err := ch.Get(DeadLetterQueue, true)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			var deadBody JobMessage
			if err := json.Unmarshal(deadMsg.Body, &deadBody); err != nil {
				t.Fatal(err)
			}
			if deadBody.JobID != dlqID {
				t.Fatalf("unexpected dead-letter job message: %+v", deadBody)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for message %s in %s", dlqID, DeadLetterQueue)
		}
		time.Sleep(25 * time.Millisecond)
	}
}
