package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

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

// MemoryStore 抽象 k=1 诊断记忆存储（Redis 不可用时允许降级为首次诊断）。
type MemoryStore interface {
	Load(ctx context.Context, key MemoryKey) (*LastDiagnosis, error)
	Save(ctx context.Context, key MemoryKey, entry LastDiagnosis) error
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

func (m *RedisMemory) Load(ctx context.Context, key MemoryKey) (*LastDiagnosis, error) {
	if m == nil || m.client == nil {
		return nil, nil
	}
	raw, err := m.client.Get(ctx, key.redisKey()).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entry LastDiagnosis
	if err := json.Unmarshal(raw, &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}

func (m *RedisMemory) Save(ctx context.Context, key MemoryKey, entry LastDiagnosis) error {
	if m == nil || m.client == nil {
		return nil
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return m.client.Set(ctx, key.redisKey(), raw, m.ttl).Err()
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
