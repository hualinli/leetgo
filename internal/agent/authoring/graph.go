package authoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/judge"
)

const (
	nodeS1Contract   = "s1_contract"
	nodeS2Solutions  = "s2_solutions"
	nodeS3Cases      = "s3_cases"
	nodeS4Verify     = "s4_verify"
	nodeS6BlindSolve = "s6_blind_solve"
	nodeRepair       = "prepare_repair"
	nodeFinalize     = "finalize"
)

var slugSanitizer = regexp.MustCompile(`[^a-z0-9]+`)

// Pipeline 使用 Eino compose.Graph 编排「S1 契约 → S2 双解 → S3 混合用例 → S4 沙箱对拍 → S6 盲解验证 + 最多 2 轮回环修复」。
type Pipeline struct {
	core       agentv1.InternalAgentCoreServiceClient
	authoring  agentv1.InternalAuthoringServiceClient
	sandbox    Sandbox
	authorLLM  model.BaseChatModel
	blindLLM   model.BaseChatModel
	cfg        Config
	compiled   compose.Runnable[*PipelineState, *PipelineState]
}

func NewPipeline(
	core agentv1.InternalAgentCoreServiceClient,
	authoringClient agentv1.InternalAuthoringServiceClient,
	sandbox Sandbox,
	authorLLM model.BaseChatModel,
	blindLLM model.BaseChatModel,
	cfg Config,
) (*Pipeline, error) {
	if blindLLM == nil {
		blindLLM = authorLLM
	}
	p := &Pipeline{
		core:      core,
		authoring: authoringClient,
		sandbox:   sandbox,
		authorLLM: authorLLM,
		blindLLM:  blindLLM,
		cfg:       cfg.withDefaults(),
	}
	runnable, err := p.buildGraph()
	if err != nil {
		return nil, err
	}
	p.compiled = runnable
	return p, nil
}

func (p *Pipeline) buildGraph() (compose.Runnable[*PipelineState, *PipelineState], error) {
	g := compose.NewGraph[*PipelineState, *PipelineState]()

	if err := g.AddLambdaNode(nodeOneShot, compose.InvokableLambda(p.runOneShot)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeS1Contract, compose.InvokableLambda(p.runS1Contract)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeS2Solutions, compose.InvokableLambda(p.runS2Solutions)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeS3Cases, compose.InvokableLambda(p.runS3Cases)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeS4Verify, compose.InvokableLambda(p.runS4Verify)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeS5Mutation, compose.InvokableLambda(p.runS5Mutation)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeS6BlindSolve, compose.InvokableLambda(p.runS6BlindSolve)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeRepair, compose.InvokableLambda(p.runPrepareRepair)); err != nil {
		return nil, err
	}
	if err := g.AddLambdaNode(nodeFinalize, compose.InvokableLambda(p.runFinalize)); err != nil {
		return nil, err
	}

	startBranch := compose.NewGraphBranch(func(_ context.Context, st *PipelineState) (string, error) {
		if st.GenerationMode == "oneshot" {
			return nodeOneShot, nil
		}
		return nodeS1Contract, nil
	}, map[string]bool{
		nodeOneShot:    true,
		nodeS1Contract: true,
	})
	if err := g.AddBranch(compose.START, startBranch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(nodeOneShot, nodeS4Verify); err != nil {
		return nil, err
	}
	if err := g.AddEdge(nodeS1Contract, nodeS2Solutions); err != nil {
		return nil, err
	}
	if err := g.AddEdge(nodeS2Solutions, nodeS3Cases); err != nil {
		return nil, err
	}
	if err := g.AddEdge(nodeS3Cases, nodeS4Verify); err != nil {
		return nil, err
	}

	s4Branch := compose.NewGraphBranch(func(_ context.Context, st *PipelineState) (string, error) {
		if st.S4Passed {
			if st.EnableMutationTest {
				return nodeS5Mutation, nil
			}
			if st.GenerationMode == "oneshot" {
				return nodeFinalize, nil
			}
			return nodeS6BlindSolve, nil
		}
		if int(st.RepairRound) < p.cfg.MaxRepairRounds {
			return nodeRepair, nil
		}
		return nodeFinalize, nil
	}, map[string]bool{
		nodeS5Mutation:   true,
		nodeS6BlindSolve: true,
		nodeRepair:       true,
		nodeFinalize:     true,
	})
	if err := g.AddBranch(nodeS4Verify, s4Branch); err != nil {
		return nil, err
	}

	s5Branch := compose.NewGraphBranch(func(_ context.Context, st *PipelineState) (string, error) {
		if st.GenerationMode == "oneshot" {
			return nodeFinalize, nil
		}
		return nodeS6BlindSolve, nil
	}, map[string]bool{
		nodeS6BlindSolve: true,
		nodeFinalize:     true,
	})
	if err := g.AddBranch(nodeS5Mutation, s5Branch); err != nil {
		return nil, err
	}

	s6Branch := compose.NewGraphBranch(func(_ context.Context, st *PipelineState) (string, error) {
		if st.S6BlindPassed {
			return nodeFinalize, nil
		}
		if int(st.RepairRound) < p.cfg.MaxRepairRounds {
			return nodeRepair, nil
		}
		return nodeFinalize, nil
	}, map[string]bool{
		nodeRepair:   true,
		nodeFinalize: true,
	})
	if err := g.AddBranch(nodeS6BlindSolve, s6Branch); err != nil {
		return nil, err
	}

	repairBranch := compose.NewGraphBranch(func(_ context.Context, st *PipelineState) (string, error) {
		switch st.RepairTarget {
		case nodeOneShot:
			return nodeOneShot, nil
		case nodeS2Solutions:
			return nodeS2Solutions, nil
		case nodeS3Cases:
			return nodeS3Cases, nil
		default:
			return nodeS1Contract, nil
		}
	}, map[string]bool{
		nodeOneShot:     true,
		nodeS1Contract:  true,
		nodeS2Solutions: true,
		nodeS3Cases:     true,
	})
	if err := g.AddBranch(nodeRepair, repairBranch); err != nil {
		return nil, err
	}
	if err := g.AddEdge(nodeFinalize, compose.END); err != nil {
		return nil, err
	}

	return g.Compile(context.Background(), compose.WithMaxRunSteps(40))
}

// Run 执行整条自动化出题流水线并返回最终状态（含草稿、验证报告与分级终态）。
func (p *Pipeline) Run(ctx context.Context, job *agentv1.AuthoringJob) (*PipelineState, error) {
	if p.authorLLM == nil {
		return nil, errors.New("authoring LLM is not configured")
	}
	runCtx, cancel := context.WithTimeout(ctx, p.cfg.TotalTimeout)
	defer cancel()

	genMode, dualMode, enableMutation := parseJobOptions(job.GetExtraNotes())
	state := &PipelineState{
		Job:                job,
		GenerationMode:     genMode,
		DualMode:           dualMode,
		EnableMutationTest: enableMutation,
		StartedAt:          time.Now(),
	}
	return p.compiled.Invoke(runCtx, state)
}

func (p *Pipeline) runS1Contract(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	started := time.Now()
	p.reportProgress(ctx, st, nodeS1Contract)

	raw, err := p.callLLM(ctx, st, p.authorLLM, p.cfg.ModelName, "authoring_s1", s1ContractSystemPrompt(), s1ContractUserPrompt(st))
	if err != nil {
		st.addStage(nodeS1Contract, "error", err.Error(), started)
		return nil, err
	}

	var out contractOutput
	if err := unmarshalJSONObject(raw, &out); err != nil {
		st.FailureStage = nodeS1Contract
		st.FailureDetail = fmt.Sprintf("S1 输出非合法 JSON: %v", err)
		st.addStage(nodeS1Contract, "failed", st.FailureDetail, started)
		return st, nil
	}
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.StatementMD) == "" {
		st.FailureStage = nodeS1Contract
		st.FailureDetail = "S1 缺少 title 或 statement_md"
		st.addStage(nodeS1Contract, "failed", st.FailureDetail, started)
		return st, nil
	}

	if preset := extractPresetSlug(st.Job.GetExtraNotes()); preset != "" {
		out.Slug = sanitizeSlug(preset, st.Job.GetId())
	} else {
		out.Slug = sanitizeSlug(out.Slug, st.Job.GetId())
	}
	if out.Difficulty < 1 || out.Difficulty > 3 {
		out.Difficulty = int32(st.Job.GetDifficulty())
		if out.Difficulty < 1 || out.Difficulty > 3 {
			out.Difficulty = 2
		}
	}
	if out.TimeLimitMS < 500 || out.TimeLimitMS > 5000 {
		out.TimeLimitMS = 2000
	}
	if out.MemoryLimitKB < 32768 || out.MemoryLimitKB > 262144 {
		out.MemoryLimitKB = 65536
	}
	if len(out.Tags) == 0 {
		out.Tags = st.Job.GetTags()
	}
	if strings.TrimSpace(out.Archetype) == "" {
		out.Archetype = "standard"
	}
	if out.BruteMaxN < 4 {
		out.BruteMaxN = 15
	} else if out.BruteMaxN > 200 {
		out.BruteMaxN = 200
	}

	contractRaw, _ := json.Marshal(map[string]any{
		"archetype":     out.Archetype,
		"brute_max_n":   out.BruteMaxN,
		"input_format":  out.InputFormat,
		"output_format": out.OutputFormat,
		"constraints":   out.Constraints,
		"edge_rules":    out.EdgeRules,
	})
	st.Contract = &out
	st.ContractRaw = string(contractRaw)
	st.FailureStage = ""
	st.FailureDetail = ""
	st.addStage(nodeS1Contract, "ok", fmt.Sprintf("slug=%s title=%s", out.Slug, out.Title), started)
	return st, nil
}

func (p *Pipeline) runS2Solutions(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	if st.FailureStage != "" || st.Contract == nil {
		return st, nil
	}
	started := time.Now()
	p.reportProgress(ctx, st, nodeS2Solutions)

	raw, err := p.callLLM(ctx, st, p.authorLLM, p.cfg.ModelName, "authoring_s2", s2SolutionsSystemPrompt(), s2SolutionsUserPrompt(st))
	if err != nil {
		st.addStage(nodeS2Solutions, "error", err.Error(), started)
		return nil, err
	}
	var out solutionsOutput
	if err := unmarshalJSONObject(raw, &out); err != nil {
		st.FailureStage = nodeS2Solutions
		st.FailureDetail = fmt.Sprintf("S2 输出非合法 JSON: %v", err)
		st.addStage(nodeS2Solutions, "failed", st.FailureDetail, started)
		return st, nil
	}
	if strings.TrimSpace(out.BrutePython) == "" || strings.TrimSpace(out.OptimalGo) == "" {
		st.FailureStage = nodeS2Solutions
		st.FailureDetail = "S2 缺少 brute_python 或 optimal_go 源码"
		st.addStage(nodeS2Solutions, "failed", st.FailureDetail, started)
		return st, nil
	}
	st.Solutions = &out
	st.addStage(nodeS2Solutions, "ok", fmt.Sprintf("brute=%dB optimal=%dB", len(out.BrutePython), len(out.OptimalGo)), started)
	return st, nil
}

func (p *Pipeline) runS3Cases(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	if st.FailureStage != "" || st.Contract == nil || st.Solutions == nil {
		return st, nil
	}
	started := time.Now()
	// 当仅定向修复 S2 代码时，直接复用已生成通过自检的测试数据进入 S4 对拍，省去冗余生成开销。
	if st.ReuseCases && st.RawCases != nil && len(st.SmallGenInputs) > 0 && len(st.LargeGenInputs) > 0 {
		st.ReuseCases = false
		st.addStage(nodeS3Cases, "ok", "复用已有测试数据进行定向复测", started)
		return st, nil
	}
	st.ReuseCases = false
	p.reportProgress(ctx, st, nodeS3Cases)

	raw, err := p.callLLM(ctx, st, p.authorLLM, p.cfg.ModelName, "authoring_s3", s3CasesSystemPrompt(), s3CasesUserPrompt(st))
	if err != nil {
		st.addStage(nodeS3Cases, "error", err.Error(), started)
		return nil, err
	}
	var out casesOutput
	if err := unmarshalJSONObject(raw, &out); err != nil {
		st.FailureStage = nodeS3Cases
		st.FailureDetail = fmt.Sprintf("S3 输出非合法 JSON: %v", err)
		st.addStage(nodeS3Cases, "failed", st.FailureDetail, started)
		return st, nil
	}
	out.SampleInputs = filterNonEmptyInputs(out.SampleInputs)
	out.EdgeInputs = filterNonEmptyInputs(out.EdgeInputs)
	if len(out.SampleInputs) == 0 {
		st.FailureStage = nodeS3Cases
		st.FailureDetail = "S3 未提供任何非空公开样例输入"
		st.addStage(nodeS3Cases, "failed", st.FailureDetail, started)
		return st, nil
	}
	if strings.TrimSpace(out.GeneratorPython) == "" {
		st.FailureStage = nodeS3Cases
		st.FailureDetail = "S3 缺少 generator_python 数据生成器"
		st.addStage(nodeS3Cases, "failed", st.FailureDetail, started)
		return st, nil
	}
	// 先保存本轮草稿，便于生成器失败触发 S3 定向修复时回显上一轮脚本。
	st.RawCases = &out

	// 在 go-judge 沙箱中执行 LLM 生成的固定种子 Python 生成器（遵守不变量 I1）。
	smallInputs := make([]string, 0, 4)
	for seed := 1; seed <= 4; seed++ {
		res, execErr := p.sandbox.Execute(ctx, out.GeneratorPython, fmt.Sprintf("small %d\n", seed), 2*time.Second, 128<<20)
		if execErr != nil {
			st.addStage(nodeS3Cases, "error", execErr.Error(), started)
			return nil, execErr
		}
		if res.Verdict != "OK" || !res.ValidStdout() || strings.TrimSpace(res.Stdout) == "" {
			st.FailureStage = nodeS3Cases
			st.FailureDetail = fmt.Sprintf("生成器 small %d 失败: verdict=%s stderr=%s", seed, res.Verdict, truncateText(res.Stderr, 400))
			st.addStage(nodeS3Cases, "failed", st.FailureDetail, started)
			return st, nil
		}
		smallInputs = append(smallInputs, res.Stdout)
	}

	largeInputs := make([]string, 0, 2)
	for seed := 1; seed <= 2; seed++ {
		res, execErr := p.sandbox.Execute(ctx, out.GeneratorPython, fmt.Sprintf("large %d\n", seed), 3*time.Second, 128<<20)
		if execErr != nil {
			st.addStage(nodeS3Cases, "error", execErr.Error(), started)
			return nil, execErr
		}
		if res.Verdict != "OK" || !res.ValidStdout() || strings.TrimSpace(res.Stdout) == "" {
			st.FailureStage = nodeS3Cases
			st.FailureDetail = fmt.Sprintf("生成器 large %d 失败: verdict=%s stderr=%s", seed, res.Verdict, truncateText(res.Stderr, 400))
			st.addStage(nodeS3Cases, "failed", st.FailureDetail, started)
			return st, nil
		}
		if len(res.Stdout) > MaxSingleGenBytes {
			st.FailureStage = nodeS3Cases
			st.FailureDetail = fmt.Sprintf("生成器 large %d 输出过大 (%dB > %dB)，请减小大数据规模", seed, len(res.Stdout), MaxSingleGenBytes)
			st.addStage(nodeS3Cases, "failed", st.FailureDetail, started)
			return st, nil
		}
		largeInputs = append(largeInputs, res.Stdout)
	}

	st.RawCases = &out
	st.SmallGenInputs = smallInputs
	st.LargeGenInputs = largeInputs
	st.addStage(nodeS3Cases, "ok", fmt.Sprintf("samples=%d edges=%d small_gen=%d large_gen=%d", len(out.SampleInputs), len(out.EdgeInputs), len(smallInputs), len(largeInputs)), started)
	return st, nil
}

func (p *Pipeline) runS4Verify(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	st.S4Passed = false
	if st.FailureStage != "" || st.Contract == nil || st.Solutions == nil || st.RawCases == nil {
		return st, nil
	}
	started := time.Now()
	p.reportProgress(ctx, st, nodeS4Verify)

	cpu := time.Duration(st.Contract.TimeLimitMS) * time.Millisecond
	mem := int64(st.Contract.MemoryLimitKB) * 1024

	optProg, optBuild, err := p.sandbox.Compile(ctx, "go", st.Solutions.OptimalGo, "")
	if err != nil {
		st.addStage(nodeS4Verify, "error", err.Error(), started)
		return nil, err
	}
	if optBuild.Verdict != "OK" || optProg == nil {
		st.FailureStage = nodeS4Verify
		st.FailureDetail = fmt.Sprintf("Go 最优解编译失败 (%s): %s", optBuild.Verdict, truncateText(optBuild.Stderr, 600))
		st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
		return st, nil
	}
	defer optProg.Close(context.Background())

	bruteProg, bruteBuild, pyLabel, err := p.compileSecondaryPython(ctx, st)
	if err != nil {
		st.addStage(nodeS4Verify, "error", err.Error(), started)
		return nil, err
	}
	if bruteBuild.Verdict != "OK" || bruteProg == nil {
		st.FailureStage = nodeS4Verify
		st.FailureDetail = fmt.Sprintf("%s准备失败 (%s)", pyLabel, bruteBuild.Verdict)
		st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
		return st, nil
	}
	defer bruteProg.Close(context.Background())

	var (
		samples    []*problemv1.Sample
		edges      []*problemv1.Sample
		hidden     []*problemv1.Sample
		allForDual []struct {
			label    string
			input    string
			expected string
		}
		smallMatch int32
		largePass  int32
		maxTimeMS  int32
		totalBytes int
	)

	crossCheck := func(label, input string) (*problemv1.Sample, error) {
		optRes, runErr := optProg.Run(ctx, input, cpu, mem)
		if runErr != nil {
			return nil, runErr
		}
		if optRes.Verdict != "OK" {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("Go 最优解在 %s 失败: verdict=%s stderr=%s input=%q", label, optRes.Verdict, truncateText(optRes.Stderr, 300), truncateText(input, 200))
			return nil, nil
		}
		if len(optRes.Stdout) > MaxSingleOutputBytes {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("%s 输出 %d 字节超过 60 KiB OLE 防线，请缩小该用例规模", label, len(optRes.Stdout))
			return nil, nil
		}
		bruteRes, runErr := bruteProg.Run(ctx, input, cpu, mem)
		if runErr != nil {
			return nil, runErr
		}
		if bruteRes.Verdict != "OK" {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("%s在 %s 失败: verdict=%s stderr=%s input=%q", pyLabel, label, bruteRes.Verdict, truncateText(bruteRes.Stderr, 300), truncateText(input, 200))
			return nil, nil
		}
		if !optRes.ValidStdout() || !bruteRes.ValidStdout() {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("双解对拍在 %s 输出包含非法 UTF-8", label)
			return nil, nil
		}
		if !optRes.MatchesOutput(bruteRes.Stdout) {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("双解对拍在 %s 输出不一致: input=%q optimal=%q secondary=%q", label, truncateText(input, 200), truncateText(optRes.Stdout, 200), truncateText(bruteRes.Stdout, 200))
			return nil, nil
		}
		smallMatch++
		if ms := int32(optRes.Time.Milliseconds()); ms > maxTimeMS {
			maxTimeMS = ms
		}
		totalBytes += len(input) + len(optRes.Stdout)
		allForDual = append(allForDual, struct {
			label    string
			input    string
			expected string
		}{label: label, input: input, expected: optRes.Stdout})
		return &problemv1.Sample{Input: input, ExpectedOutput: optRes.Stdout}, nil
	}

	for i, in := range st.RawCases.SampleInputs {
		tc, runErr := crossCheck(fmt.Sprintf("sample#%d", i+1), in)
		if runErr != nil {
			return nil, runErr
		}
		if tc == nil {
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
		samples = append(samples, tc)
	}
	for i, in := range st.RawCases.EdgeInputs {
		tc, runErr := crossCheck(fmt.Sprintf("edge#%d", i+1), in)
		if runErr != nil {
			return nil, runErr
		}
		if tc == nil {
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
		edges = append(edges, tc)
	}
	for i, in := range st.SmallGenInputs {
		tc, runErr := crossCheck(fmt.Sprintf("small_gen#%d", i+1), in)
		if runErr != nil {
			return nil, runErr
		}
		if tc == nil {
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
		hidden = append(hidden, tc)
	}

	// 大数据仅跑 Go 最优解，验证时限并生成期望输出。
	for i, in := range st.LargeGenInputs {
		optRes, runErr := optProg.Run(ctx, in, cpu, mem)
		if runErr != nil {
			return nil, runErr
		}
		if optRes.Verdict != "OK" {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("Go 最优解在大数据 large#%d 失败: verdict=%s stderr=%s", i+1, optRes.Verdict, truncateText(optRes.Stderr, 300))
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
		if !optRes.ValidStdout() {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("Go 最优解在大数据 large#%d 输出包含非法 UTF-8", i+1)
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
		if len(optRes.Stdout) > MaxSingleOutputBytes {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("大数据 large#%d 输出 %d 字节超过 60 KiB OLE 防线，请缩小规模", i+1, len(optRes.Stdout))
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
		largePass++
		if ms := int32(optRes.Time.Milliseconds()); ms > maxTimeMS {
			maxTimeMS = ms
		}
		totalBytes += len(in) + len(optRes.Stdout)
		allForDual = append(allForDual, struct {
			label    string
			input    string
			expected string
		}{label: fmt.Sprintf("large#%d", i+1), input: in, expected: optRes.Stdout})
		hidden = append(hidden, &problemv1.Sample{Input: in, ExpectedOutput: optRes.Stdout})
	}

	if totalBytes > MaxCombinedCaseBytes {
		st.FailureStage = nodeS4Verify
		st.FailureDetail = fmt.Sprintf("合并用例总大小 %d 字节超过上限 %d 字节，请减小大数据用例规模", totalBytes, MaxCombinedCaseBytes)
		st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
		return st, nil
	}

	// 若开启双模式，在 go-judge 沙箱内完成起始模板编译 + Python/Go 核心代码驱动 4 路对拍校验。
	if st.DualMode {
		if dualErr := p.verifyDualModeInSandbox(ctx, st, cpu, mem, allForDual); dualErr != nil {
			st.addStage(nodeS4Verify, "error", dualErr.Error(), started)
			return nil, dualErr
		}
		if st.FailureStage != "" {
			st.addStage(nodeS4Verify, "failed", st.FailureDetail, started)
			return st, nil
		}
	}

	st.VerifiedSamples = samples
	st.VerifiedEdge = edges
	st.VerifiedHidden = hidden
	st.S4Passed = true
	st.SmallCasesMatched = smallMatch
	st.LargeCasesPassed = largePass
	st.OptimalMaxTimeMS = maxTimeMS
	st.TotalCaseBytes = int32(totalBytes)
	st.addStage(nodeS4Verify, "ok", fmt.Sprintf("small_matched=%d large_passed=%d dual_verified=%v max_ms=%d bytes=%d", smallMatch, largePass, st.DualModeVerified, maxTimeMS, totalBytes), started)
	return st, nil
}

func (p *Pipeline) runS6BlindSolve(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	st.S6BlindPassed = false
	started := time.Now()
	p.reportProgress(ctx, st, nodeS6BlindSolve)

	raw, err := p.callLLM(ctx, st, p.blindLLM, p.cfg.BlindModelName, "authoring_s6", s6BlindSolveSystemPrompt(), s6BlindSolveUserPrompt(st))
	if err != nil {
		st.addStage(nodeS6BlindSolve, "error", err.Error(), started)
		return nil, err
	}
	var out blindSolveOutput
	if err := unmarshalJSONObject(raw, &out); err != nil {
		st.S6BlindVerdict = "INVALID_OUTPUT"
		st.S6BlindDetail = fmt.Sprintf("盲解输出非合法 JSON: %v", err)
		st.FailureStage = nodeS6BlindSolve
		st.FailureDetail = st.S6BlindDetail
		st.addStage(nodeS6BlindSolve, "failed", st.S6BlindDetail, started)
		return st, nil
	}
	lang := strings.ToLower(strings.TrimSpace(out.Language))
	if lang != "go" && lang != "python" {
		lang = "go"
	}
	if strings.TrimSpace(out.Source) == "" {
		st.S6BlindVerdict = "EMPTY"
		st.S6BlindDetail = "盲解未返回代码"
		st.FailureStage = nodeS6BlindSolve
		st.FailureDetail = st.S6BlindDetail
		st.addStage(nodeS6BlindSolve, "failed", st.S6BlindDetail, started)
		return st, nil
	}

	allCases := make([]judge.TestCase, 0, len(st.VerifiedSamples)+len(st.VerifiedHidden)+len(st.VerifiedEdge))
	for i, s := range st.VerifiedSamples {
		allCases = append(allCases, judge.TestCase{Kind: "sample", Ordinal: int32(i + 1), Input: s.GetInput(), Expected: s.GetExpectedOutput()})
	}
	for i, s := range st.VerifiedHidden {
		allCases = append(allCases, judge.TestCase{Kind: "hidden", Ordinal: int32(i + 1), Input: s.GetInput(), Expected: s.GetExpectedOutput()})
	}
	for i, s := range st.VerifiedEdge {
		allCases = append(allCases, judge.TestCase{Kind: "edge", Ordinal: int32(i + 1), Input: s.GetInput(), Expected: s.GetExpectedOutput()})
	}

	report, err := p.sandbox.Judge(ctx, judge.Request{
		Language:    lang,
		Source:      out.Source,
		Cases:       allCases,
		CPULimit:    time.Duration(st.Contract.TimeLimitMS) * time.Millisecond,
		MemoryLimit: int64(st.Contract.MemoryLimitKB) * 1024,
	})
	if err != nil {
		st.addStage(nodeS6BlindSolve, "error", err.Error(), started)
		return nil, err
	}

	st.S6BlindVerdict = report.Verdict
	if report.Verdict == "AC" {
		st.S6BlindPassed = true
		st.S6BlindDetail = fmt.Sprintf("盲解 (%s) 一次 AC，全部 %d/%d 用例通过（耗时 %d ms）", lang, report.PassedCases, report.TotalCases, report.TimeMS)
		st.addStage(nodeS6BlindSolve, "ok", st.S6BlindDetail, started)
		return st, nil
	}

	detail := fmt.Sprintf("盲解 (%s) 未通过: verdict=%s (%d/%d)", lang, report.Verdict, report.PassedCases, report.TotalCases)
	if report.CompileOutput != "" {
		detail += " | compile=" + truncateText(report.CompileOutput, 400)
	}
	if report.FailedCase != nil {
		detail += fmt.Sprintf(" | failed=%s#%d input=%q expected=%q actual=%q",
			report.FailedCase.Kind, report.FailedCase.Ordinal,
			truncateText(report.FailedCase.Input, 200),
			truncateText(report.FailedCase.Expected, 200),
			truncateText(report.FailedCase.Actual, 200))
	}
	st.S6BlindDetail = detail
	st.FailureStage = nodeS6BlindSolve
	st.FailureDetail = detail
	st.addStage(nodeS6BlindSolve, "failed", detail, started)
	return st, nil
}

func (p *Pipeline) runPrepareRepair(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	started := time.Now()
	st.RepairRound++
	st.LastFailureStage = st.FailureStage
	st.LastFailureDetail = st.FailureDetail
	st.FailureStage = ""
	st.FailureDetail = ""
	st.S4Passed = false
	st.S6BlindPassed = false
	st.ReuseCases = false
	st.RepairTarget = chooseRepairTarget(st)
	if st.RepairTarget == nodeS2Solutions && st.RawCases != nil && len(st.SmallGenInputs) > 0 && len(st.LargeGenInputs) > 0 {
		st.ReuseCases = true
	}
	p.reportProgress(ctx, st, "repairing")
	st.addStage(nodeRepair, "ok", fmt.Sprintf("第 %d 轮定向修复: %s → %s (reuse_cases=%v)", st.RepairRound, st.LastFailureStage, st.RepairTarget, st.ReuseCases), started)
	return st, nil
}

// chooseRepairTarget 按失败阶段与原因决定最小回退起点，避免单点出错重跑全链路。
func chooseRepairTarget(st *PipelineState) string {
	if st.GenerationMode == "oneshot" {
		return nodeOneShot
	}
	if st.Contract == nil {
		return nodeS1Contract
	}
	switch st.LastFailureStage {
	case nodeS1Contract, nodeS6BlindSolve:
		return nodeS1Contract
	case nodeS2Solutions:
		return nodeS2Solutions
	case nodeS3Cases:
		if st.Solutions == nil {
			return nodeS2Solutions
		}
		return nodeS3Cases
	case nodeS4Verify:
		detail := st.LastFailureDetail
		if strings.Contains(detail, "合并用例总大小") || strings.Contains(detail, "60 KiB OLE") ||
			(strings.Contains(detail, "Python 暴力解") && (strings.Contains(detail, "verdict=TLE") || strings.Contains(detail, "verdict=MLE"))) {
			return nodeS3Cases
		}
		return nodeS2Solutions
	default:
		return nodeS1Contract
	}
}

func (p *Pipeline) runFinalize(_ context.Context, st *PipelineState) (*PipelineState, error) {
	switch {
	case st.GenerationMode == "oneshot" && st.S4Passed:
		st.FinalStatus = "ready_for_review"
	case st.S4Passed && st.S6BlindPassed:
		st.FinalStatus = "ready_for_review"
	case st.S4Passed && !st.S6BlindPassed:
		st.FinalStatus = "needs_review"
	default:
		st.FinalStatus = "failed"
		st.FinalError = st.FailureDetail
		if st.FinalError == "" {
			st.FinalError = "双解对拍验证未通过"
		}
	}
	return st, nil
}

func (p *Pipeline) callLLM(ctx context.Context, st *PipelineState, cm model.BaseChatModel, modelName, purpose, sysPrompt, userPrompt string) (string, error) {
	started := time.Now()
	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage(sysPrompt),
		schema.UserMessage(userPrompt),
	})
	latencyMS := int32(time.Since(started).Milliseconds())

	var pTok, cTok, tTok int32
	if resp != nil && resp.ResponseMeta != nil && resp.ResponseMeta.Usage != nil {
		pTok = int32(resp.ResponseMeta.Usage.PromptTokens)
		cTok = int32(resp.ResponseMeta.Usage.CompletionTokens)
		tTok = int32(resp.ResponseMeta.Usage.TotalTokens)
		if tTok == 0 {
			tTok = pTok + cTok
		}
		st.TotalTokens += tTok
	}

	if p.core != nil {
		status := "ok"
		errMsg := ""
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				status = "cancelled"
			} else {
				status = "error"
			}
			errMsg = err.Error()
		}
		recCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		if _, recErr := p.core.RecordLlmCall(recCtx, &agentv1.RecordLlmCallRequest{
			UserId:           st.Job.GetCreatedBy(),
			Purpose:          purpose,
			Model:            modelName,
			PromptTokens:     pTok,
			CompletionTokens: cTok,
			TotalTokens:      tTok,
			LatencyMs:        latencyMS,
			Status:           status,
			ErrorMessage:     errMsg,
		}); recErr != nil {
			slog.Warn("record authoring llm_call failed", "job_id", st.Job.GetId(), "purpose", purpose, "err", recErr)
		}
		cancel()
	}

	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

func (p *Pipeline) reportProgress(ctx context.Context, st *PipelineState, stage string) {
	if p.authoring == nil {
		return
	}
	updCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if _, err := p.authoring.UpdateAuthoringProgress(updCtx, &agentv1.UpdateAuthoringProgressRequest{
		Id:           st.Job.GetId(),
		CurrentStage: stage,
		RepairRounds: st.RepairRound,
		Report:       st.buildReport(),
	}); err != nil {
		slog.Warn("update authoring progress failed", "job_id", st.Job.GetId(), "stage", stage, "err", err)
	}
}

func unmarshalJSONObject(raw string, dst any) error {
	raw = strings.TrimSpace(raw)
	start := strings.IndexByte(raw, '{')
	end := strings.LastIndexByte(raw, '}')
	if start < 0 || end <= start {
		return errors.New("no JSON object found in model output")
	}
	return json.Unmarshal([]byte(raw[start:end+1]), dst)
}

func sanitizeSlug(raw, jobID string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = slugSanitizer.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 48 {
		s = strings.TrimRight(s[:48], "-")
	}
	if s == "" {
		suffix := strings.ToLower(jobID)
		if len(suffix) > 8 {
			suffix = suffix[len(suffix)-8:]
		}
		s = "ai-problem-" + suffix
	}
	return s
}

func extractPresetSlug(extraNotes string) string {
	for _, line := range strings.Split(extraNotes, "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(strings.ToLower(line), "preset_slug:"); ok {
			if slug := strings.TrimSpace(rest); slug != "" {
				return slug
			}
		}
	}
	return ""
}

func filterNonEmptyInputs(inputs []string) []string {
	out := make([]string, 0, len(inputs))
	for _, in := range inputs {
		if strings.TrimSpace(in) != "" {
			out = append(out, in)
		}
	}
	return out
}

func truncateText(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
