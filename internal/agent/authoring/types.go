package authoring

import (
	"context"
	"log/slog"
	"time"

	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/agent"
	"github.com/hualinli/leetgo/internal/judge"
)

const (
	MaxCombinedCaseBytes = 2500 << 10 // 留足余量低于 core 的 3 MiB 上限
	MaxSingleGenBytes    = 256 << 10
	MaxSingleOutputBytes = 60 << 10 // 低于 go-judge 64 KiB outputLimit，防止合法用例触发 OLE
)

// Config 控制自动化出题流水线的回环次数与超时上限。
type Config struct {
	ModelName       string
	BlindModelName  string
	MaxRepairRounds int
	TotalTimeout    time.Duration
}

func (c Config) withDefaults() Config {
	if c.MaxRepairRounds <= 0 {
		c.MaxRepairRounds = 2
	}
	if c.TotalTimeout <= 0 {
		c.TotalTimeout = 5 * time.Minute
	}
	if c.ModelName == "" {
		c.ModelName = "unknown"
	}
	if c.BlindModelName == "" {
		c.BlindModelName = c.ModelName
	}
	return c
}

// Sandbox 抽象出题流水线需要的全部沙箱能力（编译复用、Python 生成器执行、全量判题）。
type Sandbox interface {
	agent.SandboxRunner
	Execute(ctx context.Context, source, input string, cpu time.Duration, memory int64) (judge.Result, error)
	Judge(ctx context.Context, req judge.Request) (judge.Report, error)
}

// JudgeSandbox 将 *judge.Runner 适配为 authoring.Sandbox。
type JudgeSandbox struct {
	runner *judge.Runner
}

func NewJudgeSandbox(runner *judge.Runner) *JudgeSandbox {
	return &JudgeSandbox{runner: runner}
}

func (s *JudgeSandbox) Compile(ctx context.Context, language, source, driver string) (agent.Program, judge.Result, error) {
	return s.runner.Compile(ctx, language, source, driver)
}

func (s *JudgeSandbox) Execute(ctx context.Context, source, input string, cpu time.Duration, memory int64) (judge.Result, error) {
	return s.runner.Execute(ctx, source, input, cpu, memory)
}

func (s *JudgeSandbox) Judge(ctx context.Context, req judge.Request) (judge.Report, error) {
	return s.runner.Judge(ctx, req)
}

type contractOutput struct {
	Slug          string   `json:"slug"`
	Title         string   `json:"title"`
	Difficulty    int32    `json:"difficulty"`
	Tags          []string `json:"tags"`
	Archetype     string   `json:"archetype,omitempty"`
	BruteMaxN     int32    `json:"brute_max_n,omitempty"`
	StatementMD   string   `json:"statement_md"`
	InputFormat   string   `json:"input_format"`
	OutputFormat  string   `json:"output_format"`
	Constraints   string   `json:"constraints"`
	EdgeRules     string   `json:"edge_rules"`
	TimeLimitMS   int32    `json:"time_limit_ms"`
	MemoryLimitKB int32    `json:"memory_limit_kb"`
}

type solutionsOutput struct {
	BrutePython   string `json:"brute_python"`
	OptimalGo     string `json:"optimal_go"`
	OptimalPython string `json:"optimal_python,omitempty"`
	FunctionPy    string `json:"function_python,omitempty"`
	FunctionGo    string `json:"function_go,omitempty"`
	Notes         string `json:"notes,omitempty"`
}

type dualModeArtifacts struct {
	Templates map[string]string
	Drivers   map[string]string
}

type oneShotOutput struct {
	Slug           string            `json:"slug"`
	Title          string            `json:"title"`
	Difficulty     int32             `json:"difficulty"`
	Tags           []string          `json:"tags"`
	Archetype      string            `json:"archetype,omitempty"`
	StatementMD    string            `json:"statement_md"`
	InputFormat    string            `json:"input_format"`
	OutputFormat   string            `json:"output_format"`
	Constraints    string            `json:"constraints"`
	EdgeRules      string            `json:"edge_rules"`
	TimeLimitMS    int32             `json:"time_limit_ms"`
	MemoryLimitKB  int32             `json:"memory_limit_kb"`
	OptimalGo      string            `json:"optimal_go"`
	OptimalPython  string            `json:"optimal_python"`
	SampleInputs   []string          `json:"sample_inputs"`
	EdgeInputs     []string          `json:"edge_inputs"`
	GeneratorPy    string            `json:"generator_python,omitempty"`
	Templates      map[string]string `json:"templates,omitempty"`
	Drivers        map[string]string `json:"drivers,omitempty"`
	FunctionPython string            `json:"function_python,omitempty"`
	FunctionGo     string            `json:"function_go,omitempty"`
	Hints          map[string]string `json:"hints,omitempty"`
}

type mutantSpec struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Source   string `json:"source"`
}

type mutationGenerateOutput struct {
	Mutants []mutantSpec `json:"mutants"`
}

type mutationKillerOutput struct {
	KillerInputs []string `json:"killer_inputs"`
}

type casesOutput struct {
	SampleInputs    []string `json:"sample_inputs"`
	EdgeInputs      []string `json:"edge_inputs"`
	GeneratorPython string   `json:"generator_python"`
}

type blindSolveOutput struct {
	Language string `json:"language"`
	Source   string `json:"source"`
}

// PipelineState 在 Eino compose.Graph 各节点间流转，携带契约、双解、用例、验证报告与回环错误上下文。
type PipelineState struct {
	Job *agentv1.AuthoringJob

	GenerationMode     string
	DualMode           bool
	EnableMutationTest bool

	StartedAt         time.Time
	RepairRound       int32
	RepairTarget      string
	ReuseCases        bool
	FailureStage      string
	FailureDetail     string
	LastFailureStage  string
	LastFailureDetail string

	Contract    *contractOutput
	ContractRaw string
	Solutions   *solutionsOutput
	RawCases    *casesOutput
	DualModeArt *dualModeArtifacts
	Hints       map[int32]string

	SmallGenInputs []string
	LargeGenInputs []string

	VerifiedSamples []*problemv1.Sample
	VerifiedHidden  []*problemv1.Sample
	VerifiedEdge    []*problemv1.Sample

	S4Passed          bool
	DualModeVerified  bool
	SmallCasesMatched int32
	LargeCasesPassed  int32
	OptimalMaxTimeMS  int32
	TotalCaseBytes    int32

	MutationTotal  int32
	MutationKilled int32
	MutationDetail string

	S6BlindPassed  bool
	S6BlindVerdict string
	S6BlindDetail  string

	FinalStatus string
	FinalError  string
	TotalTokens int32
	Stages      []*agentv1.AuthoringStageLog
}

func (s *PipelineState) addStage(stage, status, detail string, started time.Time) {
	durMS := int32(time.Since(started).Milliseconds())
	s.Stages = append(s.Stages, &agentv1.AuthoringStageLog{
		Stage:      stage,
		Round:      s.RepairRound,
		Status:     status,
		DurationMs: durMS,
		Detail:     truncateText(detail, 1024),
	})
	slog.Info("authoring stage", "job_id", s.Job.GetId(), "round", s.RepairRound, "stage", stage, "status", status, "duration_ms", durMS, "detail", truncateText(detail, 200))
}

func (s *PipelineState) buildReport() *agentv1.AuthoringReport {
	return &agentv1.AuthoringReport{
		S4Passed:          s.S4Passed,
		SmallCasesMatched: s.SmallCasesMatched,
		LargeCasesPassed:  s.LargeCasesPassed,
		OptimalMaxTimeMs:  s.OptimalMaxTimeMS,
		TotalCaseBytes:    s.TotalCaseBytes,
		S6BlindPassed:     s.S6BlindPassed,
		S6BlindVerdict:    s.S6BlindVerdict,
		S6BlindDetail:     truncateText(s.S6BlindDetail, 2048),
		RepairRounds:      s.RepairRound,
		TotalTokens:       s.TotalTokens,
		TotalDurationMs:   int32(time.Since(s.StartedAt).Milliseconds()),
		Stages:            s.Stages,
		GenerationMode:    s.GenerationMode,
		DualModeVerified:  s.DualModeVerified,
		MutationTotal:     s.MutationTotal,
		MutationKilled:    s.MutationKilled,
		MutationDetail:    truncateText(s.MutationDetail, 1024),
	}
}

func (s *PipelineState) buildDraft() *agentv1.AuthoringDraft {
	if s.Contract == nil {
		return nil
	}
	modes := []string{"stdin_stdout"}
	draft := &agentv1.AuthoringDraft{
		Slug:          s.Contract.Slug,
		Title:         s.Contract.Title,
		Difficulty:    problemv1.Difficulty(s.Contract.Difficulty),
		Tags:          s.Contract.Tags,
		StatementMd:   s.Contract.StatementMD,
		TimeLimitMs:   s.Contract.TimeLimitMS,
		MemoryLimitKb: s.Contract.MemoryLimitKB,
		Samples:       s.VerifiedSamples,
		HiddenCases:   s.VerifiedHidden,
		EdgeCases:     s.VerifiedEdge,
		ContractJson:  s.ContractRaw,
		Modes:         modes,
		Hints:         s.Hints,
	}
	if s.Solutions != nil {
		draft.OptimalLanguage = "go"
		draft.OptimalSource = s.Solutions.OptimalGo
		draft.OptimalPythonSource = s.Solutions.OptimalPython
		draft.FunctionPythonSource = s.Solutions.FunctionPy
		draft.FunctionGoSource = s.Solutions.FunctionGo
		if s.Solutions.BrutePython != "" {
			draft.BruteLanguage = "python"
			draft.BruteSource = s.Solutions.BrutePython
		}
	}
	if s.DualModeArt != nil && len(s.DualModeArt.Templates) > 0 && len(s.DualModeArt.Drivers) > 0 {
		draft.Modes = []string{"stdin_stdout", "function"}
		draft.Templates = s.DualModeArt.Templates
		draft.Drivers = s.DualModeArt.Drivers
	}
	if s.RawCases != nil {
		draft.GeneratorSource = s.RawCases.GeneratorPython
	}
	return draft
}
