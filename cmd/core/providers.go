package main

import (
	"github.com/hualinli/leetgo/internal/conf"
	"github.com/hualinli/leetgo/internal/submission/queue"
)

func newSubmissionPublisher(c *conf.Data) (*queue.Publisher, func(), error) {
	publisher, err := queue.NewPublisher(c.GetRabbitmqUrl())
	if err != nil {
		return nil, nil, err
	}
	return publisher, publisher.Close, nil
}
