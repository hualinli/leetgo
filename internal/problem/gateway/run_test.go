package gateway

import (
	"fmt"
	"testing"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/hualinli/leetgo/internal/judge"
)

func TestRunResponseReportsExecutorFileError(t *testing.T) {
	_, err := runResponse(judge.Result{}, "", fmt.Errorf("prepare executable: %w", judge.ErrExecutorFile))
	if got := kerrors.FromError(err); got == nil || got.Code != 500 || got.Reason != "RUN_FILE_ERROR" {
		t.Fatalf("expected RUN_FILE_ERROR (500), got %v", got)
	}
}
