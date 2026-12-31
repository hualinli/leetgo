package service_test

import (
	"testing"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/judge"
)

func TestExpectedOutputLimitMatchesCollector(t *testing.T) {
	if biz.MaxExpectedOutputBytes != judge.OutputLimitBytes {
		t.Fatalf("problem limit %d, collector %d", biz.MaxExpectedOutputBytes, judge.OutputLimitBytes)
	}
}
