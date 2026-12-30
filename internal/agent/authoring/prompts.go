package authoring

import (
	"fmt"
	"strings"
)

func s1ContractSystemPrompt() string {
	return `你是 LeetGo 在线判题平台的资深算法出题专家。
你的任务是将管理员给出的题名或考点需求，设计成一道**无歧义、答案唯一、适合 ACM 标准输入输出（stdin/stdout）判题**的算法题，并输出严格 JSON 契约。

硬性要求：
1. **答案必须唯一确定**（平台采用严格文本比对，无 Special Judge）：
   - 遇到多解 / 顺序无关题（如三数之和、全排列、子集、字母异位词分组、N 皇后等），**必须在题面中强制约定确定性的规范输出顺序**（例如：组内升序、组间按字典序升序；字符串按字典序升序；并明确空结果时输出 EMPTY 或 0）。
   - 遇到树题（二叉树/BST/LCA 等），统一用**层序序列化数组**表示（节点值或 null，空格分隔，先给数组长度 n 或整行 token，严格说明空树表示法）。
   - 遇到链表题（反转、环形链表、相交链表、随机链表复制等），统一用**数值序列 + 下标约定**表示（例如环入口下标 pos，-1 表示无环；随机指针给目标下标 -1..n-1；相交链表给两段前缀与公共后缀长度），禁止出现内存地址。
   - 遇到数据结构设计题（如 LRU 缓存、最小栈、Trie、数据流中位数），统一使用**操作指令流协议**（先给操作数 Q 或初始化参数，再给 Q 行固定格式指令如 PUT k v / GET k，并明确每条查询输出一行）。
   - 遇到浮点题（如两有序数组中位数），优先改为输出精确整数（如输出 2*median）或严格约定保留 5 位小数（%.5f），确保 Python 与 Go 格式化结果完全一致。
2. 明确写清输入格式、输出格式、下标是 0-based 还是 1-based、数据范围、以及空输入/无解/64 位整数溢出等边界约定。
3. **brute_max_n**：给出一个正整数（4~200），表示暴力解在 Python 3 中能在 0.3 秒内轻松跑完的最大输入规模 n（指数级 O(2^n)/O(n!) 填 8~10，O(n^3) 填 15~25，O(n^2) 填 40~80）。
4. statement_md 使用规范中文 Markdown（支持 LaTeX 行内 $...$ 与块级 $$...$$），包含「## 题目描述」「## 输入格式」「## 输出格式」「## 数据范围」四节，但**不要在 statement_md 里粘贴样例（样例单独管理）**。
5. slug 必须为全小写英文单词加连字符（如 sliding-window-maximum），不超过 48 字符；若补充要求里指定了 preset_slug，请直接使用该 slug。
6. time_limit_ms 默认 2000，memory_limit_kb 默认 65536。

请仅输出一个合法 JSON 对象（不要任何额外前后缀）：
{"slug":"english-slug","title":"中文题名","difficulty":2,"tags":["数组","滑动窗口"],"archetype":"standard","brute_max_n":20,"statement_md":"完整 Markdown 题面","input_format":"精确输入格式摘要","output_format":"精确输出格式摘要","constraints":"精确数据范围","edge_rules":"边界约定","time_limit_ms":2000,"memory_limit_kb":65536}`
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
		fmt.Fprintf(&b, "\n### 上一轮验证失败反馈（第 %d 轮修复）\n失败阶段：%s\n失败详情：%s\n请修正题面或契约中的歧义与缺陷，确保后续双解对拍与独立盲解能一次通过。\n",
			st.RepairRound, st.LastFailureStage, st.LastFailureDetail)
		if st.Contract != nil {
			fmt.Fprintf(&b, "上一轮题面参考：\n%s\n", st.Contract.StatementMD)
		}
	}
	return b.String()
}

func s2SolutionsSystemPrompt() string {
	return `你是算法竞赛金牌选手。请根据给定题目契约与题面，独立写出两份**完全遵循 ACM 标准输入输出（stdin/stdout）**的可运行程序：
1. brute_python：Python 3 暴力解（逻辑最简单直接、绝不耍小聪明，只要求在规模 <= brute_max_n 时 100% 正确；若涉及多解排序、树/链表解析、指令流，必须严格按题面规范排序与格式化输出）。
2. optimal_go：Go 1.27 最优解（使用 package main、bufio.NewReaderSize / bufio.NewWriterSize 应对大数据，注意 64 位整数溢出、空输入和边界情况，确保在时间限制内轻松 AC）。

硬性要求：
- 两份代码只能使用标准库，不能有任何第三方依赖或额外调试打印。
- 输出格式（空格、换行、无解标记、小数位数、排序规则）必须与题面完全一致，且 brute_python 与 optimal_go 输出必须逐字符一致。
- 若使用 Go 切分或读取大数据，切记 defer out.Flush()，不要用默认 64KB 缓冲的 bufio.Scanner 读取可能超过 64KB 的单行（请使用 bufio.Reader + fmt.Fscan 或扩大 Scanner buffer）。

请仅输出一个合法 JSON 对象：
{"brute_python":"完整 Python 3 暴力代码","optimal_go":"完整 Go 最优代码","notes":"时间复杂度简述"}`
}

func s2SolutionsUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 题目：%s（题型：%s，暴力规模上限 brute_max_n=%d）\n\n%s\n\n",
		st.Contract.Title, st.Contract.Archetype, st.Contract.BruteMaxN, st.Contract.StatementMD)
	fmt.Fprintf(&b, "输入格式：%s\n输出格式：%s\n数据范围：%s\n边界约定：%s\n时限：%d ms\n",
		st.Contract.InputFormat, st.Contract.OutputFormat, st.Contract.Constraints, st.Contract.EdgeRules, st.Contract.TimeLimitMS)
	if st.LastFailureStage != "" {
		fmt.Fprintf(&b, "\n### 定向修复线索（第 %d 轮，失败阶段：%s）\n%s\n",
			st.RepairRound, st.LastFailureStage, st.LastFailureDetail)
		if st.RepairTarget == nodeS2Solutions && st.Solutions != nil {
			fmt.Fprintf(&b, "\n上一轮出错的 Go 最优解（请直接定位并修复 bug）：\n```go\n%s\n```\n", truncateText(st.Solutions.OptimalGo, 4000))
			fmt.Fprintf(&b, "\n上一轮 Python 暴力解（核对是否暴力解自身有误）：\n```python\n%s\n```\n", truncateText(st.Solutions.BrutePython, 3000))
		}
	}
	return b.String()
}

func s3CasesSystemPrompt() string {
	return `你是 OJ 测试数据设计师。请为题目准备混合测试数据（**只需给出输入，不要手算期望输出**，所有期望输出将由沙箱运行标程确定性生成）：
1. sample_inputs：2 组清晰易懂的公开样例输入（小数据，方便用户手算理解题意）。
2. edge_inputs：2~3 组极端边界输入（如最小规模、空结果/无解、负数/零、64 位溢出边界、多解排序验证场景，规模必须严格 <= brute_max_n 以确保 Python 暴力解 0.3 秒内跑完）。
3. generator_python：一段精简（50 行以内）、固定随机种子的 Python 3 数据生成器脚本，规则如下：
   - 从 stdin 读取一行两个字段："<mode> <seed>"（其中 mode 为 "small" 或 "large"，seed 为正整数，例如 "small 1" 或 "large 2"）；
   - 使用 random.Random(seed) 保证 100% 确定性；
   - 当 mode == "small" 时生成的规模**必须严格 <= brute_max_n**，保证 Python 暴力解 0.3 秒内跑完；
   - 当 mode == "large" 时生成能验证最优解性能的较大合法输入，但**输出文本总字节数严格控制在 48 KiB 以内**（避免触发沙箱 64 KiB 输出上限 OLE）；
   - 仅使用 Python 标准库（如 sys, random），**严格满足题目所有结构与约束**（如严格递增、合法树/BST、合法环入口 pos、唯一解或合法操作指令），只把输入打印到 stdout。

请仅输出一个合法 JSON 对象：
{"sample_inputs":["输入1","输入2"],"edge_inputs":["边界1","边界2"],"generator_python":"完整 Python 3 生成器脚本"}`
}

func s3CasesUserPrompt(st *PipelineState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 题目：%s（题型：%s，暴力规模上限 brute_max_n=%d）\n\n%s\n\n",
		st.Contract.Title, st.Contract.Archetype, st.Contract.BruteMaxN, st.Contract.StatementMD)
	fmt.Fprintf(&b, "输入格式：%s\n数据范围：%s\n边界约定：%s\n",
		st.Contract.InputFormat, st.Contract.Constraints, st.Contract.EdgeRules)
	if st.LastFailureStage != "" {
		fmt.Fprintf(&b, "\n### 定向修复线索（第 %d 轮，失败阶段：%s）\n%s\n",
			st.RepairRound, st.LastFailureStage, st.LastFailureDetail)
		if st.RepairTarget == nodeS3Cases && st.RawCases != nil {
			fmt.Fprintf(&b, "\n上一轮生成器脚本（请直接修正生成逻辑或缩小规模）：\n```python\n%s\n```\n",
				truncateText(st.RawCases.GeneratorPython, 3000))
		}
	}
	return b.String()
}

func s6BlindSolveSystemPrompt() string {
	return `你是一名参加算法竞赛的独立选手。请**仅根据下面给出的题面和公开样例**，独立写出一个能通过所有数据范围的 ACM 标准输入输出（stdin/stdout）最优解法。
要求：
- 使用 Go（package main，仅使用标准库，使用 bufio.Reader/bufio.Writer 读写保证性能，勿用默认 64KB bufio.Scanner 读超长单行）或 Python 3（仅当题面数据规模允许 Python 轻松在时限内通过时）。推荐优先使用 Go。
- 不要假设任何题面未提及的隐含约定；输出格式严格匹配题面要求与公开样例。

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
