package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/data/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type agentRepo struct {
	data *Data
}

func NewAgentRepo(data *Data) biz.AgentRepo {
	return &agentRepo{data: data}
}

func (r *agentRepo) GetDiagnosisContext(ctx context.Context, userID uuid.UUID, submissionID string) (*biz.DiagnosisContext, error) {
	row, err := r.data.queries.GetSubmissionDiagnosisContext(ctx, sqlc.GetSubmissionDiagnosisContextParams{
		ID:     submissionID,
		UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrSubmissionNotFound
	}
	if err != nil {
		return nil, err
	}

	var ref *biz.ReferenceSolution
	refRow, err := r.data.queries.GetApprovedReferenceSolution(ctx, row.ProblemVersionID)
	if err == nil {
		ref = referenceSolutionToBiz(refRow)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	return diagnosisContextToBiz(row, ref)
}

func (r *agentRepo) GetHintContext(ctx context.Context, userID uuid.UUID, slug string) (*biz.HintContext, error) {
	meta, err := r.data.queries.GetPublishedProblemHintMeta(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, biz.ErrProblemNotFound
	}
	if err != nil {
		return nil, err
	}

	var tags []string
	if len(meta.Tags) > 0 {
		if err := json.Unmarshal(meta.Tags, &tags); err != nil {
			return nil, fmt.Errorf("decode tags for hint problem %s: %w", slug, err)
		}
	}

	hintRows, err := r.data.queries.ListProblemVersionHints(ctx, meta.ProblemVersionID)
	if err != nil {
		return nil, err
	}
	presets := make(map[int32]string, len(hintRows))
	for _, h := range hintRows {
		presets[int32(h.Level)] = h.Content
	}

	hc := &biz.HintContext{
		ProblemVersionID: meta.ProblemVersionID,
		Slug:             meta.Slug,
		Title:            meta.Title,
		Difficulty:       meta.Difficulty,
		Tags:             tags,
		StatementMD:      meta.StatementMd,
		TimeLimitMS:      meta.TimeLimitMs,
		MemoryLimitKB:    meta.MemoryLimitKb,
		PresetHints:      presets,
	}

	if refRow, err := r.data.queries.GetApprovedReferenceSolution(ctx, meta.ProblemVersionID); err == nil {
		hc.ReferenceLanguage = refRow.Lang
		hc.ReferenceSource = refRow.Code
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	if failedRow, err := r.data.queries.GetLatestFailedSubmissionForVersion(ctx, sqlc.GetLatestFailedSubmissionForVersionParams{
		UserID:           userID,
		ProblemVersionID: meta.ProblemVersionID,
	}); err == nil {
		hc.LastFailedLang = failedRow.Lang
		hc.LastFailedMode = failedRow.Mode
		hc.LastFailedSource = failedRow.Code
		hc.LastFailedVerdict = failedRow.Verdict
		hc.LastFailedDetail = formatFailedHintDetail(failedRow.Verdict, failedRow.CompileOutput, failedRow.FailedCase)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	return hc, nil
}

func formatFailedHintDetail(verdict, compileOut string, failedJSON []byte) string {
	var parts []string
	if verdict != "" {
		parts = append(parts, "verdict="+verdict)
	}
	if strings.TrimSpace(compileOut) != "" {
		s := strings.TrimSpace(compileOut)
		if len(s) > 400 {
			s = s[:400]
		}
		parts = append(parts, "compile="+s)
	}
	if len(failedJSON) > 0 {
		var fc storedFailedCase
		if err := json.Unmarshal(failedJSON, &fc); err == nil {
			detail := fmt.Sprintf("failed=%s#%d", fc.Kind, fc.Ordinal)
			if fc.Input != "" {
				in := fc.Input
				if len(in) > 200 {
					in = in[:200]
				}
				detail += fmt.Sprintf(" input=%q", in)
			}
			if fc.Expected != "" {
				exp := fc.Expected
				if len(exp) > 200 {
					exp = exp[:200]
				}
				detail += fmt.Sprintf(" expected=%q", exp)
			}
			if fc.Actual != "" {
				act := fc.Actual
				if len(act) > 200 {
					act = act[:200]
				}
				detail += fmt.Sprintf(" actual=%q", act)
			}
			if fc.Stderr != "" {
				se := fc.Stderr
				if len(se) > 200 {
					se = se[:200]
				}
				detail += fmt.Sprintf(" stderr=%q", se)
			}
			parts = append(parts, detail)
		}
	}
	return strings.Join(parts, " | ")
}

func (r *agentRepo) RecordLLMCall(ctx context.Context, call biz.LLMCall) (string, error) {
	id := newRecordID()
	var submissionID pgtype.Text
	if call.SubmissionID != "" {
		submissionID = pgtype.Text{String: call.SubmissionID, Valid: true}
	}
	var versionID pgtype.Text
	if call.ProblemVersionID != "" {
		versionID = pgtype.Text{String: call.ProblemVersionID, Valid: true}
	}
	msg := strings.ReplaceAll(call.ErrorMessage, "\x00", `\x00`)
	if len(msg) > 2048 {
		msg = msg[:2048]
	}

	saved, err := r.data.queries.InsertLLMCall(ctx, sqlc.InsertLLMCallParams{
		ID:               id,
		UserID:           call.UserID,
		SubmissionID:     submissionID,
		ProblemVersionID: versionID,
		Purpose:          call.Purpose,
		Model:            call.Model,
		PromptTokens:     call.PromptTokens,
		CompletionTokens: call.CompletionTokens,
		TotalTokens:      call.TotalTokens,
		LatencyMs:        call.LatencyMS,
		Status:           call.Status,
		ErrorMessage:     msg,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return "", biz.ErrAgentInvalidArgument
	}
	if err != nil {
		return "", err
	}
	return saved.ID, nil
}

func referenceSolutionToBiz(row sqlc.GetApprovedReferenceSolutionRow) *biz.ReferenceSolution {
	return &biz.ReferenceSolution{
		ID:               row.ID,
		ProblemVersionID: row.ProblemVersionID,
		Kind:             row.Kind,
		Language:         row.Lang,
		Source:           row.Code,
	}
}

func diagnosisContextToBiz(row sqlc.GetSubmissionDiagnosisContextRow, ref *biz.ReferenceSolution) (*biz.DiagnosisContext, error) {
	var failed *biz.SubmissionFailedCase
	if len(row.FailedCase) > 0 {
		var stored storedFailedCase
		if err := json.Unmarshal(row.FailedCase, &stored); err != nil {
			return nil, fmt.Errorf("decode failed case for submission %s: %w", row.SubmissionID, err)
		}
		failed = &biz.SubmissionFailedCase{
			Kind:      stored.Kind,
			Ordinal:   stored.Ordinal,
			Input:     stored.Input,
			Expected:  stored.Expected,
			Actual:    stored.Actual,
			Stderr:    stored.Stderr,
			Truncated: stored.Truncated,
		}
	}
	return &biz.DiagnosisContext{
		SubmissionID:      row.SubmissionID,
		ProblemVersionID:  row.ProblemVersionID,
		Slug:              row.Slug,
		Title:             row.Title,
		Statement:         row.StatementMd,
		TimeLimitMS:       row.TimeLimitMs,
		MemoryLimitKB:     row.MemoryLimitKb,
		Language:          row.Lang,
		Mode:              row.Mode,
		Source:            row.Code,
		Driver:            row.Driver,
		State:             row.State,
		Verdict:           row.Verdict.String,
		FailedCase:        failed,
		ReferenceSolution: ref,
	}, nil
}
