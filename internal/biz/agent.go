package biz

import (
	"context"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
)

var (
	ErrAgentSubmissionNotWA      = errors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_SUBMISSION_NOT_WA.String(), "diagnosis is only available for WA submissions")
	ErrAgentSubmissionNotAC      = errors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_SUBMISSION_NOT_AC.String(), "hack review is only available for AC submissions")
	ErrAgentReferenceNotFound    = errors.NotFound(agentv1.ErrorReason_ERROR_REASON_AGENT_REFERENCE_NOT_FOUND.String(), "no approved reference solution for this problem version")
	ErrAgentInvalidArgument      = errors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_INVALID_ARGUMENT.String(), "invalid agent request")
	ErrHackCandidateNotFound     = errors.NotFound(agentv1.ErrorReason_ERROR_REASON_AGENT_HACK_CANDIDATE_NOT_FOUND.String(), "hack candidate not found")
	ErrHackCandidateInvalidState = errors.Conflict(agentv1.ErrorReason_ERROR_REASON_AGENT_HACK_CANDIDATE_INVALID_STATE.String(), "hack candidate has already been reviewed")
)

type ReferenceSolution struct {
	ID               string
	ProblemVersionID string
	Kind             string
	Language         string
	Source           string
}

type DiagnosisContext struct {
	SubmissionID      string
	ProblemVersionID  string
	Slug              string
	Title             string
	Statement         string
	TimeLimitMS       int32
	MemoryLimitKB     int32
	Language          string
	Mode              string
	Source            string
	Driver            string
	State             string
	Verdict           string
	FailedCase        *SubmissionFailedCase
	ReferenceSolution *ReferenceSolution
}

type LLMCall struct {
	ID               string
	UserID           uuid.UUID
	SubmissionID     string
	ProblemVersionID string
	Purpose          string
	Model            string
	PromptTokens     int32
	CompletionTokens int32
	TotalTokens      int32
	LatencyMS        int32
	Status           string
	ErrorMessage     string
	CreatedAt        time.Time
}

type HintContext struct {
	ProblemVersionID  string
	Slug              string
	Title             string
	Difficulty        int16
	Tags              []string
	StatementMD       string
	TimeLimitMS       int32
	MemoryLimitKB     int32
	PresetHints       map[int32]string
	ReferenceLanguage string
	ReferenceSource   string
	LastFailedLang    string
	LastFailedMode    string
	LastFailedSource  string
	LastFailedVerdict string
	LastFailedDetail  string
}

type HackCandidate struct {
	ID               string
	ProblemSlug      string
	ProblemTitle     string
	ProblemVersionID string
	SubmissionID     string
	Input            string
	ExpectedOutput   string
	ActualOutput     string
	UserVerdict      string
	Analysis         string
	Status           string
	CreatedAt        time.Time
	ReviewedAt       *time.Time
}

type CreateHackCandidateInput struct {
	UserID         uuid.UUID
	SubmissionID   string
	Input          string
	ExpectedOutput string
	ActualOutput   string
	UserVerdict    string
	Analysis       string
}

type AgentRepo interface {
	GetDiagnosisContext(ctx context.Context, userID uuid.UUID, submissionID string) (*DiagnosisContext, error)
	GetHintContext(ctx context.Context, userID uuid.UUID, slug string) (*HintContext, error)
	RecordLLMCall(ctx context.Context, call LLMCall) (string, error)
	CreateHackCandidate(ctx context.Context, input CreateHackCandidateInput) (string, error)
	ListHackCandidates(ctx context.Context, status string, limit int32) ([]HackCandidate, error)
	AdoptHackCandidate(ctx context.Context, id string) (*HackCandidate, int32, error)
	DismissHackCandidate(ctx context.Context, id string) (*HackCandidate, error)
}

type AgentUsecase struct {
	repo AgentRepo
}

func NewAgentUsecase(repo AgentRepo) *AgentUsecase {
	return &AgentUsecase{repo: repo}
}

// GetDiagnosisContext 读取用户指定 WA 提交的诊断上下文与对应版本的已审核标程。
func (uc *AgentUsecase) GetDiagnosisContext(ctx context.Context, userID uuid.UUID, submissionID string) (*DiagnosisContext, error) {
	dc, err := uc.repo.GetDiagnosisContext(ctx, userID, submissionID)
	if err != nil {
		return nil, err
	}
	if dc.State != "judged" || dc.Verdict != "WA" {
		return nil, ErrAgentSubmissionNotWA
	}
	if dc.ReferenceSolution == nil {
		return nil, ErrAgentReferenceNotFound
	}
	return dc, nil
}

// GetHintContext 读取渐进式提示（L1~L5）所需的已发布题目版本、预置提示、标程与最近失败提交。
func (uc *AgentUsecase) GetHintContext(ctx context.Context, userID uuid.UUID, slug string) (*HintContext, error) {
	return uc.repo.GetHintContext(ctx, userID, slug)
}

// GetHackReviewContext 读取用户指定 AC 提交的 Hack 复核上下文与已审核标程。
func (uc *AgentUsecase) GetHackReviewContext(ctx context.Context, userID uuid.UUID, submissionID string) (*DiagnosisContext, error) {
	dc, err := uc.repo.GetDiagnosisContext(ctx, userID, submissionID)
	if err != nil {
		return nil, err
	}
	if dc.State != "judged" || dc.Verdict != "AC" {
		return nil, ErrAgentSubmissionNotAC
	}
	if dc.ReferenceSolution == nil {
		return nil, ErrAgentReferenceNotFound
	}
	return dc, nil
}

// CreateHackCandidate 写入一条经 go-judge 沙箱实证复现差异的 Hack 候选用例。
func (uc *AgentUsecase) CreateHackCandidate(ctx context.Context, input CreateHackCandidateInput) (string, error) {
	input.UserVerdict = strings.ToUpper(strings.TrimSpace(input.UserVerdict))
	switch input.UserVerdict {
	case "WA", "TLE", "MLE", "OLE", "RE":
	default:
		return "", ErrAgentInvalidArgument
	}
	if strings.ContainsRune(input.Input, 0) || len(input.Input) > 64<<10 {
		return "", ErrAgentInvalidArgument
	}
	return uc.repo.CreateHackCandidate(ctx, input)
}

func (uc *AgentUsecase) ListHackCandidates(ctx context.Context, status string, limit int32) ([]HackCandidate, error) {
	switch status {
	case "", "pending", "adopted", "dismissed":
	default:
		return nil, ErrAgentInvalidArgument
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return uc.repo.ListHackCandidates(ctx, status, limit)
}

func (uc *AgentUsecase) AdoptHackCandidate(ctx context.Context, id string) (*HackCandidate, int32, error) {
	return uc.repo.AdoptHackCandidate(ctx, id)
}

func (uc *AgentUsecase) DismissHackCandidate(ctx context.Context, id string) (*HackCandidate, error) {
	return uc.repo.DismissHackCandidate(ctx, id)
}

// RecordLLMCall 校验基础字段后将单次 LLM 调用记录落库。
func (uc *AgentUsecase) RecordLLMCall(ctx context.Context, call LLMCall) (string, error) {
	call.Purpose = strings.TrimSpace(call.Purpose)
	call.Model = strings.TrimSpace(call.Model)
	if call.Purpose == "" || call.Model == "" {
		return "", ErrAgentInvalidArgument
	}
	switch call.Status {
	case "ok", "error", "cancelled":
	default:
		return "", ErrAgentInvalidArgument
	}
	if call.PromptTokens < 0 || call.CompletionTokens < 0 || call.TotalTokens < 0 || call.LatencyMS < 0 {
		return "", ErrAgentInvalidArgument
	}
	return uc.repo.RecordLLMCall(ctx, call)
}
