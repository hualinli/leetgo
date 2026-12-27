package agent

import (
	"regexp"

	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	"google.golang.org/grpc"
)

var submissionIDPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)

// GRPCService 实现内部 AgentService gRPC 服务端。
type GRPCService struct {
	agentv1.UnimplementedAgentServiceServer
	diagnoser *Diagnoser
}

func NewGRPCService(diagnoser *Diagnoser) *GRPCService {
	return &GRPCService{diagnoser: diagnoser}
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
