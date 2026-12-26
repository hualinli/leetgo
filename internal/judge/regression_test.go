package judge_test

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func newRealGoJudgeRunner(t *testing.T) *judge.Runner {
	t.Helper()
	addr := strings.TrimSpace(os.Getenv("LEETGO_TEST_GO_JUDGE"))
	if addr == "" {
		t.Skip("LEETGO_TEST_GO_JUDGE not set; skipping real go-judge regression tests")
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial go-judge %q: %v", addr, err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	pythonPath := strings.TrimSpace(os.Getenv("GO_JUDGE_PYTHON"))
	if pythonPath == "" {
		pythonPath = "/usr/bin/python3"
	}
	return judge.NewRunner(conn, os.Getenv("GO_JUDGE_TOKEN"), pythonPath)
}

func TestGoJudgeRegression(t *testing.T) {
	runner := newRealGoJudgeRunner(t)

	sumCases := []judge.TestCase{
		{Kind: "sample", Ordinal: 1, Input: "2 3\n", Expected: "5\n"},
		{Kind: "hidden", Ordinal: 1, Input: "-10 42\n", Expected: "32\n"},
	}

	const pyAC = "import sys\na, b = map(int, sys.stdin.read().split())\nprint(a + b)\n"
	const goAC = `package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var a, b int64
	fmt.Fscan(in, &a, &b)
	fmt.Println(a + b)
}
`

	t.Run("Python/AC", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      pyAC,
			Cases:       sumCases,
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "AC" || report.PassedCases != 2 || report.TotalCases != 2 ||
			report.FailedCase != nil || report.ExecDuration <= 0 {
			t.Fatalf("unexpected Python AC report: %+v", report)
		}
	})

	t.Run("Python/WA", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      "print(0)\n",
			Cases:       sumCases,
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "WA" || report.PassedCases != 0 || report.TotalCases != 2 ||
			report.FailedCase == nil || strings.TrimSpace(report.FailedCase.Actual) != "0" {
			t.Fatalf("unexpected Python WA report: %+v", report)
		}
	})

	t.Run("Python/CE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      "def broken(:\n    pass\n",
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "CE" || report.CompileOutput == "" {
			t.Fatalf("unexpected Python CE report: %+v", report)
		}
	})

	t.Run("Python/RE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      "print(1 // 0)\n",
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "RE" || report.FailedCase == nil ||
			!strings.Contains(report.FailedCase.Stderr, "ZeroDivisionError") {
			t.Fatalf("unexpected Python RE report: %+v", report)
		}
	})

	t.Run("Python/TLE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      "while True:\n    pass\n",
			Cases:       sumCases[:1],
			CPULimit:    500 * time.Millisecond,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "TLE" {
			t.Fatalf("unexpected Python TLE report: %+v", report)
		}
	})

	t.Run("Python/MLE", func(t *testing.T) {
		const pyMLE = "buf = bytearray(128 << 20)\nfor i in range(0, len(buf), 4096):\n    buf[i] = 1\nprint(len(buf))\n"
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      pyMLE,
			Cases:       sumCases[:1],
			CPULimit:    2 * time.Second,
			MemoryLimit: 32 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "MLE" {
			t.Fatalf("unexpected Python MLE report: %+v", report)
		}
	})

	t.Run("Python/OLE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      "print('a' * (128 << 10))\n",
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "OLE" {
			t.Fatalf("unexpected Python OLE report: %+v", report)
		}
	})

	t.Run("Python/Sleep", func(t *testing.T) {
		started := time.Now()
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      "import time\ntime.sleep(60)\nprint('ok')\n",
			Cases:       sumCases[:1],
			CPULimit:    500 * time.Millisecond,
			MemoryLimit: 64 << 20,
		})
		elapsed := time.Since(started)
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "TLE" || elapsed >= 5*time.Second {
			t.Fatalf("unexpected Python Sleep report=%+v elapsed=%v", report, elapsed)
		}
	})

	t.Run("Python/ForkBomb", func(t *testing.T) {
		const pyFork = "import os\nwhile True:\n    os.fork()\n"
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      pyFork,
			Cases:       sumCases[:1],
			CPULimit:    500 * time.Millisecond,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "RE" {
			t.Fatalf("unexpected Python ForkBomb report: %+v", report)
		}
		// 拦截后沙箱应保持健康，可正常执行后续判题。
		after, err := runner.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      pyAC,
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil || after.Verdict != "AC" {
			t.Fatalf("sandbox unhealthy after Python ForkBomb: err=%v report=%+v", err, after)
		}
	})

	t.Run("Go/AC", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      goAC,
			Cases:       sumCases,
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "AC" || report.PassedCases != 2 || report.TotalCases != 2 ||
			report.FailedCase != nil || report.CompileDuration <= 0 || report.ExecDuration <= 0 {
			t.Fatalf("unexpected Go AC report: %+v", report)
		}
	})

	t.Run("Go/WA", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      "package main\nimport \"fmt\"\nfunc main() { fmt.Println(0) }\n",
			Cases:       sumCases,
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "WA" || report.PassedCases != 0 || report.FailedCase == nil {
			t.Fatalf("unexpected Go WA report: %+v", report)
		}
	})

	t.Run("Go/CE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      "package main\nfunc main() { invalid syntax }\n",
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "CE" || report.CompileOutput == "" || report.CompileDuration <= 0 {
			t.Fatalf("unexpected Go CE report: %+v", report)
		}
	})

	t.Run("Go/RE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      "package main\nfunc main() { panic(\"boom\") }\n",
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "RE" || report.FailedCase == nil ||
			!strings.Contains(report.FailedCase.Stderr, "boom") {
			t.Fatalf("unexpected Go RE report: %+v", report)
		}
	})

	t.Run("Go/TLE", func(t *testing.T) {
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      "package main\nfunc main() { for {} }\n",
			Cases:       sumCases[:1],
			CPULimit:    500 * time.Millisecond,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "TLE" {
			t.Fatalf("unexpected Go TLE report: %+v", report)
		}
	})

	t.Run("Go/MLE", func(t *testing.T) {
		const goMLE = `package main

import "fmt"

func main() {
	b := make([]byte, 128<<20)
	for i := 0; i < len(b); i += 4096 {
		b[i] = 1
	}
	fmt.Println(b[0])
}
`
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      goMLE,
			Cases:       sumCases[:1],
			CPULimit:    2 * time.Second,
			MemoryLimit: 32 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "MLE" {
			t.Fatalf("unexpected Go MLE report: %+v", report)
		}
	})

	t.Run("Go/OLE", func(t *testing.T) {
		const goOLE = `package main

import (
	"bytes"
	"os"
)

func main() {
	_, _ = os.Stdout.Write(bytes.Repeat([]byte("a"), 128<<10))
}
`
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      goOLE,
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "OLE" {
			t.Fatalf("unexpected Go OLE report: %+v", report)
		}
	})

	t.Run("Go/Sleep", func(t *testing.T) {
		started := time.Now()
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      "package main\nimport \"time\"\nfunc main() { time.Sleep(60 * time.Second) }\n",
			Cases:       sumCases[:1],
			CPULimit:    500 * time.Millisecond,
			MemoryLimit: 64 << 20,
		})
		elapsed := time.Since(started)
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "TLE" || elapsed >= 5*time.Second {
			t.Fatalf("unexpected Go Sleep report=%+v elapsed=%v", report, elapsed)
		}
	})

	t.Run("Go/ForkBomb", func(t *testing.T) {
		const goFork = `package main

import (
	"runtime"
	"time"
)

func main() {
	for range 64 {
		go func() {
			runtime.LockOSThread()
			time.Sleep(10 * time.Second)
		}()
	}
	time.Sleep(10 * time.Second)
}
`
		report, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      goFork,
			Cases:       sumCases[:1],
			CPULimit:    500 * time.Millisecond,
			MemoryLimit: 64 << 20,
		})
		if err != nil {
			t.Fatalf("Judge err = %v", err)
		}
		if report.Verdict != "RE" && report.Verdict != "TLE" {
			t.Fatalf("unexpected Go ForkBomb report: %+v", report)
		}
		after, err := runner.Judge(t.Context(), judge.Request{
			Language:    "go",
			Source:      goAC,
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err != nil || after.Verdict != "AC" {
			t.Fatalf("sandbox unhealthy after Go ForkBomb: err=%v report=%+v", err, after)
		}
	})

	t.Run("Go/WarmCompileLatency", func(t *testing.T) {
		const goWarm = `package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Split(bufio.ScanWords)
	var sum int64
	for sc.Scan() {
		v, _ := strconv.ParseInt(strings.TrimSpace(sc.Text()), 10, 64)
		sum += v
	}
	fmt.Println(sum)
}
`
		req := judge.Request{
			Language:    "go",
			Source:      goWarm,
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		}
		// 预热一次容器页缓存后统计 5 次编译耗时。
		if warm, err := runner.Judge(t.Context(), req); err != nil || warm.Verdict != "AC" {
			t.Fatalf("warmup failed: err=%v report=%+v", err, warm)
		}
		samples := make([]time.Duration, 0, 5)
		for range 5 {
			report, err := runner.Judge(t.Context(), req)
			if err != nil || report.Verdict != "AC" {
				t.Fatalf("warm compile run failed: err=%v report=%+v", err, report)
			}
			samples = append(samples, report.CompileDuration)
		}
		slices.Sort(samples)
		p50 := samples[len(samples)/2]
		p95 := samples[len(samples)-1]
		t.Logf("Go warm compile samples=%v p50=%v p95=%v", samples, p50, p95)
		if p95 >= 500*time.Millisecond {
			t.Fatalf("Go warm compile p95 = %v, want < 500ms", p95)
		}
	})

	t.Run("AuthTokenEnforced", func(t *testing.T) {
		token := os.Getenv("GO_JUDGE_TOKEN")
		if token == "" {
			t.Skip("GO_JUDGE_TOKEN not set; skipping auth token enforcement check")
		}
		addr := strings.TrimSpace(os.Getenv("LEETGO_TEST_GO_JUDGE"))
		conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatalf("dial go-judge %q: %v", addr, err)
		}
		defer conn.Close()

		pythonPath := strings.TrimSpace(os.Getenv("GO_JUDGE_PYTHON"))
		if pythonPath == "" {
			pythonPath = "/usr/bin/python3"
		}
		unauth := judge.NewRunner(conn, "", pythonPath)
		_, err = unauth.Judge(t.Context(), judge.Request{
			Language:    "python",
			Source:      pyAC,
			Cases:       sumCases[:1],
			CPULimit:    time.Second,
			MemoryLimit: 64 << 20,
		})
		if err == nil {
			t.Fatal("expected unauthenticated go-judge request to fail when GO_JUDGE_TOKEN is set")
		}
		t.Logf("unauthenticated go-judge rejected as expected: %v", err)
	})

	t.Run("FunctionMode", func(t *testing.T) {
		pyTwoSumDriver := `def run(mod, raw_input: str) -> str:
    tokens = raw_input.split()
    n, target = int(tokens[0]), int(tokens[1])
    nums = [int(tokens[2 + i]) for i in range(n)]
    ans = mod.Solution().twoSum(nums, target)
    a, b = sorted([int(ans[0]), int(ans[1])])
    return f"{a} {b}"
`
		goTwoSumDriver := `package main
import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)
func leetgoRun(raw string) (string, error) {
	fields := strings.Fields(raw)
	n, err := strconv.Atoi(fields[0])
	if err != nil { return "", err }
	target, err := strconv.Atoi(fields[1])
	if err != nil { return "", err }
	nums := make([]int, n)
	for i := range n {
		nums[i], err = strconv.Atoi(fields[2+i])
		if err != nil { return "", err }
	}
	ans := twoSum(nums, target)
	sort.Ints(ans)
	return fmt.Sprintf("%d %d", ans[0], ans[1]), nil
}
`
		cases := []judge.TestCase{
			{Kind: "sample", Ordinal: 1, Input: "4 9\n2 7 11 15", Expected: "0 1"},
			{Kind: "hidden", Ordinal: 1, Input: "3 6\n3 2 4", Expected: "1 2"},
		}

		// Python AC + stdout 调试输出隔离到 stderr。
		pyACSrc := `class Solution:
    def twoSum(self, nums, target):
        print("debug-py")
        seen = {}
        for i, x in enumerate(nums):
            if target - x in seen:
                return [seen[target - x], i]
            seen[x] = i
`
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "python", Source: pyACSrc, Driver: pyTwoSumDriver, Cases: cases, CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "AC" || report.PassedCases != 2 {
			t.Fatalf("Python function AC = %+v (failed=%+v), %v", report, report.FailedCase, err)
		}
		pyDebugRun, err := runner.RunWithDriver(t.Context(), pyACSrc, pyTwoSumDriver, cases[0].Input, cases[0].Expected, time.Second, 64<<20)
		if err != nil || pyDebugRun.Verdict != "AC" || !strings.Contains(pyDebugRun.Stderr, "debug-py") {
			t.Fatalf("Python function debug stdout isolation = %+v, %v", pyDebugRun, err)
		}

		// Python WA / CE（精确行号） / RE。
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "python", Source: "class Solution:\n    def twoSum(self, nums, target):\n        return [0, 0]\n", Driver: pyTwoSumDriver, Cases: cases, CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "WA" {
			t.Fatalf("Python function WA = %+v, %v", report, err)
		}
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "python", Source: "class Solution:\n    def twoSum(self, nums, target):\n        broken(:\n", Driver: pyTwoSumDriver, Cases: cases[:1], CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "CE" || !strings.Contains(report.CompileOutput, "solution.py") || !strings.Contains(report.CompileOutput, "line 3") {
			t.Fatalf("Python function CE = %+v, %v", report, err)
		}
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "python", Source: "class Solution:\n    def twoSum(self, nums, target):\n        return 1 // 0\n", Driver: pyTwoSumDriver, Cases: cases[:1], CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "RE" {
			t.Fatalf("Python function RE = %+v, %v", report, err)
		}

		// Go AC（省略 package 声明）+ fmt.Println 隔离到 stderr。
		goACSrc := `import "fmt"
func twoSum(nums []int, target int) []int {
	fmt.Println("debug-go")
	seen := map[int]int{}
	for i, x := range nums {
		if j, ok := seen[target-x]; ok {
			return []int{j, i}
		}
		seen[x] = i
	}
	return nil
}
`
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "go", Source: goACSrc, Driver: goTwoSumDriver, Cases: cases, CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "AC" || report.PassedCases != 2 {
			t.Fatalf("Go function AC = %+v, %v", report, err)
		}
		build, goResults, _, err := runner.RunGoWithDriver(t.Context(), goACSrc, goTwoSumDriver, []judge.Sample{{Input: cases[0].Input, Expected: cases[0].Expected}}, time.Second, 64<<20)
		if err != nil || build.Verdict != "OK" || len(goResults) != 1 || goResults[0].Verdict != "AC" || !strings.Contains(goResults[0].Stderr, "debug-go") {
			t.Fatalf("Go function debug stdout isolation = build=%+v results=%+v err=%v", build, goResults, err)
		}

		// Go WA / CE（//line solution.go:1 保持精确行号） / RE。
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "go", Source: "func twoSum(nums []int, target int) []int {\n\treturn []int{0, 0}\n}\n", Driver: goTwoSumDriver, Cases: cases, CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "WA" {
			t.Fatalf("Go function WA = %+v, %v", report, err)
		}
		goCESrc := "func twoSum(nums []int, target int) []int {\n\treturn unknownVar\n}\n"
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "go", Source: goCESrc, Driver: goTwoSumDriver, Cases: cases[:1], CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "CE" || !strings.Contains(report.CompileOutput, "solution.go:2") {
			t.Fatalf("Go function CE (line number) = %+v, %v", report, err)
		}
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "go", Source: "func twoSum(nums []int, target int) []int {\n\tpanic(\"boom\")\n}\n", Driver: goTwoSumDriver, Cases: cases[:1], CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "RE" {
			t.Fatalf("Go function RE = %+v, %v", report, err)
		}

		// Python PRELUDE 与 Go ListNode 自定义数据结构（反转链表，ACM 纯文本输入/输出）。
		pyListDriver := `class ListNode:
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next
PRELUDE = {"ListNode": ListNode}
def run(mod, raw_input: str) -> str:
    tokens = raw_input.split()
    n = int(tokens[0])
    vals = [int(tokens[1 + i]) for i in range(n)]
    dummy = ListNode(0)
    cur = dummy
    for v in vals:
        cur.next = ListNode(v)
        cur = cur.next
    head = mod.Solution().reverseList(dummy.next)
    out = []
    while head is not None:
        out.append(str(head.val))
        head = head.next
    return " ".join(out)
`
		pyListSol := `class Solution:
    def reverseList(self, head: ListNode | None) -> ListNode | None:
        prev = None
        cur = head
        while cur is not None:
            nxt = cur.next
            cur.next = prev
            prev = cur
            cur = nxt
        return prev
`
		listCases := []judge.TestCase{
			{Kind: "sample", Ordinal: 1, Input: "5\n1 2 3 4 5", Expected: "5 4 3 2 1"},
			{Kind: "edge", Ordinal: 1, Input: "0", Expected: ""},
		}
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "python", Source: pyListSol, Driver: pyListDriver, Cases: listCases, CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "AC" || report.PassedCases != 2 {
			t.Fatalf("Python ListNode AC = %+v, %v", report, err)
		}
		goListDriver := `package main
import (
	"strconv"
	"strings"
)
type ListNode struct {
	Val  int
	Next *ListNode
}
func leetgoRun(raw string) (string, error) {
	fields := strings.Fields(raw)
	n, err := strconv.Atoi(fields[0])
	if err != nil { return "", err }
	dummy := &ListNode{}
	cur := dummy
	for i := range n {
		v, err := strconv.Atoi(fields[1+i])
		if err != nil { return "", err }
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	head := reverseList(dummy.Next)
	out := []string{}
	for c := head; c != nil; c = c.Next {
		out = append(out, strconv.Itoa(c.Val))
	}
	return strings.Join(out, " "), nil
}
`
		goListSol := `func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for cur := head; cur != nil; {
		nxt := cur.Next
		cur.Next = prev
		prev = cur
		cur = nxt
	}
	return prev
}
`
		if report, err := runner.Judge(t.Context(), judge.Request{
			Language: "go", Source: goListSol, Driver: goListDriver, Cases: listCases, CPULimit: time.Second, MemoryLimit: 64 << 20,
		}); err != nil || report.Verdict != "AC" || report.PassedCases != 2 {
			t.Fatalf("Go ListNode AC = %+v, %v", report, err)
		}
	})

	t.Run("ReferenceSolutions/range-sum-queries", func(t *testing.T) {
		cases := []judge.TestCase{
			{Kind: "sample", Ordinal: 1, Input: "5 3\n3 -2 4 1 -1\n0 4\n1 3\n2 2", Expected: "5\n3\n4"},
			{Kind: "sample", Ordinal: 2, Input: "1 1\n-7\n0 0", Expected: "-7"},
			{Kind: "hidden", Ordinal: 1, Input: "6 4\n-5 10 -3 7 -2 4\n0 5\n1 4\n0 0\n3 5", Expected: "11\n12\n-5\n9"},
			{Kind: "edge", Ordinal: 1, Input: "4 2\n1000000000 1000000000 1000000000 1000000000\n0 3\n1 3", Expected: "4000000000\n3000000000"},
			{Kind: "edge", Ordinal: 2, Input: "3 2\n-1000000000 0 -1000000000\n0 2\n1 1", Expected: "-2000000000\n0"},
		}
		for _, tc := range []struct {
			lang string
			file string
		}{
			{lang: "go", file: "../../db/seed/solutions/range-sum-queries/solution.go"},
			{lang: "python", file: "../../db/seed/solutions/range-sum-queries/solution.py"},
		} {
			src, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatalf("read %s: %v", tc.file, err)
			}
			report, err := runner.Judge(t.Context(), judge.Request{
				Language:    tc.lang,
				Source:      string(src),
				Cases:       cases,
				CPULimit:    2 * time.Second,
				MemoryLimit: 64 << 20,
			})
			if err != nil || report.Verdict != "AC" || report.PassedCases != int32(len(cases)) {
				t.Fatalf("reference solution %s (%s) = %+v (failed=%+v), err=%v", tc.lang, tc.file, report, report.FailedCase, err)
			}
		}
	})
}
