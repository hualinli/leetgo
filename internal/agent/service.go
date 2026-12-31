package agent

import (
	"context"
	"regexp"

	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"google.golang.org/grpc"
)

var (
	submissionIDPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	problemSlugPattern  = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// GRPCService 实现内部 AgentService gRPC 服务端（WA 诊断 + L1~L5 渐进式提示 + AC 后 Hack 复核）。
type GRPCService struct {
	agentv1.UnimplementedAgentServiceServer
	diagnoser *Diagnoser
	hinter    *Hinter
	hacker    *Hacker
}

func NewGRPCService(diagnoser *Diagnoser) *GRPCService {
	return &GRPCService{diagnoser: diagnoser}
}

// WithHinter 挂载渐进式提示（L1~L5）状态机服务。
func (s *GRPCService) WithHinter(hinter *Hinter) *GRPCService {
	s.hinter = hinter
	return s
}

// WithHacker 挂载 AC 后一键 LLM Hack 复核服务。
func (s *GRPCService) WithHacker(hacker *Hacker) *GRPCService {
	s.hacker = hacker
	return s
}

func (s *GRPCService) DiagnoseWa(req *agentv1.DiagnoseWaRequest, stream grpc.ServerStreamingServer[agentv1.DiagnoseWaResponse]) error {
	if _, err := uuid.Parse(req.GetUserId()); err != nil {
		return ErrAgentInvalidRequest
	}
	if !submissionIDPattern.MatchString(req.GetSubmissionId()) {
		return ErrAgentInvalidRequest
	}
	_, err := s.diagnoser.DiagnoseWA(stream.Context(), req.GetUserId(), req.GetSubmissionId(), func(ev *agentv1.DiagnoseWaResponse) error {
		return stream.Send(ev)
	})
	return err
}

func (s *GRPCService) GetUserHintState(ctx context.Context, req *agentv1.GetUserHintStateRequest) (*agentv1.GetUserHintStateResponse, error) {
	if s.hinter == nil {
		return nil, ErrAgentNotConfigured
	}
	if _, err := uuid.Parse(req.GetUserId()); err != nil {
		return nil, ErrAgentInvalidRequest
	}
	if slug := req.GetSlug(); len(slug) > 64 || !problemSlugPattern.MatchString(slug) {
		return nil, ErrAgentInvalidRequest
	}
	state, err := s.hinter.GetState(ctx, req.GetUserId(), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &agentv1.GetUserHintStateResponse{State: state}, nil
}

func (s *GRPCService) UnlockUserHint(ctx context.Context, req *agentv1.UnlockUserHintRequest) (*agentv1.UnlockUserHintResponse, error) {
	if s.hinter == nil {
		return nil, ErrAgentNotConfigured
	}
	if _, err := uuid.Parse(req.GetUserId()); err != nil {
		return nil, ErrAgentInvalidRequest
	}
	if slug := req.GetSlug(); len(slug) > 64 || !problemSlugPattern.MatchString(slug) {
		return nil, ErrAgentInvalidRequest
	}
	state, err := s.hinter.Unlock(ctx, req)
	if err != nil {
		return nil, err
	}
	return &agentv1.UnlockUserHintResponse{State: state}, nil
}

func (s *GRPCService) HackReviewSubmission(ctx context.Context, req *agentv1.HackReviewSubmissionRequest) (*agentv1.HackReviewSubmissionResponse, error) {
	if s.hacker == nil {
		return nil, ErrAgentNotConfigured
	}
	if _, err := uuid.Parse(req.GetUserId()); err != nil {
		return nil, ErrAgentInvalidRequest
	}
	if !submissionIDPattern.MatchString(req.GetSubmissionId()) {
		return nil, ErrAgentInvalidRequest
	}
	res, err := s.hacker.ReviewAcceptedSubmission(ctx, req.GetUserId(), req.GetSubmissionId())
	if err != nil {
		return nil, err
	}
	return &agentv1.HackReviewSubmissionResponse{Result: res}, nil
}
