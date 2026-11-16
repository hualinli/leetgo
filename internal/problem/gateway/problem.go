package gateway

import (
	"context"

	v1 "github.com/hualinli/leetgo/api/problem/v1"
)

// Problems forwards the public read contract to core over internal gRPC.
type Problems struct {
	v1.UnimplementedProblemServiceServer
	client v1.ProblemServiceClient
}

func NewProblems(client v1.ProblemServiceClient) *Problems {
	return &Problems{client: client}
}

func (g *Problems) GetProblem(ctx context.Context, req *v1.GetProblemRequest) (*v1.Problem, error) {
	return g.client.GetProblem(ctx, req)
}

func (g *Problems) ListProblems(ctx context.Context, req *v1.ListProblemsRequest) (*v1.ListProblemsResponse, error) {
	return g.client.ListProblems(ctx, req)
}
