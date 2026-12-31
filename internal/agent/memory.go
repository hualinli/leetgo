package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	diagnosisMemoryTTL  = 24 * time.Hour
	maxCompactDiffLines = 30
)

// MemoryKey 按用户、题目版本、提交模式与语言隔离最近一次 WA 诊断记忆（k=1）。
type MemoryKey struct {
	UserID           string
	ProblemVersionID string
	Mode             string
	Language         string
}

func (k MemoryKey) redisKey() string {
	return fmt.Sprintf("agent:last_diag:%s:%s:%s:%s", k.UserID, k.ProblemVersionID, k.Mode, k.Language)
}

// LastDiagnosis 保存同一题目最近 1 次 WA 诊断的轻量上下文，用于连续排查时不复读提示。
type LastDiagnosis struct {
	SubmissionID string    `json:"submission_id"`
	Source       string    `json:"source"`
	Guidance     string    `json:"guidance"`
	RootCause    string    `json:"root_cause"`
	AttemptCount int32     `json:"attempt_count"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// MemoryTurn 在请求开始时确定顺序。同一次提交重试不累加次数。
type MemoryTurn struct {
	Previous *LastDiagnosis
	Attempt  int32
	Token    string
}

type MemoryStore interface {
	Begin(ctx context.Context, key MemoryKey, submissionID string) (MemoryTurn, error)
	Save(ctx context.Context, key MemoryKey, token string, entry LastDiagnosis) error
}

// RedisMemory 使用 Redis 保存 24h TTL 的最近一次诊断记录（符合不变量 I11）。
type RedisMemory struct {
	client redis.UniversalClient
	ttl    time.Duration
}

func NewRedisMemory(client redis.UniversalClient) *RedisMemory {
	return &RedisMemory{
		client: client,
		ttl:    diagnosisMemoryTTL,
	}
}

// 同时领取写入凭据并读取上一次已完成的诊断，避免慢请求覆盖后发请求。
var beginDiagnosis = redis.NewScript(`
local prev=redis.call('GET',KEYS[1]) or ''
local id=redis.call('HGET',KEYS[2],'submission')
local count=tonumber(redis.call('HGET',KEYS[2],'attempt')) or 0
if not id and prev ~= '' then
  local ok, entry=pcall(cjson.decode,prev)
  if ok and type(entry)=='table' and type(entry.submission_id)=='string' and type(entry.attempt_count)=='number' then
    id=entry.submission_id
    count=entry.attempt_count
  end
end
if count < 0 or count >= 2147483647 or count ~= math.floor(count) then count=0 end
if id ~= ARGV[1] or count==0 then count=count+1 end
redis.call('HSET',KEYS[2],'submission',ARGV[1],'attempt',count,'token',ARGV[2])
redis.call('PEXPIRE',KEYS[2],ARGV[3])
return {prev,count}`)

func (m *RedisMemory) Begin(ctx context.Context, key MemoryKey, submissionID string) (MemoryTurn, error) {
	if m == nil || m.client == nil {
		return MemoryTurn{}, nil
	}
	k := key.redisKey()
	token := uuid.NewString()
	result, err := beginDiagnosis.Run(ctx, m.client, []string{k, k + ":turn"}, submissionID, token, m.ttl.Milliseconds()).Slice()
	if err != nil {
		return MemoryTurn{}, err
	}
	return decodeMemoryTurn(result, token)
}

func decodeMemoryTurn(result []any, token string) (MemoryTurn, error) {
	if len(result) != 2 {
		return MemoryTurn{}, fmt.Errorf("unexpected diagnosis memory reply length %d", len(result))
	}
	raw, rawOK := result[0].(string)
	count, countOK := result[1].(int64)
	if !rawOK || !countOK || count < 1 || count > 2147483647 {
		return MemoryTurn{}, fmt.Errorf("invalid diagnosis memory reply")
	}
	turn := MemoryTurn{Token: token, Attempt: int32(count)}
	if raw != "" {
		var prev LastDiagnosis
		if err := json.Unmarshal([]byte(raw), &prev); err != nil || prev.SubmissionID == "" || prev.AttemptCount < 1 {
			// 保留本轮写入凭据，成功完成后覆盖损坏的旧记录。
			slog.Warn("ignoring invalid previous diagnosis memory")
		} else {
			turn.Previous = &prev
		}
	}
	return turn, nil
}

var saveDiagnosis = redis.NewScript(`
if redis.call('HGET',KEYS[2],'token') ~= ARGV[1] then return 0 end
redis.call('SET',KEYS[1],ARGV[2],'PX',ARGV[3])
redis.call('PEXPIRE',KEYS[2],ARGV[3])
return 1`)

func (m *RedisMemory) Save(ctx context.Context, key MemoryKey, token string, entry LastDiagnosis) error {
	if m == nil || m.client == nil || token == "" {
		return nil
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	k := key.redisKey()
	return saveDiagnosis.Run(ctx, m.client, []string{k, k + ":turn"}, token, raw, m.ttl.Milliseconds()).Err()
}

// BuildCompactDiff 计算两版源码的精简行级变更摘要（最多 maxLines 行），并中和闭合数据标签。
func BuildCompactDiff(prevSource, currSource string, maxLines int) string {
	if maxLines <= 0 {
		maxLines = maxCompactDiffLines
	}
	a := splitNormalizedLines(prevSource)
	b := splitNormalizedLines(currSource)

	// 超大文件跳过 O(N*M) LCS，退化为简短提示避免占满上下文。
	if len(a)*len(b) > 250000 {
		return "(源码较长，略去逐行 diff，请直接对照最新源码分析)"
	}

	type diffOp struct {
		kind byte // ' ', '-', '+'
		line string
	}
	ops := lcsDiff(a, b)

	// 只保留变更行及其前后各 1 行上下文。
	keep := make([]bool, len(ops))
	hasChange := false
	for i, op := range ops {
		if op.kind != ' ' {
			hasChange = true
			keep[i] = true
			if i > 0 {
				keep[i-1] = true
			}
			if i+1 < len(ops) {
				keep[i+1] = true
			}
		}
	}
	if !hasChange {
		return "(与上次被排查的代码完全相同，用户尚未修改源码)"
	}

	out := make([]string, 0, min(len(ops), maxLines+1))
	skipped := false
	for i, op := range ops {
		if !keep[i] {
			skipped = true
			continue
		}
		if skipped && len(out) > 0 {
			out = append(out, "...")
		}
		skipped = false
		safeLine := neutralizeTag(op.line, "previous_diff")
		out = append(out, fmt.Sprintf("%c %s", op.kind, safeLine))
		if len(out) >= maxLines {
			out = append(out, "... (diff 已截断)")
			break
		}
	}
	return strings.Join(out, "\n")
}

type lineDiffOp struct {
	kind byte
	line string
}

func lcsDiff(a, b []string) []lineDiffOp {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	ops := make([]lineDiffOp, 0, n+m)
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			ops = append(ops, lineDiffOp{kind: ' ', line: a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, lineDiffOp{kind: '-', line: a[i]})
			i++
		} else {
			ops = append(ops, lineDiffOp{kind: '+', line: b[j]})
			j++
		}
	}
	for i < n {
		ops = append(ops, lineDiffOp{kind: '-', line: a[i]})
		i++
	}
	for j < m {
		ops = append(ops, lineDiffOp{kind: '+', line: b[j]})
		j++
	}
	return ops
}

func splitNormalizedLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

func neutralizeTag(line, tag string) string {
	line = strings.ReplaceAll(line, "</"+tag+">", `<\/`+tag+`>`)
	line = strings.ReplaceAll(line, "<"+tag+">", `<\`+tag+`>`)
	return line
}
