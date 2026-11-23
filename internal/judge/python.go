package judge

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	outputLimit = 64 << 10
	execMethod  = "/pb.Executor/Exec"
)

var (
	ErrBusy         = errors.New("all trial run slots are busy")
	ErrExecutorFile = errors.New("go-judge could not prepare or collect execution files")
)

type Runner struct {
	client grpc.ClientConnInterface
	token  string
	path   string
	slots  chan struct{}
}

func NewRunner(client grpc.ClientConnInterface, token, path string) *Runner {
	return NewRunnerWithSlots(client, token, path, 2)
}

// NewRunnerWithSlots 创建可指定沙箱并发槽位数的执行器。
func NewRunnerWithSlots(client grpc.ClientConnInterface, token, path string, slots int) *Runner {
	if slots <= 0 {
		slots = 2
	}
	return &Runner{client: client, token: token, path: path, slots: make(chan struct{}, slots)}
}

type Result struct {
	Verdict string
	Stdout  string
	Stderr  string
	Time    time.Duration
	Memory  int64
}

func (p *Runner) Run(ctx context.Context, source, input, expected string, cpu time.Duration, memory int64) (Result, error) {
	result, err := p.Execute(ctx, source, input, cpu, memory)
	return compareOutput(result, expected), err
}

func (p *Runner) Execute(ctx context.Context, source, input string, cpu time.Duration, memory int64) (Result, error) {
	if !p.tryAcquireSlot() {
		return Result{}, ErrBusy
	}
	defer p.releaseSlot()

	result, _, err := p.runPythonOnce(ctx, source, input, cpu, memory)
	return result, err
}

func (p *Runner) runPythonOnce(ctx context.Context, source, input string, cpu time.Duration, memory int64) (Result, judgepb.Result_Status, error) {
	clock, rpcTimeout := runTimeLimits(cpu)
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	cmd := &judgepb.Command{
		Args: []string{p.path, "-I", "-B", "main.py"},
		Env:  []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"},
		Files: []*judgepb.File{
			memoryFile(input),
			outputCollector("stdout"),
			outputCollector("stderr"),
		},
		CopyIn:         map[string]*judgepb.File{"main.py": memoryFile(source)},
		CpuTimeLimit:   uint64(cpu),
		ClockTimeLimit: uint64(clock),
		MemoryLimit:    uint64(memory),
		ProcLimit:      1,
	}

	response, err := p.exec(ctx, cmd)
	if err != nil {
		return Result{}, 0, err
	}
	result, err := executionResult(response)
	if err != nil {
		return Result{}, response.GetStatus(), err
	}
	return result, response.GetStatus(), nil
}

func (p *Runner) tryAcquireSlot() bool {
	select {
	case p.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (p *Runner) acquireSlot(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case p.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Runner) releaseSlot() {
	<-p.slots
}

func runTimeLimits(cpu time.Duration) (clock time.Duration, rpcTimeout time.Duration) {
	clock = max(2*cpu, cpu+2*time.Second)
	return clock, clock + 2*time.Second
}

func (p *Runner) rpcContext(ctx context.Context) context.Context {
	if p.token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+p.token)
}

func (p *Runner) exec(ctx context.Context, cmd *judgepb.Command) (*judgepb.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var response judgepb.Response
	if err := p.client.Invoke(p.rpcContext(ctx), execMethod, &judgepb.Request{Cmd: []*judgepb.Command{cmd}}, &response, grpc.MaxCallRecvMsgSize(512<<10)); err != nil {
		return nil, fmt.Errorf("go-judge exec: %w", err)
	}
	if response.GetError() != "" {
		return nil, fmt.Errorf("go-judge exec: %s", response.GetError())
	}
	results := response.GetResults()
	if len(results) != 1 {
		return nil, fmt.Errorf("go-judge returned %d results for one command", len(results))
	}
	return results[0], nil
}

func executionResult(response *judgepb.Result) (Result, error) {
	files := response.GetFiles()
	result := Result{
		Stdout: strings.ToValidUTF8(string(files["stdout"]), "�"),
		Stderr: strings.ToValidUTF8(string(files["stderr"]), "�"),
	}
	result.Time = time.Duration(min(response.GetTime(), uint64(math.MaxInt64)))
	result.Memory = int64(min(response.GetMemory(), uint64(math.MaxInt64)))
	switch response.GetStatus() {
	case judgepb.Result_STATUS_ACCEPTED:
		result.Verdict = "OK"
	case judgepb.Result_STATUS_TIME_LIMIT_EXCEEDED:
		result.Verdict = "TLE"
	case judgepb.Result_STATUS_MEMORY_LIMIT_EXCEEDED:
		result.Verdict = "MLE"
	case judgepb.Result_STATUS_OUTPUT_LIMIT_EXCEEDED:
		result.Verdict = "OLE"
	case judgepb.Result_STATUS_NON_ZERO_EXIT, judgepb.Result_STATUS_SIGNALLED, judgepb.Result_STATUS_DANGEROUS_SYSCALL:
		result.Verdict = "RE"
	case judgepb.Result_STATUS_FILE_ERROR:
		return Result{}, ErrExecutorFile
	default:
		return Result{}, fmt.Errorf("unexpected go-judge status %q", response.GetStatus())
	}
	return result, nil
}

func memoryFile(content string) *judgepb.File {
	return &judgepb.File{File: &judgepb.File_Memory{Memory: &judgepb.MemoryFile{Content: []byte(content)}}}
}

func outputCollector(name string) *judgepb.File {
	return &judgepb.File{File: &judgepb.File_Pipe{Pipe: &judgepb.PipeCollector{Name: name, Max: outputLimit, Pipe: true}}}
}

func compareOutput(result Result, expected string) Result {
	if result.Verdict == "OK" {
		result.Verdict = "AC"
		if !sameOutput(result.Stdout, expected) {
			result.Verdict = "WA"
		}
	}
	return result
}

func sameOutput(actual, expected string) bool {
	normalize := func(output string) string {
		lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
		for i, line := range lines {
			lines[i] = strings.TrimRight(line, " \t")
		}
		return strings.TrimRight(strings.Join(lines, "\n"), "\n")
	}
	return normalize(actual) == normalize(expected)
}
