package data

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
)

func TestHot100SeedPostgres(t *testing.T) {
	hot100SQLBytes, err := os.ReadFile(filepath.Join("..", "..", "db", "seed", "hot100.sql"))
	if err != nil {
		t.Fatalf("read db/seed/hot100.sql: %v", err)
	}
	hot100SQL := string(hot100SQLBytes)
	problemsSQLBytes, err := os.ReadFile(filepath.Join("..", "..", "db", "seed", "problems.sql"))
	if err != nil {
		t.Fatalf("read db/seed/problems.sql: %v", err)
	}
	problemsSQL := string(problemsSQLBytes)

	t.Run("standalone fresh import is complete and idempotent", func(t *testing.T) {
		dsn := isolatedTestDSN(t)
		d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
		ctx := t.Context()

		// 连续导入两次，验证 100% 幂等。
		for i := range 2 {
			if _, err := d.pool.Exec(ctx, hot100SQL); err != nil {
				t.Fatalf("import hot100.sql run %d: %v", i+1, err)
			}
		}

		var problems, dualVersions, testCases, refSols, hints int
		if err := d.pool.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM problem WHERE status = 'published'),
				(SELECT count(*) FROM problem_version WHERE contract_json->'modes' @> '["stdin_stdout","function"]'::jsonb
				 AND coalesce(templates->>'python','') <> '' AND coalesce(templates->>'go','') <> ''
				 AND coalesce(drivers->>'python','') <> '' AND coalesce(drivers->>'go','') <> ''),
				(SELECT count(*) FROM test_case),
				(SELECT count(*) FROM reference_solution WHERE approved = true),
				(SELECT count(*) FROM problem_hint)
		`).Scan(&problems, &dualVersions, &testCases, &refSols, &hints); err != nil {
			t.Fatal(err)
		}
		if problems != 100 || dualVersions != 100 || refSols != 200 || hints != 300 || testCases < 800 {
			t.Fatalf("unexpected counts: problems=%d dualVersions=%d testCases=%d refSols=%d hints=%d",
				problems, dualVersions, testCases, refSols, hints)
		}

		// 抽查仓储读取接口（双模式模板 + 渐进式提示上下文）。
		probRepo := NewProblemRepo(d)
		lru, err := probRepo.GetPublished(ctx, "lru-cache")
		if err != nil {
			t.Fatalf("GetPublished(lru-cache): %v", err)
		}
		if len(lru.Modes) != 2 || lru.Templates["python"] == "" || lru.Templates["go"] == "" || len(lru.Samples) < 2 {
			t.Fatalf("unexpected lru-cache problem: modes=%v samples=%d", lru.Modes, len(lru.Samples))
		}
		user, err := NewUserRepo(d).CreateUser(ctx, &biz.User{Email: "hot100@example.com", Nickname: "hot100", PasswordHash: "hash"})
		if err != nil {
			t.Fatal(err)
		}
		hc, err := NewAgentRepo(d).GetHintContext(ctx, user.ID, "n-queens")
		if err != nil {
			t.Fatalf("GetHintContext(n-queens): %v", err)
		}
		if len(hc.PresetHints) != 3 || hc.ReferenceSource == "" {
			t.Fatalf("unexpected n-queens hint context: hints=%d refLen=%d", len(hc.PresetHints), len(hc.ReferenceSource))
		}
	})

	t.Run("coexists cleanly after db/seed/problems.sql", func(t *testing.T) {
		dsn := isolatedTestDSN(t)
		d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
		ctx := t.Context()

		if _, err := d.pool.Exec(ctx, problemsSQL); err != nil {
			t.Fatalf("import problems.sql: %v", err)
		}
		for i := range 2 {
			if _, err := d.pool.Exec(ctx, hot100SQL); err != nil {
				t.Fatalf("import hot100.sql after problems.sql run %d: %v", i+1, err)
			}
		}

		// 验证 Hot 100 全部 100 个 slug 均已发布且均有 L1/L2/L4 提示。
		var publishedHot100, hintedHot100 int
		slugs := make([]string, 0, 100)
		for _, p := range biz.Hot100Presets() {
			slugs = append(slugs, p.Slug)
		}
		if err := d.pool.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM problem WHERE slug = ANY($1) AND status = 'published'),
				(SELECT count(*) FROM problem_hint h JOIN problem p ON p.current_version_id = h.problem_version_id WHERE p.slug = ANY($1))
		`, slugs).Scan(&publishedHot100, &hintedHot100); err != nil {
			t.Fatal(err)
		}
		if publishedHot100 != 100 || hintedHot100 != 300 {
			t.Fatalf("coexistence check: publishedHot100=%d hintedHot100=%d, want 100/300", publishedHot100, hintedHot100)
		}
	})
}
