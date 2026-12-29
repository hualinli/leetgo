package authoring

import (
	"fmt"
	"strings"
)

func s1ContractSystemPrompt() string {
	return `你是 LeetGo 在线判题平台的资深算法出题专家。
你的任务是将管理员给出的题名或考点需求，设计成一道**无歧义、答案唯一、适合 ACM 标准输入输出（stdin/stdout）判题**的算法题，并输出严格 JSON 契约。

硬性要求：
1. 答案必须唯一确定（不要出多解/需要 Special Judge 的题目，也不要出浮点误差题，统一使用整数或确定字符串输出）。
2. 明确写清输入格式、输出格式、下标是 0-based 还是 1-based、数据范围（如 n <= 10^5 或适合最优解的规模）、以及空输入/无解/溢出等边界约定。
3. statement_md 使用规范中文 Markdown（支持 LaTeX 行内 $...$ 与块级 $$...$$），包含「## 题目描述」「## 输入格式」「## 输出格式」「## 数据范围」四节，但**不要在 statement_md 里粘贴样例（样例单独管理）**。
4. slug 必须为全小写英文单词加连字符（如 sliding-window-maximum），不超过 48 字符。
5. time_limit_ms 默认 2000，memory_limit_kb 默认 65536。

请仅输出一个合法 JSON 对象（不要任何额外前后缀）：
{"slug":"english-slug","title":"中文题名","difficulty":2,"tags":["数组","滑动窗口"],"statement_md":"完整 Markdown 题面","input_format":"精确输入格式摘要","output_format":"精确输出格式摘要","constraints":"精确数据范围","edge_rules":"边界约定","time_limit_ms":2000,"memory_limit_kb":65536}`
}

func s1ContractUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "出题需求：%s\n", st.Job.GetPrompt())
	fmt.Fprintf(&b, "目标难度：%d（1=简单，2=中等，3=困难）\n", st.Job.GetDifficulty())
	if len(st.Job.GetTags()) > 0 {
		fmt.Fprintf(&b, "期望标签：%s\n", strings.Join(st.Job.GetTags(), "、"))
	}
	if notes := strings.TrimSpace(st.Job.GetExtraNotes()); notes != "" {
		fmt.Fprintf(&b, "补充要求：%s\n", notes)
	}
	if st.LastFailureStage != "" {
		fmt.Fprintf(&b, "\n### 上一轮验证失败反馈（第 %d 轮修复）\n失败阶段：%s\n失败详情：%s\n请修正题面或契约中的歧义与缺陷，确保后续双解对拍与盲解能一次通过。\n",
			st.RepairRound, st.LastFailureStage, st.LastFailureDetail)
		if st.Contract != nil {
			fmt.Fprintf(&b, "上一轮题面参考：\n%s\n", st.Contract.StatementMD)
		}
	}
	return b.String()
}

func s2SolutionsSystemPrompt() string {
	return `你是算法竞赛金牌选手。请根据给定题目契约与题面，独立写出两份**完全遵循 ACM 标准输入输出（stdin/stdout）**的可运行程序：
1. brute_python：Python 3 暴力解（逻辑最简单直接、绝不耍小聪明，只要求在小数据上 100% 正确）。
2. optimal_go：Go 1.27 最优解（使用 package main、bufio.NewReaderSize / bufio.NewWriterSize 应对大数据，注意 64 位整数溢出，确保在时间限制内轻松 AC）。

硬性要求：
- 两份代码只能使用标准库，不能有任何第三方依赖或额外调试打印。
- 输出格式必须与题面完全一致（空格、换行严格匹配）。

请仅输出一个合法 JSON 对象：
{"brute_python":"完整 Python 3 暴力代码","optimal_go":"完整 Go 最优代码","notes":"时间复杂度简述"}`
}

func s2SolutionsUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 题目：%s\n\n%s\n\n", st.Contract.Title, st.Contract.StatementMD)
	fmt.Fprintf(&b, "输入格式：%s\n输出格式：%s\n数据范围：%s\n边界约定：%s\n时限：%d ms\n",
		st.Contract.InputFormat, st.Contract.OutputFormat, st.Contract.Constraints, st.Contract.EdgeRules, st.Contract.TimeLimitMS)
	if st.LastFailureStage != "" {
		fmt.Fprintf(&b, "\n### 上一轮修复线索（阶段 %s）\n%s\n", st.LastFailureStage, st.LastFailureDetail)
	}
	return b.String()
}

func s3CasesSystemPrompt() string {
	return `你是 OJ 测试数据设计师。请为题目准备混合测试数据（**只需给出输入，不要手算期望输出**，所有期望输出将由沙箱运行标程确定性生成）：
1. sample_inputs：2 组清晰易懂的公开样例输入（小数据，方便用户手算理解题意）。
2. edge_inputs：2~3 组极端边界输入（如最小规模 n=1、全负数/全零、64 位溢出边界、无解或极端答案场景，但规模适中确保 Python 暴力解能在 1 秒内跑完）。
3. generator_python：一段精简（40 行以内）、固定随机种子的 Python 3 数据生成器脚本，规则如下：
   - 从 stdin 读取一行两个字段："<mode> <seed>"（其中 mode 为 "small" 或 "large"，seed 为正整数，例如 "small 1" 或 "large 2"）；
   - 使用 random.Random(seed) 保证 100% 确定性；
   - 当 mode == "small" 时生成适合暴力解 0.5 秒内跑完的小随机合法输入（如 n 在 5~25 之间）；
   - 当 mode == "large" 时生成能验证最优解性能的较大合法输入（但输出文本总字节数严格控制在 48 KiB 以内，例如数组长度 n 在 2000~5000 之间，避免触发沙箱 64 KiB 输出上限 OLE）；
   - 仅使用 Python 标准库（如 sys, random），严格满足题目所有数据范围与约束，只把输入打印到 stdout。

请仅输出一个合法 JSON 对象：
{"sample_inputs":["输入1","输入2"],"edge_inputs":["边界1","边界2"],"generator_python":"完整 Python 3 生成器脚本"}`
}

func s3CasesUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 题目：%s\n\n%s\n\n", st.Contract.Title, st.Contract.StatementMD)
	fmt.Fprintf(&b, "输入格式：%s\n数据范围：%s\n边界约定：%s\n",
		st.Contract.InputFormat, st.Contract.Constraints, st.Contract.EdgeRules)
	if st.LastFailureStage != "" {
		fmt.Fprintf(&b, "\n### 上一轮修复线索（阶段 %s）\n%s\n", st.LastFailureStage, st.LastFailureDetail)
	}
	return b.String()
}

func s6BlindSolveSystemPrompt() string {
	return `你是一名参加算法竞赛的独立选手。请**仅根据下面给出的题面和公开样例**，独立写出一个能通过所有数据范围的 ACM 标准输入输出（stdin/stdout）最优解法。
要求：
- 使用 Go（package main，仅使用标准库，使用 bufio 读写保证性能）或 Python 3（仅当题面数据规模允许 Python 轻松在时限内通过时）。推荐优先使用 Go。
- 不要假设任何题面未提及的隐含约定；输出格式严格匹配公开样例。

请仅输出一个合法 JSON 对象：
{"language":"go","source":"完整可编译运行的源码"}`
}

func s6BlindSolveUserPrompt(st *PipelineState) string {
	var b strings.Builder
	// 故意脱敏不给原题名、不给原始 prompt、不给标程，检验纯题面是否自包含无歧义。
	fmt.Fprintf(&b, "## 算法题\n\n时间限制：%d ms | 内存限制：%d KB\n\n%s\n\n## 公开样例\n",
		st.Contract.TimeLimitMS, st.Contract.MemoryLimitKB, st.Contract.StatementMD)
	for i, s := range st.VerifiedSamples {
		fmt.Fprintf(&b, "\n### 样例 %d\n输入：\n```\n%s\n```\n期望输出：\n```\n%s\n```\n",
			i+1, strings.TrimRight(s.GetInput(), "\n"), strings.TrimRight(s.GetExpectedOutput(), "\n"))
	}
	return b.String()
}
