package gateway

import (
	"fmt"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/hualinli/leetgo/internal/judge"
)

func TestRunResponseReportsExecutorFileError(t *testing.T) {
	_, err := runResponse(judge.Result{}, "", fmt.Errorf("prepare executable: %w", judge.ErrExecutorFile))
	if got := kerrors.FromError(err); got == nil || got.Code != 500 || got.Reason != "RUN_FILE_ERROR" {
		t.Fatalf("expected RUN_FILE_ERROR (500), got %v", got)
	}
}

func TestPartialGoResponseKeepsFinishedCases(t *testing.T) {
	results := []judge.Result{
		{Verdict: "AC", Stdout: "1"},
		{Verdict: "WA", Stdout: "2"},
	}
	samples := []judge.Sample{{Expected: "1"}, {Expected: "2"}, {Expected: "3"}}

	response := partialGoResponse(results, samples, 4, 1500*time.Millisecond)

	if response.Verdict != "WA" {
		t.Fatalf("overall verdict = %q, want the first failure WA", response.Verdict)
	}
	if response.CompileMs != 1500 {
		t.Fatalf("compile ms = %d", response.CompileMs)
	}
	if len(response.Cases) != 3 {
		t.Fatalf("cases = %d, want 2 finished plus 1 interrupted", len(response.Cases))
	}
	for i, want := range []int32{4, 5, 6} {
		if got := response.Cases[i].GetSampleNumber(); got != want {
			t.Fatalf("case %d sample number = %d, want %d", i, got, want)
		}
	}
	if last := response.Cases[2]; last.GetVerdict() != "TLE" || last.GetExpectedOutput() != "" {
		t.Fatalf("interrupted case = %+v", last)
	}
	if response.Cases[0].GetExpectedOutput() != "1" || response.Cases[1].GetExpectedOutput() != "2" {
		t.Fatalf("expected outputs were not attached: %+v", response.Cases)
	}
}
