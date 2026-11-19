package data

import (
	"context"
	"errors"
	"reflect"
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
	}
	tags := []string{"数学"}
	no, err := repo.CreatePublished(ctx, problem, tags)
	if err != nil || no <= 0 {
		t.Fatalf("create published problem = %d, %v", no, err)
	}
	problem.No = no
	got, err := repo.GetPublished(ctx, problem.Slug)
	if err != nil || !reflect.DeepEqual(got, &problem) {
		t.Fatalf("published problem = %+v, %v, want %+v", got, err, problem)
	}
	list, err := repo.ListPublished(ctx, 0, tags[0], 30)
	if err != nil || len(list) != 1 || list[0].Slug != problem.Slug || list[0].No != no || !reflect.DeepEqual(list[0].Tags, tags) {
		t.Fatalf("published list = %+v, %v", list, err)
	}
	if _, err := repo.CreatePublished(ctx, problem, tags); !errors.Is(err, biz.ErrProblemSlugExists) {
		t.Fatalf("duplicate slug = %v, want conflict", err)
	}

	// 第二条样例写入失败时，题目、版本和第一条样例都应回滚。
	if _, err := data.pool.Exec(ctx, `ALTER TABLE test_case ADD CONSTRAINT reject_test_sample CHECK (sample_expected <> 'blocked-for-test')`); err != nil {
		t.Fatal(err)
	}
	problem.Slug = "retry-publish"
	problem.Samples[1].ExpectedOutput = "blocked-for-test"
	if _, err := repo.CreatePublished(ctx, problem, tags); err == nil {
		t.Fatal("create with rejected sample succeeded")
	}
	var problems, versions, samples int
	err = data.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM problem),
		(SELECT count(*) FROM problem_version), (SELECT count(*) FROM test_case)`).Scan(&problems, &versions, &samples)
	if err != nil || problems != 1 || versions != 1 || samples != 2 {
		t.Fatalf("rows after failure = %d problems, %d versions, %d samples, %v", problems, versions, samples, err)
	}
	problem.Samples[1].ExpectedOutput = ""
	if retry, err := repo.CreatePublished(ctx, problem, tags); err != nil || retry <= no {
		t.Fatalf("retry after rollback = %d, %v", retry, err)
	}
}
