package biz

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestHot100CatalogIntegrity(t *testing.T) {
	presets := Hot100Presets()
	if len(presets) != 100 {
		t.Fatalf("expected exactly 100 presets, got %d", len(presets))
	}
	slugRe := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seenSlug := make(map[string]int32, 100)
	seenRank := make(map[int32]string, 100)
	validArchetypes := map[string]bool{
		"standard":     true,
		"linked_list":  true,
		"tree":         true,
		"design":       true,
		"multi_answer": true,
		"float":        true,
	}

	for _, p := range presets {
		if p.Rank < 1 || p.Rank > 100 {
			t.Errorf("invalid rank %d for %s", p.Rank, p.Slug)
		}
		if prev, dup := seenRank[p.Rank]; dup {
			t.Errorf("duplicate rank %d: %s and %s", p.Rank, prev, p.Slug)
		}
		seenRank[p.Rank] = p.Slug

		if !slugRe.MatchString(p.Slug) || len(p.Slug) > 64 {
			t.Errorf("invalid slug %q", p.Slug)
		}
		if prev, dup := seenSlug[p.Slug]; dup {
			t.Errorf("duplicate slug %q at ranks %d and %d", p.Slug, prev, p.Rank)
		}
		seenSlug[p.Slug] = p.Rank

		if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Category) == "" || strings.TrimSpace(p.Prompt) == "" {
			t.Errorf("preset #%d (%s) missing required text", p.Rank, p.Slug)
		}
		if p.Difficulty < 1 || p.Difficulty > 3 {
			t.Errorf("preset #%d (%s) invalid difficulty %d", p.Rank, p.Slug, p.Difficulty)
		}
		if !validArchetypes[p.Archetype] {
			t.Errorf("preset #%d (%s) invalid archetype %q", p.Rank, p.Slug, p.Archetype)
		}
		if !strings.Contains(p.ExtraNotes, "preset_slug: "+p.Slug) {
			t.Errorf("preset #%d (%s) missing preset_slug marker in ExtraNotes", p.Rank, p.Slug)
		}
	}

	for _, golden := range Hot100GoldenSlugs() {
		if _, ok := seenSlug[golden]; !ok {
			t.Errorf("golden slug %q missing from Hot 100 catalog", golden)
		}
	}
}

type fakePresetAuthoringRepo struct {
	AuthoringRepo
	existing   map[string]struct{}
	latestJobs map[string]AuthoringPresetJobRef
	created    []CreateAuthoringJobInput
}

func (r *fakePresetAuthoringRepo) ListExistingProblemSlugs(_ context.Context, _ []string) (map[string]struct{}, error) {
	return r.existing, nil
}

func (r *fakePresetAuthoringRepo) ListLatestPresetJobs(_ context.Context) (map[string]AuthoringPresetJobRef, error) {
	return r.latestJobs, nil
}

func (r *fakePresetAuthoringRepo) CreateAuthoringJob(_ context.Context, in CreateAuthoringJobInput) (*AuthoringJob, error) {
	r.created = append(r.created, in)
	return &AuthoringJob{ID: "job-" + in.Prompt, Prompt: in.Prompt, Status: "queued"}, nil
}

func TestAuthoringUsecasePresetBatchDeduplicationAndRetry(t *testing.T) {
	repo := &fakePresetAuthoringRepo{
		existing: map[string]struct{}{
			"two-sum": {},
		},
		latestJobs: map[string]AuthoringPresetJobRef{
			"group-anagrams":               {JobID: "j1", Status: "running"},
			"longest-consecutive-sequence": {JobID: "j2", Status: "failed"},
		},
	}
	uc := NewAuthoringUsecase(repo, nil)
	adminID := uuid.New()

	// 哈希专题共 3 题：two-sum(已入库跳过), group-anagrams(running跳过), longest-consecutive-sequence(failed允许重新投递)
	res, err := uc.CreatePresetBatch(context.Background(), CreatePresetBatchInput{
		CreatedBy: adminID,
		Category:  "哈希",
	})
	if err != nil {
		t.Fatalf("CreatePresetBatch: %v", err)
	}
	if len(res.CreatedJobs) != 1 || len(res.SkippedSlugs) != 2 {
		t.Fatalf("expected 1 created and 2 skipped, got created=%d skipped=%v", len(res.CreatedJobs), res.SkippedSlugs)
	}
	if !strings.Contains(repo.created[0].ExtraNotes, "preset_slug: longest-consecutive-sequence") {
		t.Fatalf("unexpected created job notes: %q", repo.created[0].ExtraNotes)
	}

	// RetryFailedOnly 仅重投 failed/discarded
	repo.created = nil
	retryRes, err := uc.CreatePresetBatch(context.Background(), CreatePresetBatchInput{
		CreatedBy:       adminID,
		RetryFailedOnly: true,
	})
	if err != nil {
		t.Fatalf("CreatePresetBatch retry: %v", err)
	}
	if len(retryRes.CreatedJobs) != 1 {
		t.Fatalf("expected 1 retried failed job, got %d", len(retryRes.CreatedJobs))
	}
}
