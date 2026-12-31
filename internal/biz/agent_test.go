package biz

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type stubAgentRepo struct {
	AgentRepo
	dc        *DiagnosisContext
	err       error
	recorded  []LLMCall
	recordErr error
}

func (s *stubAgentRepo) GetDiagnosisContext(context.Context, uuid.UUID, string) (*DiagnosisContext, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.dc, nil
}

func (s *stubAgentRepo) GetHintContext(context.Context, uuid.UUID, string) (*HintContext, error) {
	return nil, ErrProblemNotFound
}

func (s *stubAgentRepo) RecordLLMCall(_ context.Context, call LLMCall) (string, error) {
	if s.recordErr != nil {
		return "", s.recordErr
	}
	s.recorded = append(s.recorded, call)
	return "01KAGENTLLMCALL00000000001", nil
}

func TestAgentUsecaseGetDiagnosisContext(t *testing.T) {
	userID := uuid.New()
	subID := "AAAAAAAAAAAAAAAAAAAAAAAAAA"

	t.Run("rejects non-WA submission", func(t *testing.T) {
		uc := NewAgentUsecase(&stubAgentRepo{dc: &DiagnosisContext{
			SubmissionID: subID, State: "judged", Verdict: "AC",
			ReferenceSolution: &ReferenceSolution{Language: "go", Source: "package main"},
		}})
		if _, err := uc.GetDiagnosisContext(t.Context(), userID, subID); !errors.Is(err, ErrAgentSubmissionNotWA) {
			t.Fatalf("got err = %v, want ErrAgentSubmissionNotWA", err)
		}
	})

	t.Run("rejects queued submission", func(t *testing.T) {
		uc := NewAgentUsecase(&stubAgentRepo{dc: &DiagnosisContext{
			SubmissionID: subID, State: "queued",
		}})
		if _, err := uc.GetDiagnosisContext(t.Context(), userID, subID); !errors.Is(err, ErrAgentSubmissionNotWA) {
			t.Fatalf("got err = %v, want ErrAgentSubmissionNotWA", err)
		}
	})

	t.Run("rejects missing approved reference solution", func(t *testing.T) {
		uc := NewAgentUsecase(&stubAgentRepo{dc: &DiagnosisContext{
			SubmissionID: subID, State: "judged", Verdict: "WA",
		}})
		if _, err := uc.GetDiagnosisContext(t.Context(), userID, subID); !errors.Is(err, ErrAgentReferenceNotFound) {
			t.Fatalf("got err = %v, want ErrAgentReferenceNotFound", err)
		}
	})

	t.Run("returns WA diagnosis context with reference", func(t *testing.T) {
		want := &DiagnosisContext{
			SubmissionID:      subID,
			ProblemVersionID:  "01K00000000000000000000101",
			Slug:              "range-sum-queries",
			State:             "judged",
			Verdict:           "WA",
			ReferenceSolution: &ReferenceSolution{ID: "01KREF", Language: "go", Source: "package main"},
		}
		uc := NewAgentUsecase(&stubAgentRepo{dc: want})
		got, err := uc.GetDiagnosisContext(t.Context(), userID, subID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})
}

func TestAgentUsecaseRecordLLMCall(t *testing.T) {
	repo := &stubAgentRepo{}
	uc := NewAgentUsecase(repo)
	userID := uuid.New()

	if _, err := uc.RecordLLMCall(t.Context(), LLMCall{UserID: userID, Purpose: "", Model: "gpt-4o-mini", Status: "ok"}); !errors.Is(err, ErrAgentInvalidArgument) {
		t.Fatalf("empty purpose: got %v", err)
	}
	if _, err := uc.RecordLLMCall(t.Context(), LLMCall{UserID: userID, Purpose: "wa_diagnose", Model: "gpt-4o-mini", Status: "bad"}); !errors.Is(err, ErrAgentInvalidArgument) {
		t.Fatalf("invalid status: got %v", err)
	}
	if _, err := uc.RecordLLMCall(t.Context(), LLMCall{UserID: userID, Purpose: "wa_diagnose", Model: "gpt-4o-mini", Status: "ok", PromptTokens: -1}); !errors.Is(err, ErrAgentInvalidArgument) {
		t.Fatalf("negative tokens: got %v", err)
	}

	id, err := uc.RecordLLMCall(t.Context(), LLMCall{
		UserID: userID, Purpose: "wa_diagnose", Model: "gpt-4o-mini",
		PromptTokens: 100, CompletionTokens: 50, TotalTokens: 150, LatencyMS: 800, Status: "ok",
	})
	if err != nil || id == "" || len(repo.recorded) != 1 {
		t.Fatalf("RecordLLMCall -> id=%q err=%v recorded=%d", id, err, len(repo.recorded))
	}
}
