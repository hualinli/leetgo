package authoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/agent"
	agentqueue "github.com/hualinli/leetgo/internal/agent/queue"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type fakeChatModel struct {
	mu      sync.Mutex
	handler func(call int, msgs []*schema.Message) (string, error)
	calls   int
	prompts []string
}

func (m *fakeChatModel) Generate(_ context.Context, input []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	m.mu.Lock()
	m.calls++
	idx := m.calls
	if len(input) > 1 {
		m.prompts = append(m.prompts, input[1].Content)
	}
	fn := m.handler
	m.mu.Unlock()

	content, err := fn(idx, input)
	if err != nil {
		return nil, err
	}
	return &schema.Message{
		Role:    schema.Assistant,
		Content: content,
		ResponseMeta: &schema.ResponseMeta{
			Usage: &schema.TokenUsage{
				PromptTokens:     100,
				CompletionTokens: 50,
				TotalTokens:      150,
			},
		},
	}, nil
}

func (m *fakeChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, errors.New("stream not implemented in fakeChatModel")
}

func (m *fakeChatModel) BindTools(_ []*schema.ToolInfo) error { return nil }

type fakeCoreAgentClient struct {
	agentv1.InternalAgentCoreServiceClient
	mu    sync.Mutex
	calls []*agentv1.RecordLlmCallRequest
}

func (c *fakeCoreAgentClient) RecordLlmCall(_ context.Context, in *agentv1.RecordLlmCallRequest, _ ...grpc.CallOption) (*agentv1.RecordLlmCallResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, in)
	return &agentv1.RecordLlmCallResponse{}, nil
}

type fakeAuthoringCoreClient struct {
	agentv1.InternalAuthoringServiceClient
	mu        sync.Mutex
	claimResp *agentv1.ClaimAuthoringJobResponse
	claimErr  error
	progress  []string
	completed *agentv1.CompleteAuthoringJobRequest
}

func (c *fakeAuthoringCoreClient) ClaimAuthoringJob(_ context.Context, _ *agentv1.ClaimAuthoringJobRequest, _ ...grpc.CallOption) (*agentv1.ClaimAuthoringJobResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.claimResp, c.claimErr
}

func (c *fakeAuthoringCoreClient) UpdateAuthoringProgress(_ context.Context, in *agentv1.UpdateAuthoringProgressRequest, _ ...grpc.CallOption) (*agentv1.UpdateAuthoringProgressResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.progress = append(c.progress, in.GetCurrentStage())
	return &agentv1.UpdateAuthoringProgressResponse{}, nil
}

func (c *fakeAuthoringCoreClient) CompleteAuthoringJob(_ context.Context, in *agentv1.CompleteAuthoringJobRequest, _ ...grpc.CallOption) (*agentv1.CompleteAuthoringJobResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.completed = in
	return &agentv1.CompleteAuthoringJobResponse{}, nil
}

type fakeProgram struct {
	runFn func(input string) judge.Result
}

func (p *fakeProgram) Run(_ context.Context, input string, _ time.Duration, _ int64) (judge.Result, error) {
	return p.runFn(input), nil
}

func (p *fakeProgram) Close(_ context.Context) {}

type fakeSandbox struct {
	compileFn func(language, source string) (agent.Program, judge.Result, error)
	executeFn func(source, input string) (judge.Result, error)
	judgeFn   func(req judge.Request) (judge.Report, error)
}

func (s *fakeSandbox) Compile(_ context.Context, language, source, _ string) (agent.Program, judge.Result, error) {
	return s.compileFn(language, source)
}

func (s *fakeSandbox) Execute(_ context.Context, source, input string, _ time.Duration, _ int64) (judge.Result, error) {
	return s.executeFn(source, input)
}

func (s *fakeSandbox) Judge(_ context.Context, req judge.Request) (judge.Report, error) {
	return s.judgeFn(req)
}

func sampleContractJSON() string {
	b, _ := json.Marshal(contractOutput{
		Slug:          "Sum Array Elements!",
		Title:         "数组元素求和",
		Difficulty:    1,
		Tags:          []string{"数组"},
		StatementMD:   "## 题目描述\n给定 $n$ 个整数，求它们的和。\n## 输入格式\n第一行 $n$，第二行 $n$ 个整数。\n## 输出格式\n输出总和。\n## 数据范围\n$1 \\le n \\le 10^5$",
		InputFormat:   "n + n ints",
		OutputFormat:  "sum",
		Constraints:   "1 <= n <= 10^5",
		EdgeRules:     "n >= 1",
		TimeLimitMS:   2000,
		MemoryLimitKB: 65536,
	})
	return string(b)
}

func sampleSolutionsJSON(optimalMarker string) string {
	b, _ := json.Marshal(solutionsOutput{
		BrutePython: "print('brute')",
		OptimalGo:   optimalMarker,
		Notes:       "O(n)",
	})
	return string(b)
}

func sampleCasesJSON() string {
	b, _ := json.Marshal(casesOutput{
		SampleInputs:    []string{"2\n1 2\n", "3\n-1 0 5\n"},
		EdgeInputs:      []string{"1\n0\n"},
		GeneratorPython: "import sys; print(sys.stdin.read().strip())",
	})
	return string(b)
}

func sampleBlindJSON() string {
	b, _ := json.Marshal(blindSolveOutput{
		Language: "go",
		Source:   "package main\nfunc main(){}\n",
	})
	return string(b)
}

func sumInputAnswer(input string) string {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return "0\n"
	}
	if fields[0] == "small" || fields[0] == "large" {
		return "42\n"
	}
	return fmt.Sprintf("%d\n", len(fields))
}

func TestPipelineHappyPathReadyForReview(t *testing.T) {
	coreAgent := &fakeCoreAgentClient{}
	coreAuthoring := &fakeAuthoringCoreClient{}

	authorLLM := &fakeChatModel{
		handler: func(call int, _ []*schema.Message) (string, error) {
			switch call {
			case 1:
				return sampleContractJSON(), nil
			case 2:
				return sampleSolutionsJSON("GOOD_OPT"), nil
			case 3:
				return sampleCasesJSON(), nil
			default:
				return "", fmt.Errorf("unexpected author call %d", call)
			}
		},
	}
	blindLLM := &fakeChatModel{
		handler: func(call int, msgs []*schema.Message) (string, error) {
			// 确认盲解只看到脱敏题面与样例，不泄露题名和原始 prompt。
			userPrompt := msgs[1].Content
			if strings.Contains(userPrompt, "数组元素求和") {
				t.Errorf("blind prompt leaked problem title: %s", userPrompt)
			}
			if strings.Contains(userPrompt, "GOOD_OPT") {
				t.Errorf("blind prompt leaked reference solution")
			}
			return sampleBlindJSON(), nil
		},
	}

	sb := &fakeSandbox{
		executeFn: func(_, input string) (judge.Result, error) {
			return judge.Result{Verdict: "OK", Stdout: strings.TrimSpace(input) + "\n"}, nil
		},
		compileFn: func(language, _ string) (agent.Program, judge.Result, error) {
			return &fakeProgram{runFn: func(input string) judge.Result {
				return judge.Result{Verdict: "OK", Stdout: sumInputAnswer(input), Time: 12 * time.Millisecond}
			}}, judge.Result{Verdict: "OK"}, nil
		},
		judgeFn: func(req judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "AC", PassedCases: int32(len(req.Cases)), TotalCases: int32(len(req.Cases)), TimeMS: 15}, nil
		},
	}

	p, err := NewPipeline(coreAgent, coreAuthoring, sb, authorLLM, blindLLM, Config{
		ModelName:       "test-author",
		BlindModelName:  "test-blind",
		MaxRepairRounds: 2,
		TotalTimeout:    30 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewPipeline: %v", err)
	}

	st, err := p.Run(context.Background(), &agentv1.AuthoringJob{
		Id:         "job-1",
		Prompt:     "出一道数组求和入门题",
		Difficulty: problemv1.Difficulty_DIFFICULTY_EASY,
		CreatedBy:  "admin-1",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.FinalStatus != "ready_for_review" {
		t.Fatalf("expected ready_for_review, got %q (err=%q)", st.FinalStatus, st.FinalError)
	}
	if !st.S4Passed || !st.S6BlindPassed {
		t.Fatalf("expected S4 and S6 passed, got s4=%v s6=%v", st.S4Passed, st.S6BlindPassed)
	}
	// 2 samples + 1 edge + 4 small = 7 small matched, 2 large passed
	if st.SmallCasesMatched != 7 || st.LargeCasesPassed != 2 {
		t.Fatalf("unexpected case counts: small=%d large=%d", st.SmallCasesMatched, st.LargeCasesPassed)
	}
	draft := st.buildDraft()
	if draft.GetSlug() != "sum-array-elements" {
		t.Fatalf("unexpected sanitized slug: %q", draft.GetSlug())
	}
	if len(draft.GetSamples()) != 2 || len(draft.GetEdgeCases()) != 1 || len(draft.GetHiddenCases()) != 6 {
		t.Fatalf("unexpected draft case counts: samples=%d edge=%d hidden=%d", len(draft.GetSamples()), len(draft.GetEdgeCases()), len(draft.GetHiddenCases()))
	}
	if len(coreAgent.calls) != 4 {
		t.Fatalf("expected 4 LLM ledger calls, got %d", len(coreAgent.calls))
	}
	if st.TotalTokens != 600 {
		t.Fatalf("expected 600 total tokens, got %d", st.TotalTokens)
	}
}

func TestPipelineRepairLoopRecoversFromS4Mismatch(t *testing.T) {
	authorLLM := &fakeChatModel{
		handler: func(call int, msgs []*schema.Message) (string, error) {
			switch call {
			case 1:
				return sampleContractJSON(), nil
			case 2:
				return sampleSolutionsJSON("BUGGY_OPT"), nil
			case 3:
				return sampleCasesJSON(), nil
			case 4:
				// 定向修复：S4 双解不一致直接回到 S2，且携带上次出错的 Go 代码，不再重跑 S1 和 S3。
				if !strings.Contains(msgs[1].Content, "双解对拍") || !strings.Contains(msgs[1].Content, "BUGGY_OPT") {
					t.Errorf("round 1 S2 missing S4 failure feedback or previous code: %s", msgs[1].Content)
				}
				return sampleSolutionsJSON("FIXED_OPT"), nil
			default:
				return "", fmt.Errorf("unexpected call %d (expected surgical repair to skip S1/S3)", call)
			}
		},
	}
	blindLLM := &fakeChatModel{
		handler: func(_ int, _ []*schema.Message) (string, error) {
			return sampleBlindJSON(), nil
		},
	}

	sb := &fakeSandbox{
		executeFn: func(_, input string) (judge.Result, error) {
			return judge.Result{Verdict: "OK", Stdout: strings.TrimSpace(input) + "\n"}, nil
		},
		compileFn: func(language, source string) (agent.Program, judge.Result, error) {
			return &fakeProgram{runFn: func(input string) judge.Result {
				if language == "go" && source == "BUGGY_OPT" {
					return judge.Result{Verdict: "OK", Stdout: "wrong\n"}
				}
				return judge.Result{Verdict: "OK", Stdout: sumInputAnswer(input)}
			}}, judge.Result{Verdict: "OK"}, nil
		},
		judgeFn: func(req judge.Request) (judge.Report, error) {
			return judge.Report{Verdict: "AC", PassedCases: int32(len(req.Cases)), TotalCases: int32(len(req.Cases))}, nil
		},
	}

	p, err := NewPipeline(nil, nil, sb, authorLLM, blindLLM, Config{MaxRepairRounds: 2})
	if err != nil {
		t.Fatalf("NewPipeline: %v", err)
	}
	st, err := p.Run(context.Background(), &agentv1.AuthoringJob{Id: "job-repair", Prompt: "test"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.FinalStatus != "ready_for_review" || st.RepairRound != 1 {
		t.Fatalf("expected ready_for_review after 1 repair round, got status=%q rounds=%d", st.FinalStatus, st.RepairRound)
	}
	if authorLLM.calls != 4 {
		t.Fatalf("expected 4 author LLM calls with surgical S2 repair, got %d", authorLLM.calls)
	}
}

func TestPipelineSurgicalRepairS3AndPresetSlug(t *testing.T) {
	t.Run("S3 generator OLE repairs S3 directly without rerunning S1/S2", func(t *testing.T) {
		authorLLM := &fakeChatModel{
			handler: func(call int, msgs []*schema.Message) (string, error) {
				switch call {
				case 1:
					return sampleContractJSON(), nil
				case 2:
					return sampleSolutionsJSON("GOOD_OPT"), nil
				case 3:
					b, _ := json.Marshal(casesOutput{
						SampleInputs:    []string{"2\n1 2\n"},
						EdgeInputs:      []string{"1\n0\n"},
						GeneratorPython: "GEN_V1_OLE",
					})
					return string(b), nil
				case 4:
					if !strings.Contains(msgs[1].Content, "GEN_V1_OLE") || !strings.Contains(msgs[1].Content, "OLE") {
						t.Errorf("round 1 S3 missing previous generator or OLE detail: %s", msgs[1].Content)
					}
					b, _ := json.Marshal(casesOutput{
						SampleInputs:    []string{"2\n1 2\n"},
						EdgeInputs:      []string{"1\n0\n"},
						GeneratorPython: "GEN_V2_OK",
					})
					return string(b), nil
				default:
					return "", fmt.Errorf("unexpected call %d", call)
				}
			},
		}
		blindLLM := &fakeChatModel{handler: func(_ int, _ []*schema.Message) (string, error) { return sampleBlindJSON(), nil }}
		sb := &fakeSandbox{
			executeFn: func(source, input string) (judge.Result, error) {
				if source == "GEN_V1_OLE" && strings.HasPrefix(input, "large") {
					return judge.Result{Verdict: "OLE"}, nil
				}
				return judge.Result{Verdict: "OK", Stdout: strings.TrimSpace(input) + "\n"}, nil
			},
			compileFn: func(_, _ string) (agent.Program, judge.Result, error) {
				return &fakeProgram{runFn: func(input string) judge.Result {
					return judge.Result{Verdict: "OK", Stdout: sumInputAnswer(input)}
				}}, judge.Result{Verdict: "OK"}, nil
			},
			judgeFn: func(req judge.Request) (judge.Report, error) {
				return judge.Report{Verdict: "AC", PassedCases: int32(len(req.Cases)), TotalCases: int32(len(req.Cases))}, nil
			},
		}

		p, err := NewPipeline(nil, nil, sb, authorLLM, blindLLM, Config{MaxRepairRounds: 2})
		if err != nil {
			t.Fatalf("NewPipeline: %v", err)
		}
		st, err := p.Run(context.Background(), &agentv1.AuthoringJob{
			Id:         "job-s3-repair",
			Prompt:     "test",
			ExtraNotes: "preset_slug: linked-list-cycle-ii\n注意环入口下标",
		})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if st.FinalStatus != "ready_for_review" || st.RepairRound != 1 || authorLLM.calls != 4 {
			t.Fatalf("unexpected state: status=%q round=%d calls=%d", st.FinalStatus, st.RepairRound, authorLLM.calls)
		}
		if st.buildDraft().GetSlug() != "linked-list-cycle-ii" {
			t.Fatalf("expected preset slug linked-list-cycle-ii, got %q", st.buildDraft().GetSlug())
		}
	})

	t.Run("S4 Python brute TLE routes to S3 to shrink cases", func(t *testing.T) {
		authorLLM := &fakeChatModel{
			handler: func(call int, _ []*schema.Message) (string, error) {
				switch call {
				case 1:
					return sampleContractJSON(), nil
				case 2:
					return sampleSolutionsJSON("GOOD_OPT"), nil
				case 3:
					b, _ := json.Marshal(casesOutput{
						SampleInputs:    []string{"2\n1 2\n"},
						EdgeInputs:      []string{"BIG_EDGE\n"},
						GeneratorPython: "GEN_V1",
					})
					return string(b), nil
				case 4:
					b, _ := json.Marshal(casesOutput{
						SampleInputs:    []string{"2\n1 2\n"},
						EdgeInputs:      []string{"1\n0\n"},
						GeneratorPython: "GEN_V2",
					})
					return string(b), nil
				default:
					return "", fmt.Errorf("unexpected call %d", call)
				}
			},
		}
		blindLLM := &fakeChatModel{handler: func(_ int, _ []*schema.Message) (string, error) { return sampleBlindJSON(), nil }}
		sb := &fakeSandbox{
			executeFn: func(_, input string) (judge.Result, error) {
				return judge.Result{Verdict: "OK", Stdout: strings.TrimSpace(input) + "\n"}, nil
			},
			compileFn: func(language, _ string) (agent.Program, judge.Result, error) {
				return &fakeProgram{runFn: func(input string) judge.Result {
					if language == "python" && strings.Contains(input, "BIG_EDGE") {
						return judge.Result{Verdict: "TLE"}
					}
					return judge.Result{Verdict: "OK", Stdout: sumInputAnswer(input)}
				}}, judge.Result{Verdict: "OK"}, nil
			},
			judgeFn: func(req judge.Request) (judge.Report, error) {
				return judge.Report{Verdict: "AC", PassedCases: int32(len(req.Cases)), TotalCases: int32(len(req.Cases))}, nil
			},
		}

		p, err := NewPipeline(nil, nil, sb, authorLLM, blindLLM, Config{MaxRepairRounds: 2})
		if err != nil {
			t.Fatalf("NewPipeline: %v", err)
		}
		st, err := p.Run(context.Background(), &agentv1.AuthoringJob{Id: "job-tle-repair", Prompt: "test"})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if st.FinalStatus != "ready_for_review" || st.RepairRound != 1 || authorLLM.calls != 4 {
			t.Fatalf("unexpected state: status=%q round=%d calls=%d", st.FinalStatus, st.RepairRound, authorLLM.calls)
		}
	})
}

func TestPipelineExhaustedS4FailsAndExhaustedS6NeedsReview(t *testing.T) {
	t.Run("S4 exhausted -> failed", func(t *testing.T) {
		authorLLM := &fakeChatModel{
			handler: func(call int, _ []*schema.Message) (string, error) {
				switch call {
				case 1:
					return sampleContractJSON(), nil
				case 3:
					return sampleCasesJSON(), nil
				default:
					// call 2 (round 0 S2), call 4 (round 1 surgical S2), call 5 (round 2 surgical S2)
					return sampleSolutionsJSON("BUGGY_OPT"), nil
				}
			},
		}
		sb := &fakeSandbox{
			executeFn: func(_, input string) (judge.Result, error) {
				return judge.Result{Verdict: "OK", Stdout: strings.TrimSpace(input) + "\n"}, nil
			},
			compileFn: func(language, _ string) (agent.Program, judge.Result, error) {
				return &fakeProgram{runFn: func(_ string) judge.Result {
					if language == "go" {
						return judge.Result{Verdict: "OK", Stdout: "1\n"}
					}
					return judge.Result{Verdict: "OK", Stdout: "2\n"}
				}}, judge.Result{Verdict: "OK"}, nil
			},
		}

		p, err := NewPipeline(nil, nil, sb, authorLLM, authorLLM, Config{MaxRepairRounds: 2})
		if err != nil {
			t.Fatalf("NewPipeline: %v", err)
		}
		st, err := p.Run(context.Background(), &agentv1.AuthoringJob{Id: "job-fail", Prompt: "test"})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if st.FinalStatus != "failed" || st.RepairRound != 2 {
			t.Fatalf("expected failed at round 2, got status=%q round=%d", st.FinalStatus, st.RepairRound)
		}
		if !strings.Contains(st.FinalError, "双解对拍") {
			t.Fatalf("expected S4 mismatch detail, got %q", st.FinalError)
		}
	})

	t.Run("S4 pass + S6 exhausted -> needs_review", func(t *testing.T) {
		authorLLM := &fakeChatModel{
			handler: func(call int, _ []*schema.Message) (string, error) {
				switch (call - 1) % 3 {
				case 0:
					return sampleContractJSON(), nil
				case 1:
					return sampleSolutionsJSON("GOOD_OPT"), nil
				default:
					return sampleCasesJSON(), nil
				}
			},
		}
		blindLLM := &fakeChatModel{
			handler: func(_ int, _ []*schema.Message) (string, error) {
				return sampleBlindJSON(), nil
			},
		}
		sb := &fakeSandbox{
			executeFn: func(_, input string) (judge.Result, error) {
				return judge.Result{Verdict: "OK", Stdout: strings.TrimSpace(input) + "\n"}, nil
			},
			compileFn: func(_, _ string) (agent.Program, judge.Result, error) {
				return &fakeProgram{runFn: func(input string) judge.Result {
					return judge.Result{Verdict: "OK", Stdout: sumInputAnswer(input)}
				}}, judge.Result{Verdict: "OK"}, nil
			},
			judgeFn: func(req judge.Request) (judge.Report, error) {
				return judge.Report{
					Verdict:     "WA",
					PassedCases: 1,
					TotalCases:  int32(len(req.Cases)),
					FailedCase:  &judge.FailedCase{Kind: "edge", Ordinal: 1, Input: "1\n0\n", Expected: "2\n", Actual: "0\n"},
				}, nil
			},
		}

		p, err := NewPipeline(nil, nil, sb, authorLLM, blindLLM, Config{MaxRepairRounds: 2})
		if err != nil {
			t.Fatalf("NewPipeline: %v", err)
		}
		st, err := p.Run(context.Background(), &agentv1.AuthoringJob{Id: "job-review", Prompt: "test"})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if st.FinalStatus != "needs_review" || !st.S4Passed || st.S6BlindPassed || st.RepairRound != 2 {
			t.Fatalf("expected needs_review (s4=true, s6=false, round=2), got status=%q s4=%v s6=%v round=%d",
				st.FinalStatus, st.S4Passed, st.S6BlindPassed, st.RepairRound)
		}
		if st.S6BlindVerdict != "WA" {
			t.Fatalf("expected WA verdict, got %q", st.S6BlindVerdict)
		}
	})
}

func TestWorkerProcessMessageAndDeadLetter(t *testing.T) {
	t.Run("malformed body rejected", func(t *testing.T) {
		w := NewWorker(&fakeAuthoringCoreClient{}, nil)
		if got := w.ProcessMessage(context.Background(), []byte("not-json")); got != agentqueue.OutcomeReject {
			t.Fatalf("expected reject, got %v", got)
		}
	})

	t.Run("already terminal job idempotently acked", func(t *testing.T) {
		fc := &fakeAuthoringCoreClient{
			claimResp: &agentv1.ClaimAuthoringJobResponse{Claimed: false},
		}
		w := NewWorker(fc, nil)
		if got := w.ProcessMessage(context.Background(), []byte(`{"job_id":"job-1"}`)); got != agentqueue.OutcomeAck {
			t.Fatalf("expected ack, got %v", got)
		}
		if fc.completed != nil {
			t.Fatalf("did not expect CompleteAuthoringJob call")
		}
	})

	t.Run("dead letter marks failed", func(t *testing.T) {
		fc := &fakeAuthoringCoreClient{}
		w := NewWorker(fc, nil)
		if got := w.ProcessDeadLetter(context.Background(), []byte(`{"job_id":"job-dlq"}`)); got != agentqueue.OutcomeAck {
			t.Fatalf("expected ack, got %v", got)
		}
		if fc.completed == nil || fc.completed.GetStatus() != "failed" || fc.completed.GetId() != "job-dlq" {
			t.Fatalf("unexpected dead letter completion: %+v", fc.completed)
		}
	})
}

// TestPipelineRealGoJudge 仅在设置 LEETGO_TEST_GO_JUDGE 时运行，验证真实 go-judge 沙箱的生成器、双解对拍与盲解判题。
func TestPipelineRealGoJudge(t *testing.T) {
	addr := strings.TrimSpace(os.Getenv("LEETGO_TEST_GO_JUDGE"))
	if addr == "" {
		t.Skip("set LEETGO_TEST_GO_JUDGE (e.g. 127.0.0.1:5051) to run real go-judge authoring test")
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial go-judge: %v", err)
	}
	defer conn.Close()

	runner := judge.NewRunnerWithSlots(conn, os.Getenv("GO_JUDGE_TOKEN"), "/usr/bin/python3", 2)

	brutePy := `import sys
data = list(map(int, sys.stdin.read().split()))
n = data[0]
arr = data[1:1+n]
ans = 0
for x in arr:
    ans += x
print(ans)
`
	optimalGo := `package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	var sum int64
	for i := 0; i < n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		sum += x
	}
	fmt.Println(sum)
}
`
	genPy := `import random, sys
mode, seed_s = sys.stdin.read().split()
rng = random.Random(int(seed_s))
if mode == "small":
    n = rng.randint(5, 15)
else:
    n = 2000
arr = [rng.randint(-100000, 100000) for _ in range(n)]
print(n)
print(" ".join(map(str, arr)))
`

	authorLLM := &fakeChatModel{
		handler: func(call int, _ []*schema.Message) (string, error) {
			switch call {
			case 1:
				return sampleContractJSON(), nil
			case 2:
				b, _ := json.Marshal(solutionsOutput{BrutePython: brutePy, OptimalGo: optimalGo})
				return string(b), nil
			case 3:
				b, _ := json.Marshal(casesOutput{
					SampleInputs:    []string{"3\n1 2 3\n", "2\n-5 10\n"},
					EdgeInputs:      []string{"1\n0\n", "2\n1000000000 1000000000\n"},
					GeneratorPython: genPy,
				})
				return string(b), nil
			default:
				return "", fmt.Errorf("unexpected call %d", call)
			}
		},
	}
	blindLLM := &fakeChatModel{
		handler: func(_ int, _ []*schema.Message) (string, error) {
			b, _ := json.Marshal(blindSolveOutput{Language: "go", Source: optimalGo})
			return string(b), nil
		},
	}

	p, err := NewPipeline(nil, nil, NewJudgeSandbox(runner), authorLLM, blindLLM, Config{
		ModelName:       "stub",
		MaxRepairRounds: 1,
		TotalTimeout:    60 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewPipeline: %v", err)
	}
	st, err := p.Run(context.Background(), &agentv1.AuthoringJob{Id: "job-real-judge", Prompt: "数组求和"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if st.FinalStatus != "ready_for_review" {
		t.Fatalf("expected ready_for_review, got %q (error=%q, s6=%q)", st.FinalStatus, st.FinalError, st.S6BlindDetail)
	}
	if got := strings.TrimSpace(st.VerifiedSamples[0].GetExpectedOutput()); got != "6" {
		t.Fatalf("expected sample[0] output 6, got %q", got)
	}
	if got := strings.TrimSpace(st.VerifiedEdge[1].GetExpectedOutput()); got != "2000000000" {
		t.Fatalf("expected edge[1] output 2000000000, got %q", got)
	}
}

// TestPipelineLiveLLM 仅在显式开启 LEETGO_TEST_LIVE_LLM=1 且提供真实模型与 go-judge 时运行，用于手工端到端冒烟验证。
func TestPipelineLiveLLM(t *testing.T) {
	if os.Getenv("LEETGO_TEST_LIVE_LLM") != "1" {
		t.Skip("set LEETGO_TEST_LIVE_LLM=1 with LLM_API_KEY and LEETGO_TEST_GO_JUDGE to run live authoring smoke test")
	}
	apiKey := strings.TrimSpace(os.Getenv("LLM_API_KEY"))
	baseURL := strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
	modelName := strings.TrimSpace(os.Getenv("LLM_MODEL"))
	judgeAddr := strings.TrimSpace(os.Getenv("LEETGO_TEST_GO_JUDGE"))
	if apiKey == "" || judgeAddr == "" {
		t.Skip("LLM_API_KEY and LEETGO_TEST_GO_JUDGE are required")
	}
	if modelName == "" {
		modelName = "gpt-4o-mini"
	}

	cm, err := openai.NewChatModel(context.Background(), &openai.ChatModelConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   modelName,
		Timeout: 180 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewChatModel: %v", err)
	}

	conn, err := grpc.NewClient(judgeAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial go-judge: %v", err)
	}
	defer conn.Close()

	runner := judge.NewRunnerWithSlots(conn, os.Getenv("GO_JUDGE_TOKEN"), "/usr/bin/python3", 2)
	p, err := NewPipeline(nil, nil, NewJudgeSandbox(runner), cm, cm, Config{
		ModelName:       modelName,
		BlindModelName:  modelName,
		MaxRepairRounds: 2,
		TotalTimeout:    4 * time.Minute,
	})
	if err != nil {
		t.Fatalf("NewPipeline: %v", err)
	}

	st, err := p.Run(context.Background(), &agentv1.AuthoringJob{
		Id:         "live-smoke-1",
		Prompt:     "滑动窗口求长度恰好为 k 的连续子数组最大和",
		Difficulty: problemv1.Difficulty_DIFFICULTY_EASY,
		Tags:       []string{"滑动窗口", "数组"},
		ExtraNotes: "数组元素可包含负数，注意 64 位整数；数据规模 n <= 10^5",
	})
	if err != nil {
		t.Fatalf("live Run: %v", err)
	}
	t.Logf("status=%s rounds=%d tokens=%d s4=%v(small=%d,large=%d,max_ms=%d,bytes=%d) s6=%v(%s: %s)",
		st.FinalStatus, st.RepairRound, st.TotalTokens,
		st.S4Passed, st.SmallCasesMatched, st.LargeCasesPassed, st.OptimalMaxTimeMS, st.TotalCaseBytes,
		st.S6BlindPassed, st.S6BlindVerdict, st.S6BlindDetail)
	for _, lg := range st.Stages {
		t.Logf("  [R%d] %-14s %-6s %5dms %s", lg.GetRound(), lg.GetStage(), lg.GetStatus(), lg.GetDurationMs(), lg.GetDetail())
	}
	if st.FinalStatus != "ready_for_review" && st.FinalStatus != "needs_review" {
		t.Fatalf("live authoring failed: status=%s err=%s", st.FinalStatus, st.FinalError)
	}
}

func TestS4RejectsInvalidOutput(t *testing.T) {
	for _, tc := range []struct{ lang, input string }{{"go", "small"}, {"python", "small"}, {"go", "large"}} {
		t.Run(tc.lang+"-"+tc.input, func(t *testing.T) {
			sb := &fakeSandbox{compileFn: func(lang, _ string) (agent.Program, judge.Result, error) {
				return &fakeProgram{runFn: func(input string) judge.Result {
					out := "�"
					if lang == tc.lang && input == tc.input {
						out = "\xff"
					}
					return judge.Result{Verdict: "OK", Stdout: out}
				}}, judge.Result{Verdict: "OK"}, nil
			}}
			p := &Pipeline{sandbox: sb}
			st, err := p.runS4Verify(t.Context(), &PipelineState{Contract: &contractOutput{}, Solutions: &solutionsOutput{}, RawCases: &casesOutput{SampleInputs: []string{"small"}}, LargeGenInputs: []string{"large"}})
			if err != nil {
				t.Fatal(err)
			}
			if st.S4Passed || st.FailureStage != nodeS4Verify || !strings.Contains(st.FailureDetail, "UTF-8") || len(st.VerifiedHidden) != 0 {
				t.Fatalf("invalid output not rejected: %+v", st)
			}
		})
	}
}
