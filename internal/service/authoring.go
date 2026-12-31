package service

import (
	"context"

	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/biz"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthoringCoreService struct {
	agentv1.UnimplementedInternalAuthoringServiceServer
	usecase *biz.AuthoringUsecase
}

func NewAuthoringCoreService(usecase *biz.AuthoringUsecase) *AuthoringCoreService {
	return &AuthoringCoreService{usecase: usecase}
}

func (s *AuthoringCoreService) CreateAdminAuthoringJob(ctx context.Context, req *agentv1.CreateAdminAuthoringJobRequest) (*agentv1.CreateAdminAuthoringJobResponse, error) {
	createdBy, err := uuid.Parse(req.GetCreatedBy())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	job, err := s.usecase.CreateJob(ctx, biz.CreateAuthoringJobInput{
		CreatedBy:          createdBy,
		Prompt:             req.GetPrompt(),
		Difficulty:         int16(req.GetDifficulty()),
		Tags:               req.GetTags(),
		ExtraNotes:         req.GetExtraNotes(),
		GenerationMode:     req.GetGenerationMode(),
		DualMode:           req.GetDualMode(),
		EnableMutationTest: req.GetEnableMutationTest(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.CreateAdminAuthoringJobResponse{Job: authoringJobProto(job)}, nil
}

func (s *AuthoringCoreService) ListAdminAuthoringJobs(ctx context.Context, req *agentv1.ListAdminAuthoringJobsRequest) (*agentv1.ListAdminAuthoringJobsResponse, error) {
	jobs, err := s.usecase.ListJobs(ctx, req.GetStatus(), req.GetLimit())
	if err != nil {
		return nil, err
	}
	summaries := make([]*agentv1.AuthoringJobSummary, 0, len(jobs))
	for i := range jobs {
		summaries = append(summaries, authoringJobSummaryProto(&jobs[i]))
	}
	return &agentv1.ListAdminAuthoringJobsResponse{Jobs: summaries}, nil
}

func (s *AuthoringCoreService) GetAdminAuthoringJob(ctx context.Context, req *agentv1.GetAdminAuthoringJobRequest) (*agentv1.GetAdminAuthoringJobResponse, error) {
	if !submissionIDPattern.MatchString(req.GetId()) {
		return nil, biz.ErrAuthoringInvalidInput
	}
	job, err := s.usecase.GetJob(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &agentv1.GetAdminAuthoringJobResponse{Job: authoringJobProto(job)}, nil
}

func (s *AuthoringCoreService) PublishAdminAuthoringJob(ctx context.Context, req *agentv1.PublishAdminAuthoringJobRequest) (*agentv1.PublishAdminAuthoringJobResponse, error) {
	if !submissionIDPattern.MatchString(req.GetId()) {
		return nil, biz.ErrAuthoringInvalidInput
	}
	if slug := req.GetSlug(); slug != "" && !validProblemSlug(slug) {
		return nil, biz.ErrProblemInvalidSlug
	}
	job, prob, err := s.usecase.PublishJob(ctx, req.GetId(), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &agentv1.PublishAdminAuthoringJobResponse{
		Job:     authoringJobProto(job),
		Problem: authoringProblemProto(prob),
	}, nil
}

func (s *AuthoringCoreService) DiscardAdminAuthoringJob(ctx context.Context, req *agentv1.DiscardAdminAuthoringJobRequest) (*agentv1.DiscardAdminAuthoringJobResponse, error) {
	if !submissionIDPattern.MatchString(req.GetId()) {
		return nil, biz.ErrAuthoringInvalidInput
	}
	job, err := s.usecase.DiscardJob(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &agentv1.DiscardAdminAuthoringJobResponse{Job: authoringJobProto(job)}, nil
}

func (s *AuthoringCoreService) ListAdminAuthoringPresets(ctx context.Context, req *agentv1.ListAdminAuthoringPresetsRequest) (*agentv1.ListAdminAuthoringPresetsResponse, error) {
	items, err := s.usecase.ListPresets(ctx, req.GetCategory())
	if err != nil {
		return nil, err
	}
	out := make([]*agentv1.AuthoringPreset, 0, len(items))
	for _, it := range items {
		out = append(out, &agentv1.AuthoringPreset{
			Rank:                it.Preset.Rank,
			Slug:                it.Preset.Slug,
			Title:               it.Preset.Title,
			Category:            it.Preset.Category,
			Difficulty:          problemv1.Difficulty(it.Preset.Difficulty),
			Tags:                it.Preset.Tags,
			Archetype:           it.Preset.Archetype,
			Prompt:              it.Preset.Prompt,
			ExtraNotes:          it.Preset.ExtraNotes,
			ExistingProblemSlug: it.ExistingProblemSlug,
			LatestJobId:         it.LatestJobID,
			LatestJobStatus:     it.LatestJobStatus,
		})
	}
	return &agentv1.ListAdminAuthoringPresetsResponse{Presets: out}, nil
}

func (s *AuthoringCoreService) CreateAdminAuthoringPresetBatch(ctx context.Context, req *agentv1.CreateAdminAuthoringPresetBatchRequest) (*agentv1.CreateAdminAuthoringPresetBatchResponse, error) {
	createdBy, err := uuid.Parse(req.GetCreatedBy())
	if err != nil {
		return nil, biz.ErrUserInvalidArgument
	}
	res, err := s.usecase.CreatePresetBatch(ctx, biz.CreatePresetBatchInput{
		CreatedBy:          createdBy,
		Slugs:              req.GetSlugs(),
		Category:           req.GetCategory(),
		All:                req.GetAll(),
		IncludeExisting:    req.GetIncludeExisting(),
		RetryFailedOnly:    req.GetRetryFailedOnly(),
		GenerationMode:     req.GetGenerationMode(),
		DualMode:           req.GetDualMode(),
		EnableMutationTest: req.GetEnableMutationTest(),
	})
	if err != nil {
		return nil, err
	}
	summaries := make([]*agentv1.AuthoringJobSummary, 0, len(res.CreatedJobs))
	for i := range res.CreatedJobs {
		summaries = append(summaries, authoringJobSummaryProto(&res.CreatedJobs[i]))
	}
	return &agentv1.CreateAdminAuthoringPresetBatchResponse{
		CreatedJobs:  summaries,
		SkippedSlugs: res.SkippedSlugs,
	}, nil
}

func (s *AuthoringCoreService) ClaimAuthoringJob(ctx context.Context, req *agentv1.ClaimAuthoringJobRequest) (*agentv1.ClaimAuthoringJobResponse, error) {
	if !submissionIDPattern.MatchString(req.GetId()) {
		return nil, biz.ErrAuthoringInvalidInput
	}
	job, claimed, err := s.usecase.ClaimJob(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &agentv1.ClaimAuthoringJobResponse{
		Claimed: claimed,
		Job:     authoringJobProto(job),
	}, nil
}

func (s *AuthoringCoreService) UpdateAuthoringProgress(ctx context.Context, req *agentv1.UpdateAuthoringProgressRequest) (*agentv1.UpdateAuthoringProgressResponse, error) {
	if !submissionIDPattern.MatchString(req.GetId()) {
		return nil, biz.ErrAuthoringInvalidInput
	}
	applied, err := s.usecase.UpdateProgress(ctx, req.GetId(), req.GetCurrentStage(), req.GetRepairRounds(), convertAuthoringReport(req.GetReport()))
	if err != nil {
		return nil, err
	}
	return &agentv1.UpdateAuthoringProgressResponse{Applied: applied}, nil
}

func (s *AuthoringCoreService) CompleteAuthoringJob(ctx context.Context, req *agentv1.CompleteAuthoringJobRequest) (*agentv1.CompleteAuthoringJobResponse, error) {
	if !submissionIDPattern.MatchString(req.GetId()) {
		return nil, biz.ErrAuthoringInvalidInput
	}
	job, applied, err := s.usecase.CompleteJob(ctx, biz.CompleteAuthoringJobInput{
		ID:           req.GetId(),
		Status:       req.GetStatus(),
		CurrentStage: req.GetCurrentStage(),
		RepairRounds: req.GetRepairRounds(),
		Draft:        convertAuthoringDraft(req.GetDraft()),
		Report:       convertAuthoringReport(req.GetReport()),
		ErrorMessage: req.GetErrorMessage(),
	})
	if err != nil {
		return nil, err
	}
	return &agentv1.CompleteAuthoringJobResponse{
		Applied: applied,
		Job:     authoringJobProto(job),
	}, nil
}

func convertAuthoringDraft(pb *agentv1.AuthoringDraft) *biz.AuthoringDraft {
	if pb == nil {
		return nil
	}
	return &biz.AuthoringDraft{
		Slug:                 pb.GetSlug(),
		Title:                pb.GetTitle(),
		Difficulty:           int16(pb.GetDifficulty()),
		Tags:                 pb.GetTags(),
		StatementMD:          pb.GetStatementMd(),
		TimeLimitMS:          pb.GetTimeLimitMs(),
		MemoryLimitKB:        pb.GetMemoryLimitKb(),
		Samples:              convertProtoSamples(pb.GetSamples()),
		HiddenCases:          convertProtoSamples(pb.GetHiddenCases()),
		EdgeCases:            convertProtoSamples(pb.GetEdgeCases()),
		OptimalLanguage:      pb.GetOptimalLanguage(),
		OptimalSource:        pb.GetOptimalSource(),
		BruteLanguage:        pb.GetBruteLanguage(),
		BruteSource:          pb.GetBruteSource(),
		GeneratorSource:      pb.GetGeneratorSource(),
		ContractJSON:         pb.GetContractJson(),
		Modes:                pb.GetModes(),
		Templates:            pb.GetTemplates(),
		Drivers:              pb.GetDrivers(),
		OptimalPythonSource:  pb.GetOptimalPythonSource(),
		FunctionPythonSource: pb.GetFunctionPythonSource(),
		FunctionGoSource:     pb.GetFunctionGoSource(),
		Hints:                pb.GetHints(),
	}
}

func convertProtoSamples(items []*problemv1.Sample) []biz.ProblemSample {
	out := make([]biz.ProblemSample, 0, len(items))
	for _, s := range items {
		out = append(out, biz.ProblemSample{
			Input:          s.GetInput(),
			ExpectedOutput: s.GetExpectedOutput(),
		})
	}
	return out
}

func convertAuthoringReport(pb *agentv1.AuthoringReport) *biz.AuthoringReport {
	if pb == nil {
		return nil
	}
	stages := make([]biz.AuthoringStageLog, 0, len(pb.GetStages()))
	for _, st := range pb.GetStages() {
		stages = append(stages, biz.AuthoringStageLog{
			Stage:      st.GetStage(),
			Round:      st.GetRound(),
			Status:     st.GetStatus(),
			DurationMS: st.GetDurationMs(),
			Detail:     st.GetDetail(),
		})
	}
	return &biz.AuthoringReport{
		S4Passed:          pb.GetS4Passed(),
		SmallCasesMatched: pb.GetSmallCasesMatched(),
		LargeCasesPassed:  pb.GetLargeCasesPassed(),
		OptimalMaxTimeMS:  pb.GetOptimalMaxTimeMs(),
		TotalCaseBytes:    pb.GetTotalCaseBytes(),
		S6BlindPassed:     pb.GetS6BlindPassed(),
		S6BlindVerdict:    pb.GetS6BlindVerdict(),
		S6BlindDetail:     pb.GetS6BlindDetail(),
		RepairRounds:      pb.GetRepairRounds(),
		TotalTokens:       pb.GetTotalTokens(),
		TotalDurationMS:   pb.GetTotalDurationMs(),
		Stages:            stages,
		GenerationMode:    pb.GetGenerationMode(),
		DualModeVerified:  pb.GetDualModeVerified(),
		MutationTotal:     pb.GetMutationTotal(),
		MutationKilled:    pb.GetMutationKilled(),
		MutationDetail:    pb.GetMutationDetail(),
	}
}

func authoringJobSummaryProto(job *biz.AuthoringJob) *agentv1.AuthoringJobSummary {
	summary := &agentv1.AuthoringJobSummary{
		Id:            job.ID,
		Prompt:        job.Prompt,
		Difficulty:    problemv1.Difficulty(job.Difficulty),
		Tags:          job.Tags,
		Status:        job.Status,
		CurrentStage:  job.CurrentStage,
		RepairRounds:  job.RepairRounds,
		PublishedSlug: job.PublishedSlug,
		ErrorMessage:  job.ErrorMessage,
		CreatedAt:     timestamppb.New(job.CreatedAt),
		UpdatedAt:     timestamppb.New(job.UpdatedAt),
	}
	if job.Draft != nil {
		summary.DraftSlug = job.Draft.Slug
		summary.DraftTitle = job.Draft.Title
	}
	if job.Report != nil {
		summary.S4Passed = job.Report.S4Passed
		summary.S6BlindPassed = job.Report.S6BlindPassed
	}
	if job.FinishedAt != nil {
		summary.FinishedAt = timestamppb.New(*job.FinishedAt)
	}
	return summary
}

func authoringJobProto(job *biz.AuthoringJob) *agentv1.AuthoringJob {
	pb := &agentv1.AuthoringJob{
		Id:                 job.ID,
		CreatedBy:          job.CreatedBy.String(),
		Prompt:             job.Prompt,
		Difficulty:         problemv1.Difficulty(job.Difficulty),
		Tags:               job.Tags,
		ExtraNotes:         job.ExtraNotes,
		Status:             job.Status,
		CurrentStage:       job.CurrentStage,
		RepairRounds:       job.RepairRounds,
		ErrorMessage:       job.ErrorMessage,
		PublishedProblemId: job.PublishedProblemID,
		PublishedSlug:      job.PublishedSlug,
		CreatedAt:          timestamppb.New(job.CreatedAt),
		UpdatedAt:          timestamppb.New(job.UpdatedAt),
	}
	if job.FinishedAt != nil {
		pb.FinishedAt = timestamppb.New(*job.FinishedAt)
	}
	if job.Draft != nil {
		pb.Draft = &agentv1.AuthoringDraft{
			Slug:                 job.Draft.Slug,
			Title:                job.Draft.Title,
			Difficulty:           problemv1.Difficulty(job.Draft.Difficulty),
			Tags:                 job.Draft.Tags,
			StatementMd:          job.Draft.StatementMD,
			TimeLimitMs:          job.Draft.TimeLimitMS,
			MemoryLimitKb:        job.Draft.MemoryLimitKB,
			Samples:              bizSamplesToProto(job.Draft.Samples),
			HiddenCases:          bizSamplesToProto(job.Draft.HiddenCases),
			EdgeCases:            bizSamplesToProto(job.Draft.EdgeCases),
			OptimalLanguage:      job.Draft.OptimalLanguage,
			OptimalSource:        job.Draft.OptimalSource,
			BruteLanguage:        job.Draft.BruteLanguage,
			BruteSource:          job.Draft.BruteSource,
			GeneratorSource:      job.Draft.GeneratorSource,
			ContractJson:         job.Draft.ContractJSON,
			Modes:                job.Draft.Modes,
			Templates:            job.Draft.Templates,
			Drivers:              job.Draft.Drivers,
			OptimalPythonSource:  job.Draft.OptimalPythonSource,
			FunctionPythonSource: job.Draft.FunctionPythonSource,
			FunctionGoSource:     job.Draft.FunctionGoSource,
			Hints:                job.Draft.Hints,
		}
	}
	if job.Report != nil {
		stages := make([]*agentv1.AuthoringStageLog, 0, len(job.Report.Stages))
		for _, st := range job.Report.Stages {
			stages = append(stages, &agentv1.AuthoringStageLog{
				Stage:      st.Stage,
				Round:      st.Round,
				Status:     st.Status,
				DurationMs: st.DurationMS,
				Detail:     st.Detail,
			})
		}
		pb.Report = &agentv1.AuthoringReport{
			S4Passed:          job.Report.S4Passed,
			SmallCasesMatched: job.Report.SmallCasesMatched,
			LargeCasesPassed:  job.Report.LargeCasesPassed,
			OptimalMaxTimeMs:  job.Report.OptimalMaxTimeMS,
			TotalCaseBytes:    job.Report.TotalCaseBytes,
			S6BlindPassed:     job.Report.S6BlindPassed,
			S6BlindVerdict:    job.Report.S6BlindVerdict,
			S6BlindDetail:     job.Report.S6BlindDetail,
			RepairRounds:      job.Report.RepairRounds,
			TotalTokens:       job.Report.TotalTokens,
			TotalDurationMs:   job.Report.TotalDurationMS,
			Stages:            stages,
			GenerationMode:    job.Report.GenerationMode,
			DualModeVerified:  job.Report.DualModeVerified,
			MutationTotal:     job.Report.MutationTotal,
			MutationKilled:    job.Report.MutationKilled,
			MutationDetail:    job.Report.MutationDetail,
		}
	}
	return pb
}

func bizSamplesToProto(items []biz.ProblemSample) []*problemv1.Sample {
	out := make([]*problemv1.Sample, 0, len(items))
	for _, s := range items {
		out = append(out, &problemv1.Sample{
			Input:          s.Input,
			ExpectedOutput: s.ExpectedOutput,
		})
	}
	return out
}

func authoringProblemProto(p *biz.Problem) *problemv1.Problem {
	if p == nil {
		return nil
	}
	return &problemv1.Problem{
		Slug:          p.Slug,
		Title:         p.Title,
		Difficulty:    problemv1.Difficulty(p.Difficulty),
		StatementMd:   p.StatementMD,
		TimeLimitMs:   p.TimeLimitMS,
		MemoryLimitKb: p.MemoryLimitKB,
		Samples:       bizSamplesToProto(p.Samples),
		No:            p.No,
		Modes:         p.Modes,
	}
}
