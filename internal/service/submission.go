package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	v1 "github.com/hualinli/leetgo/api/submission/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const maxStatusFilterSlugs = 100

var (
	submissionIDPattern        = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	problemVersionIDPattern    = regexp.MustCompile(`^[0-9A-Z]{26}$`)
	submissionRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

type SubmissionService struct {
	v1.UnimplementedInternalSubmissionServiceServer
	usecase *biz.SubmissionUsecase
}

func NewSubmissionService(usecase *biz.SubmissionUsecase) *SubmissionService {
	return &SubmissionService{usecase: usecase}
}

func (s *SubmissionService) CreateOwnedSubmission(ctx context.Context, req *v1.CreateOwnedSubmissionRequest) (*v1.Submission, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	submission, err := convertSubmission(req)
	if err != nil {
		return nil, err
	}
	created, err := s.usecase.CreateSubmission(ctx, userID, submission)
	if err != nil {
		return nil, err
	}
	return submissionProto(created), nil
}

func (s *SubmissionService) GetOwnedSubmission(ctx context.Context, req *v1.GetOwnedSubmissionRequest) (*v1.Submission, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	id := req.GetId()
	if !submissionIDPattern.MatchString(id) {
		return nil, biz.ErrSubmissionInvalidID
	}
	submission, err := s.usecase.GetOwnedSubmission(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return submissionProto(submission), nil
}

func (s *SubmissionService) ListOwnedProblemStatuses(ctx context.Context, req *v1.ListOwnedProblemStatusesRequest) (*v1.ListOwnedProblemStatusesResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	status := req.GetStatus()
	if status != "" && status != "attempted" && status != "solved" {
		return nil, biz.ErrSubmissionInvalidStatus
	}
	slugs, err := convertProblemStatusSlugs(req.GetSlugs())
	if err != nil {
		return nil, err
	}
	items, err := s.usecase.ListUserProblemStatuses(ctx, userID, status, slugs)
	if err != nil {
		return nil, err
	}
	statuses := make([]*v1.UserProblemStatus, 0, len(items))
	for _, item := range items {
		entry := &v1.UserProblemStatus{
			Slug:       item.Slug,
			Status:     item.Status,
			No:         item.No,
			Title:      item.Title,
			Difficulty: problemv1.Difficulty(item.Difficulty),
		}
		if item.FirstACAt != nil {
			entry.FirstAcAt = timestamppb.New(*item.FirstACAt)
		}
		statuses = append(statuses, entry)
	}
	return &v1.ListOwnedProblemStatusesResponse{Statuses: statuses}, nil
}

func (s *SubmissionService) ListOwnedSubmissions(ctx context.Context, req *v1.ListOwnedSubmissionsRequest) (*v1.ListOwnedSubmissionsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	slug := req.GetSlug()
	if slug != "" && !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	before, err := parseSubmissionCursor(req.GetCursor())
	if err != nil {
		return nil, err
	}
	items, next, err := s.usecase.ListOwnedSubmissions(ctx, userID, slug, before)
	if err != nil {
		return nil, err
	}
	summaries := make([]*v1.SubmissionSummary, 0, len(items))
	for _, item := range items {
		entry := &v1.SubmissionSummary{
			Id:               item.ID,
			Slug:             item.Slug,
			ProblemVersionId: item.ProblemVersionID,
			Language:         item.Language,
			Mode:             item.Mode,
			State:            item.State,
			Verdict:          item.Verdict,
			CreatedAt:        timestamppb.New(item.CreatedAt),
			TimeMs:           copyInt32Ptr(item.TimeMS),
			MemoryKb:         copyInt32Ptr(item.MemoryKB),
			PassedCases:      copyInt32Ptr(item.PassedCases),
			TotalCases:       copyInt32Ptr(item.TotalCases),
		}
		if item.JudgedAt != nil {
			entry.JudgedAt = timestamppb.New(*item.JudgedAt)
		}
		summaries = append(summaries, entry)
	}
	return &v1.ListOwnedSubmissionsResponse{
		Submissions: summaries,
		NextCursor:  formatSubmissionCursor(next),
	}, nil
}

func (s *SubmissionService) ListOwnedRecentPracticedProblems(ctx context.Context, req *v1.ListOwnedRecentPracticedProblemsRequest) (*v1.ListOwnedRecentPracticedProblemsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	items, err := s.usecase.ListRecentPracticedProblems(ctx, userID, req.GetLimit())
	if err != nil {
		return nil, err
	}
	problems := make([]*v1.RecentPracticedProblem, 0, len(items))
	for _, item := range items {
		problems = append(problems, &v1.RecentPracticedProblem{
			Slug:             item.Slug,
			No:               item.No,
			Title:            item.Title,
			Difficulty:       problemv1.Difficulty(item.Difficulty),
			Tags:             item.Tags,
			LastSubmissionId: item.LastSubmissionID,
			LastLanguage:     item.LastLanguage,
			LastMode:         item.LastMode,
			LastState:        item.LastState,
			LastVerdict:      item.LastVerdict,
			LastPracticedAt:  timestamppb.New(item.LastPracticedAt),
		})
	}
	return &v1.ListOwnedRecentPracticedProblemsResponse{Problems: problems}, nil
}

func (s *SubmissionService) GetOwnedPracticeStats(ctx context.Context, req *v1.GetOwnedPracticeStatsRequest) (*v1.GetOwnedPracticeStatsResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	stats, err := s.usecase.GetPracticeStats(ctx, userID, req.GetDays(), req.GetTzOffsetMinutes())
	if err != nil {
		return nil, err
	}
	return &v1.GetOwnedPracticeStatsResponse{Stats: practiceStatsProto(stats)}, nil
}

func (s *SubmissionService) GetJudgeTask(ctx context.Context, req *v1.GetJudgeTaskRequest) (*v1.GetJudgeTaskResponse, error) {
	jobID := req.GetJobId()
	if !submissionIDPattern.MatchString(jobID) {
		return nil, biz.ErrSubmissionInvalidID
	}
	task, err := s.usecase.GetJudgeTask(ctx, jobID)
	if err != nil {
		return nil, err
	}
	return &v1.GetJudgeTaskResponse{
		JobId:            task.JobID,
		SubmissionId:     task.SubmissionID,
		ProblemVersionId: task.ProblemVersionID,
		Language:         task.Language,
		Source:           task.Source,
		State:            task.State,
		Mode:             task.Mode,
		TimeLimitMs:      task.TimeLimitMS,
		MemoryLimitKb:    task.MemoryLimitKB,
		Driver:           task.Driver,
	}, nil
}

func (s *SubmissionService) ListProblemVersionTestCases(ctx context.Context, req *v1.ListProblemVersionTestCasesRequest) (*v1.ListProblemVersionTestCasesResponse, error) {
	versionID := req.GetProblemVersionId()
	if !problemVersionIDPattern.MatchString(versionID) {
		return nil, biz.ErrSubmissionInvalidID
	}
	cases, err := s.usecase.ListProblemVersionTestCases(ctx, versionID)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.JudgeTestCase, 0, len(cases))
	for _, tc := range cases {
		items = append(items, &v1.JudgeTestCase{
			Kind:     tc.Kind,
			Ordinal:  tc.Ordinal,
			Input:    tc.Input,
			Expected: tc.Expected,
		})
	}
	return &v1.ListProblemVersionTestCasesResponse{TestCases: items}, nil
}

func (s *SubmissionService) ReportJudgeResult(ctx context.Context, req *v1.ReportJudgeResultRequest) (*v1.ReportJudgeResultResponse, error) {
	result, err := convertJudgeResult(req)
	if err != nil {
		return nil, err
	}
	applied, err := s.usecase.ReportJudgeResult(ctx, result)
	if err != nil {
		return nil, err
	}
	return &v1.ReportJudgeResultResponse{Applied: applied}, nil
}

func submissionProto(s *biz.Submission) *v1.Submission {
	out := &v1.Submission{
		Id:               s.ID,
		Slug:             s.Slug,
		ProblemVersionId: s.ProblemVersionID,
		Language:         s.Language,
		Mode:             s.Mode,
		Source:           s.Source,
		State:            s.State,
		Verdict:          s.Verdict,
		CreatedAt:        timestamppb.New(s.CreatedAt),
		TimeMs:           copyInt32Ptr(s.TimeMS),
		MemoryKb:         copyInt32Ptr(s.MemoryKB),
		PassedCases:      copyInt32Ptr(s.PassedCases),
		TotalCases:       copyInt32Ptr(s.TotalCases),
		CompileOutput:    s.CompileOutput,
	}
	if s.FailedCase != nil {
		out.FailedCase = &v1.FailedCase{
			Kind:      s.FailedCase.Kind,
			Ordinal:   s.FailedCase.Ordinal,
			Input:     s.FailedCase.Input,
			Expected:  s.FailedCase.Expected,
			Actual:    s.FailedCase.Actual,
			Stderr:    s.FailedCase.Stderr,
			Truncated: s.FailedCase.Truncated,
		}
	}
	if s.JudgedAt != nil {
		out.JudgedAt = timestamppb.New(*s.JudgedAt)
	}
	return out
}

func practiceStatsProto(s *biz.PracticeStats) *v1.PracticeStats {
	if s == nil {
		return &v1.PracticeStats{}
	}
	out := &v1.PracticeStats{
		TotalProblems:       s.TotalProblems,
		SolvedProblems:      s.SolvedProblems,
		AttemptedProblems:   s.AttemptedProblems,
		ByDifficulty:        make([]*v1.DifficultyProgress, 0, len(s.ByDifficulty)),
		TotalSubmissions:    s.TotalSubmissions,
		AcceptedSubmissions: s.AcceptedSubmissions,
		ActiveDays:          s.ActiveDays,
		CurrentStreakDays:   s.CurrentStreakDays,
		LongestStreakDays:   s.LongestStreakDays,
		HeatmapDays:         s.HeatmapDays,
		DailyActivity:       make([]*v1.DailyActivity, 0, len(s.DailyActivity)),
		ByTag:               make([]*v1.TagProgress, 0, len(s.ByTag)),
		ByLanguage:          make([]*v1.LanguageBreakdown, 0, len(s.ByLanguage)),
		ByVerdict:           make([]*v1.VerdictBreakdown, 0, len(s.ByVerdict)),
	}
	for _, d := range s.ByDifficulty {
		out.ByDifficulty = append(out.ByDifficulty, &v1.DifficultyProgress{
			Difficulty: problemv1.Difficulty(d.Difficulty),
			Solved:     d.Solved,
			Attempted:  d.Attempted,
			Total:      d.Total,
		})
	}
	for _, day := range s.DailyActivity {
		out.DailyActivity = append(out.DailyActivity, &v1.DailyActivity{
			Date:        day.Date,
			Submissions: day.Submissions,
			Accepted:    day.Accepted,
		})
	}
	for _, tag := range s.ByTag {
		out.ByTag = append(out.ByTag, &v1.TagProgress{
			Tag:    tag.Tag,
			Solved: tag.Solved,
			Total:  tag.Total,
		})
	}
	for _, lang := range s.ByLanguage {
		out.ByLanguage = append(out.ByLanguage, &v1.LanguageBreakdown{
			Language:    lang.Language,
			Submissions: lang.Submissions,
			Accepted:    lang.Accepted,
		})
	}
	for _, v := range s.ByVerdict {
		out.ByVerdict = append(out.ByVerdict, &v1.VerdictBreakdown{
			Verdict:     v.Verdict,
			Submissions: v.Submissions,
		})
	}
	return out
}

func copyInt32Ptr(v *int32) *int32 {
	if v == nil {
		return nil
	}
	n := *v
	return &n
}

func convertJudgeResult(req *v1.ReportJudgeResultRequest) (biz.JudgeResult, error) {
	jobID := req.GetJobId()
	if !submissionIDPattern.MatchString(jobID) {
		return biz.JudgeResult{}, biz.ErrSubmissionInvalidID
	}
	state, verdict := req.GetState(), req.GetVerdict()
	switch state {
	case "judged":
		if !validJudgedVerdict(verdict) {
			return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
		}
	case "failed":
		if verdict != "SE" {
			return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
		}
	default:
		return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
	}
	for _, metric := range []*int32{req.TimeMs, req.MemoryKb, req.PassedCases, req.TotalCases} {
		if metric != nil && *metric < 0 {
			return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
		}
	}
	if req.PassedCases != nil && req.TotalCases != nil && *req.PassedCases > *req.TotalCases {
		return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
	}
	// 兼容未上报计数的旧版 Worker。提供计数时 AC 必须全部通过。
	if verdict == "AC" && (req.PassedCases != nil || req.TotalCases != nil) &&
		(req.PassedCases == nil || req.TotalCases == nil || req.GetTotalCases() == 0 || req.GetPassedCases() != req.GetTotalCases()) {
		return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
	}
	var failed *biz.SubmissionFailedCase
	if fc := req.GetFailedCase(); fc != nil {
		if verdict == "AC" || verdict == "CE" || verdict == "SE" || !validTestCaseKind(fc.GetKind()) || fc.GetOrdinal() <= 0 {
			return biz.JudgeResult{}, biz.ErrSubmissionInvalidResult
		}
		failed = &biz.SubmissionFailedCase{
			Kind:      fc.GetKind(),
			Ordinal:   fc.GetOrdinal(),
			Input:     fc.GetInput(),
			Expected:  fc.GetExpected(),
			Actual:    fc.GetActual(),
			Stderr:    fc.GetStderr(),
			Truncated: fc.GetTruncated(),
		}
	}
	return biz.JudgeResult{
		JobID:         jobID,
		State:         state,
		Verdict:       verdict,
		TimeMS:        copyInt32Ptr(req.TimeMs),
		MemoryKB:      copyInt32Ptr(req.MemoryKb),
		PassedCases:   copyInt32Ptr(req.PassedCases),
		TotalCases:    copyInt32Ptr(req.TotalCases),
		CompileOutput: req.GetCompileOutput(),
		FailedCase:    failed,
	}, nil
}

func validJudgedVerdict(v string) bool {
	switch v {
	case "AC", "WA", "TLE", "MLE", "OLE", "RE", "CE":
		return true
	default:
		return false
	}
}

func validTestCaseKind(k string) bool {
	switch k {
	case "sample", "hidden", "edge":
		return true
	default:
		return false
	}
}

func convertSubmission(req *v1.CreateOwnedSubmissionRequest) (biz.Submission, error) {
	slug := req.GetSlug()
	if !validProblemSlug(slug) {
		return biz.Submission{}, biz.ErrProblemInvalidSlug
	}
	language := req.GetLanguage()
	if language != "go" && language != "python" {
		return biz.Submission{}, biz.ErrSubmissionUnsupportedLanguage
	}
	source := req.GetSource()
	if len(source) > 64<<10 || !validProblemText(source) {
		return biz.Submission{}, biz.ErrSubmissionInvalidSource
	}
	mode := req.GetMode()
	if mode == "" {
		mode = "stdin_stdout"
	}
	if mode != "stdin_stdout" && mode != "function" {
		return biz.Submission{}, biz.ErrSubmissionUnsupportedMode
	}
	requestID := req.GetRequestId()
	if requestID != "" && !submissionRequestIDPattern.MatchString(requestID) {
		return biz.Submission{}, biz.ErrSubmissionInvalidRequestID
	}
	return biz.Submission{Slug: slug, Language: language, Mode: mode, Source: source, RequestID: requestID}, nil
}

func convertProblemStatusSlugs(raw []string) ([]string, error) {
	if len(raw) > maxStatusFilterSlugs {
		return nil, biz.ErrProblemInvalidSlug
	}
	if len(raw) == 0 {
		return nil, nil
	}
	slugs := make([]string, 0, len(raw))
	seen := make(map[string]struct{}, len(raw))
	for _, slug := range raw {
		if !validProblemSlug(slug) {
			return nil, biz.ErrProblemInvalidSlug
		}
		if _, ok := seen[slug]; ok {
			continue
		}
		seen[slug] = struct{}{}
		slugs = append(slugs, slug)
	}
	return slugs, nil
}

func formatSubmissionCursor(c *biz.SubmissionCursor) string {
	if c == nil {
		return ""
	}
	raw := fmt.Sprintf("%d:%s", c.CreatedAt.UnixMicro(), c.ID)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func parseSubmissionCursor(raw string) (*biz.SubmissionCursor, error) {
	if raw == "" {
		return nil, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, biz.ErrSubmissionInvalidCursor
	}
	tsPart, idPart, ok := strings.Cut(string(decoded), ":")
	if !ok || !submissionIDPattern.MatchString(idPart) {
		return nil, biz.ErrSubmissionInvalidCursor
	}
	micro, err := strconv.ParseInt(tsPart, 10, 64)
	if err != nil {
		return nil, biz.ErrSubmissionInvalidCursor
	}
	return &biz.SubmissionCursor{
		CreatedAt: time.UnixMicro(micro).UTC(),
		ID:        idPart,
	}, nil
}
