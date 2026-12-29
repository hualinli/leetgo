package main

import (
	"time"

	agentqueue "github.com/hualinli/leetgo/internal/agent/queue"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/submission/queue"
	"github.com/redis/go-redis/v9"
)

func newSubmissionPublisher(c *conf.Data) (*queue.Publisher, func(), error) {
	publisher, err := queue.NewPublisher(c.GetRabbitmqUrl())
	if err != nil {
		return nil, nil, err
	}
	return publisher, publisher.Close, nil
}

func newAuthoringPublisher(c *conf.Data) (*agentqueue.Publisher, func(), error) {
	publisher, err := agentqueue.NewPublisher(c.GetRabbitmqUrl())
	if err != nil {
		return nil, nil, err
	}
	return publisher, publisher.Close, nil
}

func newSubmissionReconciler(repo biz.SubmissionReconcileRepo, publisher *queue.Publisher, dispatcher *queue.Dispatcher) *queue.Reconciler {
	return queue.NewReconciler(repo, publisher, dispatcher.Wake)
}

func newRedis(c *conf.Data) (*redis.Client, func()) {
	client := redis.NewClient(&redis.Options{
		Addr: c.GetRedis().GetAddr(), ContextTimeoutEnabled: true,
		DialTimeout: time.Second, WriteTimeout: time.Second, ReadTimeout: time.Second,
		MaxRetries: -1,
	})
	return client, func() { _ = client.Close() }
}
