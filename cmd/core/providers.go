package main

import (
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/submission/queue"
)

func newSubmissionPublisher(c *conf.Data) (*queue.Publisher, error) {
	return queue.NewPublisher(c.GetRabbitmqUrl())
}
