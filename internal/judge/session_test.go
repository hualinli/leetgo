package judge

import (
	"context"
	"testing"
	"time"

	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

type sessionFakeClient struct {
	execCalls   int
	deleteCalls int
	lastFileID  string
	execFn      func(*judgepb.Request) (*judgepb.Response, error)
}

func (f *sessionFakeClient) Invoke(_ context.Context, method string, args any, reply any, _ ...grpc.CallOption) error {
	switch method {
	case execMethod:
		f.execCalls++
		resp, err := f.execFn(args.(*judgepb.Request))
		if err != nil {
			return err
		}
		dst := reply.(*judgepb.Response)
		proto.Reset(dst)
		proto.Merge(dst, resp)
		return nil
	case "/pb.Executor/FileDelete":
		f.deleteCalls++
		f.lastFileID = args.(*judgepb.FileID).GetFileId()
		*reply.(*emptypb.Empty) = emptypb.Empty{}
		return nil
	default:
		return nil
	}
}

func (f *sessionFakeClient) NewStream(context.Context, *grpc.StreamDesc, string, ...grpc.CallOption) (grpc.ClientStream, error) {
	return nil, nil
}

func TestCompiledProgramGoReusesFileID(t *testing.T) {
	client := &sessionFakeClient{
		execFn: func(req *judgepb.Request) (*judgepb.Response, error) {
			cmd := req.GetCmd()[0]
			if len(cmd.GetCopyOutCached()) > 0 {
				return &judgepb.Response{
					Results: []*judgepb.Result{{
						Status:  judgepb.Result_STATUS_ACCEPTED,
						FileIds: map[string]string{"main": "cached-bin-1"},
					}},
				}, nil
			}
			cachedID := cmd.GetCopyIn()["main"].GetCached().GetFileId()
			if cachedID != "cached-bin-1" {
				t.Fatalf("expected cached fileId cached-bin-1, got %q", cachedID)
			}
			in := string(cmd.GetFiles()[0].GetMemory().GetContent())
			return &judgepb.Response{
				Results: []*judgepb.Result{{
					Status: judgepb.Result_STATUS_ACCEPTED,
					Files:  map[string][]byte{"stdout": []byte("out:" + in)},
				}},
			}, nil
		},
	}

	runner := NewRunner(client, "tok", "/usr/bin/python3")
	prog, build, err := runner.Compile(t.Context(), "go", "package main\nfunc main(){}\n", "")
	if err != nil || build.Verdict != "OK" || prog == nil {
		t.Fatalf("Compile -> prog=%v build=%+v err=%v", prog, build, err)
	}
	for _, input := range []string{"a", "b", "c"} {
		res, err := prog.Run(t.Context(), input, time.Second, 64<<20)
		if err != nil || res.Verdict != "OK" || res.Stdout != "out:"+input {
			t.Fatalf("Run(%q) -> res=%+v err=%v", input, res, err)
		}
	}
	prog.Close(t.Context())
	prog.Close(t.Context())

	if client.execCalls != 4 {
		t.Fatalf("execCalls = %d, want 4 (1 compile + 3 runs)", client.execCalls)
	}
	if client.deleteCalls != 1 || client.lastFileID != "cached-bin-1" {
		t.Fatalf("deleteCalls = %d lastFileID = %q, want 1 / cached-bin-1", client.deleteCalls, client.lastFileID)
	}
}

func TestSameOutputExported(t *testing.T) {
	if !SameOutput("1 2  \r\n3\n\n", "1 2\n3") {
		t.Fatal("expected normalized outputs to match")
	}
	if SameOutput("1\n2", "1\n3") {
		t.Fatal("expected different outputs not to match")
	}
}
