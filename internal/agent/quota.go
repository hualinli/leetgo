package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"github.com/redis/go-redis/v9"
)

var (
	ErrQuotaExceeded       = errors.New(429, agentv1.ErrorReason_ERROR_REASON_AGENT_QUOTA_EXCEEDED.String(), "daily WA diagnosis quota exceeded")
	ErrAgentUnavailable    = errors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_UNAVAILABLE.String(), "WA diagnosis service unavailable")
	ErrAgentNotConfigured  = errors.ServiceUnavailable(agentv1.ErrorReason_ERROR_REASON_AGENT_NOT_CONFIGURED.String(), "WA diagnosis LLM is not configured")
	ErrProblemUnsupported  = errors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_PROBLEM_UNSUPPORTED.String(), "WA diagnosis is not yet supported for this problem")
	ErrAgentInvalidRequest = errors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_INVALID_ARGUMENT.String(), "invalid diagnosis request")
)

// QuotaGuard 控制每用户的每日诊断配额。
type QuotaGuard interface {
	Consume(ctx context.Context, userID string) (remaining int, err error)
}

var dailyQuotaScript = redis.NewScript(`
local current = redis.call("GET", KEYS[1])
if current and tonumber(current) >= tonumber(ARGV[1]) then
	return -1
end
local next = redis.call("INCR", KEYS[1])
if next == 1 then
	redis.call("EXPIRE", KEYS[1], tonumber(ARGV[2]))
end
return tonumber(ARGV[1]) - next
`)

// RedisQuota 按 UTC 自然日在 Redis 中原子扣减用户每日诊断次数（故障时 fail-closed）。
type RedisQuota struct {
	client redis.UniversalClient
	limit  int
	now    func() time.Time
}

func NewRedisQuota(client redis.UniversalClient, dailyLimit int) *RedisQuota {
	if dailyLimit <= 0 {
		dailyLimit = 20
	}
	return &RedisQuota{
		client: client,
		limit:  dailyLimit,
		now:    time.Now,
	}
}

func (q *RedisQuota) Consume(ctx context.Context, userID string) (int, error) {
	if q == nil || q.client == nil {
		return 0, ErrAgentUnavailable
	}
	now := q.now().UTC()
	nextDay := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	ttl := int(nextDay.Sub(now).Seconds())
	if ttl < 60 {
		ttl = 60
	}
	key := fmt.Sprintf("agent:quota:wa_diag:%s:%s", userID, now.Format("2006-01-02"))
	res, err := dailyQuotaScript.Run(ctx, q.client, []string{key}, q.limit, ttl).Int()
	if err != nil {
		return 0, ErrAgentUnavailable
	}
	if res < 0 {
		return 0, ErrQuotaExceeded
	}
	return res, nil
}
