package judge

import (
	"context"
	"sync"
	"time"
)

// CompiledProgram 表示单次诊断会话内已准备好的可执行程序。
// Go 程序仅编译一次并缓存 go-judge fileId，Python 程序保留源码与驱动按次运行。
type CompiledProgram struct {
	runner   *Runner
	language string
	source   string
	driver   string
	fileID   string

	mu     sync.Mutex
	closed bool
}

// Compile 在沙箱中为指定程序准备可重复执行的会话对象；Go 会立即编译并缓存二进制。
// 若 Go 编译失败，返回的 Result.Verdict 为 CE/TLE/MLE/OLE，CompiledProgram 为 nil。
func (p *Runner) Compile(ctx context.Context, language, source, driver string) (*CompiledProgram, Result, error) {
	switch language {
	case "python":
		return &CompiledProgram{
			runner:   p,
			language: language,
			source:   source,
			driver:   driver,
		}, Result{Verdict: "OK"}, nil
	case "go":
		if err := p.acquireSlot(ctx); err != nil {
			return nil, Result{}, err
		}
		build, id, _, err := p.compileGo(ctx, source, driver)
		p.releaseSlot()
		if err != nil {
			return nil, Result{}, err
		}
		if build.Verdict != "OK" {
			return nil, build, nil
		}
		return &CompiledProgram{
			runner:   p,
			language: language,
			fileID:   id,
		}, build, nil
	default:
		return nil, Result{}, ErrUnsupportedLanguage
	}
}

// Run 使用同一份已编译程序（或 Python 源码）在指定限制下执行单条输入。
func (c *CompiledProgram) Run(ctx context.Context, input string, cpu time.Duration, memory int64) (Result, error) {
	if cpu <= 0 || memory <= 0 {
		return Result{}, ErrInvalidLimits
	}
	c.mu.Lock()
	closed := c.closed
	fileID := c.fileID
	c.mu.Unlock()
	if closed {
		return Result{}, ErrExecutorFile
	}

	if err := c.runner.acquireSlot(ctx); err != nil {
		return Result{}, err
	}
	defer c.runner.releaseSlot()

	if c.language == "go" {
		return c.runner.runGoBinary(ctx, fileID, input, cpu, memory)
	}
	res, _, err := c.runner.runPythonOnce(ctx, c.source, c.driver, input, cpu, memory)
	return res, err
}

// Close 释放 Go 程序在 go-judge 侧缓存的二进制文件，可重复调用。
func (c *CompiledProgram) Close(ctx context.Context) {
	if c == nil {
		return
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	fileID := c.fileID
	c.mu.Unlock()

	if fileID != "" {
		c.runner.deleteFile(ctx, fileID)
	}
}

// SameOutput 按正式判题规则比较两段输出（忽略行尾空白与末尾换行）。
func SameOutput(actual, expected string) bool {
	return sameOutput(actual, expected)
}
