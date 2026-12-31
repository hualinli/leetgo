package biz

import (
	"context"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/google/uuid"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
)

var (
	ErrAuthoringNotFound     = errors.NotFound(agentv1.ErrorReason_ERROR_REASON_AGENT_AUTHORING_NOT_FOUND.String(), "authoring job not found")
	ErrAuthoringInvalidState = errors.Conflict(agentv1.ErrorReason_ERROR_REASON_AGENT_AUTHORING_INVALID_STATE.String(), "authoring job is not in an actionable state")
	ErrAuthoringInvalidInput = errors.BadRequest(agentv1.ErrorReason_ERROR_REASON_AGENT_AUTHORING_INVALID_INPUT.String(), "invalid authoring request")
)

type AuthoringDraft struct {
	Slug                 string            `json:"slug"`
	Title                string            `json:"title"`
	Difficulty           int16             `json:"difficulty"`
	Tags                 []string          `json:"tags"`
	StatementMD          string            `json:"statement_md"`
	TimeLimitMS          int32             `json:"time_limit_ms"`
	MemoryLimitKB        int32             `json:"memory_limit_kb"`
	Samples              []ProblemSample   `json:"samples"`
	HiddenCases          []ProblemSample   `json:"hidden_cases"`
	EdgeCases            []ProblemSample   `json:"edge_cases"`
	OptimalLanguage      string            `json:"optimal_language"`
	OptimalSource        string            `json:"optimal_source"`
	BruteLanguage        string            `json:"brute_language"`
	BruteSource          string            `json:"brute_source"`
	GeneratorSource      string            `json:"generator_source"`
	ContractJSON         string            `json:"contract_json"`
	Modes                []string          `json:"modes,omitempty"`
	Templates            map[string]string `json:"templates,omitempty"`
	Drivers              map[string]string `json:"drivers,omitempty"`
	OptimalPythonSource  string            `json:"optimal_python_source,omitempty"`
	FunctionPythonSource string            `json:"function_python_source,omitempty"`
	FunctionGoSource     string            `json:"function_go_source,omitempty"`
	Hints                map[int32]string  `json:"hints,omitempty"`
}

type AuthoringStageLog struct {
	Stage      string `json:"stage"`
	Round      int32  `json:"round"`
	Status     string `json:"status"`
	DurationMS int32  `json:"duration_ms"`
	Detail     string `json:"detail"`
}

type AuthoringReport struct {
	S4Passed          bool                `json:"s4_passed"`
	SmallCasesMatched int32               `json:"small_cases_matched"`
	LargeCasesPassed  int32               `json:"large_cases_passed"`
	OptimalMaxTimeMS  int32               `json:"optimal_max_time_ms"`
	TotalCaseBytes    int32               `json:"total_case_bytes"`
	S6BlindPassed     bool                `json:"s6_blind_passed"`
	S6BlindVerdict    string              `json:"s6_blind_verdict"`
	S6BlindDetail     string              `json:"s6_blind_detail"`
	RepairRounds      int32               `json:"repair_rounds"`
	TotalTokens       int32               `json:"total_tokens"`
	TotalDurationMS   int32               `json:"total_duration_ms"`
	Stages            []AuthoringStageLog `json:"stages"`
	GenerationMode    string              `json:"generation_mode,omitempty"`
	DualModeVerified  bool                `json:"dual_mode_verified,omitempty"`
	MutationTotal     int32               `json:"mutation_total,omitempty"`
	MutationKilled    int32               `json:"mutation_killed,omitempty"`
	MutationDetail    string              `json:"mutation_detail,omitempty"`
}

type AuthoringJob struct {
	ID                 string
	CreatedBy          uuid.UUID
	Prompt             string
	Difficulty         int16
	Tags               []string
	ExtraNotes         string
	Status             string
	CurrentStage       string
	RepairRounds       int32
	Draft              *AuthoringDraft
	Report             *AuthoringReport
	ErrorMessage       string
	PublishedProblemID string
	PublishedSlug      string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	FinishedAt         *time.Time
}

type CreateAuthoringJobInput struct {
	CreatedBy          uuid.UUID
	Prompt             string
	Difficulty         int16
	Tags               []string
	ExtraNotes         string
	GenerationMode     string
	DualMode           bool
	EnableMutationTest bool
}

type CompleteAuthoringJobInput struct {
	ID           string
	Status       string
	CurrentStage string
	RepairRounds int32
	Draft        *AuthoringDraft
	Report       *AuthoringReport
	ErrorMessage string
}

type CreatePresetBatchInput struct {
	CreatedBy          uuid.UUID
	Slugs              []string
	Category           string
	All                bool
	IncludeExisting    bool
	RetryFailedOnly    bool
	GenerationMode     string
	DualMode           bool
	EnableMutationTest bool
}

type CreatePresetBatchResult struct {
	CreatedJobs  []AuthoringJob
	SkippedSlugs []string
}

type AuthoringRepo interface {
	CreateAuthoringJob(ctx context.Context, input CreateAuthoringJobInput) (*AuthoringJob, error)
	GetAuthoringJob(ctx context.Context, id string) (*AuthoringJob, error)
	ListAuthoringJobs(ctx context.Context, status string, limit int32) ([]AuthoringJob, error)
	ListExistingProblemSlugs(ctx context.Context, slugs []string) (map[string]struct{}, error)
	ListLatestPresetJobs(ctx context.Context) (map[string]AuthoringPresetJobRef, error)
	ClaimAuthoringJob(ctx context.Context, id string) (*AuthoringJob, bool, error)
	UpdateAuthoringJobProgress(ctx context.Context, id, stage string, repairRounds int32, report *AuthoringReport) (bool, error)
	CompleteAuthoringJob(ctx context.Context, input CompleteAuthoringJobInput) (*AuthoringJob, bool, error)
	PublishAuthoringJob(ctx context.Context, id, slugOverride string) (*AuthoringJob, *Problem, error)
	DiscardAuthoringJob(ctx context.Context, id string) (*AuthoringJob, error)
}

type AuthoringJobOutboxRepo interface {
	PublishAuthoringJob(ctx context.Context, id string, publish func(context.Context, string) error) error
	PublishNextAuthoringJob(ctx context.Context, publish func(context.Context, string) error) (bool, error)
}

type AuthoringJobDispatcher interface {
	DispatchAuthoringJob(ctx context.Context, id string)
}

type AuthoringUsecase struct {
	repo       AuthoringRepo
	dispatcher AuthoringJobDispatcher
}

func NewAuthoringUsecase(repo AuthoringRepo, dispatcher AuthoringJobDispatcher) *AuthoringUsecase {
	return &AuthoringUsecase{repo: repo, dispatcher: dispatcher}
}

func (uc *AuthoringUsecase) CreateJob(ctx context.Context, input CreateAuthoringJobInput) (*AuthoringJob, error) {
	input.Prompt = strings.TrimSpace(input.Prompt)
	input.ExtraNotes = strings.TrimSpace(input.ExtraNotes)
	if input.Prompt == "" || len([]rune(input.Prompt)) > 500 {
		return nil, ErrAuthoringInvalidInput
	}
	if len([]rune(input.ExtraNotes)) > 2000 {
		return nil, ErrAuthoringInvalidInput
	}
	mode := strings.ToLower(strings.TrimSpace(input.GenerationMode))
	switch mode {
	case "", "oneshot", "thorough":
	default:
		return nil, ErrAuthoringInvalidInput
	}
	input.ExtraNotes = appendAuthoringOptions(input.ExtraNotes, mode, input.DualMode, input.EnableMutationTest)
	if input.Difficulty < 1 || input.Difficulty > 3 {
		input.Difficulty = 2
	}
	cleanTags := make([]string, 0, len(input.Tags))
	seen := make(map[string]struct{}, len(input.Tags))
	for _, tag := range input.Tags {
		t := strings.TrimSpace(tag)
		if t == "" || len([]rune(t)) > 32 {
			continue
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		cleanTags = append(cleanTags, t)
		if len(cleanTags) >= 8 {
			break
		}
	}
	input.Tags = cleanTags

	created, err := uc.repo.CreateAuthoringJob(ctx, input)
	if err != nil {
		return nil, err
	}
	if uc.dispatcher != nil {
		uc.dispatcher.DispatchAuthoringJob(ctx, created.ID)
	}
	return created, nil
}

func (uc *AuthoringUsecase) GetJob(ctx context.Context, id string) (*AuthoringJob, error) {
	return uc.repo.GetAuthoringJob(ctx, id)
}

func (uc *AuthoringUsecase) ListJobs(ctx context.Context, status string, limit int32) ([]AuthoringJob, error) {
	switch status {
	case "", "queued", "running", "ready_for_review", "needs_review", "published", "failed", "discarded":
	default:
		return nil, ErrAuthoringInvalidInput
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return uc.repo.ListAuthoringJobs(ctx, status, limit)
}

func (uc *AuthoringUsecase) ClaimJob(ctx context.Context, id string) (*AuthoringJob, bool, error) {
	return uc.repo.ClaimAuthoringJob(ctx, id)
}

func (uc *AuthoringUsecase) UpdateProgress(ctx context.Context, id, stage string, repairRounds int32, report *AuthoringReport) (bool, error) {
	if strings.TrimSpace(stage) == "" || repairRounds < 0 {
		return false, ErrAuthoringInvalidInput
	}
	return uc.repo.UpdateAuthoringJobProgress(ctx, id, stage, repairRounds, report)
}

// ValidateOutputs 同时用于草稿入库和发布旧草稿时的校验。
func (d *AuthoringDraft) ValidateOutputs() error {
	for _, group := range [][]ProblemSample{d.Samples, d.HiddenCases, d.EdgeCases} {
		for _, sample := range group {
			if len(sample.ExpectedOutput) > MaxExpectedOutputBytes {
				return ErrAuthoringInvalidInput
			}
		}
	}
	return nil
}

func (uc *AuthoringUsecase) CompleteJob(ctx context.Context, input CompleteAuthoringJobInput) (*AuthoringJob, bool, error) {
	switch input.Status {
	case "ready_for_review", "needs_review", "failed":
	default:
		return nil, false, ErrAuthoringInvalidInput
	}
	if input.RepairRounds < 0 {
		return nil, false, ErrAuthoringInvalidInput
	}
	if (input.Status == "ready_for_review" || input.Status == "needs_review") && input.Draft == nil {
		return nil, false, ErrAuthoringInvalidInput
	}
	if input.Draft != nil {
		if err := input.Draft.ValidateOutputs(); err != nil {
			return nil, false, err
		}
	}
	return uc.repo.CompleteAuthoringJob(ctx, input)
}

func (uc *AuthoringUsecase) PublishJob(ctx context.Context, id, slugOverride string) (*AuthoringJob, *Problem, error) {
	return uc.repo.PublishAuthoringJob(ctx, id, strings.TrimSpace(slugOverride))
}

func (uc *AuthoringUsecase) DiscardJob(ctx context.Context, id string) (*AuthoringJob, error) {
	return uc.repo.DiscardAuthoringJob(ctx, id)
}

func (uc *AuthoringUsecase) ListPresets(ctx context.Context, category string) ([]AuthoringPresetItem, error) {
	category = strings.TrimSpace(category)
	all := Hot100Presets()
	filtered := make([]AuthoringPreset, 0, len(all))
	slugs := make([]string, 0, len(all))
	for _, p := range all {
		if category != "" && p.Category != category {
			continue
		}
		filtered = append(filtered, p)
		slugs = append(slugs, p.Slug)
	}
	existing, err := uc.repo.ListExistingProblemSlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	latestJobs, err := uc.repo.ListLatestPresetJobs(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]AuthoringPresetItem, 0, len(filtered))
	for _, p := range filtered {
		item := AuthoringPresetItem{Preset: p}
		if _, ok := existing[p.Slug]; ok {
			item.ExistingProblemSlug = p.Slug
		}
		if ref, ok := latestJobs[p.Slug]; ok {
			item.LatestJobID = ref.JobID
			item.LatestJobStatus = ref.Status
		}
		items = append(items, item)
	}
	return items, nil
}

func (uc *AuthoringUsecase) CreatePresetBatch(ctx context.Context, input CreatePresetBatchInput) (*CreatePresetBatchResult, error) {
	category := strings.TrimSpace(input.Category)
	if len(input.Slugs) == 0 && category == "" && !input.All && !input.RetryFailedOnly {
		return nil, ErrAuthoringInvalidInput
	}

	items, err := uc.ListPresets(ctx, category)
	if err != nil {
		return nil, err
	}

	var wanted map[string]struct{}
	if len(input.Slugs) > 0 {
		wanted = make(map[string]struct{}, len(input.Slugs))
		for _, s := range input.Slugs {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				wanted[trimmed] = struct{}{}
			}
		}
		if len(wanted) == 0 {
			return nil, ErrAuthoringInvalidInput
		}
	}

	res := &CreatePresetBatchResult{}
	for _, item := range items {
		p := item.Preset
		if wanted != nil {
			if _, ok := wanted[p.Slug]; !ok {
				continue
			}
		}
		if input.RetryFailedOnly {
			if item.LatestJobStatus != "failed" && item.LatestJobStatus != "discarded" {
				continue
			}
		} else if !input.IncludeExisting {
			if item.ExistingProblemSlug != "" {
				res.SkippedSlugs = append(res.SkippedSlugs, p.Slug)
				continue
			}
			switch item.LatestJobStatus {
			case "queued", "running", "ready_for_review", "needs_review", "published":
				res.SkippedSlugs = append(res.SkippedSlugs, p.Slug)
				continue
			}
		}

		batchMode := strings.ToLower(strings.TrimSpace(input.GenerationMode))
		if batchMode == "" {
			// Hot 100 预设题默认走 One-Shot 经典题模式，省 Token 且自带沙箱兜底。
			batchMode = "oneshot"
		}
		created, createErr := uc.CreateJob(ctx, CreateAuthoringJobInput{
			CreatedBy:          input.CreatedBy,
			Prompt:             p.Prompt,
			Difficulty:         p.Difficulty,
			Tags:               p.Tags,
			ExtraNotes:         p.ExtraNotes,
			GenerationMode:     batchMode,
			DualMode:           input.DualMode,
			EnableMutationTest: input.EnableMutationTest,
		})
		if createErr != nil {
			return nil, createErr
		}
		res.CreatedJobs = append(res.CreatedJobs, *created)
	}
	return res, nil
}

// appendAuthoringOptions 将出题模式与验证开关以规范指令行写入 extra_notes，供 agent 流水线无状态读取。
func appendAuthoringOptions(extraNotes, mode string, dualMode, enableMutation bool) string {
	var directives []string
	if mode != "" {
		directives = append(directives, "generation_mode: "+mode)
	}
	if dualMode {
		directives = append(directives, "dual_mode: true")
	}
	if enableMutation {
		directives = append(directives, "mutation_test: true")
	}
	if len(directives) == 0 {
		return extraNotes
	}
	prefix := strings.Join(directives, "\n")
	if strings.TrimSpace(extraNotes) == "" {
		return prefix
	}
	return prefix + "\n" + extraNotes
}
