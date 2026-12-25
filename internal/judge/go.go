package judge

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/hualinli/leetgo/internal/judge/judgepb"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Sample struct {
	Input    string
	Expected string
}

const goFunctionHarness = `package main

import (
	"io"
	"os"
)

func main() {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		_, _ = io.WriteString(os.Stderr, err.Error())
		os.Exit(1)
	}
	realStdout := os.Stdout
	os.Stdout = os.Stderr
	out, err := leetgoRun(string(raw))
	os.Stdout = realStdout
	if err != nil {
		_, _ = io.WriteString(os.Stderr, err.Error())
		os.Exit(1)
	}
	_, _ = io.WriteString(realStdout, out)
}
`

// prepareGoFunctionSource 在用户省略 package 声明时补上 package main 与 //line 指令，
// 让编译器报错继续指向编辑器中的原始行号。
func prepareGoFunctionSource(source string) string {
	i := 0
	n := len(source)
	for i < n {
		switch source[i] {
		case ' ', '\t', '\r', '\n':
			i++
		case '/':
			if i+1 < n && source[i+1] == '/' {
				i += 2
				for i < n && source[i] != '\n' {
					i++
				}
				continue
			}
			if i+1 < n && source[i+1] == '*' {
				end := strings.Index(source[i+2:], "*/")
				if end < 0 {
					return "package main\n//line solution.go:1\n" + source
				}
				i += end + 4
				continue
			}
			return "package main\n//line solution.go:1\n" + source
		default:
			if strings.HasPrefix(source[i:], "package") {
				rest := source[i+len("package"):]
				if rest != "" && (rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\r' || rest[0] == '\n') {
					return source
				}
			}
			return "package main\n//line solution.go:1\n" + source
		}
	}
	return "package main\n//line solution.go:1\n" + source
}

// RunGo compiles once and runs each sample with the resulting executable.
func (p *Runner) RunGo(ctx context.Context, source string, samples []Sample, cpu time.Duration, memory int64) (Result, []Result, time.Duration, error) {
	return p.RunGoWithDriver(ctx, source, "", samples, cpu, memory)
}

// RunGoWithDriver compiles source (optionally paired with a server driver) once and runs each sample.
func (p *Runner) RunGoWithDriver(ctx context.Context, source, driver string, samples []Sample, cpu time.Duration, memory int64) (Result, []Result, time.Duration, error) {
	if !p.tryAcquireSlot() {
		return Result{}, nil, 0, ErrBusy
	}
	defer p.releaseSlot()

	build, id, elapsed, err := p.compileGo(ctx, source, driver)
	if err != nil || build.Verdict != "OK" {
		return build, nil, elapsed, err
	}
	defer p.deleteFile(ctx, id)

	results := make([]Result, 0, len(samples))
	for _, sample := range samples {
		result, err := p.runGoBinary(ctx, id, sample.Input, cpu, memory)
		if err != nil {
			// Keep the samples that already finished: the caller reports them
			// instead of discarding the whole run when the shared budget expires.
			return build, results, elapsed, err
		}
		results = append(results, compareOutput(result, sample.Expected))
	}
	return build, results, elapsed, nil
}

// RunGoOnce compiles source and executes the resulting binary once with input.
// It backs free execution without samples, so the verdict is never compared.
func (p *Runner) RunGoOnce(ctx context.Context, source, input string, cpu time.Duration, memory int64) (Result, time.Duration, error) {
	return p.RunGoOnceWithDriver(ctx, source, "", input, cpu, memory)
}

// RunGoOnceWithDriver compiles source (optionally paired with a server driver) and executes once with input.
func (p *Runner) RunGoOnceWithDriver(ctx context.Context, source, driver, input string, cpu time.Duration, memory int64) (Result, time.Duration, error) {
	if !p.tryAcquireSlot() {
		return Result{}, 0, ErrBusy
	}
	defer p.releaseSlot()

	build, id, elapsed, err := p.compileGo(ctx, source, driver)
	if err != nil || build.Verdict != "OK" {
		return build, elapsed, err
	}
	defer p.deleteFile(ctx, id)

	result, err := p.runGoBinary(ctx, id, input, cpu, memory)
	if err != nil {
		return Result{}, elapsed, err
	}
	return result, elapsed, nil
}

// compileGo builds source with the sandbox Go toolchain. The caller owns the
// cached executable and must delete it, unless compilation failed.
func (p *Runner) compileGo(ctx context.Context, source, driver string) (Result, string, time.Duration, error) {
	started := time.Now()
	compileCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	copyIn := map[string]*judgepb.File{"main.go": memoryFile(source)}
	if driver != "" {
		copyIn = map[string]*judgepb.File{
			"leetgo_main.go": memoryFile(goFunctionHarness),
			"driver.go":      memoryFile(driver),
			"solution.go":    memoryFile(prepareGoFunctionSource(source)),
		}
	}
	compiled, err := p.exec(compileCtx, &judgepb.Command{
		Args:   []string{"/bin/sh", "/usr/local/bin/leetgo-go-build"},
		Env:    []string{"PATH=/usr/local/go/bin:/usr/bin:/bin", "HOME=/w", "CGO_ENABLED=0", "GOENV=off", "GO111MODULE=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOCACHE=/w/.go-cache"},
		Files:  []*judgepb.File{memoryFile(""), outputCollector("stdout"), outputCollector("stderr")},
		CopyIn: copyIn,
		// Optional so go-judge preserves the compiler's nonzero exit status.
		CopyOutCached:  []*judgepb.CopyOutFile{{Name: "main", Optional: true}},
		CopyOutMax:     32 << 20,
		CpuTimeLimit:   uint64(10 * time.Second),
		ClockTimeLimit: uint64(13 * time.Second),
		MemoryLimit:    512 << 20,
		ProcLimit:      64,
	})
	cancel()
	elapsed := time.Since(started)
	if err != nil {
		return Result{}, "", elapsed, err
	}
	id := compiled.GetFileIds()["main"]
	buildResult, err := executionResult(compiled)
	if err != nil {
		if id != "" {
			p.deleteFile(ctx, id)
		}
		return Result{}, "", elapsed, err
	}
	if buildResult.Verdict != "OK" {
		buildResult.Verdict = compileVerdict(buildResult.Verdict)
		if id != "" {
			p.deleteFile(ctx, id)
		}
		return buildResult, "", elapsed, nil
	}
	if id == "" {
		return Result{}, "", elapsed, fmt.Errorf("go-judge did not return the compiled executable")
	}
	return buildResult, id, elapsed, nil
}

// compileVerdict maps the sandbox result of a build to the verdict users see.
// Non-zero exits and crashes are compile errors, but a compiler that exceeded
// its CPU, memory, or output budget must keep that verdict so the failure is
// diagnosable instead of looking like a syntax error with empty stderr.
func compileVerdict(verdict string) string {
	switch verdict {
	case "TLE", "MLE", "OLE":
		return verdict
	default:
		return "CE"
	}
}

// runGoBinary executes a previously compiled cached executable once.
func (p *Runner) runGoBinary(ctx context.Context, id, input string, cpu time.Duration, memory int64) (Result, error) {
	clock, rpcTimeout := runTimeLimits(cpu)
	runCtx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	executed, err := p.exec(runCtx, &judgepb.Command{
		Args:           []string{"./main"},
		Env:            []string{"GOMAXPROCS=2"},
		Files:          []*judgepb.File{memoryFile(input), outputCollector("stdout"), outputCollector("stderr")},
		CopyIn:         map[string]*judgepb.File{"main": {File: &judgepb.File_Cached{Cached: &judgepb.FileID{FileId: id}}}},
		CpuTimeLimit:   uint64(cpu),
		ClockTimeLimit: uint64(clock),
		MemoryLimit:    uint64(memory),
		ProcLimit:      16,
	})
	if err != nil {
		return Result{}, err
	}
	return executionResult(executed)
}

func (p *Runner) deleteFile(ctx context.Context, id string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := p.client.Invoke(p.rpcContext(ctx), "/pb.Executor/FileDelete", &judgepb.FileID{FileId: id}, &emptypb.Empty{}); err != nil {
		log.Warn("delete go-judge build artifact", "err", err)
	}
}
