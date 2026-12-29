//go:build eval

package main

import (
	"testing"

	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
)

func TestControlAttributionWithoutOutputDifference(t *testing.T) {
	var m controlMetrics
	m.observe(&agentv1.DiagnoseResult{RootCause: "整数溢出", LineStart: 1, Suggestion: "修改变量类型"})
	m.observe(&agentv1.DiagnoseResult{Suggestion: "无需修改"})
	if m.total != 2 || m.differences != 0 || m.attributions != 1 || m.suggestions != 1 || len(m.notes) != 2 {
		t.Fatalf("control metrics: %+v", m)
	}
}
