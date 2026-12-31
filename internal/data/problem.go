package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type problemRepo struct {
	data *Data
}

func NewProblemRepo(data *Data) biz.ProblemRepo {
	return &problemRepo{data: data}
}

type problemSample struct {
	Input          string `json:"input"`
	ExpectedOutput string `json:"expected_output"`
}

func (r *problemRepo) CreatePublished(ctx context.Context, problem biz.Problem, tags []string) (int32, error) {
	tagsJSON, err := json.Marshal(tags)
	if err != nil {
		return 0, err
	}
	templates := problem.Templates
	if templates == nil {
		templates = map[string]string{}
	}
	templatesJSON, err := json.Marshal(templates)
	if err != nil {
		return 0, err
	}
	drivers := problem.Drivers
	if drivers == nil {
		drivers = map[string]string{}
	}
	driversJSON, err := json.Marshal(drivers)
	if err != nil {
		return 0, err
	}
	modesJSON, err := encodeProblemModes(problem.Modes)
	if err != nil {
		return 0, err
	}

	problemID, versionID := newRecordID(), newRecordID()
	var no int32
	err = pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		// 先建立题目和版本的外键关系，再发布。事务提交前外部不可见。
		if err := queries.InsertProblem(ctx, sqlc.InsertProblemParams{
			ID: problemID, Slug: problem.Slug, Title: problem.Title, Difficulty: problem.Difficulty, Tags: tagsJSON,
		}); err != nil {
			return err
		}
		if err := queries.InsertFirstProblemVersion(ctx, sqlc.InsertFirstProblemVersionParams{
			ID: versionID, ProblemID: problemID, StatementMd: problem.StatementMD, Modes: modesJSON,
			TimeLimitMs: problem.TimeLimitMS, MemoryLimitKb: problem.MemoryLimitKB,
			Templates: templatesJSON, Drivers: driversJSON,
		}); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "sample", problem.Samples); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "hidden", problem.HiddenCases); err != nil {
			return err
		}
		if err := insertProblemTestCases(ctx, queries, versionID, "edge", problem.EdgeCases); err != nil {
			return err
		}
		if err := validateProblemCaseSize(ctx, queries, versionID); err != nil {
			return err
		}
		number, err := queries.PublishProblem(ctx, sqlc.PublishProblemParams{
			ID: problemID, CurrentVersionID: pgtype.Text{String: versionID, Valid: true},
		})
		no = number.Int32
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "problem_slug_key" {
		return 0, biz.ErrProblemSlugExists
	}
	if err != nil {
		return 0, err
	}
	return no, nil
}

func (r *problemRepo) UpdatePublished(ctx context.Context, slug string, update biz.ProblemUpdate) (*biz.Problem, error) {
	var updated *biz.Problem
	err := pgx.BeginFunc(ctx, r.data.pool, func(tx pgx.Tx) error {
		queries := r.data.queries.WithTx(tx)
		current, err := queries.LockEditableProblem(ctx, slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return biz.ErrProblemNotFound
		}
		if err != nil {
			return err
		}
		cfg, err := queries.GetProblemVersionConfig(ctx, current.CurrentVersionID.String)
		if err != nil {
			return err
		}
		currentModes, err := decodeProblemModes(cfg.Modes)
		if err != nil {
			return err
		}
		currentTemplates, err := decodeCodeMap(cfg.Templates, "templates")
		if err != nil {
			return err
		}
		currentDrivers, err := decodeCodeMap(cfg.Drivers, "drivers")
		if err != nil {
			return err
		}

		currentlyFunction := slices.Contains(currentModes, "function")
		targetFunction := currentlyFunction
		if update.EnableFunctionMode != nil {
			targetFunction = *update.EnableFunctionMode
		}

		effectiveTemplates := currentTemplates
		if update.Templates != nil {
			effectiveTemplates = update.Templates
		}
		effectiveDrivers := currentDrivers
		if update.Drivers != nil {
			effectiveDrivers = update.Drivers
		}

		if !targetFunction {
			if update.Drivers != nil && len(update.Drivers) > 0 {
				return biz.ErrProblemInvalidContent("drivers can only be updated when function mode is enabled")
			}
		} else {
			if !hasBothLanguages(effectiveTemplates) {
				return biz.ErrProblemInvalidContent("function mode problems require python and go templates")
			}
			if !hasBothLanguages(effectiveDrivers) {
				return biz.ErrProblemInvalidContent("function mode problems require python and go drivers")
			}
		}

		previousID, versionID := current.CurrentVersionID.String, newRecordID()
		var statement pgtype.Text
		if update.StatementMD != nil {
			statement = pgtype.Text{String: *update.StatementMD, Valid: true}
		}
		var modesJSON []byte
		if update.EnableFunctionMode != nil {
			targetModes := []string{"stdin_stdout"}
			if targetFunction {
				targetModes = append(targetModes, "function")
			}
			modesJSON, err = encodeProblemModes(targetModes)
			if err != nil {
				return err
			}
		}
		var templatesJSON []byte
		if update.Templates != nil {
			templatesJSON, err = json.Marshal(update.Templates)
			if err != nil {
				return err
			}
		}
		var driversJSON []byte
		if update.Drivers != nil {
			driversJSON, err = json.Marshal(update.Drivers)
			if err != nil {
				return err
			}
		} else if currentlyFunction && !targetFunction {
			driversJSON = []byte("{}")
		}
		if err := queries.InsertNextProblemVersion(ctx, sqlc.InsertNextProblemVersionParams{
			ID: versionID, PreviousID: previousID, StatementMd: statement, Modes: modesJSON,
			Templates: templatesJSON, Drivers: driversJSON,
		}); err != nil {
			return err
		}
		if err := copyProblemVersionCases(
			ctx, queries, previousID, versionID,
			update.Samples == nil, update.HiddenCases == nil, update.EdgeCases == nil,
		); err != nil {
			return err
		}
		if update.Samples != nil {
			if err := insertProblemTestCases(ctx, queries, versionID, "sample", update.Samples); err != nil {
				return err
			}
		}
		if update.HiddenCases != nil {
			if err := insertProblemTestCases(ctx, queries, versionID, "hidden", *update.HiddenCases); err != nil {
				return err
			}
		}
		if update.EdgeCases != nil {
			if err := insertProblemTestCases(ctx, queries, versionID, "edge", *update.EdgeCases); err != nil {
				return err
			}
		}
		if err := validateProblemCaseSize(ctx, queries, versionID); err != nil {
			return err
		}
		if err := queries.SetCurrentProblemVersion(ctx, sqlc.SetCurrentProblemVersionParams{
			ID: current.ID, CurrentVersionID: pgtype.Text{String: versionID, Valid: true},
		}); err != nil {
			return err
		}

		updated, err = getEditableProblem(ctx, queries, slug)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *problemRepo) ArchiveProblem(ctx context.Context, slug string) error {
	count, err := r.data.queries.ArchiveProblem(ctx, slug)
	if err != nil {
		return err
	}
	if count == 0 {
		return biz.ErrProblemNotFound
	}
	return nil
}

func (r *problemRepo) RestoreProblem(ctx context.Context, slug string) error {
	count, err := r.data.queries.RestoreProblem(ctx, slug)
	if err != nil {
		return err
	}
	if count == 0 {
		return biz.ErrProblemNotFound
	}
	return nil
}

func validateProblemCaseSize(ctx context.Context, queries *sqlc.Queries, versionID string) error {
	cases, err := queries.ListProblemVersionTestCases(ctx, versionID)
	if err != nil {
		return err
	}
	// gRPC 默认接收上限为 4 MiB，为管理详情中的题面、模板等字段留出余量。
	remaining := 3 << 20
	for _, testCase := range cases {
		// 每条用例预留 32 字节，覆盖类型、序号及 protobuf 长度前缀。
		remaining -= len(testCase.Input.String) + len(testCase.Expected.String) + 32
		if remaining < 0 {
			return biz.ErrProblemInvalidContent("combined test cases exceed the 3 MiB limit")
		}
	}
	return nil
}

func copyProblemVersionCases(
	ctx context.Context,
	queries *sqlc.Queries,
	previousID, versionID string,
	copySamples, copyHidden, copyEdge bool,
) error {
	sourceIDs, err := queries.ListProblemVersionCaseIDs(ctx, sqlc.ListProblemVersionCaseIDsParams{
		ProblemVersionID: previousID,
		CopySamples:      copySamples,
		CopyHidden:       copyHidden,
		CopyEdge:         copyEdge,
	})
	if err != nil || len(sourceIDs) == 0 {
		return err
	}
	targetIDs := make([]string, len(sourceIDs))
	for i := range targetIDs {
		targetIDs[i] = newRecordID()
	}
	return queries.CopyProblemVersionCases(ctx, sqlc.CopyProblemVersionCasesParams{
		VersionID: versionID, SourceIds: sourceIDs, TargetIds: targetIDs,
	})
}

func insertProblemTestCases(ctx context.Context, queries *sqlc.Queries, versionID, kind string, cases []biz.ProblemSample) error {
	for i, tc := range cases {
		if err := queries.InsertProblemTestCase(ctx, sqlc.InsertProblemTestCaseParams{
			ID: newRecordID(), ProblemVersionID: versionID, Kind: kind, Ordinal: int32(i + 1),
			Input:    pgtype.Text{String: tc.Input, Valid: true},
			Expected: pgtype.Text{String: tc.ExpectedOutput, Valid: true},
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *problemRepo) GetPublished(ctx context.Context, slug string) (*biz.Problem, error) {
	return getPublishedProblem(ctx, r.data.queries, slug)
}

func (r *problemRepo) GetPublishedRunConfig(ctx context.Context, slug string) (*biz.ProblemRunConfig, error) {
	row, err := r.data.queries.GetPublishedProblemRunConfig(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	samples, err := decodeProblemCases(row.Samples, "samples")
	if err != nil {
		return nil, err
	}
	modes, err := decodeProblemModes(row.Modes)
	if err != nil {
		return nil, err
	}
	var drivers map[string]string
	if len(row.Drivers) > 0 {
		if err := json.Unmarshal(row.Drivers, &drivers); err != nil {
			return nil, fmt.Errorf("decode problem drivers: %w", err)
		}
	}
	return &biz.ProblemRunConfig{
		Modes:         modes,
		TimeLimitMS:   row.TimeLimitMs,
		MemoryLimitKB: row.MemoryLimitKb,
		Samples:       samples,
		Drivers:       drivers,
	}, nil
}

func (r *problemRepo) GetAdmin(ctx context.Context, slug string) (*biz.Problem, error) {
	row, err := r.data.queries.GetAdminProblem(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	return adminProblemToBiz(row)
}

func getPublishedProblem(ctx context.Context, queries *sqlc.Queries, slug string) (*biz.Problem, error) {
	row, err := queries.GetPublishedProblem(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	problem, err := buildProblemSummaryVersion(
		row.Slug, row.Title, row.Difficulty, row.No,
		row.StatementMd, row.Modes, row.TimeLimitMs, row.MemoryLimitKb,
		row.Samples, row.Templates,
	)
	if err != nil {
		return nil, err
	}
	problem.PrevSlug = row.PrevSlug
	problem.NextSlug = row.NextSlug
	return problem, nil
}

func getEditableProblem(ctx context.Context, queries *sqlc.Queries, slug string) (*biz.Problem, error) {
	row, err := queries.GetEditableProblem(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	return buildProblemSummaryVersion(
		row.Slug, row.Title, row.Difficulty, row.No,
		row.StatementMd, row.Modes, row.TimeLimitMs, row.MemoryLimitKb,
		row.Samples, row.Templates,
	)
}

func decodeProblemCases(raw []byte, kind string) ([]biz.ProblemSample, error) {
	var cases []problemSample
	if err := json.Unmarshal(raw, &cases); err != nil {
		return nil, fmt.Errorf("decode problem %s: %w", kind, err)
	}
	converted := make([]biz.ProblemSample, 0, len(cases))
	for _, tc := range cases {
		converted = append(converted, biz.ProblemSample{
			Input: tc.Input, ExpectedOutput: tc.ExpectedOutput,
		})
	}
	return converted, nil
}

func buildProblemSummaryVersion(
	slug, title string,
	difficulty int16,
	no pgtype.Int4,
	statementMD string,
	modesRaw []byte,
	timeLimitMS, memoryLimitKB int32,
	samplesRaw, templatesRaw []byte,
) (*biz.Problem, error) {
	modes, err := decodeProblemModes(modesRaw)
	if err != nil {
		return nil, err
	}
	samples, err := decodeProblemCases(samplesRaw, "samples")
	if err != nil {
		return nil, err
	}
	var templates map[string]string
	if err := json.Unmarshal(templatesRaw, &templates); err != nil {
		return nil, fmt.Errorf("decode problem templates: %w", err)
	}

	return &biz.Problem{
		Slug: slug, Title: title, Difficulty: difficulty,
		StatementMD: statementMD, Modes: modes, TimeLimitMS: timeLimitMS, MemoryLimitKB: memoryLimitKB,
		Samples: samples, Templates: templates, No: no.Int32,
	}, nil
}

func adminProblemToBiz(row sqlc.GetAdminProblemRow) (*biz.Problem, error) {
	problem, err := buildProblemSummaryVersion(
		row.Slug, row.Title, row.Difficulty, row.No,
		row.StatementMd, row.Modes, row.TimeLimitMs, row.MemoryLimitKb,
		row.Samples, row.Templates,
	)
	if err != nil {
		return nil, err
	}
	hiddenCases, err := decodeProblemCases(row.HiddenCases, "hidden cases")
	if err != nil {
		return nil, err
	}
	edgeCases, err := decodeProblemCases(row.EdgeCases, "edge cases")
	if err != nil {
		return nil, err
	}
	var drivers map[string]string
	if len(row.Drivers) > 0 {
		if err := json.Unmarshal(row.Drivers, &drivers); err != nil {
			return nil, fmt.Errorf("decode problem drivers: %w", err)
		}
	}
	problem.HiddenCases = hiddenCases
	problem.EdgeCases = edgeCases
	if len(drivers) > 0 {
		problem.Drivers = drivers
	}
	problem.Version = row.Ver
	problem.Status = row.Status
	return problem, nil
}

func encodeProblemModes(modes []string) ([]byte, error) {
	if len(modes) == 0 {
		modes = []string{"stdin_stdout"}
	}
	return json.Marshal(modes)
}

func decodeProblemModes(raw []byte) ([]string, error) {
	var modes []string
	if err := json.Unmarshal(raw, &modes); err != nil {
		return nil, fmt.Errorf("decode problem modes: %w", err)
	}
	if len(modes) == 0 {
		return []string{"stdin_stdout"}, nil
	}
	return modes, nil
}

func decodeCodeMap(raw []byte, kind string) (map[string]string, error) {
	if len(raw) == 0 {
		return map[string]string{}, nil
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("decode problem %s: %w", kind, err)
	}
	if m == nil {
		return map[string]string{}, nil
	}
	return m, nil
}

func hasBothLanguages(values map[string]string) bool {
	return values["python"] != "" && values["go"] != ""
}

func (r *problemRepo) ListPublished(ctx context.Context, afterNo int32, tag, query string, difficulty int16, limit int32) ([]biz.ProblemSummary, error) {
	rows, err := r.data.queries.ListPublishedProblems(ctx, sqlc.ListPublishedProblemsParams{
		AfterNo: afterNo, Tag: tag, Query: query, Difficulty: difficulty, PageLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	problems := make([]biz.ProblemSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := buildProblemSummary(row.Slug, row.Title, row.Difficulty, row.Tags, row.No, "")
		if err != nil {
			return nil, err
		}
		problems = append(problems, summary)
	}
	return problems, nil
}

func (r *problemRepo) ListPublishedBySlugs(ctx context.Context, slugs []string) ([]biz.ProblemSummary, error) {
	if len(slugs) == 0 {
		return nil, nil
	}
	rows, err := r.data.queries.ListPublishedProblemsBySlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	problems := make([]biz.ProblemSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := buildProblemSummary(row.Slug, row.Title, row.Difficulty, row.Tags, row.No, "")
		if err != nil {
			return nil, err
		}
		problems = append(problems, summary)
	}
	return problems, nil
}

func (r *problemRepo) PickRandomPublished(ctx context.Context, filter biz.RandomProblemFilter) (*biz.RandomProblemPick, error) {
	excludeSolved := filter.ExcludeSolved && filter.HasUser
	tryPick := func(exclSolved bool, exclSlug string) (sqlc.PickRandomPublishedProblemRow, error) {
		return r.data.queries.PickRandomPublishedProblem(ctx, sqlc.PickRandomPublishedProblemParams{
			Difficulty:    filter.Difficulty,
			Tag:           filter.Tag,
			ExcludeSlug:   exclSlug,
			ExcludeSolved: exclSolved,
			UserID:        filter.UserID,
		})
	}

	row, err := tryPick(excludeSolved, filter.ExcludeSlug)
	allSolvedFallback := false
	if errors.Is(err, pgx.ErrNoRows) && excludeSolved {
		allSolvedFallback = true
		row, err = tryPick(false, filter.ExcludeSlug)
	}
	if errors.Is(err, pgx.ErrNoRows) && filter.ExcludeSlug != "" {
		if excludeSolved {
			row, err = tryPick(true, "")
			if err == nil {
				allSolvedFallback = false
			}
		}
		if errors.Is(err, pgx.ErrNoRows) {
			row, err = tryPick(false, "")
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	return &biz.RandomProblemPick{
		Slug:              row.Slug,
		Title:             row.Title,
		Difficulty:        row.Difficulty,
		No:                row.No.Int32,
		AllSolvedFallback: allSolvedFallback,
	}, nil
}

func (r *problemRepo) GetNote(ctx context.Context, userID uuid.UUID, slug string) (*biz.ProblemNote, error) {
	row, err := r.data.queries.GetUserProblemNote(ctx, sqlc.GetUserProblemNoteParams{
		UserID: userID,
		Slug:   slug,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	note := &biz.ProblemNote{
		Slug:    row.Slug,
		Content: row.Content,
	}
	if row.UpdatedAt.Valid {
		t := row.UpdatedAt.Time
		note.UpdatedAt = &t
	}
	return note, nil
}

func (r *problemRepo) UpsertNote(ctx context.Context, userID uuid.UUID, slug, content string) (*biz.ProblemNote, error) {
	problemID, err := r.data.queries.GetPublishedProblemIDBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(content) == "" {
		if err := r.data.queries.DeleteUserProblemNote(ctx, sqlc.DeleteUserProblemNoteParams{
			UserID:    userID,
			ProblemID: problemID,
		}); err != nil {
			return nil, err
		}
		return &biz.ProblemNote{Slug: slug, Content: ""}, nil
	}
	updatedAt, err := r.data.queries.UpsertUserProblemNote(ctx, sqlc.UpsertUserProblemNoteParams{
		UserID:    userID,
		ProblemID: problemID,
		Content:   content,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return nil, biz.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &biz.ProblemNote{
		Slug:      slug,
		Content:   content,
		UpdatedAt: &updatedAt,
	}, nil
}

func (r *problemRepo) ListFavorites(ctx context.Context, userID uuid.UUID) ([]biz.FavoriteProblemSummary, error) {
	rows, err := r.data.queries.ListUserFavoriteProblems(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]biz.FavoriteProblemSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := buildProblemSummary(row.Slug, row.Title, row.Difficulty, row.Tags, row.No, "")
		if err != nil {
			return nil, err
		}
		items = append(items, biz.FavoriteProblemSummary{
			Slug:        summary.Slug,
			Title:       summary.Title,
			Difficulty:  summary.Difficulty,
			Tags:        summary.Tags,
			No:          summary.No,
			FavoritedAt: row.FavoritedAt,
		})
	}
	return items, nil
}

func (r *problemRepo) AddFavorite(ctx context.Context, userID uuid.UUID, slug string) error {
	problemID, err := r.data.queries.GetPublishedProblemIDBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return biz.ErrProblemNotFound
	}
	if err != nil {
		return err
	}
	err = r.data.queries.InsertUserProblemFavorite(ctx, sqlc.InsertUserProblemFavoriteParams{
		UserID:    userID,
		ProblemID: problemID,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return biz.ErrUserNotFound
	}
	return err
}

func (r *problemRepo) RemoveFavorite(ctx context.Context, userID uuid.UUID, slug string) error {
	return r.data.queries.DeleteUserProblemFavoriteBySlug(ctx, sqlc.DeleteUserProblemFavoriteBySlugParams{
		UserID: userID,
		Slug:   slug,
	})
}

func (r *problemRepo) ListAdmin(ctx context.Context, afterNo int32, status string, limit int32) ([]biz.ProblemSummary, error) {
	rows, err := r.data.queries.ListAdminProblems(ctx, sqlc.ListAdminProblemsParams{
		AfterNo: afterNo, Status: status, PageLimit: limit,
	})
	if err != nil {
		return nil, err
	}
	problems := make([]biz.ProblemSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := buildProblemSummary(row.Slug, row.Title, row.Difficulty, row.Tags, row.No, row.Status)
		if err != nil {
			return nil, err
		}
		problems = append(problems, summary)
	}
	return problems, nil
}

func buildProblemSummary(slug, title string, difficulty int16, tagsRaw []byte, no pgtype.Int4, status string) (biz.ProblemSummary, error) {
	var tags []string
	if err := json.Unmarshal(tagsRaw, &tags); err != nil {
		return biz.ProblemSummary{}, fmt.Errorf("decode tags for problem %s: %w", slug, err)
	}
	return biz.ProblemSummary{
		// Published and archived rows always carry a display number (see problem_published_no).
		Slug: slug, Title: title, Difficulty: difficulty, Tags: tags, No: no.Int32, Status: status,
	}, nil
}
