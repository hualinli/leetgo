package judge

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

func TestPythonExecGRPC(t *testing.T) {
	for _, tc := range []struct {
		name, stdout, verdict string
		status                judgepb.Result_Status
		compare               bool
	}{
		{"execute", "123\n", "OK", judgepb.Result_STATUS_ACCEPTED, false},
		{"match", "1\n", "AC", judgepb.Result_STATUS_ACCEPTED, true},
		{"mismatch", "2\n", "WA", judgepb.Result_STATUS_ACCEPTED, true},
		{"timeout", "", "TLE", judgepb.Result_STATUS_TIME_LIMIT_EXCEEDED, false},
		{"runtime error", "", "RE", judgepb.Result_STATUS_NON_ZERO_EXIT, false},
		{"executor error", "", "", judgepb.Result_STATUS_INTERNAL_ERROR, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listener := bufconn.Listen(1 << 20)
			server := grpc.NewServer()
			server.RegisterService(&grpc.ServiceDesc{
				ServiceName: "pb.Executor",
				HandlerType: (*interface{})(nil),
				Methods: []grpc.MethodDesc{{
					MethodName: "Exec",
					Handler: func(_ any, ctx context.Context, decode func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
						if token := metadata.ValueFromIncomingContext(ctx, "authorization"); len(token) != 1 || token[0] != "Bearer test-token" {
							t.Errorf("unexpected authorization metadata: %v", token)
						}
						var req judgepb.Request
						if err := decode(&req); err != nil {
							return nil, err
						}
						if len(req.GetCmd()) != 1 {
							t.Errorf("expected one command, got %d", len(req.GetCmd()))
						} else {
							cmd := req.GetCmd()[0]
							if cmd.GetCpuTimeLimit() != uint64(time.Second) || cmd.GetMemoryLimit() != 64<<20 ||
								string(cmd.GetCopyIn()["main.py"].GetMemory().GetContent()) != "print(123)" {
								t.Errorf("unexpected command: %v", cmd)
							}
							if files := cmd.GetFiles(); len(files) != 3 ||
								string(files[0].GetMemory().GetContent()) != "" ||
								files[1].GetPipe().GetName() != "stdout" || files[2].GetPipe().GetName() != "stderr" {
								t.Errorf("unexpected standard streams: %v", files)
							}
						}
						return &judgepb.Response{Results: []*judgepb.Result{{
							Status: tc.status,
							Time:   uint64(42 * time.Millisecond),
							Memory: 12 << 20,
							Files:  map[string][]byte{"stdout": []byte(tc.stdout)},
						}}}, nil
					},
				}},
			}, struct{}{})
			go func() { _ = server.Serve(listener) }()
			t.Cleanup(server.Stop)
			conn, err := grpc.NewClient("passthrough:///go-judge-test",
				grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
					return listener.DialContext(ctx)
				}),
				grpc.WithTransportCredentials(insecure.NewCredentials()),
			)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = conn.Close() })

			runner := NewRunner(conn, "test-token", "/usr/bin/python3")
			var got Result
			if tc.compare {
				got, err = runner.Run(context.Background(), "print(123)", "", "1", time.Second, 64<<20)
			} else {
				got, err = runner.Execute(context.Background(), "print(123)", "", time.Second, 64<<20)
			}
			if (err != nil) != (tc.verdict == "") || got.Verdict != tc.verdict || got.Stdout != tc.stdout {
				t.Fatalf("got %+v, %v, want verdict %q and stdout %q", got, err, tc.verdict, tc.stdout)
			}
			if err == nil && (got.Time != 42*time.Millisecond || got.Memory != 12<<20) {
				t.Fatalf("metrics = (%v, %d), want (42ms, %d)", got.Time, got.Memory, 12<<20)
			}
		})
	}
}

func TestPythonExecWithDriverUsesMultiFileCopyIn(t *testing.T) {
	var seen map[string][]byte
	runner := NewRunner(fakeExecutor(func(_ context.Context, _ string, req, reply any) error {
		cmd := req.(*judgepb.Request).GetCmd()[0]
		seen = make(map[string][]byte, len(cmd.GetCopyIn()))
		for k, f := range cmd.GetCopyIn() {
			seen[k] = f.GetMemory().GetContent()
		}
		reply.(*judgepb.Response).Results = []*judgepb.Result{{
			Status: judgepb.Result_STATUS_ACCEPTED,
			Files:  map[string][]byte{"stdout": []byte("[0,1]")},
		}}
		return nil
	}), "", "/usr/bin/python3")

	got, err := runner.RunWithDriver(t.Context(), "def two_sum(): pass", "def run(m, s): return '[0,1]'", "[2,7]\n9", "[0,1]", time.Second, 64<<20)
	if err != nil || got.Verdict != "AC" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if string(seen["driver.py"]) != "def run(m, s): return '[0,1]'" || string(seen["solution.py"]) != "def two_sum(): pass" {
		t.Fatalf("unexpected copyIn: %v", seen)
	}
	if len(seen["main.py"]) == 0 {
		t.Fatal("missing main.py harness in copyIn")
	}
}

func TestInvalidUTF8CannotMatchReplacementRune(t *testing.T) {
	r, err := executionResult(&judgepb.Result{Status: judgepb.Result_STATUS_ACCEPTED, Files: map[string][]byte{"stdout": {0xff}}})
	if err != nil {
		t.Fatal(err)
	}
	if compareOutput(Result{Verdict: "OK", Stdout: "�"}, "�").Verdict != "AC" {
		t.Fatal("valid replacement rune rejected")
	}
	if compareOutput(r, "�").Verdict == "AC" {
		t.Error("UTF: invalid output byte matched valid replacement character")
	}
}
