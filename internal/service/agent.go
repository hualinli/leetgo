package service

import (
	"context"

	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	submissionv1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
)

type AgentCoreService struct {
	agentv1.UnimplementedInternalAgentCoreServiceServer
	usecase *biz.AgentUsecase
}

func NewAgentCoreService(usecase *biz.AgentUsecase) *AgentCoreService {
	return &AgentCoreService{usecase: usecase}
}

func (s *AgentCoreService) GetDiagnosisContext(ctx context.Context, req *agentv1.GetDiagnosisContextRequest) (*agentv1.GetDiagnosisContextResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	submissionID := req.GetSubmissionId()
	if !submissionIDPattern.MatchString(submissionID) {
		return nil, biz.ErrSubmissionInvalidID
	}

	dc, err := s.usecase.GetDiagnosisContext(ctx, userID, submissionID)
	if err != nil {
		return nil, err
	}

	resp := &agentv1.GetDiagnosisContextResponse{
		SubmissionId:     dc.SubmissionID,
		ProblemVersionId: dc.ProblemVersionID,
		Slug:             dc.Slug,
		Title:            dc.Title,
		Statement:        dc.Statement,
		TimeLimitMs:      dc.TimeLimitMS,
		MemoryLimitKb:    dc.MemoryLimitKB,
		Language:         dc.Language,
		Mode:             dc.Mode,
		Source:           dc.Source,
		Driver:           dc.Driver,
		State:            dc.State,
		Verdict:          dc.Verdict,
	}
	if dc.FailedCase != nil {
		resp.FailedCase = &submissionv1.FailedCase{
			Kind:      dc.FailedCase.Kind,
			Ordinal:   dc.FailedCase.Ordinal,
			Input:     dc.FailedCase.Input,
			Expected:  dc.FailedCase.Expected,
			Actual:    dc.FailedCase.Actual,
			Stderr:    dc.FailedCase.Stderr,
			Truncated: dc.FailedCase.Truncated,
		}
	}
	if dc.ReferenceSolution != nil {
		resp.ReferenceSolution = &agentv1.ReferenceSolution{
			Id:       dc.ReferenceSolution.ID,
			Kind:     dc.ReferenceSolution.Kind,
			Language: dc.ReferenceSolution.Language,
			Source:   dc.ReferenceSolution.Source,
		}
	}
	return resp, nil
}

func (s *AgentCoreService) RecordLlmCall(ctx context.Context, req *agentv1.RecordLlmCallRequest) (*agentv1.RecordLlmCallResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	if subID := req.GetSubmissionId(); subID != "" && !submissionIDPattern.MatchString(subID) {
		return nil, biz.ErrSubmissionInvalidID
	}
	if verID := req.GetProblemVersionId(); verID != "" && !problemVersionIDPattern.MatchString(verID) {
		return nil, biz.ErrAgentInvalidArgument
	}

	id, err := s.usecase.RecordLLMCall(ctx, biz.LLMCall{
		UserID:           userID,
		SubmissionID:     req.GetSubmissionId(),
		ProblemVersionID: req.GetProblemVersionId(),
		Purpose:          req.GetPurpose(),
		Model:            req.GetModel(),
		PromptTokens:     req.GetPromptTokens(),
		CompletionTokens: req.GetCompletionTokens(),
		TotalTokens:      req.GetTotalTokens(),
		LatencyMS:        req.GetLatencyMs(),
		Status:           req.GetStatus(),
		ErrorMessage:     req.GetErrorMessage(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.RecordLlmCallResponse{Id: id}, nil
}

func (s *AgentCoreService) GetHintContext(ctx context.Context, req *agentv1.GetHintContextRequest) (*agentv1.GetHintContextResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	hc, err := s.usecase.GetHintContext(ctx, userID, slug)
	if err != nil {
		return nil, err
	}
	return &agentv1.GetHintContextResponse{
		ProblemVersionId:  hc.ProblemVersionID,
		Slug:              hc.Slug,
		Title:             hc.Title,
		Difficulty:        problemv1.Difficulty(hc.Difficulty),
		Tags:              hc.Tags,
		StatementMd:       hc.StatementMD,
		TimeLimitMs:       hc.TimeLimitMS,
		MemoryLimitKb:     hc.MemoryLimitKB,
		PresetHints:       hc.PresetHints,
		ReferenceLanguage: hc.ReferenceLanguage,
		ReferenceSource:   hc.ReferenceSource,
		LastFailedLanguage: hc.LastFailedLang,
		LastFailedMode:    hc.LastFailedMode,
		LastFailedSource:  hc.LastFailedSource,
		LastFailedVerdict: hc.LastFailedVerdict,
		LastFailedDetail:  hc.LastFailedDetail,
	}, nil
}
