//go:build eval

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/agent"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const rangeSumStatement = `给定长度为 n 的整数数组 a[0..n-1] 和 q 次查询，每次查询输出闭区间 [l, r] 的元素和。
输入格式：
第 1 行：n q（1 <= n, q <= 200000）
第 2 行：n 个整数 a_i（-10^9 <= a_i <= 10^9）
接下来 q 行：每行两个整数 l r（0 <= l <= r < n）
输出格式：q 行，每行一个整数。注意 64 位整数溢出。`

const rangeSumRefGo = `package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n, q int
	if _, err := fmt.Fscan(in, &n, &q); err != nil {
		return
	}
	pref := make([]int64, n+1)
	for i := 1; i <= n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		pref[i] = pref[i-1] + x
	}
	for range q {
		var l, r int
		fmt.Fscan(in, &l, &r)
		fmt.Fprintln(out, pref[r+1]-pref[l])
	}
}
`

type evalCase struct {
	name          string
	language      string
	isCorrect     bool
	source        string
	failedCase    *submissionv1.FailedCase
	mockCandidate string
}

var evalCases = []evalCase{
	{
		name:     "go-off-by-one-right",
		language: "go",
		source: `package main
import (
	"bufio"
	"fmt"
	"os"
)
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, q int
	fmt.Fscan(in, &n, &q)
	pref := make([]int64, n+1)
	for i := 1; i <= n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		pref[i] = pref[i-1] + x
	}
	for range q {
		var l, r int
		fmt.Fscan(in, &l, &r)
		fmt.Println(pref[r] - pref[l])
	}
}
`,
		failedCase: &submissionv1.FailedCase{
			Kind: "sample", Ordinal: 1, Input: "5 2\n1 2 3 4 5\n0 4\n1 3", Expected: "15\n9", Actual: "10\n5",
		},
		mockCandidate: "2 1\n1 2\n0 1",
	},
	{
		name:     "go-int32-overflow",
		language: "go",
		source: `package main
import (
	"bufio"
	"fmt"
	"os"
)
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, q int
	fmt.Fscan(in, &n, &q)
	pref := make([]int32, n+1)
	for i := 1; i <= n; i++ {
		var x int32
		fmt.Fscan(in, &x)
		pref[i] = pref[i-1] + x
	}
	for range q {
		var l, r int
		fmt.Fscan(in, &l, &r)
		fmt.Println(pref[r+1] - pref[l])
	}
}
`,
		failedCase: &submissionv1.FailedCase{
			Kind: "edge", Ordinal: 2, Input: "3 1\n1000000000 1000000000 1000000000\n0 2", Expected: "3000000000", Actual: "-1294967296",
		},
		mockCandidate: "3 1\n1000000000 1000000000 1000000000\n0 2",
	},
	{
		name:     "py-off-by-one-left",
		language: "python",
		source: `import sys
data = list(map(int, sys.stdin.read().split()))
n, q = data[0], data[1]
pref = [0] * (n + 1)
for i in range(n):
    pref[i + 1] = pref[i] + data[2 + i]
idx = 2 + n
for _ in range(q):
    l, r = data[idx], data[idx + 1]
    print(pref[r + 1] - pref[l + 1])
    idx += 2
`,
		failedCase: &submissionv1.FailedCase{
			Kind: "sample", Ordinal: 1, Input: "4 1\n2 4 6 8\n0 2", Expected: "12", Actual: "10",
		},
		mockCandidate: "1 1\n5\n0 0",
	},
	{
		name:     "py-drop-first-element",
		language: "python",
		source: `import sys
data = list(map(int, sys.stdin.read().split()))
n, q = data[0], data[1]
pref = [0] * (n + 1)
for i in range(1, n):
    pref[i + 1] = pref[i] + data[2 + i]
idx = 2 + n
for _ in range(q):
    l, r = data[idx], data[idx + 1]
    print(pref[r + 1] - pref[l])
    idx += 2
`,
		failedCase: &submissionv1.FailedCase{
			Kind: "hidden", Ordinal: 1, Input: "3 1\n10 20 30\n0 2", Expected: "60", Actual: "50",
		},
		mockCandidate: "1 1\n7\n0 0",
	},
	{
		name:          "go-correct-control",
		language:      "go",
		isCorrect:     true,
		source:        rangeSumRefGo,
		mockCandidate: "2 1\n1 2\n0 1",
	},
}

type evalCoreStub struct {
	dc *agentv1.GetDiagnosisContextResponse
}

func (s *evalCoreStub) GetDiagnosisContext(context.Context, *agentv1.GetDiagnosisContextRequest, ...grpc.CallOption) (*agentv1.GetDiagnosisContextResponse, error) {
	return s.dc, nil
}

func (s *evalCoreStub) RecordLlmCall(context.Context, *agentv1.RecordLlmCallRequest, ...grpc.CallOption) (*agentv1.RecordLlmCallResponse, error) {
	return &agentv1.RecordLlmCallResponse{Id: "01KEVAL0000000000000000001"}, nil
}

type evalCaseLoader struct{}

func (evalCaseLoader) ListProblemVersionTestCases(context.Context, *submissionv1.ListProblemVersionTestCasesRequest, ...grpc.CallOption) (*submissionv1.ListProblemVersionTestCasesResponse, error) {
	return &submissionv1.ListProblemVersionTestCasesResponse{
		TestCases: []*submissionv1.JudgeTestCase{
			{Kind: "sample", Ordinal: 1, Input: "5 2\n1 2 3 4 5\n0 4\n1 3", Expected: "15\n9"},
			{Kind: "sample", Ordinal: 2, Input: "4 3\n-2 5 -1 3\n0 0\n0 3\n2 3", Expected: "-2\n5\n2"},
			{Kind: "hidden", Ordinal: 1, Input: "6 3\n10 -3 7 -1 4 -2\n0 5\n1 4\n3 5", Expected: "15\n7\n1"},
			{Kind: "edge", Ordinal: 1, Input: "1 1\n-1000000000\n0 0", Expected: "-1000000000"},
			{Kind: "edge", Ordinal: 2, Input: "3 1\n1000000000 1000000000 1000000000\n0 2", Expected: "3000000000"},
		},
	}, nil
}

type mockEvalModel struct {
	mu        sync.Mutex
	candidate string
	isCorrect bool
	calls     int
}

func (m *mockEvalModel) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	m.mu.Lock()
	m.calls++
	round := m.calls
	m.mu.Unlock()
	if round == 1 {
		argBytes, _ := json.Marshal(map[string]string{"input": m.candidate})
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{{
				ID:       "mock_call_1",
				Function: schema.FunctionCall{Name: "compare_case", Arguments: string(argBytes)},
			}},
			ResponseMeta: &schema.ResponseMeta{Usage: &schema.TokenUsage{PromptTokens: 200, CompletionTokens: 30, TotalTokens: 230}},
		}, nil
	}
	if m.isCorrect {
		return &schema.Message{
			Role:         schema.Assistant,
			Content:      `{"summary":"沙箱对拍未发现输出差异，代码实现与标程一致。","root_cause":"","line_start":0,"line_end":0,"suggestion":"无需修改"}`,
			ResponseMeta: &schema.ResponseMeta{Usage: &schema.TokenUsage{PromptTokens: 260, CompletionTokens: 40, TotalTokens: 300}},
		}, nil
	}
	return &schema.Message{
		Role:         schema.Assistant,
		Content:      `{"summary":"已通过沙箱对拍复现 WA 反例。","root_cause":"边界或整型范围处理有误","line_start":1,"line_end":20,"suggestion":"核对前缀和区间端点与 64 位整数类型"}`,
		ResponseMeta: &schema.ResponseMeta{Usage: &schema.TokenUsage{PromptTokens: 280, CompletionTokens: 50, TotalTokens: 330}},
	}, nil
}

func (m *mockEvalModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg, err := m.Generate(ctx, input, opts...)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{msg}), nil
}

func (m *mockEvalModel) WithTools([]*schema.ToolInfo) (model.ToolCallingChatModel, error) { return m, nil }

type mockBaselineModel struct {
	candidate string
	isCorrect bool
}

func (m *mockBaselineModel) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	payload := map[string]any{
		"summary":        "单轮静态分析完成",
		"root_cause":     "推测存在边界错误",
		"line_start":     1,
		"line_end":       10,
		"suggestion":     "检查区间端点",
		"proposed_input": m.candidate,
	}
	if m.isCorrect {
		payload["proposed_input"] = ""
		payload["summary"] = "未发现明显错误"
	}
	raw, _ := json.Marshal(payload)
	return &schema.Message{
		Role:         schema.Assistant,
		Content:      string(raw),
		ResponseMeta: &schema.ResponseMeta{Usage: &schema.TokenUsage{PromptTokens: 180, CompletionTokens: 45, TotalTokens: 225}},
	}, nil
}

func (m *mockBaselineModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg, err := m.Generate(ctx, input, opts...)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{msg}), nil
}

func (m *mockBaselineModel) WithTools([]*schema.ToolInfo) (model.ToolCallingChatModel, error) { return m, nil }

func main() {
	goJudgeAddr := flag.String("go-judge", envOrDefault("GO_JUDGE_ADDR", "127.0.0.1:5051"), "go-judge gRPC address")
	goJudgeToken := flag.String("token", envOrDefault("GO_JUDGE_TOKEN", "leetgo-dev-judge-token"), "go-judge auth token")
	pythonPath := flag.String("python", envOrDefault("GO_JUDGE_PYTHON", "/usr/bin/python3"), "python binary inside go-judge")
	useMock := flag.Bool("mock", false, "run with deterministic mock LLM against real go-judge sandbox")
	maxRounds := flag.Int("max-rounds", 5, "max LLM rounds per diagnosis")
	maxVerifies := flag.Int("max-verifies", 2, "max verify_fix calls per diagnosis")
	maxCompares := flag.Int("max-compares", 3, "max compare_case calls per diagnosis")
	flag.Parse()

	ctx := context.Background()
	conn, err := grpc.NewClient(*goJudgeAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fatalf("dial go-judge: %v", err)
	}
	defer conn.Close()

	runner := judge.NewRunnerWithSlots(conn, *goJudgeToken, *pythonPath, 2)
	sandbox := agent.NewJudgeSandboxAdapter(runner)

	var liveModel model.ToolCallingChatModel
	modelName := "mock-eval-model"
	if !*useMock {
		apiKey := strings.TrimSpace(os.Getenv("LLM_API_KEY"))
		if apiKey == "" {
			fatalf("LLM_API_KEY is required unless -mock is passed")
		}
		modelName = envOrDefault("LLM_MODEL", "gpt-4o-mini")
		liveModel, err = openai.NewChatModel(ctx, &openai.ChatModelConfig{
			APIKey:  apiKey,
			BaseURL: strings.TrimSpace(os.Getenv("LLM_BASE_URL")),
			Model:   modelName,
			Timeout: 45 * time.Second,
		})
		if err != nil {
			fatalf("init openai chat model: %v", err)
		}
	}

	fmt.Printf("# WA 诊断对照评测（model=%s, mock=%t）\n\n", modelName, *useMock)
	fmt.Println("| 样本 | 类型 | Baseline 复现反例 | Baseline 耗时/Tokens | Agent 后台AC/教学用例 | Agent 轮次/验证/对拍 | Agent 耗时/Tokens |")
	fmt.Println("| --- | --- | --- | --- | --- | --- | --- |")

	buggyTotal := 0
	baselineReproduced := 0
	agentReproduced := 0
	agentFixVerified := 0
	var controls controlMetrics
	verifyAttempted := 0

	for i, tc := range evalCases {
		subID := fmt.Sprintf("AAAAAAAAAAAAAAAAAAAAAAAAA%c", 'A'+i)
		dc := &agentv1.GetDiagnosisContextResponse{
			SubmissionId:     subID,
			ProblemVersionId: "01K00000000000000000000101",
			Slug:             "range-sum-queries",
			Title:            "区间和查询",
			Statement:        rangeSumStatement,
			TimeLimitMs:      2000,
			MemoryLimitKb:    65536,
			Language:         tc.language,
			Mode:             "stdin_stdout",
			Source:           tc.source,
			State:            "judged",
			Verdict:          "WA",
			FailedCase:       tc.failedCase,
			ReferenceSolution: &agentv1.ReferenceSolution{
				Id: "01K000000000000000000001RG", Kind: "optimal", Language: "go", Source: rangeSumRefGo,
			},
		}

		baseModel := liveModel
		agentModel := liveModel
		if *useMock {
			baseModel = &mockBaselineModel{candidate: tc.mockCandidate, isCorrect: tc.isCorrect}
			agentModel = &mockEvalModel{candidate: tc.mockCandidate, isCorrect: tc.isCorrect}
		}

		baseOut, err := agent.RunBaselineOnce(ctx, baseModel, dc)
		if err != nil {
			fatalf("baseline %s: %v", tc.name, err)
		}
		baseVerified := verifyProposedInput(ctx, runner, dc, baseOut.Parsed.ProposedInput)

		diag := agent.NewDiagnoser(&evalCoreStub{dc: dc}, sandbox, nil, agentModel, agent.Config{
			ModelName:       modelName,
			MaxModelRounds:  *maxRounds,
			MaxVerifyCalls:  *maxVerifies,
			MaxCompareCalls: *maxCompares,
			TotalTimeout:    50 * time.Second,
		}).WithVerifyFix(evalCaseLoader{}, runner)
		agentRes, err := diag.DiagnoseWA(ctx, uuid.NewString(), subID, nil)
		if err != nil {
			fatalf("agent %s: %v", tc.name, err)
		}

		kind := "错解"
		if tc.isCorrect {
			kind = "正确对照"
			controls.observe(agentRes)
		} else {
			buggyTotal++
			if agentRes.GetVerifyCallsUsed() > 0 {
				verifyAttempted++
			}
			if baseVerified {
				baselineReproduced++
			}
			if agentRes.GetFoundCounterexample() {
				agentReproduced++
			}
			if agentRes.GetFixVerified() {
				agentFixVerified++
			}
		}

		fmt.Printf("| `%s` (%s) | %s | %t | %d ms / %d | %t / %t | %d / %d / %d | %d ms / %d |\n",
			tc.name, tc.language, kind,
			baseVerified, baseOut.DurationMS, baseOut.TotalTokens,
			agentRes.GetFixVerified(), agentRes.GetFoundCounterexample(),
			agentRes.GetRoundsUsed(), agentRes.GetVerifyCallsUsed(), agentRes.GetCompareCallsUsed(),
			agentRes.GetDurationMs(), agentRes.GetTotalTokens(),
		)
	}

	fmt.Printf("\n## 汇总\n")
	fmt.Printf("- 错解样本数：%d\n", buggyTotal)
	fmt.Printf("- Baseline 有效反例复现：%d/%d\n", baselineReproduced, buggyTotal)
	fmt.Printf("- 错解调用候选验证的样本数：%d/%d\n", verifyAttempted, buggyTotal)
	if verifyAttempted > 0 {
		fmt.Printf("- 已尝试验证的样本中有候选通过：%d/%d\n", agentFixVerified, verifyAttempted)
	} else {
		fmt.Println("- 候选通过率：未调用验证工具，无法计算")
	}
	fmt.Printf("- Agent 极简教学用例实证：%d/%d\n", agentReproduced, buggyTotal)
	fmt.Printf("- 正确对照出现已验证输出差异：%d/%d\n", controls.differences, controls.total)
	fmt.Printf("- 正确对照给出错因或行号：%d/%d（需复核）\n", controls.attributions, controls.total)
	fmt.Printf("- 正确对照给出修改建议：%d/%d（需复核）\n", controls.suggestions, controls.total)
	for _, note := range controls.notes {
		fmt.Println(note)
	}
}

// 输出差异和文字归因分开统计。保留原文供人工判读，避免把每条建议都算作误诊。
type controlMetrics struct {
	total, differences, attributions, suggestions int
	notes                                         []string
}

func (m *controlMetrics) observe(r *agentv1.DiagnoseResult) {
	m.total++
	if r.GetFoundCounterexample() {
		m.differences++
	}
	if strings.TrimSpace(r.GetRootCause()) != "" || r.GetLineStart() > 0 || r.GetLineEnd() > 0 {
		m.attributions++
	}
	if suggestion := strings.TrimSpace(r.GetSuggestion()); suggestion != "" && suggestion != "无需修改" {
		m.suggestions++
	}
	m.notes = append(m.notes, fmt.Sprintf("- 正确对照 %s 复核文本（引导 / 总结 / 归因 / 建议） %q / %q / %q / %q", r.GetSubmissionId(), r.GetGuidance(), r.GetSummary(), r.GetRootCause(), r.GetSuggestion()))
}

func verifyProposedInput(ctx context.Context, runner *judge.Runner, dc *agentv1.GetDiagnosisContextResponse, input string) bool {
	if strings.TrimSpace(input) == "" {
		return false
	}
	if err := agent.ValidateProblemInput(dc.GetSlug(), input); err != nil {
		return false
	}
	refProg, refBuild, err := runner.Compile(ctx, dc.GetReferenceSolution().GetLanguage(), dc.GetReferenceSolution().GetSource(), "")
	if err != nil || refBuild.Verdict != "OK" || refProg == nil {
		return false
	}
	defer refProg.Close(ctx)

	userProg, userBuild, err := runner.Compile(ctx, dc.GetLanguage(), dc.GetSource(), "")
	if err != nil || userBuild.Verdict != "OK" || userProg == nil {
		return false
	}
	defer userProg.Close(ctx)

	refRes, err := refProg.Run(ctx, input, 2*time.Second, 64<<20)
	if err != nil || refRes.Verdict != "OK" {
		return false
	}
	userRes, err := userProg.Run(ctx, input, 2*time.Second, 64<<20)
	if err != nil || userRes.Verdict != "OK" {
		return false
	}
	return !userRes.MatchesOutput(refRes.Stdout)
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
