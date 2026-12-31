package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
)

type memHackCache struct {
	data map[string]*agentv1.HackReviewResult
}

func (c *memHackCache) Load(_ context.Context, key string) (*agentv1.HackReviewResult, error) {
	return c.data[key], nil
}

func (c *memHackCache) Save(_ context.Context, key string, r *agentv1.HackReviewResult) error {
	if c.data == nil {
		c.data = map[string]*agentv1.HackReviewResult{}
	}
	cp := *r
	c.data[key] = &cp
	return nil
}

type hackCoreStub struct {
	agentv1.InternalAgentCoreServiceClient
	ctxResp      *agentv1.GetDiagnosisContextResponse
	createdCands []*agentv1.CreateHackCandidateRequest
	recorded     []*agentv1.RecordLlmCallRequest
}

func (s *hackCoreStub) GetHackReviewContext(_ context.Context, _ *agentv1.GetHackReviewContextRequest, _ ...grpc.CallOption) (*agentv1.GetHackReviewContextResponse, error) {
	return &agentv1.GetHackReviewContextResponse{Context: s.ctxResp}, nil
}

func (s *hackCoreStub) CreateHackCandidate(_ context.Context, in *agentv1.CreateHackCandidateRequest, _ ...grpc.CallOption) (*agentv1.CreateHackCandidateResponse, error) {
	s.createdCands = append(s.createdCands, in)
	return &agentv1.CreateHackCandidateResponse{Id: "01KHACKCANDIDATE0000000001"}, nil
}

func (s *hackCoreStub) RecordLlmCall(_ context.Context, in *agentv1.RecordLlmCallRequest, _ ...grpc.CallOption) (*agentv1.RecordLlmCallResponse, error) {
	s.recorded = append(s.recorded, in)
	return &agentv1.RecordLlmCallResponse{Id: "01KLLMCALL0000000000000001"}, nil
}

type hackProgramStub struct {
	isRef bool
}

func (p *hackProgramStub) Run(_ context.Context, input string, _ time.Duration, _ int64) (judge.Result, error) {
	if strings.Contains(input, "INVALID_REF") {
		return judge.Result{Verdict: "RE", Stderr: "bad input"}, nil
	}
	if !p.isRef && input == "RUN_ERROR" {
		return judge.Result{}, context.DeadlineExceeded
	}
	if p.isRef {
		return judge.Result{Verdict: "OK", Stdout: "REF:" + strings.TrimSpace(input)}, nil
	}
	if strings.Contains(input, "NEG_EDGE") {
		return judge.Result{Verdict: "OK", Stdout: "WRONG_0"}, nil
	}
	return judge.Result{Verdict: "OK", Stdout: "REF:" + strings.TrimSpace(input)}, nil
}

func (p *hackProgramStub) Close(context.Context) {}

type hackSandboxStub struct{}

func (s *hackSandboxStub) Compile(_ context.Context, _, source, _ string) (Program, judge.Result, error) {
	return &hackProgramStub{isRef: strings.Contains(source, "REF_SOL")}, judge.Result{Verdict: "OK"}, nil
}

type hackModelStub struct {
	content string
	calls   int
}

func (m *hackModelStub) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	m.calls++
	return &schema.Message{Content: m.content}, nil
}

func (m *hackModelStub) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, nil
}

func (m *hackModelStub) BindTools([]*schema.ToolInfo) error { return nil }

func TestHackerVerifiesCounterexampleCachesAndFiltersInvalidInputs(t *testing.T) {
	payload, _ := json.Marshal(hackLLMOutput{
		Summary:            "代码在负数边界存在逻辑漏洞",
		ComplexityAnalysis: "时间复杂度 O(n)，空间复杂度 O(1)。",
		HackInputs:         []string{"INVALID_REF", "NEG_EDGE"},
	})
	core := &hackCoreStub{
		ctxResp: &agentv1.GetDiagnosisContextResponse{
			SubmissionId:     "01KSUBMISSION0000000000001",
			ProblemVersionId: "01KVERSION0000000000000001",
			Slug:             "two-sum",
			Title:            "两数之和",
			Statement:        "求两数之和",
			TimeLimitMs:      2000,
			MemoryLimitKb:    65536,
			Language:         "python",
			Mode:             "stdin_stdout",
			Source:           "print(0)\n",
			State:            "judged",
			Verdict:          "AC",
			ReferenceSolution: &agentv1.ReferenceSolution{
				Id: "01KREF00000000000000000001", Kind: "optimal", Language: "go", Source: "REF_SOL",
			},
		},
	}
	llm := &hackModelStub{content: string(payload)}
	cache := &memHackCache{}
	hacker := NewHacker(core, &hackSandboxStub{}, cache, nil, llm, HackConfig{ModelName: "test-model"})

	res1, err := hacker.ReviewAcceptedSubmission(t.Context(), "11111111-1111-1111-1111-111111111111", "01KSUBMISSION0000000000001")
	if err != nil {
		t.Fatalf("ReviewAcceptedSubmission 1: %v", err)
	}
	if !res1.GetHacked() || res1.GetVerdict() != "WA" || res1.GetCached() {
		t.Fatalf("expected sandbox-confirmed WA hack, got %+v", res1)
	}
	if res1.GetCounterexample().GetInput() != "NEG_EDGE" || res1.GetCandidateId() == "" || len(core.createdCands) != 1 {
		t.Fatalf("expected verified counterexample & candidate saved, got res=%+v cands=%d", res1, len(core.createdCands))
	}
	if res1.GetTrialsRun() != 1 {
		t.Fatalf("INVALID_REF should be skipped before trial count, got trials=%d", res1.GetTrialsRun())
	}

	// 同代码二次触发命中 24h 缓存，不再调 LLM。
	res2, err := hacker.ReviewAcceptedSubmission(t.Context(), "11111111-1111-1111-1111-111111111111", "01KSUBMISSION0000000000001")
	if err != nil {
		t.Fatalf("ReviewAcceptedSubmission 2: %v", err)
	}
	if !res2.GetCached() || llm.calls != 1 {
		t.Fatalf("expected cached=true and llm.calls=1, got cached=%v calls=%d", res2.GetCached(), llm.calls)
	}
}

func TestHackerSurvivedCodeReturnsVerified(t *testing.T) {
	payload, _ := json.Marshal(hackLLMOutput{
		Summary:            "边界覆盖完整，未发现漏洞",
		ComplexityAnalysis: "时间复杂度 O(n)，空间复杂度 O(n)。",
		HackInputs:         []string{"NORMAL_EDGE_1", "NORMAL_EDGE_2"},
	})
	core := &hackCoreStub{
		ctxResp: &agentv1.GetDiagnosisContextResponse{
			SubmissionId:     "01KSUBMISSION0000000000002",
			ProblemVersionId: "01KVERSION0000000000000001",
			Slug:             "two-sum",
			Title:            "两数之和",
			Statement:        "求两数之和",
			TimeLimitMs:      2000,
			MemoryLimitKb:    65536,
			Language:         "python",
			Mode:             "stdin_stdout",
			Source:           "print('ok')\n",
			State:            "judged",
			Verdict:          "AC",
			ReferenceSolution: &agentv1.ReferenceSolution{
				Id: "01KREF00000000000000000001", Kind: "optimal", Language: "go", Source: "REF_SOL",
			},
		},
	}
	hacker := NewHacker(core, &hackSandboxStub{}, &memHackCache{}, nil, &hackModelStub{content: string(payload)}, HackConfig{ModelName: "test-model"})
	res, err := hacker.ReviewAcceptedSubmission(t.Context(), "11111111-1111-1111-1111-111111111111", "01KSUBMISSION0000000000002")
	if err != nil {
		t.Fatalf("ReviewAcceptedSubmission: %v", err)
	}
	if res.GetHacked() || res.GetVerdict() != "VERIFIED" || res.GetTrialsRun() != 2 || len(core.createdCands) != 0 {
		t.Fatalf("expected VERIFIED with 2 trials and 0 candidates, got %+v", res)
	}
}

func TestHackerRequiresCompletedTrials(t *testing.T) {
	for _, tt := range []struct {
		name, content string
		trials        int32
	}{
		{"malformed", "invalid JSON", 0},
		{"invalid reference", `{"hack_inputs":["INVALID_REF"]}`, 0},
		{"sandbox error", `{"hack_inputs":["RUN_ERROR"]}`, 0},
		{"partial", `{"hack_inputs":["RUN_ERROR","valid"]}`, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			core := &hackCoreStub{ctxResp: &agentv1.GetDiagnosisContextResponse{
				Slug: "two-sum", Source: "user", ReferenceSolution: &agentv1.ReferenceSolution{Source: "REF_SOL"},
			}}
			cache := &memHackCache{}
			hacker := NewHacker(core, &hackSandboxStub{}, cache, nil, &hackModelStub{content: tt.content}, HackConfig{})
			res, err := hacker.ReviewAcceptedSubmission(t.Context(), "user", "submission")
			if tt.trials == 0 {
				if err == nil || res != nil || len(cache.data) != 0 {
					t.Fatalf("incomplete review: result=%v err=%v cache entries=%d", res, err, len(cache.data))
				}
			} else if err != nil || res.GetTrialsRun() != tt.trials || res.GetVerdict() != "VERIFIED" {
				t.Fatalf("expected %d completed trials, got %v err=%v", tt.trials, res, err)
			}
		})
	}
}
