package gateway

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	runRequestsPerUser = 10
	runRateWindow      = time.Minute
)

// Rate limits are shared by all API replicas. Start the window and increment
// within one Redis operation so concurrent requests cannot omit the expiry.
var countRunRequest = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return count
`)

type RunLimiter struct {
	redis *redis.Client
}

func NewRunLimiter(client *redis.Client) *RunLimiter {
	return &RunLimiter{redis: client}
}

func (l *RunLimiter) allow(ctx context.Context, userID string) (bool, error) {
	count, err := countRunRequest.Run(ctx, l.redis, []string{"judge:run-rate:" + userID}, runRateWindow.Milliseconds()).Int()
	return count <= runRequestsPerUser, err
}
