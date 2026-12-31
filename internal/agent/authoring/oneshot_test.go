package authoring

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"github.com/hualinli/leetgo/internal/agent"
	"github.com/hualinli/leetgo/internal/judge"
)

type stubOneShotProgram struct {
	fn func(input string) judge.Result
}

func (p *stubOneShotProgram) Run(_ context.Context, input string, _ time.Duration, _ int64) (judge.Result, error) {
	return p.fn(input), nil
}

func (p *stubOneShotProgram) Close(context.Context) {}

type oneShotChatModel struct {
	responses []*schema.Message
	idx       int
}

func (m *oneShotChatModel) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	if m.idx >= len(m.responses) {
		return &schema.Message{Content: "{}"}, nil
	}
	r := m.responses[m.idx]
	m.idx++
	return r, nil
}

func (m *oneShotChatModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, nil
}

func (m *oneShotChatModel) BindTools([]*schema.ToolInfo) error { return nil }

type stubOneShotSandbox struct {
	oleTrigger bool
	mutKillers map[string]bool
}

func (s *stubOneShotSandbox) Compile(_ context.Context, lang, source, driver string) (agent.Program, judge.Result, error) {
	if strings.Contains(source, "COMPILE_ERR") {
		return nil, judge.Result{Verdict: "CE", Stderr: "syntax error"}, nil
	}
	return &stubOneShotProgram{
		fn: func(input string) judge.Result {
			if s.oleTrigger && strings.Contains(input, "HUGE") {
				return judge.Result{Verdict: "OK", Stdout: strings.Repeat("a", 65*1024)}
			}
			// 所有 4 路正确实现（go/python × acm/fn）统一返回 "OUT:" + trimmed input。
			return judge.Result{Verdict: "OK", Stdout: "OUT:" + strings.TrimSpace(input), Time: 4 * time.Millisecond}
		},
	}, judge.Result{Verdict: "OK"}, nil
}

func (s *stubOneShotSandbox) Execute(_ context.Context, _ string, input string, _ time.Duration, _ int64) (judge.Result, error) {
	return judge.Result{Verdict: "OK", Stdout: "GEN_" + strings.TrimSpace(input)}, nil
}

func (s *stubOneShotSandbox) Judge(_ context.Context, req judge.Request) (judge.Report, error) {
	// mutant-1 被任何普通用例击杀；mutant-2 只在输入含 "KILLER" 时被击杀。
	if strings.Contains(req.Source, "MUTANT_ALWAYS_WA") {
		return judge.Report{Verdict: "WA", PassedCases: 0, TotalCases: int32(len(req.Cases))}, nil
	}
	if strings.Contains(req.Source, "MUTANT_NEEDS_KILLER") {
		for _, tc := range req.Cases {
			if strings.Contains(tc.Input, "KILLER") {
				return judge.Report{Verdict: "WA", PassedCases: 0, TotalCases: int32(len(req.Cases))}, nil
			}
		}
		return judge.Report{Verdict: "AC", PassedCases: int32(len(req.Cases)), TotalCases: int32(len(req.Cases))}, nil
	}
	return judge.Report{Verdict: "AC", PassedCases: int32(len(req.Cases)), TotalCases: int32(len(req.Cases))}, nil
}

func TestOneShotDualModeAndMutationTesting(t *testing.T) {
	oneShotPayload, _ := json.Marshal(oneShotOutput{
		Slug:          "two-sum",
		Title:         "两数之和",
		Difficulty:    1,
		Tags:          []string{"哈希表", "数组"},
		StatementMD:   "## 题目描述\n求两数之和 $a+b$。\n## 输入格式\n输入。\n## 输出格式\n输出。\n## 数据范围\n$1 \\le n \\le 10^5$。",
		InputFormat:   "n target + nums",
		OutputFormat:  "i j",
		Constraints:   "1<=n<=10^5",
		EdgeRules:     "无解 -1",
		TimeLimitMS:   2000,
		MemoryLimitKB: 65536,
		OptimalGo:     "package main\nfunc main(){}",
		OptimalPython: "print(1)",
		SampleInputs:  []string{"S1", "S2"},
		EdgeInputs:    []string{"E1", "E2"},
		GeneratorPy:   "print('gen')",
		Templates: map[string]string{
			"python": "class Solution:\n    def twoSum(self, nums: list[int], target: int) -> list[int]:\n        pass\n",
			"go":     "func twoSum(nums []int, target int) []int {\n\treturn nil\n}\n",
		},
		Drivers: map[string]string{
			"python": "def run(mod, raw):\n    return ''\n",
			"go":     "package main\nfunc leetgoRun(raw string) (string, error) { return \"\", nil }\n",
		},
		FunctionPython: "class Solution:\n    def twoSum(self, nums, target):\n        return [0, 1]\n",
		FunctionGo:     "func twoSum(nums []int, target int) []int { return []int{0, 1} }\n",
		Hints: map[string]string{
			"1": "考点方向：哈希表 $O(n)$。",
			"2": "核心不变量：边遍历边查补数。",
			"4": "1. 创建哈希表；2. 查补数；3. 返回下标。",
		},
	})
	mutPayload, _ := json.Marshal(mutationGenerateOutput{
		Mutants: []mutantSpec{
			{Name: "常错解", Language: "python", Source: "MUTANT_ALWAYS_WA"},
			{Name: "漏极端边界", Language: "python", Source: "MUTANT_NEEDS_KILLER"},
		},
	})
	killerPayload, _ := json.Marshal(mutationKillerOutput{
		KillerInputs: []string{"KILLER_EDGE"},
	})

	llm := &oneShotChatModel{
		responses: []*schema.Message{
			{Content: string(oneShotPayload)},
			{Content: string(mutPayload)},
			{Content: string(killerPayload)},
		},
	}

	p, err := NewPipeline(nil, nil, &stubOneShotSandbox{}, llm, llm, Config{ModelName: "test-model", MaxRepairRounds: 2})
	if err != nil {
		t.Fatal(err)
	}

	st, err := p.Run(t.Context(), &agentv1.AuthoringJob{
		Id:         "01JTESTAUTHORINGJOB0000001",
		Prompt:     "两数之和",
		Difficulty: 1,
		Tags:       []string{"哈希表", "数组"},
		ExtraNotes: "generation_mode: oneshot\ndual_mode: true\nmutation_test: true\npreset_slug: two-sum",
	})
	if err != nil {
		t.Fatalf("Pipeline.Run: %v", err)
	}
	if st.FinalStatus != "ready_for_review" {
		t.Fatalf("FinalStatus = %q, want ready_for_review (err=%q)", st.FinalStatus, st.FinalError)
	}
	if !st.DualModeVerified {
		t.Fatalf("expected DualModeVerified=true")
	}
	if st.MutationTotal != 2 || st.MutationKilled != 2 {
		t.Fatalf("mutation = %d/%d, want 2/2", st.MutationKilled, st.MutationTotal)
	}
	// 原有 2 个 edge + 1 个错解反测自动补造的杀手用例。
	if len(st.VerifiedEdge) != 3 || st.VerifiedEdge[2].GetInput() != "KILLER_EDGE" {
		t.Fatalf("expected killer edge case appended, got %+v", st.VerifiedEdge)
	}
	draft := st.buildDraft()
	if len(draft.GetModes()) != 2 || draft.GetHints()[1] == "" || draft.GetHints()[4] == "" || draft.GetOptimalPythonSource() == "" {
		t.Fatalf("unexpected dual-mode draft: modes=%v hints=%v", draft.GetModes(), draft.GetHints())
	}
}

func TestOneShotOLEGuardTriggersRepair(t *testing.T) {
	badPayload, _ := json.Marshal(oneShotOutput{
		Slug:          "perm-ole",
		Title:         "全排列",
		Difficulty:    2,
		StatementMD:   "## 题目描述\n求排列。\n## 输入格式\n输入。\n## 输出格式\n输出。\n## 数据范围\n$1 \\le n \\le 7$。",
		OptimalGo:     "package main\nfunc main(){}",
		OptimalPython: "print(1)",
		SampleInputs:  []string{"S1", "S2"},
		EdgeInputs:    []string{"HUGE_CASE", "E2"},
	})
	fixedPayload, _ := json.Marshal(oneShotOutput{
		Slug:          "perm-ole",
		Title:         "全排列",
		Difficulty:    2,
		StatementMD:   "## 题目描述\n求排列。\n## 输入格式\n输入。\n## 输出格式\n输出。\n## 数据范围\n$1 \\le n \\le 6$。",
		OptimalGo:     "package main\nfunc main(){}",
		OptimalPython: "print(1)",
		SampleInputs:  []string{"S1", "S2"},
		EdgeInputs:    []string{"SAFE_E1", "E2"},
	})

	llm := &oneShotChatModel{
		responses: []*schema.Message{
			{Content: string(badPayload)},
			{Content: string(fixedPayload)},
		},
	}
	p, err := NewPipeline(nil, nil, &stubOneShotSandbox{oleTrigger: true}, llm, llm, Config{ModelName: "test-model", MaxRepairRounds: 2})
	if err != nil {
		t.Fatal(err)
	}
	st, err := p.Run(t.Context(), &agentv1.AuthoringJob{
		Id:         "01JTESTAUTHORINGJOB0000002",
		Prompt:     "全排列",
		Difficulty: 2,
		ExtraNotes: "generation_mode: oneshot",
	})
	if err != nil {
		t.Fatalf("Pipeline.Run: %v", err)
	}
	if st.FinalStatus != "ready_for_review" || st.RepairRound != 1 {
		t.Fatalf("got status=%q repair_round=%d, want ready_for_review round=1 (last_fail=%s)", st.FinalStatus, st.RepairRound, st.LastFailureDetail)
	}
	if !strings.Contains(st.LastFailureDetail, "60 KiB OLE") {
		t.Fatalf("expected 60 KiB OLE failure detail, got %q", st.LastFailureDetail)
	}
}
