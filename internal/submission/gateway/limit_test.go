package gateway

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/google/uuid"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	authbiz "github.com/hualinli/leetgo/internal/auth/biz"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	authservice "github.com/hualinli/leetgo/internal/auth/service"
	"google.golang.org/grpc"
)

func TestNormalizeSourceAndFingerprint(t *testing.T) {
	base := "print(1)\r\n# 注释\r\n\r\nprint(2)"
	sameNormalized := "print(1)\n# 注释\n\nprint(2)"
	if got := normalizeSource(base); got != sameNormalized {
		t.Fatalf("normalizeSource = %q, want %q", got, sameNormalized)
	}
	if submissionFingerprint("sum", "stdin_stdout", "python", base) != submissionFingerprint("sum", "stdin_stdout", "python", sameNormalized) {
		t.Fatal("CRLF changed fingerprint")
	}

	// 注释与空行语义保留，改变注释或空行应得到不同指纹。
	commentChanged := "print(1)\n# 另一条注释\n\nprint(2)"
	blankLineRemoved := "print(1)\n# 注释\nprint(2)"
	if submissionFingerprint("sum", "stdin_stdout", "python", base) == submissionFingerprint("sum", "stdin_stdout", "python", commentChanged) {
		t.Fatal("comment change unexpectedly produced identical fingerprint")
	}
	if submissionFingerprint("sum", "stdin_stdout", "python", base) == submissionFingerprint("sum", "stdin_stdout", "python", blankLineRemoved) {
		t.Fatal("blank line change unexpectedly produced identical fingerprint")
	}
	if submissionFingerprint("sum", "stdin_stdout", "python", base) == submissionFingerprint("other-sum", "stdin_stdout", "python", base) {
		t.Fatal("different slug produced identical fingerprint")
	}
	if submissionFingerprint("sum", "stdin_stdout", "python", base) == submissionFingerprint("sum", "stdin_stdout", "go", base) {
		t.Fatal("different language produced identical fingerprint")
	}
	if submissionFingerprint("sum", "stdin_stdout", "python", base) == submissionFingerprint("sum", "function", "python", base) {
		t.Fatal("different mode produced identical fingerprint")
	}
}

func TestSubmissionsCreateGuard(t *testing.T) {
	jwt, err := authdata.NewJWT(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	auth := authservice.NewAuthService(authbiz.New(nil, nil, nil, jwt), authservice.ProxyPolicy{})
	userID := uuid.NewString()
	token, _, err := jwt.Sign(userID, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	newAuthContext := func() (context.Context, http.Header) {
		reqHeader := make(http.Header)
		reqHeader.Set("Authorization", "Bearer "+token)
		replyHeader := make(http.Header)
		tr := &stubHTTPTransport{req: headerMap(reqHeader), reply: headerMap(replyHeader)}
		return transport.NewServerContext(t.Context(), tr), replyHeader
	}

	// 1. 非法入参前置拦截，不调用 Guard 也不调用下游 core。
	guard := &stubSubmitGuard{}
	client := &stubInternalSubmissionClient{}
	gw := NewSubmissions(client, auth, guard)

	invalidReqs := []struct {
		name   string
		req    *v1.CreateSubmissionRequest
		reason string
	}{
		{"invalid slug", &v1.CreateSubmissionRequest{Slug: "Bad_Slug", Language: "python", Source: "print(1)"}, problemv1.ErrorReason_PROBLEM_INVALID_SLUG.String()},
		{"unsupported mode", &v1.CreateSubmissionRequest{Slug: "sum", Mode: "interactive", Language: "python", Source: "print(1)"}, v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_MODE.String()},
		{"unsupported lang", &v1.CreateSubmissionRequest{Slug: "sum", Language: "rust", Source: "fn main(){}"}, v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_LANGUAGE.String()},
		{"empty source", &v1.CreateSubmissionRequest{Slug: "sum", Language: "python", Source: "   \n"}, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_SOURCE.String()},
		{"null byte in source", &v1.CreateSubmissionRequest{Slug: "sum", Language: "python", Source: "print(\x00)"}, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_SOURCE.String()},
		{"oversized source", &v1.CreateSubmissionRequest{Slug: "sum", Language: "python", Source: strings.Repeat("a", maxSubmissionSourceBytes+1)}, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_SOURCE.String()},
		{"invalid request id", &v1.CreateSubmissionRequest{Slug: "sum", Language: "python", Source: "print(1)", RequestId: "bad id"}, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_REQUEST_ID.String()},
	}
	for _, tc := range invalidReqs {
		t.Run(tc.name, func(t *testing.T) {
			ctx, reply := newAuthContext()
			_, err := gw.CreateSubmission(ctx, tc.req)
			ke := kerrors.FromError(err)
			if ke == nil || ke.Code != 400 || ke.Reason != tc.reason || guard.calls != 0 || client.createCalls != 0 {
				t.Fatalf("got err=%v, guardCalls=%d, clientCalls=%d", err, guard.calls, client.createCalls)
			}
			if reply.Get("Cache-Control") != "no-store" {
				t.Fatalf("missing no-store header: %v", reply)
			}
		})
	}

	validReq := &v1.CreateSubmissionRequest{Slug: "sum", Language: "python", Source: "print(1)"}

	// 2. 防抖拒绝 -> 429 + Retry-After，不调用下游。
	guard = &stubSubmitGuard{lease: SubmitLease{Rejected: RejectDuplicate, RetryAfter: 1200 * time.Millisecond}}
	client = &stubInternalSubmissionClient{}
	gw = NewSubmissions(client, auth, guard)
	ctx, reply := newAuthContext()
	_, err = gw.CreateSubmission(ctx, validReq)
	if ke := kerrors.FromError(err); ke == nil || ke.Code != 429 || ke.Reason != v1.ErrorReason_ERROR_REASON_SUBMISSION_DUPLICATE.String() ||
		reply.Get("Retry-After") != "2" || client.createCalls != 0 {
		t.Fatalf("duplicate guard = %v, retryAfter=%q, clientCalls=%d", err, reply.Get("Retry-After"), client.createCalls)
	}

	// 3. 限流拒绝 -> 429 + Retry-After（不足 1s 兜底为 1），不调用下游。
	guard = &stubSubmitGuard{lease: SubmitLease{Rejected: RejectRateLimited, RetryAfter: 200 * time.Millisecond}}
	gw = NewSubmissions(client, auth, guard)
	ctx, reply = newAuthContext()
	_, err = gw.CreateSubmission(ctx, validReq)
	if ke := kerrors.FromError(err); ke == nil || ke.Code != 429 || ke.Reason != v1.ErrorReason_ERROR_REASON_SUBMISSION_RATE_LIMITED.String() ||
		reply.Get("Retry-After") != "1" || client.createCalls != 0 {
		t.Fatalf("rate limit guard = %v, retryAfter=%q, clientCalls=%d", err, reply.Get("Retry-After"), client.createCalls)
	}

	// 4. Guard 依赖不可用 -> 503 fail-closed。
	guard = &stubSubmitGuard{err: errors.New("redis down")}
	gw = NewSubmissions(client, auth, guard)
	ctx, _ = newAuthContext()
	_, err = gw.CreateSubmission(ctx, validReq)
	if ke := kerrors.FromError(err); ke == nil || ke.Code != 503 || ke.Reason != v1.ErrorReason_ERROR_REASON_SUBMISSION_LIMIT_UNAVAILABLE.String() ||
		client.createCalls != 0 {
		t.Fatalf("unavailable guard = %v, clientCalls=%d", err, client.createCalls)
	}

	// 5. 下游 CreateOwnedSubmission 返回 404 时应释放防抖占位和 request_id 占位。
	released, releasedReq := 0, 0
	guard = &stubSubmitGuard{
		lease: SubmitLease{
			Rejected: RejectNone,
			release: func(context.Context) error {
				released++
				return nil
			},
			releaseReq: func(context.Context) error {
				releasedReq++
				return nil
			},
		},
	}
	downstreamErr := kerrors.NotFound(problemv1.ErrorReason_PROBLEM_NOT_FOUND.String(), "problem not found")
	client = &stubInternalSubmissionClient{err: downstreamErr}
	gw = NewSubmissions(client, auth, guard)
	ctx, _ = newAuthContext()
	_, err = gw.CreateSubmission(ctx, validReq)
	if !errors.Is(err, downstreamErr) || released != 1 || releasedReq != 1 || client.createCalls != 1 {
		t.Fatalf("downstream 404: err=%v, released=%d, releasedReq=%d, calls=%d", err, released, releasedReq, client.createCalls)
	}

	// 5b. 下游返回 503 时释放防抖占位，但保留 request_id 占位以便重试直接穿透到 core 幂等查询。
	released, releasedReq = 0, 0
	client = &stubInternalSubmissionClient{err: kerrors.ServiceUnavailable("UNAVAILABLE", "temp down")}
	gw = NewSubmissions(client, auth, guard)
	ctx, _ = newAuthContext()
	_, err = gw.CreateSubmission(ctx, validReq)
	if err == nil || released != 1 || releasedReq != 0 {
		t.Fatalf("downstream 503: err=%v, released=%d, releasedReq=%d", err, released, releasedReq)
	}

	// 6. 下游成功时不释放防抖占位也不释放 request_id 占位。
	released, releasedReq = 0, 0
	client = &stubInternalSubmissionClient{resp: &v1.Submission{Id: "SUBMISSION0000000000000001"}}
	gw = NewSubmissions(client, auth, guard)
	ctx, _ = newAuthContext()
	got, err := gw.CreateSubmission(ctx, validReq)
	if err != nil || got.GetId() != "SUBMISSION0000000000000001" || released != 0 || releasedReq != 0 || client.createCalls != 1 {
		t.Fatalf("downstream success: got=%v, err=%v, released=%d, releasedReq=%d", got, err, released, releasedReq)
	}
}

func TestSubmitLimiterRedis(t *testing.T) {
	addr := os.Getenv("LEETGO_TEST_REDIS")
	if addr == "" {
		t.Skip("LEETGO_TEST_REDIS is not set")
	}
	client := authdata.NewRedis(addr)
	t.Cleanup(func() { _ = client.Close() })

	ctx := t.Context()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping redis %q: %v", addr, err)
	}

	userID := "test-" + uuid.NewString()
	const slug = "range-sum"
	limiter := newSubmitLimiter(client, 3, 800*time.Millisecond, 200*time.Millisecond)

	cleanupKeys := func(keys ...string) {
		_ = client.Del(context.Background(), keys...).Err()
	}
	rateKey := "judge:submit-rate:" + userID
	src1 := "print(1)  \nprint(10)\n"
	src1Variant := "print(1)  \r\nprint(10)\r\n"
	src2 := "print(2)"
	src3 := "print(3)"
	src4 := "print(4)"
	t.Cleanup(func() {
		cleanupKeys(
			rateKey,
			"judge:submit-debounce:"+userID+":"+submissionFingerprint(slug, "stdin_stdout", "python", src1),
			"judge:submit-debounce:"+userID+":"+submissionFingerprint(slug, "function", "python", src1),
			"judge:submit-debounce:"+userID+":"+submissionFingerprint(slug, "stdin_stdout", "python", src2),
			"judge:submit-debounce:"+userID+":"+submissionFingerprint(slug, "stdin_stdout", "python", src3),
			"judge:submit-debounce:"+userID+":"+submissionFingerprint(slug, "stdin_stdout", "python", src4),
		)
	})

	// 1. 首次提交放行。
	lease1, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1, "req-1")
	if err != nil || lease1.Rejected != RejectNone {
		t.Fatalf("first acquire = %+v, %v", lease1, err)
	}
	t.Cleanup(func() { cleanupKeys("judge:submit-req:" + userID + ":req-1") })

	// 1b. 相同 request_id 重试穿透防抖且不消耗限流配额（配额此时仍仅用了 1/3）。
	retryLease, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1Variant, "req-1")
	if err != nil || retryLease.Rejected != RejectNone {
		t.Fatalf("same request_id retry = %+v, %v", retryLease, err)
	}

	// 2. 相同源码（含 CRLF 变体）但换新 request_id 仍触发防抖拒绝，且不消耗限流配额。
	for range 3 {
		dupLease, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1Variant, "req-dup")
		if err != nil || dupLease.Rejected != RejectDuplicate || dupLease.RetryAfter <= 0 {
			t.Fatalf("duplicate acquire = %+v, %v", dupLease, err)
		}
	}

	// 2b. 同题同语言同代码但切换 mode 不应触发防抖（配额升为 2/3）。
	fnModeLease, err := limiter.Acquire(ctx, userID, slug, "function", "python", src1, "")
	if err != nil || fnModeLease.Rejected != RejectNone {
		t.Fatalf("different mode acquire = %+v, %v", fnModeLease, err)
	}

	// 3. 接着再提交 1 段不同代码应把配额推到 3/3；第 4 段不同代码应触发限流 429。
	lease2, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src2, "")
	if err != nil || lease2.Rejected != RejectNone {
		t.Fatalf("acquire(%q) = %+v, %v", src2, lease2, err)
	}
	rateLease, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src4, "")
	if err != nil || rateLease.Rejected != RejectRateLimited || rateLease.RetryAfter <= 0 {
		t.Fatalf("rate limited acquire = %+v, %v", rateLease, err)
	}
	// 即使配额已满，已有 request_id 的重试仍应放行到 core。
	retryAfterLimit, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1, "req-1")
	if err != nil || retryAfterLimit.Rejected != RejectNone {
		t.Fatalf("same request_id after rate limit = %+v, %v", retryAfterLimit, err)
	}

	// 4. 验证 Compare-And-Delete：旧 lease1 的释放不能误删后来写入的防抖占位。
	time.Sleep(250 * time.Millisecond)
	// 先确保防抖已过期、rateWindow 也让它自然刷新。
	time.Sleep(650 * time.Millisecond)

	oldLease, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1, "")
	if err != nil || oldLease.Rejected != RejectNone {
		t.Fatalf("re-acquire src1 = %+v, %v", oldLease, err)
	}
	time.Sleep(250 * time.Millisecond) // src1 防抖过期
	newLease, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1, "")
	if err != nil || newLease.Rejected != RejectNone {
		t.Fatalf("acquire new src1 = %+v, %v", newLease, err)
	}
	// 用旧 token 的 oldLease 尝试释放，不得删掉 newLease 的防抖占位。
	if err := oldLease.ReleaseDebounce(ctx); err != nil {
		t.Fatalf("release stale lease: %v", err)
	}
	stillDebounced, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1, "")
	if err != nil || stillDebounced.Rejected != RejectDuplicate {
		t.Fatalf("stale release cleared new debounce: %+v, %v", stillDebounced, err)
	}
	// 用正确的 newLease 释放后，同一代码可立即重新提交。
	if err := newLease.ReleaseDebounce(ctx); err != nil {
		t.Fatalf("release active lease: %v", err)
	}
	afterRelease, err := limiter.Acquire(ctx, userID, slug, "stdin_stdout", "python", src1, "")
	if err != nil || afterRelease.Rejected != RejectNone {
		t.Fatalf("acquire after active release = %+v, %v", afterRelease, err)
	}

	// 5. 多 goroutine 并发提交相同代码：严格只有 1 个通过，其余全部防抖拒绝。
	concurrentUser := "conc-" + uuid.NewString()
	concurrentDebKey := "judge:submit-debounce:" + concurrentUser + ":" + submissionFingerprint(slug, "stdin_stdout", "go", src1)
	concurrentRateKey := "judge:submit-rate:" + concurrentUser
	t.Cleanup(func() { cleanupKeys(concurrentRateKey, concurrentDebKey) })

	const workers = 10
	results := make(chan RejectKind, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			lease, err := limiter.Acquire(ctx, concurrentUser, slug, "stdin_stdout", "go", src1, "")
			if err != nil {
				t.Errorf("concurrent acquire error: %v", err)
				return
			}
			results <- lease.Rejected
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	allowedCount, dupCount := 0, 0
	for kind := range results {
		switch kind {
		case RejectNone:
			allowedCount++
		case RejectDuplicate:
			dupCount++
		default:
			t.Fatalf("unexpected concurrent reject kind: %v", kind)
		}
	}
	if allowedCount != 1 || dupCount != workers-1 {
		t.Fatalf("concurrent counts allowed=%d dup=%d, want 1 and %d", allowedCount, dupCount, workers-1)
	}
}

type stubSubmitGuard struct {
	calls int
	lease SubmitLease
	err   error
}

func (g *stubSubmitGuard) Acquire(context.Context, string, string, string, string, string, string) (SubmitLease, error) {
	g.calls++
	if g.err != nil {
		return SubmitLease{}, g.err
	}
	return g.lease, nil
}

type stubInternalSubmissionClient struct {
	v1.InternalSubmissionServiceClient
	createCalls int
	resp        *v1.Submission
	err         error
}

func (c *stubInternalSubmissionClient) CreateOwnedSubmission(context.Context, *v1.CreateOwnedSubmissionRequest, ...grpc.CallOption) (*v1.Submission, error) {
	c.createCalls++
	if c.err != nil {
		return nil, c.err
	}
	return c.resp, nil
}

type headerMap http.Header

func (h headerMap) Get(key string) string      { return http.Header(h).Get(key) }
func (h headerMap) Set(key, value string)      { http.Header(h).Set(key, value) }
func (h headerMap) Add(key, value string)      { http.Header(h).Add(key, value) }
func (h headerMap) Values(key string) []string { return http.Header(h).Values(key) }
func (h headerMap) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}

type stubHTTPTransport struct {
	req   transport.Header
	reply transport.Header
}

func (s *stubHTTPTransport) Kind() transport.Kind            { return transport.KindHTTP }
func (s *stubHTTPTransport) Endpoint() string                { return "http://127.0.0.1:8000" }
func (s *stubHTTPTransport) Operation() string               { return v1.OperationSubmissionServiceCreateSubmission }
func (s *stubHTTPTransport) RequestHeader() transport.Header { return s.req }
func (s *stubHTTPTransport) ReplyHeader() transport.Header   { return s.reply }

func TestFingerprintPreservesRawStringWhitespace(t *testing.T) {
	fp := func(src string) string { return submissionFingerprint("sum", "stdin_stdout", "go", src) }
	if fp("s := `a \nb`") == fp("s := `a\nb`") {
		t.Error("FINGERPRINT: differing raw string data collapsed")
	}
}
