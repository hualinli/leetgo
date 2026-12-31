package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"google.golang.org/protobuf/proto"
)

const (
	validRecordID = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	seedVersionID = "01K00000000000000000000101"
)

type fakeSubmissionRepo struct {
	biz.SubmissionRepo
	task             *biz.JudgeTask
	taskCalls        int
	cases            []biz.JudgeTestCase
	casesCalls       int
	reported         []biz.JudgeResult
	applied          string
	owned            *biz.Submission
	lastVersion      string
	statuses         []biz.UserProblemStatus
	statusesCalls    int
	lastStatusUser   uuid.UUID
	lastStatusFilter string
	lastStatusSlugs  []string
	summaries        []biz.SubmissionSummary
	listCalls        int
	lastListUser     uuid.UUID
	lastListSlug     string
	lastListBefore   *biz.SubmissionCursor
	lastListLimit    int32
	created          []biz.Submission
	stats            *biz.PracticeStats
	lastStatsDays    int32
	lastStatsTZ      int32
}

func (r *fakeSubmissionRepo) CreateSubmission(_ context.Context, _ uuid.UUID, s biz.Submission) (*biz.Submission, string, error) {
	r.created = append(r.created, s)
	return &biz.Submission{ID: validRecordID, Slug: s.Slug, Language: s.Language, Mode: s.Mode, Source: s.Source, State: "queued", CreatedAt: time.Now().UTC()}, "", nil
}

func (r *fakeSubmissionRepo) GetOwnedSubmission(context.Context, uuid.UUID, string) (*biz.Submission, error) {
	return r.owned, nil
}

func (r *fakeSubmissionRepo) ListOwnedSubmissions(_ context.Context, userID uuid.UUID, slug string, before *biz.SubmissionCursor, limit int32) ([]biz.SubmissionSummary, error) {
	r.listCalls++
	r.lastListUser = userID
	r.lastListSlug = slug
	r.lastListBefore = before
	r.lastListLimit = limit
	return r.summaries, nil
}

func (r *fakeSubmissionRepo) ListUserProblemStatuses(_ context.Context, userID uuid.UUID, status string, slugs []string) ([]biz.UserProblemStatus, error) {
	r.statusesCalls++
	r.lastStatusUser = userID
	r.lastStatusFilter = status
	r.lastStatusSlugs = append([]string(nil), slugs...)
	return r.statuses, nil
}

func (r *fakeSubmissionRepo) GetJudgeTask(context.Context, string) (*biz.JudgeTask, error) {
	r.taskCalls++
	return r.task, nil
}

func (r *fakeSubmissionRepo) ListProblemVersionTestCases(_ context.Context, versionID string) ([]biz.JudgeTestCase, error) {
	r.casesCalls++
	r.lastVersion = versionID
	return r.cases, nil
}

func (r *fakeSubmissionRepo) ReportJudgeResult(_ context.Context, res biz.JudgeResult) (string, error) {
	r.reported = append(r.reported, res)
	return r.applied, nil
}

func (r *fakeSubmissionRepo) GetPracticeStats(_ context.Context, _ uuid.UUID, days, tzOffsetMinutes int32) (*biz.PracticeStats, error) {
	r.lastStatsDays = days
	r.lastStatsTZ = tzOffsetMinutes
	return r.stats, nil
}

func int32Ptr(v int32) *int32 { return &v }

func TestGetJudgeTask(t *testing.T) {
	repo := &fakeSubmissionRepo{
		task: &biz.JudgeTask{
			JobID:            validRecordID,
			SubmissionID:     "BBBBBBBBBBBBBBBBBBBBBBBBBB",
			ProblemVersionID: seedVersionID,
			Language:         "go",
			Source:           "package main\nfunc main(){}\n",
			State:            "queued",
			Mode:             "stdin_stdout",
			TimeLimitMS:      2000,
			MemoryLimitKB:    65536,
		},
	}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))

	if _, err := svc.GetJudgeTask(t.Context(), &v1.GetJudgeTaskRequest{JobId: "bad-id"}); !errors.IsBadRequest(err) ||
		errors.Reason(err) != v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_ID.String() || repo.taskCalls != 0 {
		t.Fatalf("invalid job_id = %v, calls = %d", err, repo.taskCalls)
	}

	got, err := svc.GetJudgeTask(t.Context(), &v1.GetJudgeTaskRequest{JobId: validRecordID})
	if err != nil || repo.taskCalls != 1 {
		t.Fatalf("GetJudgeTask = %v, calls = %d", err, repo.taskCalls)
	}
	if got.GetJobId() != validRecordID || got.GetSubmissionId() != repo.task.SubmissionID ||
		got.GetProblemVersionId() != seedVersionID || got.GetLanguage() != "go" ||
		got.GetSource() != repo.task.Source || got.GetState() != "queued" ||
		got.GetMode() != "stdin_stdout" || got.GetTimeLimitMs() != 2000 || got.GetMemoryLimitKb() != 65536 {
		t.Fatalf("unexpected task response: %+v", got)
	}
}

func TestListProblemVersionTestCases(t *testing.T) {
	repo := &fakeSubmissionRepo{
		cases: []biz.JudgeTestCase{
			{Kind: "sample", Ordinal: 1, Input: "1\n", Expected: "1\n"},
			{Kind: "hidden", Ordinal: 1, Input: "2\n", Expected: "2\n"},
		},
	}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))

	if _, err := svc.ListProblemVersionTestCases(t.Context(), &v1.ListProblemVersionTestCasesRequest{ProblemVersionId: "short"}); !errors.IsBadRequest(err) ||
		errors.Reason(err) != v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_ID.String() || repo.casesCalls != 0 {
		t.Fatalf("invalid version_id = %v, calls = %d", err, repo.casesCalls)
	}

	for _, versionID := range []string{validRecordID, seedVersionID} {
		got, err := svc.ListProblemVersionTestCases(t.Context(), &v1.ListProblemVersionTestCasesRequest{ProblemVersionId: versionID})
		if err != nil || repo.lastVersion != versionID || len(got.GetTestCases()) != 2 {
			t.Fatalf("version %s = %+v, err = %v", versionID, got, err)
		}
		if got.GetTestCases()[0].GetKind() != "sample" || got.GetTestCases()[1].GetKind() != "hidden" {
			t.Fatalf("unexpected order: %+v", got.GetTestCases())
		}
	}
}

func TestReportJudgeResultValidationAndMapping(t *testing.T) {
	repo := &fakeSubmissionRepo{applied: "submission"}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))

	validReq := &v1.ReportJudgeResultRequest{
		JobId:       validRecordID,
		State:       "judged",
		Verdict:     "WA",
		TimeMs:      int32Ptr(0),
		MemoryKb:    int32Ptr(1024),
		PassedCases: int32Ptr(0),
		TotalCases:  int32Ptr(3),
		FailedCase: &v1.FailedCase{
			Kind: "hidden", Ordinal: 1, Input: "1", Expected: "2", Actual: "3", Stderr: "", Truncated: true,
		},
	}

	invalidCases := []struct {
		name   string
		mutate func(*v1.ReportJudgeResultRequest)
		reason v1.ErrorReason
	}{
		{"invalid job id", func(r *v1.ReportJudgeResultRequest) { r.JobId = "bad" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_ID},
		{"invalid state", func(r *v1.ReportJudgeResultRequest) { r.State = "queued" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"invalid judged verdict", func(r *v1.ReportJudgeResultRequest) { r.Verdict = "SE" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"failed with non-SE", func(r *v1.ReportJudgeResultRequest) { r.State = "failed"; r.Verdict = "AC"; r.FailedCase = nil }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"partial AC", func(r *v1.ReportJudgeResultRequest) {
			r.Verdict = "AC"
			r.FailedCase = nil
			r.PassedCases = int32Ptr(1)
		}, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"empty AC", func(r *v1.ReportJudgeResultRequest) { r.Verdict = "AC"; r.FailedCase = nil; r.TotalCases = int32Ptr(0) }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"negative time", func(r *v1.ReportJudgeResultRequest) { r.TimeMs = int32Ptr(-1) }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"negative memory", func(r *v1.ReportJudgeResultRequest) { r.MemoryKb = int32Ptr(-1) }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"passed exceeds total", func(r *v1.ReportJudgeResultRequest) { r.PassedCases = int32Ptr(4) }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"invalid failed kind", func(r *v1.ReportJudgeResultRequest) { r.FailedCase.Kind = "custom" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"non-positive failed ordinal", func(r *v1.ReportJudgeResultRequest) { r.FailedCase.Ordinal = 0 }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"failed case on AC", func(r *v1.ReportJudgeResultRequest) { r.Verdict = "AC" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"failed case on CE", func(r *v1.ReportJudgeResultRequest) { r.Verdict = "CE" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
		{"failed case on SE", func(r *v1.ReportJudgeResultRequest) { r.State = "failed"; r.Verdict = "SE" }, v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_RESULT},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			req := proto.CloneOf(validReq)
			tc.mutate(req)
			_, err := svc.ReportJudgeResult(t.Context(), req)
			if !errors.IsBadRequest(err) || errors.Reason(err) != tc.reason.String() || len(repo.reported) != 0 {
				t.Fatalf("got %v, reported = %d", err, len(repo.reported))
			}
		})
	}

	resp, err := svc.ReportJudgeResult(t.Context(), validReq)
	if err != nil || !resp.GetApplied() || len(repo.reported) != 1 {
		t.Fatalf("ReportJudgeResult = %+v, %v, reported = %d", resp, err, len(repo.reported))
	}
	wantDO := biz.JudgeResult{
		JobID: validRecordID, State: "judged", Verdict: "WA",
		TimeMS: int32Ptr(0), MemoryKB: int32Ptr(1024), PassedCases: int32Ptr(0), TotalCases: int32Ptr(3),
		FailedCase: &biz.SubmissionFailedCase{
			Kind: "hidden", Ordinal: 1, Input: "1", Expected: "2", Actual: "3", Truncated: true,
		},
	}
	if !reflect.DeepEqual(repo.reported[0], wantDO) {
		t.Fatalf("reported DO = %+v, want %+v", repo.reported[0], wantDO)
	}

	repo.applied = ""
	seResp, err := svc.ReportJudgeResult(t.Context(), &v1.ReportJudgeResultRequest{
		JobId: validRecordID, State: "failed", Verdict: "SE",
	})
	if err != nil || seResp.GetApplied() || len(repo.reported) != 2 {
		t.Fatalf("idempotent SE ReportJudgeResult = %+v, %v", seResp, err)
	}
}

type terminalPublisherFunc func(context.Context, string) error

func (f terminalPublisherFunc) PublishTerminal(ctx context.Context, id string) error {
	return f(ctx, id)
}

func TestTerminalNotificationIsBestEffortAndOnlyPublishedOnce(t *testing.T) {
	repo := &fakeSubmissionRepo{applied: validRecordID}
	type notification struct {
		id  string
		err error
	}
	notices := make(chan notification, 2)
	release := make(chan struct{})
	defer close(release)
	publisher := terminalPublisherFunc(func(ctx context.Context, id string) error {
		notices <- notification{id: id, err: ctx.Err()}
		// 发布未返回，RPC 仍应已经确认 PostgreSQL 中的终态。
		select {
		case <-release:
		case <-ctx.Done():
		}
		return fmt.Errorf("redis unavailable")
	})
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, publisher))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := &v1.ReportJudgeResultRequest{JobId: validRecordID, State: "judged", Verdict: "AC"}
	response, err := svc.ReportJudgeResult(ctx, req)
	cancel()
	if err != nil || !response.GetApplied() {
		t.Fatalf("write with unavailable Redis: %v, %v", response, err)
	}
	select {
	case got := <-notices:
		if got.id != validRecordID || got.err != nil {
			t.Fatalf("invalid notification: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("terminal notification missing")
	}

	repo.applied = ""
	response, err = svc.ReportJudgeResult(t.Context(), req)
	if err != nil || response.GetApplied() {
		t.Fatalf("duplicate write: %v, %v", response, err)
	}
	select {
	case got := <-notices:
		t.Fatalf("duplicate notification: %+v", got)
	case <-time.After(20 * time.Millisecond):
	}
}

func TestGetOwnedSubmissionMapsResultFields(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	judgedAt := now.Add(2 * time.Second)
	repo := &fakeSubmissionRepo{
		owned: &biz.Submission{
			ID: validRecordID, Slug: "range-sum-queries", ProblemVersionID: seedVersionID,
			Language: "python", Source: "print(1)", State: "judged", Verdict: "WA", CreatedAt: now,
			TimeMS: int32Ptr(0), MemoryKB: int32Ptr(4096), PassedCases: int32Ptr(1), TotalCases: int32Ptr(5),
			CompileOutput: "warning",
			FailedCase: &biz.SubmissionFailedCase{
				Kind: "edge", Ordinal: 2, Input: "in", Expected: "exp", Actual: "act", Stderr: "err", Truncated: true,
			},
			JudgedAt: &judgedAt,
		},
	}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))

	got, err := svc.GetOwnedSubmission(t.Context(), &v1.GetOwnedSubmissionRequest{
		UserId: uuid.NewString(), Id: validRecordID,
	})
	if err != nil {
		t.Fatalf("GetOwnedSubmission = %v", err)
	}
	if got.TimeMs == nil || got.GetTimeMs() != 0 ||
		got.MemoryKb == nil || got.GetMemoryKb() != 4096 ||
		got.PassedCases == nil || got.GetPassedCases() != 1 ||
		got.TotalCases == nil || got.GetTotalCases() != 5 ||
		got.GetCompileOutput() != "warning" ||
		got.GetJudgedAt().AsTime() != judgedAt ||
		got.GetFailedCase().GetKind() != "edge" || got.GetFailedCase().GetOrdinal() != 2 || !got.GetFailedCase().GetTruncated() {
		t.Fatalf("unexpected mapped submission: %+v", got)
	}
}

func TestListOwnedProblemStatuses(t *testing.T) {
	firstAC := time.Unix(1700000100, 0).UTC()
	repo := &fakeSubmissionRepo{
		statuses: []biz.UserProblemStatus{
			{Slug: "sum", No: 1, Title: "两数之和", Difficulty: 1, Status: "solved", FirstACAt: &firstAC},
			{Slug: "two-sum", No: 2, Title: "两数之和 II", Difficulty: 2, Status: "attempted"},
		},
	}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))
	validUserID := uuid.New()

	invalidCases := []struct {
		name   string
		req    *v1.ListOwnedProblemStatusesRequest
		reason string
	}{
		{
			name:   "invalid user_id",
			req:    &v1.ListOwnedProblemStatusesRequest{UserId: "not-a-uuid"},
			reason: biz.ErrUserInvalidArgument.Reason,
		},
		{
			name:   "invalid status pending",
			req:    &v1.ListOwnedProblemStatusesRequest{UserId: validUserID.String(), Status: "pending"},
			reason: v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_STATUS.String(),
		},
		{
			name:   "invalid status AC",
			req:    &v1.ListOwnedProblemStatusesRequest{UserId: validUserID.String(), Status: "AC"},
			reason: v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_STATUS.String(),
		},
		{
			name:   "invalid slug format",
			req:    &v1.ListOwnedProblemStatusesRequest{UserId: validUserID.String(), Slugs: []string{"sum", "Bad_Slug"}},
			reason: biz.ErrProblemInvalidSlug.Reason,
		},
		{
			name:   "empty slug in list",
			req:    &v1.ListOwnedProblemStatusesRequest{UserId: validUserID.String(), Slugs: []string{""}},
			reason: biz.ErrProblemInvalidSlug.Reason,
		},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.ListOwnedProblemStatuses(t.Context(), tc.req)
			if !errors.IsBadRequest(err) || errors.Reason(err) != tc.reason || repo.statusesCalls != 0 {
				t.Fatalf("got err = %v (reason=%q), calls = %d, want reason=%q", err, errors.Reason(err), repo.statusesCalls, tc.reason)
			}
		})
	}

	tooManySlugs := make([]string, maxStatusFilterSlugs+1)
	for i := range tooManySlugs {
		tooManySlugs[i] = fmt.Sprintf("prob-%d", i+1)
	}
	if _, err := svc.ListOwnedProblemStatuses(t.Context(), &v1.ListOwnedProblemStatusesRequest{
		UserId: validUserID.String(), Slugs: tooManySlugs,
	}); !errors.IsBadRequest(err) || errors.Reason(err) != biz.ErrProblemInvalidSlug.Reason || repo.statusesCalls != 0 {
		t.Fatalf("too many slugs err = %v, calls = %d", err, repo.statusesCalls)
	}

	resp, err := svc.ListOwnedProblemStatuses(t.Context(), &v1.ListOwnedProblemStatusesRequest{
		UserId: validUserID.String(),
		Status: "solved",
		Slugs:  []string{"sum", "two-sum", "sum"},
	})
	if err != nil {
		t.Fatalf("ListOwnedProblemStatuses = %v", err)
	}
	if repo.statusesCalls != 1 || repo.lastStatusUser != validUserID || repo.lastStatusFilter != "solved" ||
		!reflect.DeepEqual(repo.lastStatusSlugs, []string{"sum", "two-sum"}) {
		t.Fatalf("unexpected repo call: calls=%d user=%v status=%q slugs=%v",
			repo.statusesCalls, repo.lastStatusUser, repo.lastStatusFilter, repo.lastStatusSlugs)
	}
	got := resp.GetStatuses()
	if len(got) != 2 ||
		got[0].GetSlug() != "sum" || got[0].GetNo() != 1 || got[0].GetTitle() != "两数之和" || got[0].GetDifficulty() != problemv1.Difficulty_DIFFICULTY_EASY || got[0].GetStatus() != "solved" || got[0].GetFirstAcAt() == nil || !got[0].GetFirstAcAt().AsTime().Equal(firstAC) ||
		got[1].GetSlug() != "two-sum" || got[1].GetNo() != 2 || got[1].GetTitle() != "两数之和 II" || got[1].GetDifficulty() != problemv1.Difficulty_DIFFICULTY_MEDIUM || got[1].GetStatus() != "attempted" || got[1].GetFirstAcAt() != nil {
		t.Fatalf("unexpected mapped statuses: %+v", got)
	}
}

func TestListOwnedSubmissions(t *testing.T) {
	baseCreated := time.Unix(1700000500, 123000).UTC()
	judgedAt := baseCreated.Add(500 * time.Millisecond)
	var summaries []biz.SubmissionSummary
	for i := range 21 {
		id := fmt.Sprintf("AAAAAAAAAAAAAAAAAAAAAAAA%02d", i)
		// 仅使用 base32 字母 A-Z 和 2-7。
		id = validRecordID[:24] + string([]byte{'A' + byte(i/2), 'A' + byte(i%2)})
		entry := biz.SubmissionSummary{
			ID:               id,
			Slug:             "sum",
			ProblemVersionID: seedVersionID,
			Language:         "go",
			State:            "judged",
			Verdict:          "AC",
			CreatedAt:        baseCreated.Add(-time.Duration(i) * time.Second),
			TimeMS:           int32Ptr(0),
			MemoryKB:         int32Ptr(2048),
			PassedCases:      int32Ptr(3),
			TotalCases:       int32Ptr(3),
			JudgedAt:         &judgedAt,
		}
		if i == 1 {
			entry.State = "queued"
			entry.Verdict = ""
			entry.TimeMS = nil
			entry.MemoryKB = nil
			entry.PassedCases = nil
			entry.TotalCases = nil
			entry.JudgedAt = nil
		}
		summaries = append(summaries, entry)
	}
	repo := &fakeSubmissionRepo{summaries: summaries}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))
	validUserID := uuid.New()

	invalidCases := []struct {
		name   string
		req    *v1.ListOwnedSubmissionsRequest
		reason string
	}{
		{"invalid user_id", &v1.ListOwnedSubmissionsRequest{UserId: "bad"}, biz.ErrUserInvalidArgument.Reason},
		{"invalid slug", &v1.ListOwnedSubmissionsRequest{UserId: validUserID.String(), Slug: "Bad_Slug"}, biz.ErrProblemInvalidSlug.Reason},
		{"bad base64 cursor", &v1.ListOwnedSubmissionsRequest{UserId: validUserID.String(), Cursor: "!!!"}, biz.ErrSubmissionInvalidCursor.Reason},
		{"missing colon in cursor", &v1.ListOwnedSubmissionsRequest{UserId: validUserID.String(), Cursor: base64.RawURLEncoding.EncodeToString([]byte("123456"))}, biz.ErrSubmissionInvalidCursor.Reason},
		{"non-numeric ts in cursor", &v1.ListOwnedSubmissionsRequest{UserId: validUserID.String(), Cursor: base64.RawURLEncoding.EncodeToString([]byte("abc:" + validRecordID))}, biz.ErrSubmissionInvalidCursor.Reason},
		{"invalid id in cursor", &v1.ListOwnedSubmissionsRequest{UserId: validUserID.String(), Cursor: base64.RawURLEncoding.EncodeToString([]byte("12345:bad-id"))}, biz.ErrSubmissionInvalidCursor.Reason},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.ListOwnedSubmissions(t.Context(), tc.req)
			if !errors.IsBadRequest(err) || errors.Reason(err) != tc.reason || repo.listCalls != 0 {
				t.Fatalf("got err = %v (reason=%q), calls = %d, want reason=%q", err, errors.Reason(err), repo.listCalls, tc.reason)
			}
		})
	}

	resp1, err := svc.ListOwnedSubmissions(t.Context(), &v1.ListOwnedSubmissionsRequest{
		UserId: validUserID.String(),
		Slug:   "sum",
	})
	if err != nil {
		t.Fatalf("ListOwnedSubmissions page 1 = %v", err)
	}
	if repo.listCalls != 1 || repo.lastListUser != validUserID || repo.lastListSlug != "sum" ||
		repo.lastListBefore != nil || repo.lastListLimit != 21 {
		t.Fatalf("unexpected repo args: calls=%d user=%v slug=%q before=%v limit=%d",
			repo.listCalls, repo.lastListUser, repo.lastListSlug, repo.lastListBefore, repo.lastListLimit)
	}
	if len(resp1.GetSubmissions()) != 20 || resp1.GetNextCursor() == "" {
		t.Fatalf("page1 len=%d nextCursor=%q", len(resp1.GetSubmissions()), resp1.GetNextCursor())
	}
	first := resp1.GetSubmissions()[0]
	if first.TimeMs == nil || first.GetTimeMs() != 0 || first.GetMemoryKb() != 2048 ||
		first.GetPassedCases() != 3 || first.GetTotalCases() != 3 || !first.GetJudgedAt().AsTime().Equal(judgedAt) {
		t.Fatalf("unexpected first summary: %+v", first)
	}
	second := resp1.GetSubmissions()[1]
	if second.GetState() != "queued" || second.GetVerdict() != "" || second.GetJudgedAt() != nil || second.TimeMs != nil {
		t.Fatalf("unexpected queued summary: %+v", second)
	}

	// 验证 next_cursor 往返解析回到第 20 条记录的 (created_at, id)。
	repo.summaries = summaries[20:]
	resp2, err := svc.ListOwnedSubmissions(t.Context(), &v1.ListOwnedSubmissionsRequest{
		UserId: validUserID.String(),
		Slug:   "sum",
		Cursor: resp1.GetNextCursor(),
	})
	if err != nil {
		t.Fatalf("ListOwnedSubmissions page 2 = %v", err)
	}
	wantCursorTime := summaries[19].CreatedAt
	if repo.lastListBefore == nil || repo.lastListBefore.ID != summaries[19].ID || !repo.lastListBefore.CreatedAt.Equal(wantCursorTime) {
		t.Fatalf("decoded before cursor = %+v, want id=%s ts=%v", repo.lastListBefore, summaries[19].ID, wantCursorTime)
	}
	if len(resp2.GetSubmissions()) != 1 || resp2.GetNextCursor() != "" {
		t.Fatalf("page2 len=%d nextCursor=%q", len(resp2.GetSubmissions()), resp2.GetNextCursor())
	}
}

func TestCreateSubmissionRequestIDValidation(t *testing.T) {
	repo := &fakeSubmissionRepo{}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))
	userID := uuid.NewString()

	for _, bad := range []string{"has space", "bad/id", "中文", string(make([]byte, 65))} {
		_, err := svc.CreateOwnedSubmission(t.Context(), &v1.CreateOwnedSubmissionRequest{
			UserId: userID, Slug: "two-sum", Language: "python", Source: "print(1)", RequestId: bad,
		})
		if !errors.IsBadRequest(err) || errors.Reason(err) != v1.ErrorReason_ERROR_REASON_SUBMISSION_INVALID_REQUEST_ID.String() {
			t.Fatalf("bad request_id %q -> %v, want INVALID_REQUEST_ID", bad, err)
		}
	}
	if len(repo.created) != 0 {
		t.Fatalf("repo should not be called on invalid request_id, got %d", len(repo.created))
	}

	if _, err := svc.CreateOwnedSubmission(t.Context(), &v1.CreateOwnedSubmissionRequest{
		UserId: userID, Slug: "two-sum", Language: "python", Source: "print(1)", RequestId: "req_123-abc",
	}); err != nil {
		t.Fatalf("valid request_id failed: %v", err)
	}
	if len(repo.created) != 1 || repo.created[0].RequestID != "req_123-abc" || repo.created[0].Mode != "stdin_stdout" {
		t.Fatalf("unexpected created submissions: %+v", repo.created)
	}
	if _, err := svc.CreateOwnedSubmission(t.Context(), &v1.CreateOwnedSubmissionRequest{
		UserId: userID, Slug: "two-sum", Mode: "unknown", Language: "python", Source: "print(1)",
	}); !errors.IsBadRequest(err) || errors.Reason(err) != v1.ErrorReason_ERROR_REASON_SUBMISSION_UNSUPPORTED_MODE.String() {
		t.Fatalf("unsupported mode -> %v, want UNSUPPORTED_MODE", err)
	}
}

func TestGetOwnedPracticeStats(t *testing.T) {
	repo := &fakeSubmissionRepo{
		stats: &biz.PracticeStats{
			TotalProblems:       10,
			SolvedProblems:      3,
			AttemptedProblems:   2,
			TotalSubmissions:    8,
			AcceptedSubmissions: 4,
			ActiveDays:          5,
			CurrentStreakDays:   2,
			LongestStreakDays:   4,
			HeatmapDays:         180,
			ByDifficulty:        []biz.DifficultyProgress{{Difficulty: 1, Solved: 2, Attempted: 1, Total: 5}},
			DailyActivity:       []biz.DailyActivity{{Date: "2026-12-30", Submissions: 3, Accepted: 1}},
			ByTag:               []biz.TagProgress{{Tag: "数组", Solved: 2, Total: 4}},
			ByLanguage:          []biz.LanguageBreakdown{{Language: "go", Submissions: 5, Accepted: 3}},
			ByVerdict:           []biz.VerdictBreakdown{{Verdict: "AC", Submissions: 4}},
		},
	}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil, nil))

	// 默认 days=0 归一化为 180，超范围 tz_offset 夹紧到 [-720, 840]。
	resp, err := svc.GetOwnedPracticeStats(t.Context(), &v1.GetOwnedPracticeStatsRequest{
		UserId:          uuid.NewString(),
		Days:            0,
		TzOffsetMinutes: 9999,
	})
	if err != nil {
		t.Fatalf("GetOwnedPracticeStats = %v", err)
	}
	if repo.lastStatsDays != 180 || repo.lastStatsTZ != 840 {
		t.Fatalf("normalized args = (%d, %d), want (180, 840)", repo.lastStatsDays, repo.lastStatsTZ)
	}
	got := resp.GetStats()
	if got.GetSolvedProblems() != 3 || got.GetTotalProblems() != 10 || got.GetCurrentStreakDays() != 2 {
		t.Fatalf("unexpected proto stats: %+v", got)
	}
	if len(got.GetByDifficulty()) != 1 || got.GetByDifficulty()[0].GetDifficulty().String() != "DIFFICULTY_EASY" {
		t.Fatalf("unexpected difficulty proto: %+v", got.GetByDifficulty())
	}
}
