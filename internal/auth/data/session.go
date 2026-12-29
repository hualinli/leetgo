package data

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/auth/biz"
	"github.com/redis/go-redis/v9"
)

type Store struct{ client *redis.Client }

func NewStore(client *redis.Client) *Store { return &Store{client: client} }
func digest(s string) string               { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func (s *Store) Create(ctx context.Context, sid, id, secret string, version int64, ttl time.Duration) error {
	script := redis.NewScript(`redis.call('HSET',KEYS[1],'uid',ARGV[1],'current',ARGV[2],'version',ARGV[5]);redis.call('PEXPIRE',KEYS[1],ARGV[3]);redis.call('SADD',KEYS[2],ARGV[4]);redis.call('PEXPIRE',KEYS[2],ARGV[3]);return 1`)
	return script.Run(ctx, s.client, []string{"auth:session:" + sid, "auth:user:" + id}, id, digest(secret), ttl.Milliseconds(), sid, version).Err()
}

// Lookup reads the session's owner and credential version without touching the
// rotating secret, so callers can validate a refresh before consuming it.
func (s *Store) Lookup(ctx context.Context, sid string) (string, int64, error) {
	values, err := s.client.HMGet(ctx, "auth:session:"+sid, "uid", "version").Result()
	if err != nil {
		return "", 0, err
	}
	if len(values) != 2 {
		return "", 0, biz.ErrInvalidSession
	}
	uid, ok := values[0].(string)
	if !ok || uid == "" {
		return "", 0, biz.ErrInvalidSession
	}
	raw, ok := values[1].(string)
	if !ok {
		return "", 0, biz.ErrInvalidSession
	}
	version, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return "", 0, biz.ErrInvalidSession
	}
	return uid, version, nil
}

// Rotate consumes old and installs next. Repeating the exact rotation (the same
// pair the client already sent, e.g. because its response was lost) is
// idempotent: the session is left untouched and the caller can hand out the same
// pair again. The consumed-secret marker records which secret it was rotated to,
// so a retry is only accepted for that exact pair; presenting any other secret
// with the current one as next is a forgery, not a retry. Anything else that
// presents a consumed secret revokes the session.
func (s *Store) Rotate(ctx context.Context, sid, old, next string, _ time.Duration) (string, int64, error) {
	script := redis.NewScript(`local uid=redis.call('HGET',KEYS[1],'uid');if not uid then return '' end
if ARGV[1]==ARGV[2] then return '' end
local current=redis.call('HGET',KEYS[1],'current')
if current~=ARGV[2] then
  if current~=ARGV[1] then
    if redis.call('EXISTS',KEYS[2])==1 then redis.call('DEL',KEYS[1]);redis.call('SREM','auth:user:'..uid,ARGV[3]) end
    return ''
  end
  local ttl=redis.call('PTTL',KEYS[1]);if ttl<=0 then return '' end
  redis.call('SET',KEYS[2],ARGV[2],'PX',ttl);redis.call('HSET',KEYS[1],'current',ARGV[2]);return uid..'|'..redis.call('HGET',KEYS[1],'version')
end
if redis.call('GET',KEYS[2])==ARGV[2] then return uid..'|'..(redis.call('HGET',KEYS[1],'version') or '0') end
return ''`)
	id, err := script.Run(ctx, s.client, []string{"auth:session:" + sid, "auth:used:" + sid + ":" + digest(old)}, digest(old), digest(next), sid).Text()
	if errors.Is(err, redis.Nil) || (err == nil && id == "") {
		return "", 0, biz.ErrInvalidSession
	}
	if err != nil {
		return "", 0, err
	}
	uid, ver, ok := strings.Cut(id, "|")
	if !ok {
		return "", 0, biz.ErrInvalidSession
	}
	version, err := strconv.ParseInt(ver, 10, 64)
	if err != nil {
		return "", 0, err
	}
	return uid, version, nil
}

// RevokeSession drops a session when the presented secret is its current one, or
// one it already rotated away from: logout must not fail just because another
// tab refreshed first. A secret the session never issued proves nothing and is
// ignored, so knowing a session id is not enough to end somebody's session.
func (s *Store) RevokeSession(ctx context.Context, sid, secret string) error {
	script := redis.NewScript(`local uid=redis.call('HGET',KEYS[1],'uid');if not uid then return 0 end
local known=redis.call('HGET',KEYS[1],'current')==ARGV[1]
if not known then known=redis.call('EXISTS',KEYS[2])==1 end
if not known then return 0 end
redis.call('DEL',KEYS[1]);redis.call('SREM','auth:user:'..uid,ARGV[2]);return 1`)
	keys := []string{"auth:session:" + sid, "auth:used:" + sid + ":" + digest(secret)}
	return script.Run(ctx, s.client, keys, digest(secret), sid).Err()
}
func (s *Store) RevokeAll(ctx context.Context, id string) error {
	script := redis.NewScript(`local ss=redis.call('SMEMBERS',KEYS[1]);for _,sid in ipairs(ss) do redis.call('DEL','auth:session:'..sid) end;redis.call('DEL',KEYS[1]);return 1`)
	return script.Run(ctx, s.client, []string{"auth:user:" + id}).Err()
}

// 使用唯一标记区分相同数字的两次签发。消费后保留占位到原有效期结束。
var changeCode = redis.NewScript(`
local previous = redis.call('GET',KEYS[1]) or ''
local expires = redis.call('PEXPIRETIME',KEYS[1])
if ARGV[1] == 'consume' then
  if previous ~= ARGV[2] and string.sub(previous,1,65) ~= ARGV[2]..':' then return nil end
  redis.call('SET',KEYS[1],ARGV[3],'KEEPTTL')
else
  redis.call('SET',KEYS[1],ARGV[3],'PX',ARGV[4])
end
return {previous,expires}`)

var undoCode = redis.NewScript(`
if redis.call('GET',KEYS[1]) ~= ARGV[1] then return 0 end
if tonumber(ARGV[3]) > 0 then
  redis.call('SET',KEYS[1],ARGV[2],'PXAT',ARGV[3])
else
  redis.call('DEL',KEYS[1])
end
return 1`)

func (s *Store) PutCode(ctx context.Context, key, code string, ttl time.Duration) (biz.CodeRollback, error) {
	return s.updateCode(ctx, key, "put", "", digest(code)+":"+uuid.NewString(), ttl)
}

func (s *Store) ConsumeCode(ctx context.Context, key, code string) (biz.CodeRollback, error) {
	return s.updateCode(ctx, key, "consume", digest(code), "used:"+uuid.NewString(), 0)
}

func (s *Store) updateCode(ctx context.Context, key, action, expected, next string, ttl time.Duration) (biz.CodeRollback, error) {
	keys := []string{"auth:code:" + key}
	old, err := changeCode.Run(ctx, s.client, keys, action, expected, next, ttl.Milliseconds()).Slice()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) error {
		return undoCode.Run(ctx, s.client, keys, next, old[0], old[1]).Err()
	}, nil
}

func (s *Store) Allow(ctx context.Context, key string, max int, ttl time.Duration) (bool, error) {
	script := redis.NewScript(`local n=redis.call('INCR',KEYS[1]);if n==1 then redis.call('PEXPIRE',KEYS[1],ARGV[1]) end;return n`)
	n, err := script.Run(ctx, s.client, []string{"auth:limit:" + key}, strconv.FormatInt(ttl.Milliseconds(), 10)).Int()
	return n <= max, err
}

// RefundAllow returns quota spent by Allow when the work it paid for failed.
func (s *Store) RefundAllow(ctx context.Context, key string) error {
	script := redis.NewScript(`local n=redis.call('DECR',KEYS[1]);if n<=0 then redis.call('DEL',KEYS[1]) end;return 1`)
	return script.Run(ctx, s.client, []string{"auth:limit:" + key}).Err()
}
func NewRedis(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: strings.TrimSpace(addr)})
}

// Login attempts are counted twice: per connection peer (spray protection) and
// per peer plus target account (that account's own typos). Both counters are
// spent *before* the password is checked, which is what makes the limit hold
// under concurrent requests, and both are fixed windows that start with the
// first attempt in them.
func loginFailureKeys(source, account string) []string {
	return []string{
		"auth:login-failures:source:" + source,
		"auth:login-failures:account:" + source + "|" + account,
	}
}
func (s *Store) ReserveLogin(ctx context.Context, source, account string, sourceMax, accountMax int, window time.Duration) (bool, error) {
	script := redis.NewScript(`local src=redis.call('INCR',KEYS[1]);if src==1 then redis.call('PEXPIRE',KEYS[1],ARGV[3]) end
local acct=redis.call('INCR',KEYS[2]);if acct==1 then redis.call('PEXPIRE',KEYS[2],ARGV[3]) end
if src>tonumber(ARGV[1]) or acct>tonumber(ARGV[2]) then return 0 end
return 1`)
	n, err := script.Run(ctx, s.client, loginFailureKeys(source, account), sourceMax, accountMax, window.Milliseconds()).Int()
	return n == 1, err
}

// RefundLogin returns the attempt spent by a successful login. The account
// budget is dropped entirely; the peer budget only gives back this attempt, so
// logging in elsewhere cannot reset a guessing streak.
func (s *Store) RefundLogin(ctx context.Context, source, account string) error {
	script := redis.NewScript(`local n=redis.call('DECR',KEYS[1]);if n<=0 then redis.call('DEL',KEYS[1]) end
redis.call('DEL',KEYS[2]);return 1`)
	return script.Run(ctx, s.client, loginFailureKeys(source, account)).Err()
}

// ClearLoginFailures drops this source's failed attempts for an account. It is
// used after a password reset: the mailbox owner proved control, so the old
// password's failures no longer describe the credential on offer. Other
// sources keep their counters, which expire with the window anyway.
func (s *Store) ClearLoginFailures(ctx context.Context, source, account string) error {
	_, err := s.client.Del(ctx, loginFailureKeys(source, account)[1]).Result()
	return err
}
