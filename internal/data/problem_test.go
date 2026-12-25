package data

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/conf"
)

func TestCreatePublishedProblemPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := context.Background()
	repo := NewProblemRepo(data)
	problem := biz.Problem{
		Slug: "add-two-numbers", Title: "两数相加", Difficulty: 1, StatementMD: "输出两数之和。\n",
		Mode: "stdin_stdout", TimeLimitMS: 1000, MemoryLimitKB: 65536,
		Templates: map[string]string{"python": "import sys\n"},
		Samples: []biz.ProblemSample{
			{Input: " 1 2\n", ExpectedOutput: "3\n"},
			{Input: "", ExpectedOutput: ""},
		},
		HiddenCases: []biz.ProblemSample{
			{Input: "100 200\n", ExpectedOutput: "300\n"},
		},
		EdgeCases: []biz.ProblemSample{
			{Input: "-1 1\n", ExpectedOutput: "0\n"},
		},
	}
	tags := []string{"数学"}
	no, err := repo.CreatePublished(ctx, problem, tags)
	if err != nil || no <= 0 {
		t.Fatalf("create published problem = %d, %v", no, err)
	}
	problem.No = no
	wantPublic := problem
	wantPublic.HiddenCases = nil
	wantPublic.EdgeCases = nil
	got, err := repo.GetPublished(ctx, problem.Slug)
	if err != nil || !reflect.DeepEqual(got, &wantPublic) {
		t.Fatalf("published problem = %+v, %v, want %+v", got, err, wantPublic)
	}
	wantAdmin := problem
	wantAdmin.Version = 1
	wantAdmin.Status = "published"
	gotAdmin, err := repo.GetAdmin(ctx, problem.Slug)
	if err != nil || !reflect.DeepEqual(gotAdmin, &wantAdmin) {
		t.Fatalf("admin problem = %+v, %v, want %+v", gotAdmin, err, wantAdmin)
	}
	adminList, err := repo.ListAdmin(ctx, 0, "", 30)
	if err != nil || len(adminList) != 1 || adminList[0].Slug != problem.Slug || adminList[0].Status != "published" {
		t.Fatalf("admin list = %+v, %v", adminList, err)
	}
	list, err := repo.ListPublished(ctx, 0, tags[0], 30)
	if err != nil || len(list) != 1 || list[0].Slug != problem.Slug || list[0].No != no || !reflect.DeepEqual(list[0].Tags, tags) {
		t.Fatalf("published list = %+v, %v", list, err)
	}
	if _, err := repo.CreatePublished(ctx, problem, tags); !errors.Is(err, biz.ErrProblemSlugExists) {
		t.Fatalf("duplicate slug = %v, want conflict", err)
	}

	// 第二条样例写入失败时，题目、版本和所有用例都应回滚。
	if _, err := data.pool.Exec(ctx, `ALTER TABLE test_case ADD CONSTRAINT reject_test_sample CHECK (expected <> 'blocked-for-test')`); err != nil {
		t.Fatal(err)
	}
	problem.Slug = "retry-publish"
	problem.Samples[1].ExpectedOutput = "blocked-for-test"
	if _, err := repo.CreatePublished(ctx, problem, tags); err == nil {
		t.Fatal("create with rejected sample succeeded")
	}
	// 隐藏用例写入失败时，题目、版本和公开样例也应回滚。
	problem.Samples[1].ExpectedOutput = ""
	problem.HiddenCases[0].ExpectedOutput = "blocked-for-test"
	if _, err := repo.CreatePublished(ctx, problem, tags); err == nil {
		t.Fatal("create with rejected hidden case succeeded")
	}
	var problems, versions, cases int
	err = data.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM problem),
		(SELECT count(*) FROM problem_version), (SELECT count(*) FROM test_case)`).Scan(&problems, &versions, &cases)
	if err != nil || problems != 1 || versions != 1 || cases != 4 {
		t.Fatalf("rows after failure = %d problems, %d versions, %d cases, %v", problems, versions, cases, err)
	}
	problem.HiddenCases[0].ExpectedOutput = "300\n"
	if retry, err := repo.CreatePublished(ctx, problem, tags); err != nil || retry <= no {
		t.Fatalf("retry after rollback = %d, %v", retry, err)
	}
}

func TestUpdateAndArchivePublishedProblemPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()
	repo := NewProblemRepo(data)
	original := biz.Problem{
		Slug: "versioned-sum", Title: "求和", Difficulty: 1, StatementMD: "原题面。",
		Mode: "stdin_stdout", TimeLimitMS: 1000, MemoryLimitKB: 65536,
		Templates: map[string]string{"go": "package main\n"},
		Samples:   []biz.ProblemSample{{Input: "1 2\n", ExpectedOutput: "3\n"}},
	}
	original.No, err = repo.CreatePublished(ctx, original, []string{"数学"})
	if err != nil {
		t.Fatal(err)
	}
	var problemID, originalVersionID string
	if err := data.pool.QueryRow(ctx, "SELECT id, current_version_id FROM problem WHERE slug = $1", original.Slug).
		Scan(&problemID, &originalVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `UPDATE problem_version SET contract_json = contract_json || '{"checker":"exact"}'::jsonb WHERE id = $1`, originalVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input_ref, expected_ref)
		VALUES ($1, $3, 'hidden', 1, 'hidden.in', 'hidden.out'), ($2, $3, 'edge', 1, 'edge.in', 'edge.out')`,
		newRecordID(), newRecordID(), originalVersionID); err != nil {
		t.Fatal(err)
	}
	if _, err := data.pool.Exec(ctx, `INSERT INTO test_case (id, problem_version_id, kind, ordinal, input, expected)
		VALUES ($1, $3, 'hidden', 2, E'10 20\n', E'30\n'), ($2, $3, 'edge', 2, E'-5 5\n', E'0\n')`,
		newRecordID(), newRecordID(), originalVersionID); err != nil {
		t.Fatal(err)
	}

	want := original
	want.StatementMD = "只修改题面。"
	updated, err := repo.UpdatePublished(ctx, original.Slug, biz.ProblemUpdate{StatementMD: &want.StatementMD})
	if err != nil || !reflect.DeepEqual(updated, &want) {
		t.Fatalf("statement update = %+v, %v, want %+v", updated, err, want)
	}

	// 两个局部更新基于各自获得行锁时的当前版本，保留对方已提交的修改。
	want.StatementMD = "再改一次题面。"
	want.Samples = []biz.ProblemSample{{Input: " 3 4\n", ExpectedOutput: "7\n"}, {Input: "", ExpectedOutput: ""}}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, patch := range []biz.ProblemUpdate{{StatementMD: &want.StatementMD}, {Samples: want.Samples}} {
		go func() {
			<-start
			_, err := repo.UpdatePublished(ctx, original.Slug, patch)
			results <- err
		}()
	}
	close(start)
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	got, err := repo.GetPublished(ctx, original.Slug)
	if err != nil || !reflect.DeepEqual(got, &want) {
		t.Fatalf("current problem = %+v, %v, want %+v", got, err, want)
	}

	var statement, sample, currentVersionID string
	var versions, hiddenRef, edgeRef, hiddenInline, edgeInline int
	err = data.pool.QueryRow(ctx, `SELECT v.statement_md, c.expected FROM problem_version v
		JOIN test_case c ON c.problem_version_id = v.id WHERE v.id = $1 AND c.kind = 'sample' AND c.ordinal = 1`,
		originalVersionID).Scan(&statement, &sample)
	if err != nil || statement != original.StatementMD || sample != original.Samples[0].ExpectedOutput {
		t.Fatalf("original version = %q, %q, %v", statement, sample, err)
	}
	err = data.pool.QueryRow(ctx, `SELECT p.current_version_id,
		(SELECT count(*) FROM problem_version WHERE problem_id = p.id AND contract_json->>'checker' = 'exact'),
		(SELECT count(*) FROM test_case WHERE problem_version_id = p.current_version_id AND kind = 'hidden' AND ordinal = 1 AND input_ref = 'hidden.in' AND expected_ref = 'hidden.out'),
		(SELECT count(*) FROM test_case WHERE problem_version_id = p.current_version_id AND kind = 'edge' AND ordinal = 1 AND input_ref = 'edge.in' AND expected_ref = 'edge.out'),
		(SELECT count(*) FROM test_case WHERE problem_version_id = p.current_version_id AND kind = 'hidden' AND ordinal = 2 AND input = E'10 20\n' AND expected = E'30\n'),
		(SELECT count(*) FROM test_case WHERE problem_version_id = p.current_version_id AND kind = 'edge' AND ordinal = 2 AND input = E'-5 5\n' AND expected = E'0\n')
		FROM problem p WHERE p.id = $1`, problemID).Scan(&currentVersionID, &versions, &hiddenRef, &edgeRef, &hiddenInline, &edgeInline)
	if err != nil || currentVersionID == originalVersionID || versions != 4 || hiddenRef != 1 || edgeRef != 1 || hiddenInline != 1 || edgeInline != 1 {
		t.Fatalf("new version %q, versions = %d, hidden = (%d,%d), edge = (%d,%d), %v", currentVersionID, versions, hiddenRef, hiddenInline, edgeRef, edgeInline, err)
	}

	if _, err := data.pool.Exec(ctx, `ALTER TABLE test_case ADD CONSTRAINT reject_update_sample CHECK (expected <> 'blocked-for-test')`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdatePublished(ctx, original.Slug, biz.ProblemUpdate{Samples: []biz.ProblemSample{
		{Input: "1 1", ExpectedOutput: "2"}, {ExpectedOutput: "blocked-for-test"},
	}}); err == nil {
		t.Fatal("update with rejected sample succeeded")
	}
	got, err = repo.GetPublished(ctx, original.Slug)
	if err != nil || !reflect.DeepEqual(got, &want) {
		t.Fatalf("problem after rollback = %+v, %v", got, err)
	}

	// 单独替换隐藏用例应保留公开样例与边界用例，同时递增版本号。
	newHidden := []biz.ProblemSample{{Input: "100 200\n", ExpectedOutput: "300\n"}}
	if _, err := repo.UpdatePublished(ctx, original.Slug, biz.ProblemUpdate{HiddenCases: &newHidden}); err != nil {
		t.Fatal(err)
	}
	gotAdmin, err := repo.GetAdmin(ctx, original.Slug)
	if err != nil || gotAdmin.Version != 5 || !reflect.DeepEqual(gotAdmin.Samples, want.Samples) ||
		!reflect.DeepEqual(gotAdmin.HiddenCases, newHidden) ||
		!reflect.DeepEqual(gotAdmin.EdgeCases, []biz.ProblemSample{{Input: "-5 5\n", ExpectedOutput: "0\n"}}) {
		t.Fatalf("admin after hidden update = %+v, %v", gotAdmin, err)
	}

	// 传入空边界用例切片应在新版本清空边界用例，旧版本仍保留原行。
	emptyEdge := []biz.ProblemSample{}
	if _, err := repo.UpdatePublished(ctx, original.Slug, biz.ProblemUpdate{EdgeCases: &emptyEdge}); err != nil {
		t.Fatal(err)
	}
	gotAdmin, err = repo.GetAdmin(ctx, original.Slug)
	if err != nil || gotAdmin.Version != 6 || len(gotAdmin.EdgeCases) != 0 ||
		!reflect.DeepEqual(gotAdmin.HiddenCases, newHidden) || !reflect.DeepEqual(gotAdmin.Samples, want.Samples) {
		t.Fatalf("admin after clearing edge cases = %+v, %v", gotAdmin, err)
	}
	var originalEdgeCount int
	if err := data.pool.QueryRow(ctx, `SELECT count(*) FROM test_case WHERE problem_version_id = $1 AND kind = 'edge'`, originalVersionID).
		Scan(&originalEdgeCount); err != nil || originalEdgeCount != 2 {
		t.Fatalf("original version edge count = %d, %v", originalEdgeCount, err)
	}

	// 并发更新隐藏用例与边界用例时，双方修改都应保留。
	concurrentHidden := []biz.ProblemSample{{Input: "7 8\n", ExpectedOutput: "15\n"}}
	concurrentEdge := []biz.ProblemSample{{Input: "0 0\n", ExpectedOutput: "0\n"}}
	startCases := make(chan struct{})
	caseResults := make(chan error, 2)
	for _, patch := range []biz.ProblemUpdate{{HiddenCases: &concurrentHidden}, {EdgeCases: &concurrentEdge}} {
		go func() {
			<-startCases
			_, err := repo.UpdatePublished(ctx, original.Slug, patch)
			caseResults <- err
		}()
	}
	close(startCases)
	for range 2 {
		if err := <-caseResults; err != nil {
			t.Error(err)
		}
	}
	gotAdmin, err = repo.GetAdmin(ctx, original.Slug)
	if err != nil || gotAdmin.Version != 8 || !reflect.DeepEqual(gotAdmin.HiddenCases, concurrentHidden) ||
		!reflect.DeepEqual(gotAdmin.EdgeCases, concurrentEdge) {
		t.Fatalf("admin after concurrent case updates = %+v, %v", gotAdmin, err)
	}

	for range 2 {
		if err := repo.ArchiveProblem(ctx, original.Slug); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.ArchiveProblem(ctx, "missing-problem"); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("archive missing problem = %v", err)
	}
	if _, err := repo.GetPublished(ctx, original.Slug); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("read archived problem = %v", err)
	}
	if list, err := repo.ListPublished(ctx, 0, "", 30); err != nil || len(list) != 0 {
		t.Fatalf("list after archival = %+v, %v", list, err)
	}

	// 下架后管理端仍可按状态检索、读取并编辑生成新版本，但状态保持 archived。
	archivedList, err := repo.ListAdmin(ctx, 0, "archived", 30)
	if err != nil || len(archivedList) != 1 || archivedList[0].Slug != original.Slug || archivedList[0].Status != "archived" || archivedList[0].No != original.No {
		t.Fatalf("admin list archived = %+v, %v", archivedList, err)
	}
	if publishedAdminList, err := repo.ListAdmin(ctx, 0, "published", 30); err != nil || len(publishedAdminList) != 0 {
		t.Fatalf("admin list published = %+v, %v", publishedAdminList, err)
	}
	gotAdmin, err = repo.GetAdmin(ctx, original.Slug)
	if err != nil || gotAdmin.Status != "archived" || gotAdmin.Version != 8 {
		t.Fatalf("admin read archived = %+v, %v", gotAdmin, err)
	}
	want.StatementMD = "下架期间修复题面。"
	if _, err := repo.UpdatePublished(ctx, original.Slug, biz.ProblemUpdate{StatementMD: &want.StatementMD}); err != nil {
		t.Fatalf("update archived problem = %v", err)
	}
	gotAdmin, err = repo.GetAdmin(ctx, original.Slug)
	if err != nil || gotAdmin.Status != "archived" || gotAdmin.Version != 9 || gotAdmin.StatementMD != want.StatementMD {
		t.Fatalf("admin after archived update = %+v, %v", gotAdmin, err)
	}

	// 重新上架可幂等调用，保留原题号与下架期间编辑的新版本。
	for range 2 {
		if err := repo.RestoreProblem(ctx, original.Slug); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.RestoreProblem(ctx, "missing-problem"); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("restore missing problem = %v", err)
	}
	got, err = repo.GetPublished(ctx, original.Slug)
	if err != nil || got.No != original.No || got.StatementMD != want.StatementMD {
		t.Fatalf("published after restore = %+v, %v", got, err)
	}
	if list, err := repo.ListPublished(ctx, 0, "", 30); err != nil || len(list) != 1 || list[0].No != original.No {
		t.Fatalf("public list after restore = %+v, %v", list, err)
	}

	// draft/staging 题目不可通过管理员恢复、读取或编辑接口暴露。
	if _, err := data.pool.Exec(ctx, `INSERT INTO problem (id, slug, title, difficulty, tags, status) VALUES ($1, 'draft-only', '草稿', 1, '[]', 'draft')`, newRecordID()); err != nil {
		t.Fatal(err)
	}
	if err := repo.RestoreProblem(ctx, "draft-only"); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("restore draft problem = %v", err)
	}
	if _, err := repo.GetAdmin(ctx, "draft-only"); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("get draft admin problem = %v", err)
	}
	if _, err := repo.UpdatePublished(ctx, "draft-only", biz.ProblemUpdate{StatementMD: &want.StatementMD}); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("update draft problem = %v", err)
	}

	// 再次下架验证下架表记录完整性。
	if err := repo.ArchiveProblem(ctx, original.Slug); err != nil {
		t.Fatal(err)
	}
	var status, archivedVersionID string
	var no int32
	err = data.pool.QueryRow(ctx, `SELECT status, no, current_version_id,
		(SELECT count(*) FROM problem_version WHERE problem_id = p.id) FROM problem p WHERE p.id = $1`, problemID).
		Scan(&status, &no, &archivedVersionID, &versions)
	if err != nil || status != "archived" || no != original.No || archivedVersionID == "" || versions != 9 {
		t.Fatalf("archived row = %q, %d, %q, %d versions, %v", status, no, archivedVersionID, versions, err)
	}
}

func TestUpdateRejectsOversizedCombinedProblemCasesPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()
	repo := NewProblemRepo(data)
	problem := biz.Problem{
		Slug: "large-case-set", Title: "大用例", Mode: "stdin_stdout", Difficulty: 1,
		StatementMD: "测试", TimeLimitMS: 1500, MemoryLimitKB: 65536,
		Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
	}
	if _, err := repo.CreatePublished(ctx, problem, nil); err != nil {
		t.Fatal(err)
	}
	group := make([]biz.ProblemSample, 6)
	for i := range group {
		group[i].Input = strings.Repeat("a", 400<<10)
	}
	oversized := problem
	oversized.Slug = "oversized-create"
	oversized.HiddenCases = group
	oversized.EdgeCases = group
	sizeErr := biz.ErrProblemInvalidContent("")
	if _, err := repo.CreatePublished(ctx, oversized, nil); !errors.Is(err, sizeErr) {
		t.Fatalf("oversized create error = %v", err)
	}
	if _, err := repo.GetPublished(ctx, oversized.Slug); !errors.Is(err, biz.ErrProblemNotFound) {
		t.Fatalf("oversized create left a published problem: %v", err)
	}
	if _, err := repo.UpdatePublished(ctx, problem.Slug, biz.ProblemUpdate{HiddenCases: &group}); err != nil {
		t.Fatal(err)
	}
	// 两组分别低于 gRPC 接收上限，合并后的版本超过 4 MiB。
	if _, err := repo.UpdatePublished(ctx, problem.Slug, biz.ProblemUpdate{EdgeCases: &group}); !errors.Is(err, sizeErr) {
		t.Fatalf("oversized update error = %v", err)
	}
	current, err := repo.GetAdmin(ctx, problem.Slug)
	if err != nil || current.Version != 2 || len(current.EdgeCases) != 0 {
		t.Fatalf("current version changed after rejected update: %v", err)
	}
}

func TestFunctionModeProblemPostgres(t *testing.T) {
	dsn := isolatedTestDSN(t)
	data, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: dsn, AutoMigrate: true}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	ctx := t.Context()
	repo := NewProblemRepo(data)

	// 创建 ACM 题目用于验证禁止更新 drivers。
	acm := biz.Problem{
		Slug: "acm-only", Title: "ACM 题", Difficulty: 1, StatementMD: "ACM",
		Mode: "stdin_stdout", TimeLimitMS: 1000, MemoryLimitKB: 65536,
		Samples: []biz.ProblemSample{{Input: "1", ExpectedOutput: "1"}},
	}
	if _, err := repo.CreatePublished(ctx, acm, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.UpdatePublished(ctx, acm.Slug, biz.ProblemUpdate{
		Drivers: map[string]string{"python": "def run(m, s): return ''", "go": "package main"},
	}); !errors.Is(err, biz.ErrProblemInvalidContent("")) {
		t.Fatalf("updating drivers on ACM problem = %v, want invalid content", err)
	}

	fn := biz.Problem{
		Slug: "fn-two-sum", Title: "两数之和", Difficulty: 1, StatementMD: "核心代码题",
		Mode: "function", TimeLimitMS: 2000, MemoryLimitKB: 65536,
		Templates: map[string]string{"python": "def two_sum(): pass", "go": "func twoSum() []int { return nil }"},
		Drivers:   map[string]string{"python": "def run(m, s): return '[0,1]'", "go": "package main\nfunc leetgoRun(s string) (string, error) { return \"[0,1]\", nil }"},
		Samples:   []biz.ProblemSample{{Input: "[2,7]\n9", ExpectedOutput: "[0,1]"}},
	}
	if _, err := repo.CreatePublished(ctx, fn, []string{"数组"}); err != nil {
		t.Fatal(err)
	}

	cfg, err := repo.GetPublishedRunConfig(ctx, fn.Slug)
	if err != nil || cfg.Mode != "function" || !reflect.DeepEqual(cfg.Drivers, fn.Drivers) || len(cfg.Samples) != 1 {
		t.Fatalf("run config = %+v, %v", cfg, err)
	}
	admin, err := repo.GetAdmin(ctx, fn.Slug)
	if err != nil || !reflect.DeepEqual(admin.Drivers, fn.Drivers) || !reflect.DeepEqual(admin.Templates, fn.Templates) {
		t.Fatalf("admin = %+v, %v", admin, err)
	}

	// 更新 templates 和 drivers 应递增版本并保留新值。
	newDrivers := map[string]string{"python": "def run(m, s): return '[1,2]'", "go": "package main\nfunc leetgoRun(s string) (string, error) { return \"[1,2]\", nil }"}
	if _, err := repo.UpdatePublished(ctx, fn.Slug, biz.ProblemUpdate{Drivers: newDrivers}); err != nil {
		t.Fatal(err)
	}
	adminV2, err := repo.GetAdmin(ctx, fn.Slug)
	if err != nil || adminV2.Version != 2 || !reflect.DeepEqual(adminV2.Drivers, newDrivers) || !reflect.DeepEqual(adminV2.Templates, fn.Templates) {
		t.Fatalf("admin v2 = %+v, %v", adminV2, err)
	}

	// function 模式缺少一种语言 driver 时应拒绝更新。
	if _, err := repo.UpdatePublished(ctx, fn.Slug, biz.ProblemUpdate{Drivers: map[string]string{"python": "only py"}}); !errors.Is(err, biz.ErrProblemInvalidContent("")) {
		t.Fatalf("single-lang driver update = %v, want invalid content", err)
	}

	// 验证正式判题 GetJudgeTask 正确带出当前提交语言对应的 driver。
	subRepo := NewSubmissionRepo(data)
	userRepo := NewUserRepo(data)
	user, err := userRepo.CreateUser(ctx, &biz.User{Email: "fn-tester@example.com", PasswordHash: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	_, jobID, err := subRepo.CreateSubmission(ctx, user.ID, biz.Submission{Slug: fn.Slug, Language: "go", Source: "func twoSum() []int { return []int{1,2} }"})
	if err != nil {
		t.Fatal(err)
	}
	task, err := subRepo.GetJudgeTask(ctx, jobID)
	if err != nil || task.Mode != "function" || task.Driver != newDrivers["go"] {
		t.Fatalf("judge task = %+v, %v, want driver %q", task, err, newDrivers["go"])
	}
}
