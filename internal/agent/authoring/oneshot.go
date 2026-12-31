package authoring

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/agent"
	"github.com/hualinli/leetgo/internal/judge"
)

const (
	nodeOneShot    = "s0_oneshot"
	nodeS5Mutation = "s5_mutation"
)

var (
	inlineCodePattern = regexp.MustCompile("`[^`]*`")
	blockMathPattern  = regexp.MustCompile(`\$\$[\s\S]*?\$\$`)
	rawHTMLTagPattern = regexp.MustCompile(`(?i)<(br|table|tr|td|div|span|img|script|sup|sub)\b`)
	goPackagePattern  = regexp.MustCompile(`(?m)^\s*package\s+`)
)

// parseJobOptions 从 extra_notes 中解析 generation_mode / dual_mode / mutation_test 指令。
func parseJobOptions(extraNotes string) (mode string, dualMode bool, enableMutation bool) {
	mode = "thorough"
	for _, line := range strings.Split(extraNotes, "\n") {
		line = strings.TrimSpace(line)
		lower := strings.ToLower(line)
		if rest, ok := strings.CutPrefix(lower, "generation_mode:"); ok {
			switch strings.TrimSpace(rest) {
			case "oneshot":
				mode = "oneshot"
			case "thorough":
				mode = "thorough"
			}
		} else if rest, ok := strings.CutPrefix(lower, "dual_mode:"); ok {
			dualMode = strings.TrimSpace(rest) == "true"
		} else if rest, ok := strings.CutPrefix(lower, "mutation_test:"); ok {
			enableMutation = strings.TrimSpace(rest) == "true"
		}
	}
	return mode, dualMode, enableMutation
}

func oneShotSystemPrompt(dualMode bool) string {
	var b strings.Builder
	b.WriteString(`你是 LeetGo 在线判题平台的资深算法出题专家。针对经典/预训练充分的算法题，请在**单次 JSON 响应**中一次性产出完整题面、双语言最优 ACM 标程、边界用例、随机数据生成器与 L1/L2/L4 静态渐进提示。

硬性质量与无歧义规范：
1. statement_md 使用规范中文 Markdown（支持 LaTeX $...$ 与 $$...$$），必须包含「## 题目描述」「## 输入格式」「## 输出格式」「## 数据范围」四节，严禁使用原始 HTML 标签（如 <br>/<table>/<sup>），不要在题面里粘贴样例。
2. 答案必须唯一确定（无 Special Judge）：多解题写死规范排序顺序与空输出标记 EMPTY；树题用层序数组（先给长度 m 再给 m 个整数或 null）；链表/环/相交/随机指针用数值与 0-based 下标；设计题用指令流协议；浮点题约定 %.1f 或 %.5f。
3. optimal_go（Go 1.27，package main，标准库 + bufio 读写）与 optimal_python（Python 3.9+ 标准库）为两份独立语言的最优 ACM 标程，输出必须逐字符一致，且任意用例输出严格控制在 60 KiB 以内（避免沙箱 64 KiB OLE）。
4. sample_inputs（至少 2 组清晰小样例）与 edge_inputs（至少 2 组极端边界：最小/空、全 0/全负/全相同、64 位溢出或无解）只需提供输入文本，严禁手算期望输出。
5. generator_python 可选（推荐提供，50 行内标准库 Python 3）：从 stdin 读取 "<mode> <seed>"（mode 为 small 或 large），使用 random.Random(seed) 确定性输出单组合法输入（<=48 KiB）。
6. hints 包含 "1"（考点方向与复杂度目标）、"2"（核心不变量与关键思路）、"4"（关键步骤骨架），禁止出现 Markdown 代码块 ` + "```" + `。`)

	if dualMode {
		b.WriteString(`
7. **双模式（ACM + 核心代码）必需字段**：
   - templates: {"python": "class Solution: ...", "go": "func ...(...) ... { return ... }"}（Go 模板严禁写 package main，且必须能直接与 drivers.go 编译通过；Python 模板兼容 Python 3.9，不要写 X | None，改用 Optional[...]）。
   - drivers: {"python": "def run(mod, raw_input: str) -> str: ...", "go": "package main\n... func leetgoRun(raw string) (string, error) { ... }"}（树/链表题在 Python 驱动用 PRELUDE 注入 ListNode/TreeNode/Optional，在 Go 驱动定义对应 struct；多解题在驱动层做规范排序以与 ACM 输出完全一致）。
   - function_python 与 function_go：分别匹配 templates.python 与 templates.go 的完整最优核心代码实现（Go 源码同样不写 package main）。`)
	}

	b.WriteString(`

请仅输出一个合法 JSON 对象：
{"slug":"english-slug","title":"中文题名","difficulty":2,"tags":["数组"],"archetype":"standard","statement_md":"...","input_format":"...","output_format":"...","constraints":"...","edge_rules":"...","time_limit_ms":2000,"memory_limit_kb":65536,"optimal_go":"...","optimal_python":"...","sample_inputs":["...","..."],"edge_inputs":["...","..."],"generator_python":"...","hints":{"1":"...","2":"...","4":"..."}`)
	if dualMode {
		b.WriteString(`,"templates":{"python":"...","go":"..."},"drivers":{"python":"...","go":"..."},"function_python":"...","function_go":"..."`)
	}
	b.WriteString(`}`)
	return b.String()
}

func oneShotUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "出题需求：%s\n", st.Job.GetPrompt())
	fmt.Fprintf(&b, "目标难度：%d（1=简单，2=中等，3=困难）\n", st.Job.GetDifficulty())
	if len(st.Job.GetTags()) > 0 {
		fmt.Fprintf(&b, "期望标签：%s\n", strings.Join(st.Job.GetTags(), "、"))
	}
	if notes := strings.TrimSpace(st.Job.GetExtraNotes()); notes != "" {
		fmt.Fprintf(&b, "补充要求与契约提示：%s\n", notes)
	}
	if st.LastFailureStage != "" {
		fmt.Fprintf(&b, "\n### 第 %d 轮沙箱兜底修复反馈\n失败阶段：%s\n失败详情：%s\n请直接修正上述问题并重新输出完整的合法 JSON 对象。\n",
			st.RepairRound, st.LastFailureStage, st.LastFailureDetail)
	}
	return b.String()
}

func mutationGenerateSystemPrompt() string {
	return `你是 OJ 测试数据强度审计专家（Mutation Testing）。请针对给定题目，故意写出 3~4 份**最常见的典型错解**（ACM stdin/stdout，Python 3 或 Go），用于检验当前测试数据集能否将其 100% 击杀（判为 WA/TLE/RE）：
1. 复杂度不达标的暴力解（如 O(n^2)）；
2. 漏处理空输入/最小规模/特殊边界的错解；
3. 整型溢出 / off-by-one / 漏去重或贪心假解。

要求每份错解都能正常解析输入并运行，只是逻辑或复杂度有典型缺陷。仅输出严格 JSON：
{"mutants":[{"name":"O(n^2)暴力","language":"python","source":"..."},{"name":"漏边界","language":"python","source":"..."}]}`
}

func mutationGenerateUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 题目：%s\n\n%s\n\n数据范围：%s\n边界约定：%s\n时限：%d ms\n",
		st.Contract.Title, st.Contract.StatementMD, st.Contract.Constraints, st.Contract.EdgeRules, st.Contract.TimeLimitMS)
	if st.Solutions != nil && st.Solutions.OptimalGo != "" {
		fmt.Fprintf(&b, "\n参考最优解（仅作理解题意参考）：\n```go\n%s\n```\n", truncateText(st.Solutions.OptimalGo, 3000))
	}
	return b.String()
}

func mutationKillerSystemPrompt() string {
	return `你是 OJ 边界攻击用例设计师。下方列出的典型错解在当前用例集上居然 AC 逃逸了。请针对这些逃逸错解，构造 1~2 组**完全符合题目输入格式与数据范围**的杀手输入，使其暴露 WA 或 TLE（注意不要手算输出，且每组输入严格 <= 48 KiB）。
仅输出严格 JSON：{"killer_inputs":["杀手输入1","杀手输入2"]}`
}

func mutationKillerUserPrompt(st *PipelineState, survived []mutantSpec) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 题目：%s\n输入格式：%s\n数据范围：%s\n边界约定：%s\n\n### 逃逸的错解：\n",
		st.Contract.Title, st.Contract.InputFormat, st.Contract.Constraints, st.Contract.EdgeRules)
	for _, m := range survived {
		fmt.Fprintf(&b, "- %s (%s):\n```\n%s\n```\n", m.Name, m.Language, truncateText(m.Source, 1500))
	}
	return b.String()
}

// validateStaticGuardrails 对题面 Markdown、KaTeX、双模式模板与静态提示执行纯 Go 静态护栏检查。
func validateStaticGuardrails(st *PipelineState) string {
	if st.Contract == nil {
		return "缺少题目契约"
	}
	stmt := st.Contract.StatementMD
	if strings.ContainsRune(stmt, 0) {
		return "statement_md 含非法 NUL 字符"
	}
	for _, heading := range []string{"## 题目描述", "## 输入格式", "## 输出格式", "## 数据范围"} {
		if !strings.Contains(stmt, heading) {
			return "statement_md 缺少必需章节 " + heading
		}
	}
	noCode := inlineCodePattern.ReplaceAllString(stmt, "")
	if rawHTMLTagPattern.MatchString(noCode) {
		return "statement_md 含有被前端禁用的原始 HTML 标签"
	}
	noBlock := blockMathPattern.ReplaceAllString(noCode, "")
	if strings.Contains(noBlock, "$$") {
		return "statement_md 存在未配对的 $$ 数学公式定界符"
	}
	if countUnescapedDollar(noBlock)%2 != 0 {
		return "statement_md 存在未配对的 $ 行内公式定界符"
	}
	for _, lvl := range []int32{1, 2, 4} {
		if h, ok := st.Hints[lvl]; ok {
			if strings.Contains(h, "```") {
				return fmt.Sprintf("L%d 提示包含代码块围栏，违反防剧透规范", lvl)
			}
		}
	}
	if st.DualMode {
		if st.DualModeArt == nil ||
			strings.TrimSpace(st.DualModeArt.Templates["python"]) == "" ||
			strings.TrimSpace(st.DualModeArt.Templates["go"]) == "" ||
			strings.TrimSpace(st.DualModeArt.Drivers["python"]) == "" ||
			strings.TrimSpace(st.DualModeArt.Drivers["go"]) == "" {
			return "双模式缺少 templates 或 drivers（python/go 均须非空）"
		}
		if goPackagePattern.MatchString(st.DualModeArt.Templates["go"]) {
			return "templates.go 不能包含 package 声明"
		}
		pyTpl := st.DualModeArt.Templates["python"]
		if strings.Contains(pyTpl, " | None") && !strings.Contains(pyTpl, "from __future__ import annotations") {
			return "templates.python 使用了不兼容 Python 3.9 的 '| None' 联合语法，请改用 Optional[...]"
		}
		if st.Solutions == nil || strings.TrimSpace(st.Solutions.FunctionPy) == "" || strings.TrimSpace(st.Solutions.FunctionGo) == "" {
			return "双模式缺少 function_python 或 function_go 核心代码实现"
		}
	}
	return ""
}

func countUnescapedDollar(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '$' && (i == 0 || s[i-1] != '\\') {
			n++
		}
	}
	return n
}

func (p *Pipeline) runOneShot(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	started := time.Now()
	p.reportProgress(ctx, st, nodeOneShot)

	raw, err := p.callLLM(ctx, st, p.authorLLM, p.cfg.ModelName, "authoring_oneshot", oneShotSystemPrompt(st.DualMode), oneShotUserPrompt(st))
	if err != nil {
		st.addStage(nodeOneShot, "error", err.Error(), started)
		return nil, err
	}
	var out oneShotOutput
	if err := unmarshalJSONObject(raw, &out); err != nil {
		st.FailureStage = nodeOneShot
		st.FailureDetail = fmt.Sprintf("One-Shot 输出非合法 JSON: %v", err)
		st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
		return st, nil
	}
	if strings.TrimSpace(out.Title) == "" || strings.TrimSpace(out.StatementMD) == "" {
		st.FailureStage = nodeOneShot
		st.FailureDetail = "One-Shot 缺少 title 或 statement_md"
		st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
		return st, nil
	}
	if strings.TrimSpace(out.OptimalGo) == "" || strings.TrimSpace(out.OptimalPython) == "" {
		st.FailureStage = nodeOneShot
		st.FailureDetail = "One-Shot 缺少 optimal_go 或 optimal_python 标程"
		st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
		return st, nil
	}

	if presetSlug := extractPresetSlug(st.Job.GetExtraNotes()); presetSlug != "" {
		out.Slug = sanitizeSlug(presetSlug, st.Job.GetId())
	} else {
		out.Slug = sanitizeSlug(out.Slug, st.Job.GetId())
	}
	if out.Difficulty < 1 || out.Difficulty > 3 {
		out.Difficulty = int32(st.Job.GetDifficulty())
	}
	if out.TimeLimitMS <= 0 || out.TimeLimitMS > 10000 {
		out.TimeLimitMS = 2000
	}
	if out.MemoryLimitKB < 16384 || out.MemoryLimitKB > 524288 {
		out.MemoryLimitKB = 65536
	}
	if len(out.Tags) == 0 {
		out.Tags = st.Job.GetTags()
	}

	contract := &contractOutput{
		Slug:          out.Slug,
		Title:         out.Title,
		Difficulty:    out.Difficulty,
		Tags:          out.Tags,
		Archetype:     out.Archetype,
		StatementMD:   out.StatementMD,
		InputFormat:   out.InputFormat,
		OutputFormat:  out.OutputFormat,
		Constraints:   out.Constraints,
		EdgeRules:     out.EdgeRules,
		TimeLimitMS:   out.TimeLimitMS,
		MemoryLimitKB: out.MemoryLimitKB,
	}
	contractBytes, _ := json.Marshal(contract)
	st.Contract = contract
	st.ContractRaw = string(contractBytes)
	st.Solutions = &solutionsOutput{
		OptimalGo:     out.OptimalGo,
		OptimalPython: out.OptimalPython,
		FunctionPy:    out.FunctionPython,
		FunctionGo:    out.FunctionGo,
	}

	hints := map[int32]string{}
	for _, lvl := range []int32{1, 2, 4} {
		if h := strings.TrimSpace(out.Hints[fmt.Sprintf("%d", lvl)]); h != "" {
			hints[lvl] = h
		}
	}
	st.Hints = hints

	if st.DualMode {
		st.DualModeArt = &dualModeArtifacts{
			Templates: out.Templates,
			Drivers:   out.Drivers,
		}
	}

	out.SampleInputs = filterNonEmptyInputs(out.SampleInputs)
	out.EdgeInputs = filterNonEmptyInputs(out.EdgeInputs)
	if len(out.SampleInputs) < 2 || len(out.EdgeInputs) < 2 {
		st.FailureStage = nodeOneShot
		st.FailureDetail = fmt.Sprintf("One-Shot 样例或边界输入不足: samples=%d edges=%d（各至少 2 组）", len(out.SampleInputs), len(out.EdgeInputs))
		st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
		return st, nil
	}

	if guardErr := validateStaticGuardrails(st); guardErr != "" {
		st.FailureStage = nodeOneShot
		st.FailureDetail = "静态护栏未通过: " + guardErr
		st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
		return st, nil
	}

	// 若提供了 Python 生成器，在 go-judge 沙箱内用固定种子生成 3 组小/中数据 + 2 组大数据。
	var smallInputs, largeInputs []string
	if strings.TrimSpace(out.GeneratorPy) != "" {
		genCPU := 2 * time.Second
		genMem := int64(128 << 20)
		for seed := 1; seed <= 3; seed++ {
			res, runErr := p.sandbox.Execute(ctx, out.GeneratorPy, fmt.Sprintf("small %d\n", seed), genCPU, genMem)
			if runErr != nil {
				st.addStage(nodeOneShot, "error", runErr.Error(), started)
				return nil, runErr
			}
			if res.Verdict != "OK" || strings.TrimSpace(res.Stdout) == "" || len(res.Stdout) > MaxSingleGenBytes {
				st.FailureStage = nodeOneShot
				st.FailureDetail = fmt.Sprintf("One-Shot 生成器 small %d 失败: verdict=%s bytes=%d stderr=%s", seed, res.Verdict, len(res.Stdout), truncateText(res.Stderr, 300))
				st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
				return st, nil
			}
			smallInputs = append(smallInputs, res.Stdout)
		}
		for seed := 1; seed <= 2; seed++ {
			res, runErr := p.sandbox.Execute(ctx, out.GeneratorPy, fmt.Sprintf("large %d\n", seed), genCPU, genMem)
			if runErr != nil {
				st.addStage(nodeOneShot, "error", runErr.Error(), started)
				return nil, runErr
			}
			if res.Verdict != "OK" || strings.TrimSpace(res.Stdout) == "" || len(res.Stdout) > MaxSingleGenBytes {
				st.FailureStage = nodeOneShot
				st.FailureDetail = fmt.Sprintf("One-Shot 生成器 large %d 失败: verdict=%s bytes=%d stderr=%s", seed, res.Verdict, len(res.Stdout), truncateText(res.Stderr, 300))
				st.addStage(nodeOneShot, "failed", st.FailureDetail, started)
				return st, nil
			}
			largeInputs = append(largeInputs, res.Stdout)
		}
	}

	st.RawCases = &casesOutput{
		SampleInputs:    out.SampleInputs,
		EdgeInputs:      out.EdgeInputs,
		GeneratorPython: out.GeneratorPy,
	}
	st.SmallGenInputs = smallInputs
	st.LargeGenInputs = largeInputs
	st.addStage(nodeOneShot, "ok", fmt.Sprintf("slug=%s dual=%v samples=%d edges=%d gen=%d+%d hints=%d",
		out.Slug, st.DualMode, len(out.SampleInputs), len(out.EdgeInputs), len(smallInputs), len(largeInputs), len(hints)), started)
	return st, nil
}

// verifyDualModeInSandbox 在 go-judge 沙箱中校验双模式起始模板编译与 Python/Go 核心代码 4 路对拍一致。
func (p *Pipeline) verifyDualModeInSandbox(
	ctx context.Context,
	st *PipelineState,
	cpu time.Duration,
	mem int64,
	cases []struct {
		label    string
		input    string
		expected string
	},
) error {
	if !st.DualMode || st.DualModeArt == nil || st.Solutions == nil {
		return nil
	}
	// 1. 校验 Go 起始模板 + 驱动可干净编译。
	tplGoProg, tplGoBuild, err := p.sandbox.Compile(ctx, "go", st.DualModeArt.Templates["go"], st.DualModeArt.Drivers["go"])
	if err != nil {
		return err
	}
	if tplGoProg != nil {
		defer tplGoProg.Close(context.Background())
	}
	if tplGoBuild.Verdict != "OK" {
		st.FailureStage = nodeS4Verify
		st.FailureDetail = fmt.Sprintf("Go 双模式起始模板编译失败 (%s): %s", tplGoBuild.Verdict, truncateText(tplGoBuild.Stderr, 500))
		return nil
	}

	// 2. 编译 Go 核心代码最优解 + 驱动、准备 Python 核心代码最优解 + 驱动。
	fnGoProg, fnGoBuild, err := p.sandbox.Compile(ctx, "go", st.Solutions.FunctionGo, st.DualModeArt.Drivers["go"])
	if err != nil {
		return err
	}
	if fnGoBuild.Verdict != "OK" || fnGoProg == nil {
		st.FailureStage = nodeS4Verify
		st.FailureDetail = fmt.Sprintf("Go 核心代码最优解编译失败 (%s): %s", fnGoBuild.Verdict, truncateText(fnGoBuild.Stderr, 500))
		return nil
	}
	defer fnGoProg.Close(context.Background())

	fnPyProg, fnPyBuild, err := p.sandbox.Compile(ctx, "python", st.Solutions.FunctionPy, st.DualModeArt.Drivers["python"])
	if err != nil {
		return err
	}
	if fnPyBuild.Verdict != "OK" || fnPyProg == nil {
		st.FailureStage = nodeS4Verify
		st.FailureDetail = fmt.Sprintf("Python 核心代码最优解准备失败 (%s)", fnPyBuild.Verdict)
		return nil
	}
	defer fnPyProg.Close(context.Background())

	// 3. 在全部用例上做 4 路输出一致性校验。
	for _, tc := range cases {
		goRes, runErr := fnGoProg.Run(ctx, tc.input, cpu, mem)
		if runErr != nil {
			return runErr
		}
		if goRes.Verdict != "OK" || !judge.SameOutput(goRes.Stdout, tc.expected) {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("Go 核心代码+驱动在 %s 与 ACM 标程不一致: verdict=%s expected=%q actual=%q stderr=%s",
				tc.label, goRes.Verdict, truncateText(tc.expected, 150), truncateText(goRes.Stdout, 150), truncateText(goRes.Stderr, 200))
			return nil
		}
		pyRes, runErr := fnPyProg.Run(ctx, tc.input, cpu, mem)
		if runErr != nil {
			return runErr
		}
		if pyRes.Verdict != "OK" || !judge.SameOutput(pyRes.Stdout, tc.expected) {
			st.FailureStage = nodeS4Verify
			st.FailureDetail = fmt.Sprintf("Python 核心代码+驱动在 %s 与 ACM 标程不一致: verdict=%s expected=%q actual=%q stderr=%s",
				tc.label, pyRes.Verdict, truncateText(tc.expected, 150), truncateText(pyRes.Stdout, 150), truncateText(pyRes.Stderr, 200))
			return nil
		}
	}
	st.DualModeVerified = true
	return nil
}

// runS5Mutation 执行错解反测（Mutation Testing）：用常见错解检验用例集杀伤力，并对逃逸错解自动补造边界用例。
func (p *Pipeline) runS5Mutation(ctx context.Context, st *PipelineState) (*PipelineState, error) {
	if !st.S4Passed || st.Contract == nil {
		return st, nil
	}
	started := time.Now()
	p.reportProgress(ctx, st, nodeS5Mutation)

	raw, err := p.callLLM(ctx, st, p.authorLLM, p.cfg.ModelName, "authoring_mutation", mutationGenerateSystemPrompt(), mutationGenerateUserPrompt(st))
	if err != nil {
		st.MutationDetail = "错解反测调用失败（已降级跳过）: " + truncateText(err.Error(), 200)
		st.addStage(nodeS5Mutation, "skipped", st.MutationDetail, started)
		return st, nil
	}
	var gen mutationGenerateOutput
	if err := unmarshalJSONObject(raw, &gen); err != nil || len(gen.Mutants) == 0 {
		st.MutationDetail = "错解反测未产出有效错解（已降级跳过）"
		st.addStage(nodeS5Mutation, "skipped", st.MutationDetail, started)
		return st, nil
	}

	allCases := buildJudgeTestCases(st)
	cpu := time.Duration(st.Contract.TimeLimitMS) * time.Millisecond
	mem := int64(st.Contract.MemoryLimitKB) * 1024

	var total, killed int32
	var survived []mutantSpec
	for _, m := range gen.Mutants {
		lang := strings.ToLower(strings.TrimSpace(m.Language))
		if (lang != "python" && lang != "go") || strings.TrimSpace(m.Source) == "" {
			continue
		}
		total++
		rep, runErr := p.sandbox.Judge(ctx, judge.Request{
			Language: lang, Source: m.Source, Cases: allCases, CPULimit: cpu, MemoryLimit: mem,
		})
		if runErr != nil {
			continue
		}
		if rep.Verdict != "AC" {
			killed++
		} else {
			survived = append(survived, m)
		}
	}

	addedKillers := 0
	if len(survived) > 0 && st.Solutions != nil && st.Solutions.OptimalGo != "" {
		kRaw, kErr := p.callLLM(ctx, st, p.authorLLM, p.cfg.ModelName, "authoring_mutation_killer", mutationKillerSystemPrompt(), mutationKillerUserPrompt(st, survived))
		if kErr == nil {
			var kOut mutationKillerOutput
			if jsonErr := unmarshalJSONObject(kRaw, &kOut); jsonErr == nil {
				optProg, optBuild, compErr := p.sandbox.Compile(ctx, "go", st.Solutions.OptimalGo, "")
				if compErr == nil && optBuild.Verdict == "OK" && optProg != nil {
					defer optProg.Close(context.Background())
					for _, kin := range filterNonEmptyInputs(kOut.KillerInputs) {
						if len(kin) > MaxSingleGenBytes || strings.ContainsRune(kin, 0) {
							continue
						}
						optRes, rErr := optProg.Run(ctx, kin, cpu, mem)
						if rErr != nil || optRes.Verdict != "OK" || len(optRes.Stdout) > MaxSingleOutputBytes {
							continue
						}
						if int(st.TotalCaseBytes)+len(kin)+len(optRes.Stdout) > MaxCombinedCaseBytes {
							continue
						}
						// 验证该杀手用例至少击杀 1 份逃逸错解。
						killedAny := false
						var remaining []mutantSpec
						for _, sm := range survived {
							smLang := strings.ToLower(strings.TrimSpace(sm.Language))
							rep, sErr := p.sandbox.Judge(ctx, judge.Request{
								Language: smLang, Source: sm.Source,
								Cases: []judge.TestCase{{Kind: "edge", Ordinal: 1, Input: kin, Expected: optRes.Stdout}},
								CPULimit: cpu, MemoryLimit: mem,
							})
							if sErr == nil && rep.Verdict != "AC" {
								killed++
								killedAny = true
							} else {
								remaining = append(remaining, sm)
							}
						}
						if killedAny {
							st.VerifiedEdge = append(st.VerifiedEdge, &problemv1.Sample{Input: kin, ExpectedOutput: optRes.Stdout})
							st.TotalCaseBytes += int32(len(kin) + len(optRes.Stdout))
							addedKillers++
							survived = remaining
						}
						if len(survived) == 0 {
							break
						}
					}
				}
			}
		}
	}

	st.MutationTotal = total
	st.MutationKilled = killed
	st.MutationDetail = fmt.Sprintf("错解反测击杀 %d/%d（自动补造杀手边界用例 %d 组）", killed, total, addedKillers)
	st.addStage(nodeS5Mutation, "ok", st.MutationDetail, started)
	return st, nil
}

func buildJudgeTestCases(st *PipelineState) []judge.TestCase {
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
	return allCases
}

// compileSecondaryPython 返回 S4 对拍时使用的 Python 解法（One-Shot 模式用 OptimalPython，深度模式用 BrutePython）。
func (p *Pipeline) compileSecondaryPython(ctx context.Context, st *PipelineState) (agent.Program, judge.Result, string, error) {
	if st.GenerationMode == "oneshot" && st.Solutions != nil && strings.TrimSpace(st.Solutions.OptimalPython) != "" {
		prog, res, err := p.sandbox.Compile(ctx, "python", st.Solutions.OptimalPython, "")
		return prog, res, "Python 最优解", err
	}
	prog, res, err := p.sandbox.Compile(ctx, "python", st.Solutions.BrutePython, "")
	return prog, res, "Python 暴力解", err
}
