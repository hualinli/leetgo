package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"github.com/hualinli/leetgo/internal/biz"
)

type stubAgentServiceRepo struct {
	biz.AgentRepo
	dc        *biz.DiagnosisContext
	err       error
	recorded  []biz.LLMCall
	recordErr error
}

func (s *stubAgentServiceRepo) GetDiagnosisContext(context.Context, uuid.UUID, string) (*biz.DiagnosisContext, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.dc, nil
}

func (s *stubAgentServiceRepo) GetHintContext(context.Context, uuid.UUID, string) (*biz.HintContext, error) {
	return nil, biz.ErrProblemNotFound
}

func (s *stubAgentServiceRepo) RecordLLMCall(_ context.Context, call biz.LLMCall) (string, error) {
	if s.recordErr != nil {
		return "", s.recordErr
	}
	s.recorded = append(s.recorded, call)
	return "01K00000000000000000000099", nil
}

func TestAgentCoreService(t *testing.T) {
	userID := uuid.New().String()
	subID := strings.Repeat("A", 26)
	verID := "01K00000000000000000000101"

	repo := &stubAgentServiceRepo{
		dc: &biz.DiagnosisContext{
			SubmissionID:     subID,
			ProblemVersionID: verID,
			Slug:             "range-sum-queries",
			Title:            "区间和查询",
			Statement:        "题面",
			TimeLimitMS:      2000,
			MemoryLimitKB:    65536,
			Language:         "go",
			Mode:             "stdin_stdout",
			Source:           "package main\nfunc main(){}\n",
			State:            "judged",
			Verdict:          "WA",
			FailedCase:       &biz.SubmissionFailedCase{Kind: "sample", Ordinal: 1, Input: "1 1\n1\n0 0", Expected: "1", Actual: "0"},
			ReferenceSolution: &biz.ReferenceSolution{
				ID: "01K000000000000000000001RG", Kind: "optimal", Language: "go", Source: "package main\nfunc main(){}\n",
			},
		},
	}
	svc := NewAgentCoreService(biz.NewAgentUsecase(repo))

	if _, err := svc.GetDiagnosisContext(t.Context(), &agentv1.GetDiagnosisContextRequest{UserId: "bad", SubmissionId: subID}); !errors.Is(err, biz.ErrUserInvalidArgument) {
		t.Fatalf("bad user_id: got %v", err)
	}
	if _, err := svc.GetDiagnosisContext(t.Context(), &agentv1.GetDiagnosisContextRequest{UserId: userID, SubmissionId: "bad"}); !errors.Is(err, biz.ErrSubmissionInvalidID) {
		t.Fatalf("bad submission_id: got %v", err)
	}

	got, err := svc.GetDiagnosisContext(t.Context(), &agentv1.GetDiagnosisContextRequest{UserId: userID, SubmissionId: subID})
	if err != nil {
		t.Fatalf("GetDiagnosisContext: %v", err)
	}
	if got.GetSubmissionId() != subID || got.GetReferenceSolution().GetLanguage() != "go" || got.GetFailedCase().GetExpected() != "1" {
		t.Fatalf("unexpected response: %+v", got)
	}

	rec, err := svc.RecordLlmCall(t.Context(), &agentv1.RecordLlmCallRequest{
		UserId:           userID,
		SubmissionId:     subID,
		ProblemVersionId: verID,
		Purpose:          "wa_diagnose",
		Model:            "gpt-4o-mini",
		PromptTokens:     10,
		CompletionTokens: 20,
		TotalTokens:      30,
		LatencyMs:        250,
		Status:           "ok",
	})
	if err != nil || rec.GetId() == "" || len(repo.recorded) != 1 {
		t.Fatalf("RecordLlmCall: resp=%+v err=%v len=%d", rec, err, len(repo.recorded))
	}
}
