//go:build eval

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/agent/authoring"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type evalResult struct {
	Rank           int32    `json:"rank"`
	Slug           string   `json:"slug"`
	Title          string   `json:"title"`
	Category       string   `json:"category"`
	Archetype      string   `json:"archetype"`
	Difficulty     int16    `json:"difficulty"`
	Status         string   `json:"status"`
	S4Passed       bool     `json:"s4_passed"`
	S6BlindPassed  bool     `json:"s6_blind_passed"`
	S6BlindVerdict string   `json:"s6_blind_verdict"`
	RepairRounds   int32    `json:"repair_rounds"`
	SmallMatched   int32    `json:"small_matched"`
	LargePassed    int32    `json:"large_passed"`
	TotalBytes     int32    `json:"total_bytes"`
	TotalTokens    int32    `json:"total_tokens"`
	DurationMS     int64    `json:"duration_ms"`
	Error          string   `json:"error,omitempty"`
	S6Detail       string   `json:"s6_detail,omitempty"`
	StageTrace     []string `json:"stage_trace"`
}

func main() {
	var (
		judgeAddr   = flag.String("judge", envOr("GO_JUDGE_ADDR", "127.0.0.1:5051"), "go-judge gRPC address")
		judgeToken  = flag.String("judge-token", envOr("GO_JUDGE_TOKEN", "leetgo-dev-judge-token"), "go-judge auth token")
		baseURL     = flag.String("base-url", os.Getenv("LLM_BASE_URL"), "OpenAI-compatible base URL")
		apiKey      = flag.String("api-key", os.Getenv("LLM_API_KEY"), "OpenAI-compatible API key")
		modelName   = flag.String("model", envOr("LLM_MODEL", "mimo-v2.6-pro-ultraspeed"), "LLM model name")
		blindModel  = flag.String("blind-model", "", "optional blind solver model override")
		concurrency = flag.Int("concurrency", 2, "parallel problem authoring workers")
		maxRepair   = flag.Int("max-repair", 2, "max surgical repair rounds")
		slugsFlag   = flag.String("slugs", "", "comma-separated preset slugs (default: 10 golden Hot 100 slugs)")
		outJSON     = flag.String("out-json", "", "optional path to write raw JSON results")
	)
	flag.Parse()

	if strings.TrimSpace(*apiKey) == "" {
		fmt.Fprintln(os.Stderr, "LLM_API_KEY / -api-key is required")
		os.Exit(2)
	}
	if *blindModel == "" {
		*blindModel = *modelName
	}

	targetSlugs := biz.Hot100GoldenSlugs()
	if strings.TrimSpace(*slugsFlag) != "" {
		targetSlugs = nil
		for _, s := range strings.Split(*slugsFlag, ",") {
			if t := strings.TrimSpace(s); t != "" {
				targetSlugs = append(targetSlugs, t)
			}
		}
	}

	bySlug := make(map[string]biz.AuthoringPreset, 100)
	for _, p := range biz.Hot100Presets() {
		bySlug[p.Slug] = p
	}
	selected := make([]biz.AuthoringPreset, 0, len(targetSlugs))
	for _, slug := range targetSlugs {
		p, ok := bySlug[slug]
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown Hot 100 slug: %s\n", slug)
			os.Exit(2)
		}
		selected = append(selected, p)
	}

	ctx := context.Background()
	authorCM, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey:  *apiKey,
		BaseURL: *baseURL,
		Model:   *modelName,
		Timeout: 180 * time.Second,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "configure author model: %v\n", err)
		os.Exit(1)
	}
	blindCM := authorCM
	if *blindModel != *modelName {
		blindCM, err = openai.NewChatModel(ctx, &openai.ChatModelConfig{
			APIKey:  *apiKey,
			BaseURL: *baseURL,
			Model:   *blindModel,
			Timeout: 180 * time.Second,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "configure blind model: %v\n", err)
			os.Exit(1)
		}
	}

	conn, err := grpc.NewClient(*judgeAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "dial go-judge: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	runner := judge.NewRunnerWithSlots(conn, *judgeToken, "/usr/bin/python3", 2)
	pipeline, err := authoring.NewPipeline(nil, nil, authoring.NewJudgeSandbox(runner), authorCM, blindCM, authoring.Config{
		ModelName:       *modelName,
		BlindModelName:  *blindModel,
		MaxRepairRounds: *maxRepair,
		TotalTimeout:    5 * time.Minute,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "build authoring pipeline: %v\n", err)
		os.Exit(1)
	}

	results := make([]evalResult, len(selected))
	sem := make(chan struct{}, max(1, *concurrency))
	var wg sync.WaitGroup
	suiteStart := time.Now()

	for i, p := range selected {
		wg.Add(1)
		go func(idx int, preset biz.AuthoringPreset) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			started := time.Now()
			job := &agentv1.AuthoringJob{
				Id:         fmt.Sprintf("eval-%02d-%s", preset.Rank, preset.Slug),
				Prompt:     preset.Prompt,
				Difficulty: problemv1.Difficulty(preset.Difficulty),
				Tags:       preset.Tags,
				ExtraNotes: preset.ExtraNotes,
			}
			st, runErr := pipeline.Run(ctx, job)
			res := evalResult{
				Rank:       preset.Rank,
				Slug:       preset.Slug,
				Title:      preset.Title,
				Category:   preset.Category,
				Archetype:  preset.Archetype,
				Difficulty: preset.Difficulty,
				DurationMS: time.Since(started).Milliseconds(),
			}
			if runErr != nil {
				res.Status = "runtime_error"
				res.Error = runErr.Error()
			} else if st != nil {
				res.Status = st.FinalStatus
				res.S4Passed = st.S4Passed
				res.S6BlindPassed = st.S6BlindPassed
				res.S6BlindVerdict = st.S6BlindVerdict
				res.RepairRounds = st.RepairRound
				res.SmallMatched = st.SmallCasesMatched
				res.LargePassed = st.LargeCasesPassed
				res.TotalBytes = st.TotalCaseBytes
				res.TotalTokens = st.TotalTokens
				res.Error = st.FinalError
				res.S6Detail = st.S6BlindDetail
				for _, lg := range st.Stages {
					res.StageTrace = append(res.StageTrace, fmt.Sprintf("R%d:%s(%s)", lg.GetRound(), lg.GetStage(), lg.GetStatus()))
				}
			}
			results[idx] = res
			fmt.Fprintf(os.Stderr, "[%d/%d] #%d %-38s status=%-16s s4=%-5v s6=%-5v rounds=%d tokens=%d dur=%.1fs\n",
				idx+1, len(selected), res.Rank, res.Slug, res.Status, res.S4Passed, res.S6BlindPassed, res.RepairRounds, res.TotalTokens, float64(res.DurationMS)/1000)
		}(i, p)
	}
	wg.Wait()

	printSummary(*modelName, results, time.Since(suiteStart))
	if *outJSON != "" {
		b, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*outJSON, b, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write out-json: %v\n", err)
			os.Exit(1)
		}
	}
}

func printSummary(modelName string, results []evalResult, wall time.Duration) {
	var ready, needsReview, failed, s4Pass, s6Pass, zeroRepair int
	var totalTokens int64
	for _, r := range results {
		totalTokens += int64(r.TotalTokens)
		if r.S4Passed {
			s4Pass++
		}
		if r.S6BlindPassed {
			s6Pass++
		}
		switch r.Status {
		case "ready_for_review":
			ready++
			if r.RepairRounds == 0 {
				zeroRepair++
			}
		case "needs_review":
			needsReview++
		default:
			failed++
		}
	}

	fmt.Printf("\n### Authoring Eval Summary (`%s`)\n\n", modelName)
	fmt.Printf("- Total: %d | `ready_for_review`: **%d** (0-round: %d) | `needs_review`: %d | `failed/error`: %d\n",
		len(results), ready, zeroRepair, needsReview, failed)
	fmt.Printf("- S4 Cross-check Pass: **%d/%d** | S6 Blind AC: **%d/%d** | Total Tokens: **%d** | Wall Time: **%.1fs**\n\n",
		s4Pass, len(results), s6Pass, len(results), totalTokens, wall.Seconds())
	fmt.Println("| # | Slug | Archetype | Status | S4 | S6 | Rounds | Cases (S+L) | Tokens | Time(s) | Note |")
	fmt.Println("|---|---|---|---|---|---|---:|---|---:|---:|---|")
	for _, r := range results {
		note := r.Error
		if note == "" && !r.S6BlindPassed {
			note = r.S6Detail
		}
		if len(note) > 90 {
			note = note[:90] + "..."
		}
		note = strings.ReplaceAll(note, "\n", " ")
		note = strings.ReplaceAll(note, "|", "/")
		fmt.Printf("| %d | `%s` | %s | `%s` | %v | %s | %d | %d+%d | %d | %.1f | %s |\n",
			r.Rank, r.Slug, r.Archetype, r.Status, r.S4Passed,
			ternary(r.S6BlindPassed, "AC", r.S6BlindVerdict),
			r.RepairRounds, r.SmallMatched, r.LargePassed, r.TotalTokens, float64(r.DurationMS)/1000, note)
	}
}

func ternary(cond bool, a, b string) string {
	if cond {
		return a
	}
	if b == "" {
		return "-"
	}
	return b
}

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}
