package gateway

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	submitRequestsPerUser = 10
	submitRateWindow      = time.Minute
	submitDebounceWindow  = 10 * time.Second
)

// RejectKind 描述提交准入检查被拒绝的原因。
type RejectKind int

const (
	RejectNone RejectKind = iota
	RejectDuplicate
	RejectRateLimited
)

// SubmitLease 表示一次通过准入检查的提交占位；若后续创建提交失败可撤销防抖锁定。
type SubmitLease struct {
	Rejected   RejectKind
	RetryAfter time.Duration
	release    func(context.Context) error
	releaseReq func(context.Context) error
}

// ReleaseDebounce 仅撤销本次写入的防抖占位（Compare-And-Delete），不退回限流计数。
func (l SubmitLease) ReleaseDebounce(ctx context.Context) error {
	if l.release == nil {
		return nil
	}
	return l.release(ctx)
}

// ReleaseRequestID 仅撤销本次写入的 request_id 放行占位（Compare-And-Delete）。
func (l SubmitLease) ReleaseRequestID(ctx context.Context) error {
	if l.releaseReq == nil {
		return nil
	}
	return l.releaseReq(ctx)
}

// SubmitGuard 在提交请求发往 core 前执行防抖、幂等放行与频率限制。
type SubmitGuard interface {
	Acquire(ctx context.Context, userID, slug, mode, language, source, requestID string) (SubmitLease, error)
}

// 单条 Lua 脚本完成：
// 1) 同 request_id 重试直接放行（不触发 429 防抖，也不重复扣限流配额），交由 core 走数据库唯一约束；
// 2) 同题同代码防抖检查（命中不扣限流配额）；
// 3) 用户维度频次检查；
// 4) 放行时原子递增计数、刷新窗口过期并写入带 token 的防抖与 request_id 占位。
var acquireSubmitSlot = redis.NewScript(`
if #KEYS >= 3 and redis.call('EXISTS', KEYS[3]) == 1 then
  return {3, 0}
end
local deb_ttl = redis.call('PTTL', KEYS[2])
if deb_ttl > 0 then
  return {1, deb_ttl}
end
local limit = tonumber(ARGV[1])
local current = tonumber(redis.call('GET', KEYS[1]) or '0')
if current >= limit then
  local rate_ttl = redis.call('PTTL', KEYS[1])
  if rate_ttl < 0 then
    rate_ttl = tonumber(ARGV[2])
    redis.call('PEXPIRE', KEYS[1], rate_ttl)
  end
  return {2, rate_ttl}
end
local next = redis.call('INCR', KEYS[1])
if next == 1 or redis.call('PTTL', KEYS[1]) < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[2])
end
if tonumber(ARGV[3]) > 0 then
  redis.call('SET', KEYS[2], ARGV[4], 'PX', ARGV[3])
end
if #KEYS >= 3 and tonumber(ARGV[5]) > 0 then
  redis.call('SET', KEYS[3], ARGV[4], 'PX', ARGV[5])
end
return {0, 0}
`)

// 仅当 value 匹配本次请求的唯一 token 时才删除占位 key，避免误删后续请求的占位。
var releaseSubmitDebounce = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
  return redis.call('DEL', KEYS[1])
end
return 0
`)

type submitLimiter struct {
	redis          *redis.Client
	limit          int
	rateWindow     time.Duration
	debounceWindow time.Duration
}

// NewSubmitLimiter 构造生产默认的 Redis 提交限流与防抖守卫（10 次/分钟，10 秒同代码防抖）。
func NewSubmitLimiter(client *redis.Client) SubmitGuard {
	return newSubmitLimiter(client, submitRequestsPerUser, submitRateWindow, submitDebounceWindow)
}

func newSubmitLimiter(client *redis.Client, limit int, rateWindow, debounceWindow time.Duration) *submitLimiter {
	return &submitLimiter{
		redis:          client,
		limit:          limit,
		rateWindow:     rateWindow,
		debounceWindow: debounceWindow,
	}
}

func (l *submitLimiter) Acquire(ctx context.Context, userID, slug, mode, language, source, requestID string) (SubmitLease, error) {
	if l.redis == nil {
		return SubmitLease{}, fmt.Errorf("submit limiter redis client is nil")
	}
	rateKey := "judge:submit-rate:" + userID
	debounceKey := "judge:submit-debounce:" + userID + ":" + submissionFingerprint(slug, mode, language, source)
	keys := []string{rateKey, debounceKey}
	var reqKey string
	var reqTTL time.Duration
	if requestID != "" {
		reqKey = "judge:submit-req:" + userID + ":" + requestID
		reqTTL = max(l.rateWindow, l.debounceWindow)
		keys = append(keys, reqKey)
	}
	token := uuid.NewString()

	res, err := acquireSubmitSlot.Run(
		ctx,
		l.redis,
		keys,
		l.limit,
		l.rateWindow.Milliseconds(),
		l.debounceWindow.Milliseconds(),
		token,
		reqTTL.Milliseconds(),
	).Int64Slice()
	if err != nil {
		return SubmitLease{}, err
	}
	if len(res) != 2 {
		return SubmitLease{}, fmt.Errorf("unexpected limiter script reply length: %d", len(res))
	}

	retryAfter := time.Duration(max(res[1], 0)) * time.Millisecond
	switch res[0] {
	case 0:
		var release func(context.Context) error
		if l.debounceWindow > 0 {
			release = func(releaseCtx context.Context) error {
				return releaseSubmitDebounce.Run(releaseCtx, l.redis, []string{debounceKey}, token).Err()
			}
		}
		var releaseReq func(context.Context) error
		if reqKey != "" && reqTTL > 0 {
			releaseReq = func(releaseCtx context.Context) error {
				return releaseSubmitDebounce.Run(releaseCtx, l.redis, []string{reqKey}, token).Err()
			}
		}
		return SubmitLease{Rejected: RejectNone, release: release, releaseReq: releaseReq}, nil
	case 1:
		return SubmitLease{Rejected: RejectDuplicate, RetryAfter: retryAfter}, nil
	case 2:
		return SubmitLease{Rejected: RejectRateLimited, RetryAfter: retryAfter}, nil
	case 3:
		// 相同 request_id 重试放行，不附带释放闭包，避免失败时误删原始占位。
		return SubmitLease{Rejected: RejectNone}, nil
	default:
		return SubmitLease{}, fmt.Errorf("unexpected limiter decision code: %d", res[0])
	}
}

func normalizeSource(source string) string {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	source = strings.ReplaceAll(source, "\r", "\n")
	lines := strings.Split(source, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Join(lines, "\n")
}

func submissionFingerprint(slug, mode, language, source string) string {
	normalized := normalizeSource(source)
	h := sha256.New()
	// 用长度前缀分隔各字段，防止字段拼接产生歧义。
	fmt.Fprintf(h, "%d:%s\n%d:%s\n%d:%s\n%d:%s", len(slug), slug, len(mode), mode, len(language), language, len(normalized), normalized)
	return hex.EncodeToString(h.Sum(nil))
}
