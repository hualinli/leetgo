package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestCompareSessionRealGoJudge(t *testing.T) {
	addr := strings.TrimSpace(os.Getenv("LEETGO_TEST_GO_JUDGE"))
	if addr == "" {
		t.Skip("LEETGO_TEST_GO_JUDGE not set")
	}
	token := os.Getenv("GO_JUDGE_TOKEN")
	pythonPath := os.Getenv("GO_JUDGE_PYTHON")
	if pythonPath == "" {
		pythonPath = "/usr/bin/python3"
	}

	refBytes, err := os.ReadFile(filepath.Join("..", "..", "db", "seed", "solutions", "range-sum-queries", "solution.go"))
	if err != nil {
		t.Fatal(err)
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	runner := judge.NewRunnerWithSlots(conn, token, pythonPath, 2)
	sandbox := NewJudgeSandboxAdapter(runner)

	// 1. Go ACM 错解（int32 溢出）：正常输入一致，大数输入实证 WA 差异。
	dc := sampleDiagnosisContext()
	dc.Language = "go"
	dc.Mode = "stdin_stdout"
	dc.Source = `package main
import ("bufio"; "fmt"; "os")
func main() {
	in := bufio.NewReader(os.Stdin)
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
`
	dc.ReferenceSolution.Language = "go"
	dc.ReferenceSolution.Source = string(refBytes)

	sess := newCompareSession(dc, sandbox, 6, nil)
	t.Cleanup(func() { sess.Close(t.Context()) })

	r1, err := sess.Compare(t.Context(), "2 1\n1 2\n0 1")
	if err != nil || !r1.Valid || !r1.Matched || r1.VerifiedDiff {
		t.Fatalf("small matching case -> res=%+v err=%v", r1, err)
	}
	r2, err := sess.Compare(t.Context(), "3 1\n1000000000 1000000000 1000000000\n0 2")
	if err != nil || !r2.Valid || !r2.VerifiedDiff || strings.TrimSpace(r2.Expected) != "3000000000" {
		t.Fatalf("overflow diff case -> res=%+v err=%v", r2, err)
	}

	calls, _, best := sess.stats()
	if calls != 2 || best == nil || best.GetInput() != "3 1\n1000000000 1000000000 1000000000\n0 2" {
		t.Fatalf("unexpected session stats: calls=%d best=%+v", calls, best)
	}
}
