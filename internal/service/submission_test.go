package service

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
)

const (
	validRecordID = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	seedVersionID = "01K00000000000000000000101"
)

type fakeSubmissionRepo struct {
	biz.SubmissionRepo
	task        *biz.JudgeTask
	taskCalls   int
	cases       []biz.JudgeTestCase
	casesCalls  int
	reported    []biz.JudgeResult
	applied     bool
	owned       *biz.Submission
	lastVersion string
}

func (r *fakeSubmissionRepo) GetOwnedSubmission(context.Context, uuid.UUID, string) (*biz.Submission, error) {
	return r.owned, nil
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

func (r *fakeSubmissionRepo) ReportJudgeResult(_ context.Context, res biz.JudgeResult) (bool, error) {
	r.reported = append(r.reported, res)
	return r.applied, nil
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
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil))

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
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil))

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
	repo := &fakeSubmissionRepo{applied: true}
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil))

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
			req := &v1.ReportJudgeResultRequest{
				JobId: validReq.JobId, State: validReq.State, Verdict: validReq.Verdict,
				TimeMs: int32Ptr(*validReq.TimeMs), MemoryKb: int32Ptr(*validReq.MemoryKb),
				PassedCases: int32Ptr(*validReq.PassedCases), TotalCases: int32Ptr(*validReq.TotalCases),
			}
			if validReq.FailedCase != nil {
				fc := *validReq.FailedCase
				req.FailedCase = &fc
			}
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

	repo.applied = false
	seResp, err := svc.ReportJudgeResult(t.Context(), &v1.ReportJudgeResultRequest{
		JobId: validRecordID, State: "failed", Verdict: "SE",
	})
	if err != nil || seResp.GetApplied() || len(repo.reported) != 2 {
		t.Fatalf("idempotent SE ReportJudgeResult = %+v, %v", seResp, err)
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
	svc := NewSubmissionService(biz.NewSubmissionUsecase(repo, nil))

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
