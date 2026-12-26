//go:build bench

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	authdata "github.com/hualinli/leetgo/internal/auth/data"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	defaultBaseURL  = "http://127.0.0.1:5173"
	defaultPG       = "postgres://postgres:postgres@127.0.0.1:5432/leetgo?sslmode=disable"
	defaultRedis    = "127.0.0.1:6379"
	defaultRMQAPI   = "http://leetgo:leetgo@127.0.0.1:15672/api/queues/%2F/judge.submit.normal"
	defaultSlug     = "range-sum-queries"
	benchUserCount  = 80
	benchEmailFmt   = "bench-%03d@bench.local"
	benchPasswordH  = "$2a$10$benchmarkplaceholderhashdonotloginxxxxxxxxxxxxxxxxxxx"
)

const pyACCode = `import sys

def main():
    data = list(map(int, sys.stdin.buffer.read().split()))
    n, q = data[0], data[1]
    pref = [0] * (n + 1)
    for i in range(n):
        pref[i + 1] = pref[i] + data[2 + i]
    out = []
    idx = 2 + n
    for _ in range(q):
        l, r = data[idx], data[idx + 1]
        out.append(str(pref[r + 1] - pref[l]))
        idx += 2
    sys.stdout.write("\n".join(out) + "\n")

main()
`

const pyWACode = `import sys

def main():
    data = list(map(int, sys.stdin.buffer.read().split()))
    q = data[1]
    sys.stdout.write("\n".join(["0"] * q) + "\n")

main()
`

const pyTLECode = `while True:
    pass
`

const pyCECode = `def broken(:
    pass
`

const goACCode = `package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var n, q int
	fmt.Fscan(in, &n, &q)
	pref := make([]int64, n+1)
	for i := 1; i <= n; i++ {
		var x int64
		fmt.Fscan(in, &x)
		pref[i] = pref[i-1] + x
	}
	for range q {
		var l, r int
		fmt.Fscan(in, &l, &r)
		fmt.Fprintln(out, pref[r+1]-pref[l])
	}
}
`

const goWACode = `package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)
	var n, q int
	fmt.Fscan(in, &n, &q)
	for range q {
		fmt.Println(0)
	}
}
`

const goTLECode = `package main

func main() {
	for {
	}
}
`

const goCECode = `package main

func main() {
	undefinedSymbol()
}
`

type benchUser struct {
	ID    uuid.UUID
	Email string
	Token string
}

type sample struct {
	ID        string
	Verdict   string
	State     string
	TPost     time.Time
	TAccept   time.Time
	TTerminal time.Time
	Err       string
}

type workerLog struct {
	SubmissionID string    `json:"submission_id"`
	JobID        string    `json:"job_id"`
	Language     string    `json:"language"`
	Verdict      string    `json:"verdict"`
	CacheHit     bool      `json:"cache_hit"`
	ReceivedAt   time.Time `json:"received_at"`
	ReportedAt   time.Time `json:"reported_at"`
	CompileMS    int64     `json:"compile_ms"`
	ExecMS       int64     `json:"exec_ms"`
	ReportMS     int64     `json:"report_ms"`
	TotalMS      int64     `json:"total_ms"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: go run -tags bench ./scripts/bench <setup|cleanup|s1-steady|s1-burst|s2-run|s3-read|s4-sse|s5-fault> [flags]\n")
		os.Exit(1)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	ctx := context.Background()

	var err error
	switch cmd {
	case "setup":
		err = cmdSetup(ctx)
	case "cleanup":
		err = cmdCleanup(ctx)
	case "s1-steady":
		err = cmdS1Steady(ctx, args)
	case "s1-burst":
		err = cmdS1Burst(ctx, args)
	case "s2-run":
		err = cmdS2Run(ctx, args)
	case "s3-read":
		err = cmdS3Read(ctx, args)
	case "s4-sse":
		err = cmdS4SSE(ctx, args)
	case "s5-fault":
		err = cmdS5Fault(ctx, args)
	default:
		err = fmt.Errorf("unknown subcommand %q", cmd)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

func loadJWTSecret() (string, error) {
	if s := strings.TrimSpace(os.Getenv("JWT_SECRET")); s != "" {
		return s, nil
	}
	data, err := os.ReadFile(".env")
	if err != nil {
		return "", fmt.Errorf("read .env for JWT_SECRET: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "JWT_SECRET=") {
			return strings.Trim(strings.TrimPrefix(line, "JWT_SECRET="), `"'`), nil
		}
	}
	return "", fmt.Errorf("JWT_SECRET not found in env or .env")
}

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func openPG(ctx context.Context) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, envOr("DATABASE_SOURCE", defaultPG))
}

func openRedis() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: envOr("REDIS_ADDR", defaultRedis)})
}

func loadBenchUsers(ctx context.Context, pool *pgxpool.Pool) ([]benchUser, error) {
	secret, err := loadJWTSecret()
	if err != nil {
		return nil, err
	}
	jwt, err := authdata.NewJWT(secret)
	if err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, `SELECT id, email FROM users WHERE email LIKE 'bench-%@bench.local' ORDER BY email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []benchUser
	for rows.Next() {
		var u benchUser
		if err := rows.Scan(&u.ID, &u.Email); err != nil {
			return nil, err
		}
		tok, _, err := jwt.Sign(u.ID.String(), 2*time.Hour)
		if err != nil {
			return nil, err
		}
		u.Token = tok
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(users) < benchUserCount {
		return nil, fmt.Errorf("found %d bench users, run setup first", len(users))
	}
	return users, nil
}

func cmdSetup(ctx context.Context) error {
	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	for i := 1; i <= benchUserCount; i++ {
		email := fmt.Sprintf(benchEmailFmt, i)
		nick := fmt.Sprintf("bench-%03d", i)
		_, err := pool.Exec(ctx, `
			INSERT INTO users (id, email, nickname, password_hash, role, credential_version)
			VALUES ($1, $2, $3, $4, 'user', 1)
			ON CONFLICT (email) DO NOTHING
		`, uuid.New(), email, nick, benchPasswordH)
		if err != nil {
			return err
		}
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE email LIKE 'bench-%@bench.local'`).Scan(&count); err != nil {
		return err
	}
	fmt.Printf("setup ok: %d bench users ready\n", count)
	return nil
}

func cmdCleanup(ctx context.Context) error {
	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, `SELECT id FROM users WHERE email LIKE 'bench-%@bench.local'`)
	if err != nil {
		return err
	}
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()

	rdb := openRedis()
	defer rdb.Close()
	for _, id := range ids {
		for _, pattern := range []string{
			"judge:submit-rate:" + id.String(),
			"judge:submit-debounce:" + id.String() + ":*",
			"judge:submit-req:" + id.String() + ":*",
			"run:limit:" + id.String(),
		} {
			if strings.Contains(pattern, "*") {
				iter := rdb.Scan(ctx, 0, pattern, 100).Iterator()
				for iter.Next(ctx) {
					_ = rdb.Del(ctx, iter.Val()).Err()
				}
			} else {
				_ = rdb.Del(ctx, pattern).Err()
			}
		}
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, q := range []string{
		`DELETE FROM judge_job WHERE submission_id IN (SELECT id FROM submission WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'bench-%@bench.local'))`,
		`DELETE FROM submission WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'bench-%@bench.local')`,
		`DELETE FROM user_problem_status WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'bench-%@bench.local')`,
		`DELETE FROM users WHERE email LIKE 'bench-%@bench.local'`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Printf("cleanup ok: removed %d bench users and their submissions/jobs/redis keys\n", len(ids))
	return nil
}

func makeCode(lang, kind string, seq int64) string {
	switch lang {
	case "python":
		switch kind {
		case "AC":
			return fmt.Sprintf("# bench %d\n%s", seq, pyACCode)
		case "WA":
			return fmt.Sprintf("# bench %d\n%s", seq, pyWACode)
		case "TLE":
			return fmt.Sprintf("# bench %d\n%s", seq, pyTLECode)
		case "CE":
			return fmt.Sprintf("# bench %d\n%s", seq, pyCECode)
		}
	case "go":
		switch kind {
		case "AC":
			return fmt.Sprintf("// bench %d\n%s", seq, goACCode)
		case "WA":
			return fmt.Sprintf("// bench %d\n%s", seq, goWACode)
		case "TLE":
			return fmt.Sprintf("// bench %d\n%s", seq, goTLECode)
		case "CE":
			return fmt.Sprintf("// bench %d\n%s", seq, goCECode)
		}
	}
	panic("unsupported lang/kind: " + lang + "/" + kind)
}

func mixedKind(idx int) string {
	m := idx % 20
	switch {
	case m < 12:
		return "AC" // 60%
	case m < 17:
		return "WA" // 25%
	case m < 19:
		return "TLE" // 10%
	default:
		return "CE" // 5%
	}
}

func newHTTPClient(timeout time.Duration) *http.Client {
	tr := &http.Transport{
		MaxIdleConns:        512,
		MaxIdleConnsPerHost: 512,
		IdleConnTimeout:     90 * time.Second,
	}
	return &http.Client{Transport: tr, Timeout: timeout}
}

func postSubmission(ctx context.Context, client *http.Client, baseURL, token, slug, mode, lang, source, reqID string) (string, int, time.Time, time.Time, error) {
	body, _ := json.Marshal(map[string]any{
		"slug":      slug,
		"mode":      mode,
		"language":  lang,
		"source":    source,
		"requestId": reqID,
	})
	tPost := time.Now().UTC()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/submissions", bytes.NewReader(body))
	if err != nil {
		return "", 0, tPost, time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	tAccept := time.Now().UTC()
	if err != nil {
		return "", 0, tPost, tAccept, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, tPost, tAccept, fmt.Errorf("status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", resp.StatusCode, tPost, tAccept, err
	}
	return parsed.ID, resp.StatusCode, tPost, tAccept, nil
}

func waitTerminalSSE(ctx context.Context, client *http.Client, baseURL, token, subID string) (state, verdict string, tTerminal time.Time, err error) {
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/submissions/"+subID+"/events", nil)
		if reqErr != nil {
			return "", "", time.Time{}, reqErr
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "text/event-stream")
		resp, doErr := client.Do(req)
		if doErr != nil {
			return "", "", time.Time{}, doErr
		}
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
		var eventName string
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "event:") {
				eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			} else if strings.HasPrefix(line, "data:") && eventName == "terminal" {
				data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				var parsed struct {
					State   string `json:"state"`
					Verdict string `json:"verdict"`
				}
				_ = json.Unmarshal([]byte(data), &parsed)
				tTerminal = time.Now().UTC()
				resp.Body.Close()
				return parsed.State, parsed.Verdict, tTerminal, nil
			}
		}
		resp.Body.Close()
		// Fallback GET on clean stream close before terminal.
		st, vd, ok, getErr := getSubmission(ctx, client, baseURL, token, subID)
		if getErr == nil && ok {
			return st, vd, time.Now().UTC(), nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return "", "", time.Time{}, fmt.Errorf("timeout waiting terminal for %s", subID)
}

func getSubmission(ctx context.Context, client *http.Client, baseURL, token, subID string) (state, verdict string, terminal bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/submissions/"+subID, nil)
	if err != nil {
		return "", "", false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return "", "", false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", false, fmt.Errorf("status=%d", resp.StatusCode)
	}
	var parsed struct {
		State   string `json:"state"`
		Verdict string `json:"verdict"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", "", false, err
	}
	return parsed.State, parsed.Verdict, parsed.State == "judged" || parsed.State == "failed", nil
}

func cmdS1Steady(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("s1-steady", flag.ExitOnError)
	lang := fs.String("lang", "python", "python|go")
	mix := fs.String("mix", "mixed", "mixed|ac")
	rate := fs.Float64("rate", 2.0, "submissions per second")
	warmup := fs.Duration("warmup", 6*time.Second, "warmup duration")
	duration := fs.Duration("duration", 24*time.Second, "measurement duration")
	baseURL := fs.String("base", defaultBaseURL, "base URL")
	_ = fs.Parse(args)

	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	users, err := loadBenchUsers(ctx, pool)
	if err != nil {
		return err
	}

	httpClient := newHTTPClient(45 * time.Second)
	var seq atomic.Int64
	runStart := time.Now().UTC()

	var mu sync.Mutex
	var results []sample
	var errorsCount atomic.Int64
	var wg sync.WaitGroup

	totalDur := *warmup + *duration
	measureStart := runStart.Add(*warmup)
	interval := time.Duration(float64(time.Second) / *rate)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	endTime := runStart.Add(totalDur)

	for i := 0; time.Now().Before(endTime); i++ {
		if i > 0 {
			<-ticker.C
		}
		if time.Now().After(endTime) {
			break
		}
		idx := seq.Add(1)
		u := users[int(idx-1)%len(users)]
		kind := "AC"
		if *mix == "mixed" {
			kind = mixedKind(int(idx - 1))
		}
		code := makeCode(*lang, kind, idx)
		reqID := fmt.Sprintf("s1-%s-%d-%d", *lang, time.Now().UnixNano(), idx)
		record := time.Now().After(measureStart)

		wg.Add(1)
		go func(u benchUser, code, reqID string, record bool) {
			defer wg.Done()
			id, _, tPost, tAccept, err := postSubmission(ctx, httpClient, *baseURL, u.Token, defaultSlug, "stdin_stdout", *lang, code, reqID)
			if err != nil {
				if record {
					errorsCount.Add(1)
					mu.Lock()
					results = append(results, sample{Err: err.Error(), TPost: tPost, TAccept: tAccept})
					mu.Unlock()
				}
				return
			}
			st, vd, tTerm, sseErr := waitTerminalSSE(ctx, httpClient, *baseURL, u.Token, id)
			if record {
				if sseErr != nil {
					errorsCount.Add(1)
				}
				mu.Lock()
				results = append(results, sample{
					ID: id, State: st, Verdict: vd, TPost: tPost, TAccept: tAccept, TTerminal: tTerm,
					Err: errString(sseErr),
				})
				mu.Unlock()
			}
		}(u, code, reqID, record)
	}
	wg.Wait()
	wallEnd := time.Now().UTC()

	// Collect PG timestamps and worker JSON logs.
	ids := make([]string, 0, len(results))
	byID := make(map[string]sample, len(results))
	verdicts := map[string]int{}
	var acceptMS, e2eMS []float64
	for _, s := range results {
		if s.ID == "" {
			continue
		}
		ids = append(ids, s.ID)
		byID[s.ID] = s
		verdicts[s.Verdict]++
		acceptMS = append(acceptMS, msBetween(s.TPost, s.TAccept))
		if !s.TTerminal.IsZero() {
			e2eMS = append(e2eMS, msBetween(s.TPost, s.TTerminal))
		}
	}

	var outboxMS, queueMS, pushMS []float64
	var compileMS, execMS, reportMS, workerTotalMS []float64
	var cacheHits int
	wlogs := fetchWorkerLogs(runStart.Add(-2 * time.Second))

	if len(ids) > 0 {
		rows, err := pool.Query(ctx, `
			SELECT s.id, s.created_at, j.published_at, s.judged_at
			FROM submission s
			JOIN judge_job j ON j.submission_id = s.id
			WHERE s.id = ANY($1)
		`, ids)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var createdAt time.Time
			var publishedAt, judgedAt *time.Time
			if err := rows.Scan(&id, &createdAt, &publishedAt, &judgedAt); err != nil {
				return err
			}
			if publishedAt != nil {
				outboxMS = append(outboxMS, max(msBetween(createdAt, *publishedAt), 0))
			}
			if wl, ok := wlogs[id]; ok {
				if publishedAt != nil && !wl.ReceivedAt.IsZero() {
					queueMS = append(queueMS, max(msBetween(*publishedAt, wl.ReceivedAt), 0))
				}
				compileMS = append(compileMS, float64(wl.CompileMS))
				execMS = append(execMS, float64(wl.ExecMS))
				reportMS = append(reportMS, float64(wl.ReportMS))
				workerTotalMS = append(workerTotalMS, float64(wl.TotalMS))
				if wl.CacheHit {
					cacheHits++
				}
			}
			if s, ok := byID[id]; ok && judgedAt != nil && !s.TTerminal.IsZero() {
				pushMS = append(pushMS, max(msBetween(*judgedAt, s.TTerminal), 0))
			}
		}
	}

	effectiveDur := max(wallEnd.Sub(measureStart).Seconds(), 0.001)
	var minTerm, maxTerm time.Time
	for _, s := range results {
		if s.TTerminal.IsZero() {
			continue
		}
		if minTerm.IsZero() || s.TTerminal.Before(minTerm) {
			minTerm = s.TTerminal
		}
		if s.TTerminal.After(maxTerm) {
			maxTerm = s.TTerminal
		}
	}
	drainSpan := effectiveDur
	if !minTerm.IsZero() && maxTerm.After(minTerm) && len(e2eMS) > 1 {
		drainSpan = maxTerm.Sub(minTerm).Seconds()
	}

	fmt.Printf("=== S1 STEADY lang=%s mix=%s target_rate=%.1f/s warmup=%s duration=%s ===\n", *lang, *mix, *rate, *warmup, *duration)
	fmt.Printf("measured=%d errors=%d verdicts=%v\n", len(results), errorsCount.Load(), verdicts)
	fmt.Printf("achieved_throughput=%.2f req/s (over %.2fs terminal span)\n", float64(len(e2eMS))/drainSpan, drainSpan)
	if len(workerTotalMS) > 0 {
		fmt.Printf("worker_logs_matched=%d cache_hit=%.1f%%\n", len(workerTotalMS), 100*float64(cacheHits)/float64(len(workerTotalMS)))
	}
	printStats("accept_ms", acceptMS)
	printStats("outbox_ms", outboxMS)
	printStats("queue_ms", queueMS)
	printStats("compile_ms", compileMS)
	printStats("exec_ms", execMS)
	printStats("report_ms", reportMS)
	printStats("worker_total_ms", workerTotalMS)
	printStats("sse_push_ms", pushMS)
	printStats("e2e_ms", e2eMS)
	return checkSQLInvariants(ctx, pool, runStart)
}

func cmdS1Burst(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("s1-burst", flag.ExitOnError)
	lang := fs.String("lang", "python", "python|go")
	n := fs.Int("n", 200, "number of submissions")
	conc := fs.Int("conc", 20, "submit concurrency")
	baseURL := fs.String("base", defaultBaseURL, "base URL")
	_ = fs.Parse(args)

	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	users, err := loadBenchUsers(ctx, pool)
	if err != nil {
		return err
	}

	client := newHTTPClient(30 * time.Second)
	start := time.Now().UTC()
	var acceptMS []float64
	var mu sync.Mutex
	var okCount, errCount atomic.Int64
	sem := make(chan struct{}, *conc)
	var wg sync.WaitGroup

	// Background RabbitMQ depth poller.
	stopPoll := make(chan struct{})
	var peakReady, peakUnack int
	type point struct {
		t      float64
		ready  int
		unack  int
		queued int
	}
	var curve []point
	var pollWG sync.WaitGroup
	pollWG.Add(1)
	go func() {
		defer pollWG.Done()
		tk := time.NewTicker(500 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-stopPoll:
				return
			case <-tk.C:
				ready, unack := rmqDepth()
				var qd int
				_ = pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE state = 'queued' AND created_at >= $1`, start).Scan(&qd)
				if ready > peakReady {
					peakReady = ready
				}
				if unack > peakUnack {
					peakUnack = unack
				}
				curve = append(curve, point{t: time.Since(start).Seconds(), ready: ready, unack: unack, queued: qd})
			}
		}
	}()

	for i := 1; i <= *n; i++ {
		sem <- struct{}{}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			u := users[(i-1)%len(users)]
			code := makeCode(*lang, "AC", int64(i))
			reqID := fmt.Sprintf("burst-%s-%d-%d", *lang, start.UnixNano(), i)
			_, _, tPost, tAccept, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", *lang, code, reqID)
			if err != nil {
				errCount.Add(1)
				return
			}
			okCount.Add(1)
			mu.Lock()
			acceptMS = append(acceptMS, msBetween(tPost, tAccept))
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	injectDone := time.Since(start)

	// Wait for drain.
	deadline := time.Now().Add(180 * time.Second)
	for time.Now().Before(deadline) {
		var qd int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE state = 'queued' AND created_at >= $1`, start).Scan(&qd); err == nil && qd == 0 {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	drainDur := time.Since(start)
	close(stopPoll)
	pollWG.Wait()

	var minCreated, maxJudged *time.Time
	var acCount, totalCount int
	_ = pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE verdict = 'AC'), min(created_at), max(judged_at)
		FROM submission WHERE created_at >= $1
	`, start).Scan(&totalCount, &acCount, &minCreated, &maxJudged)
	throughput := 0.0
	if minCreated != nil && maxJudged != nil && maxJudged.After(*minCreated) {
		throughput = float64(totalCount) / maxJudged.Sub(*minCreated).Seconds()
	}

	fmt.Printf("=== S1 BURST lang=%s n=%d conc=%d ===\n", *lang, *n, *conc)
	fmt.Printf("accepted=%d errors=%d ac=%d/%d inject_time=%.2fs drain_time=%.2fs throughput=%.2f/s peak_ready=%d peak_unack=%d\n",
		okCount.Load(), errCount.Load(), acCount, totalCount, injectDone.Seconds(), drainDur.Seconds(), throughput, peakReady, peakUnack)
	printStats("accept_ms", acceptMS)
	fmt.Println("curve_samples(t_s,ready,unack,pg_queued):")
	step := max(len(curve)/10, 1)
	for i := 0; i < len(curve); i += step {
		p := curve[i]
		fmt.Printf("  %.1fs ready=%d unack=%d queued=%d\n", p.t, p.ready, p.unack, p.queued)
	}
	if len(curve) > 0 {
		p := curve[len(curve)-1]
		fmt.Printf("  %.1fs ready=%d unack=%d queued=%d\n", p.t, p.ready, p.unack, p.queued)
	}
	return checkSQLInvariants(ctx, pool, start)
}

func cmdS2Run(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("s2-run", flag.ExitOnError)
	baseURL := fs.String("base", defaultBaseURL, "base URL")
	interference := fs.Bool("interference", false, "run under concurrent S1 burst load")
	_ = fs.Parse(args)

	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	users, err := loadBenchUsers(ctx, pool)
	if err != nil {
		return err
	}
	client := newHTTPClient(30 * time.Second)

	runOne := func(u benchUser, body map[string]any) (int, int32, float64, error) {
		raw, _ := json.Marshal(body)
		t0 := time.Now()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, *baseURL+"/v1/runs", bytes.NewReader(raw))
		if err != nil {
			return 0, 0, 0, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+u.Token)
		resp, err := client.Do(req)
		elapsed := msBetween(t0, time.Now())
		if err != nil {
			return 0, 0, elapsed, err
		}
		defer resp.Body.Close()
		var parsed struct {
			CompileMS int32 `json:"compileMs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&parsed)
		return resp.StatusCode, parsed.CompileMS, elapsed, nil
	}

	measure := func(label string, count int, bodyFn func() map[string]any) {
		var lats, compiles []float64
		var ok, r429, other int
		for i := range count {
			code, cms, ms, err := runOne(users[i%len(users)], bodyFn())
			if err != nil {
				other++
				continue
			}
			switch code {
			case 200:
				ok++
				lats = append(lats, ms)
				if cms > 0 {
					compiles = append(compiles, float64(cms))
				}
			case 429:
				r429++
			default:
				other++
			}
		}
		fmt.Printf("[%s] ok=%d 429=%d other=%d\n", label, ok, r429, other)
		printStats(label+"_total_ms", lats)
		if len(compiles) > 0 {
			printStats(label+"_compile_ms", compiles)
		}
	}

	if *interference {
		fmt.Println("=== S2 INTERFERENCE (H4) ===")
		stop := make(chan struct{})
		var bgWG sync.WaitGroup
		bgWG.Add(1)
		start := time.Now().UTC()
		go func() {
			defer bgWG.Done()
			for i := 1; i <= 40; i++ {
				select {
				case <-stop:
					return
				default:
				}
				u := users[(40+i)%len(users)]
				_, _, _, _, _ = postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "TLE", int64(time.Now().UnixNano())), fmt.Sprintf("h4-%d-%d", time.Now().UnixNano(), i))
				if i%4 == 0 {
					time.Sleep(150 * time.Millisecond)
				}
			}
		}()
		time.Sleep(1 * time.Second)
		measure("py_sample_under_load", 15, func() map[string]any {
			return map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "sampleNumber": 1, "source": pyACCode}
		})
		measure("go_sample_under_load", 15, func() map[string]any {
			return map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "language": "go", "source": goACCode}
		})
		close(stop)
		bgWG.Wait()
		// Wait for H4 TLE submissions to drain cleanly.
		fmt.Println("waiting for H4 background submissions to drain...")
		for range 120 {
			var qd int
			_ = pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE state = 'queued' AND created_at >= $1`, start).Scan(&qd)
			if qd == 0 {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
		return checkSQLInvariants(ctx, pool, start)
	}

	fmt.Println("=== S2 RUN (ISOLATED) ===")
	// Warmup 1 each.
	_, _, _, _ = runOne(users[0], map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "sampleNumber": 1, "source": pyACCode})
	_, _, _, _ = runOne(users[1], map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "language": "go", "source": goACCode})

	measure("py_sample", 25, func() map[string]any {
		return map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "sampleNumber": 1, "source": pyACCode}
	})
	measure("go_sample", 25, func() map[string]any {
		return map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "language": "go", "source": goACCode}
	})
	measure("py_free", 20, func() map[string]any {
		return map[string]any{"mode": "stdin_stdout", "source": "print(42)\n", "stdin": ""}
	})
	measure("go_free", 20, func() map[string]any {
		return map[string]any{"mode": "stdin_stdout", "language": "go", "source": `package main; import "fmt"; func main(){ fmt.Println(42) }`, "stdin": ""}
	})

	// Concurrency-8 slot saturation test (API has 2 runner slots).
	var ok, r429, other atomic.Int64
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			code, _, _, err := runOne(users[20+i], map[string]any{"mode": "stdin_stdout", "source": "import time\ns=0\nfor i in range(4000000): s+=i\nprint(s)\n"})
			if err != nil {
				other.Add(1)
				return
			}
			switch code {
			case 200:
				ok.Add(1)
			case 429:
				r429.Add(1)
			default:
				other.Add(1)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("[slot_saturation_conc8] ok=%d 429=%d other=%d (429_rate=%.1f%%)\n", ok.Load(), r429.Load(), other.Load(), 100*float64(r429.Load())/8)
	return nil
}

func cmdS3Read(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("s3-read", flag.ExitOnError)
	baseURL := fs.String("base", defaultBaseURL, "base URL")
	conc := fs.Int("conc", 20, "concurrency")
	total := fs.Int("n", 200, "requests per endpoint")
	_ = fs.Parse(args)

	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	users, err := loadBenchUsers(ctx, pool)
	if err != nil {
		return err
	}
	client := newHTTPClient(15 * time.Second)

	fmt.Printf("=== S3 READ (conc=%d, n=%d each) ===\n", *conc, *total)
	endpoints := []struct {
		name string
		path string
		auth bool
	}{
		{"list_problems", "/v1/problems", false},
		{"get_problem", "/v1/problems/" + defaultSlug, false},
		{"list_submissions", "/v1/submissions?slug=" + defaultSlug, true},
	}
	for _, ep := range endpoints {
		var lats []float64
		var mu sync.Mutex
		var errs atomic.Int64
		sem := make(chan struct{}, *conc)
		var wg sync.WaitGroup
		tStart := time.Now()
		for i := range *total {
			sem <- struct{}{}
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				defer func() { <-sem }()
				t0 := time.Now()
				req, _ := http.NewRequestWithContext(ctx, http.MethodGet, *baseURL+ep.path, nil)
				if ep.auth {
					req.Header.Set("Authorization", "Bearer "+users[i%len(users)].Token)
				}
				resp, err := client.Do(req)
				ms := msBetween(t0, time.Now())
				if err != nil {
					errs.Add(1)
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					errs.Add(1)
					return
				}
				mu.Lock()
				lats = append(lats, ms)
				mu.Unlock()
			}(i)
		}
		wg.Wait()
		dur := time.Since(tStart).Seconds()
		fmt.Printf("[%s] ok=%d err=%d qps=%.1f\n", ep.name, len(lats), errs.Load(), float64(len(lats))/dur)
		printStats(ep.name+"_ms", lats)
	}
	return nil
}

func cmdS4SSE(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("s4-sse", flag.ExitOnError)
	n := fs.Int("n", 50, "concurrent SSE connections")
	label := fs.String("label", "baseline", "baseline|optimized")
	baseURL := fs.String("base", defaultBaseURL, "base URL")
	_ = fs.Parse(args)

	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	users, err := loadBenchUsers(ctx, pool)
	if err != nil {
		return err
	}
	rdb := openRedis()
	defer rdb.Close()

	client := newHTTPClient(60 * time.Second)
	start := time.Now().UTC()

	// Pause judge-worker so all N submissions remain queued while all SSE streams connect.
	if err := runShell("docker", "pause", "leetgo-judge-worker-1"); err != nil {
		return fmt.Errorf("pause judge-worker: %w", err)
	}
	unpaused := false
	defer func() {
		if !unpaused {
			_ = runShell("docker", "unpause", "leetgo-judge-worker-1")
		}
	}()

	type subInfo struct {
		id    string
		token string
	}
	subs := make([]subInfo, *n)
	var subMu sync.Mutex
	var subWG sync.WaitGroup
	sem := make(chan struct{}, 20)
	for i := range *n {
		sem <- struct{}{}
		subWG.Add(1)
		go func(i int) {
			defer subWG.Done()
			defer func() { <-sem }()
			// Spread across 80 bench users (max 3 per user at N=200 < 10/min).
			u := users[i%len(users)]
			code := makeCode("python", "AC", int64(time.Now().UnixNano())+int64(i))
			reqID := fmt.Sprintf("sse-%s-%d-%d", *label, start.UnixNano(), i)
			id, _, _, _, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", code, reqID)
			if err == nil {
				subMu.Lock()
				subs[i] = subInfo{id: id, token: u.Token}
				subMu.Unlock()
			}
		}(i)
	}
	subWG.Wait()

	var connected atomic.Int64
	var received atomic.Int64
	var connErrs atomic.Int64
	termTimes := make(map[string]time.Time, *n)
	var termMu sync.Mutex
	var sseWG sync.WaitGroup
	allConnected := make(chan struct{})
	var closeOnce sync.Once

	for _, s := range subs {
		if s.id == "" {
			connErrs.Add(1)
			continue
		}
		sseWG.Add(1)
		go func(s subInfo) {
			defer sseWG.Done()
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, *baseURL+"/v1/submissions/"+s.id+"/events", nil)
			req.Header.Set("Authorization", "Bearer "+s.token)
			req.Header.Set("Accept", "text/event-stream")
			resp, err := client.Do(req)
			if err != nil {
				connErrs.Add(1)
				return
			}
			defer resp.Body.Close()
			sc := bufio.NewScanner(resp.Body)
			sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
			var marked bool
			var ev string
			for sc.Scan() {
				line := sc.Text()
				if !marked && strings.HasPrefix(line, ": connected") {
					marked = true
					if int(connected.Add(1)) == *n {
						closeOnce.Do(func() { close(allConnected) })
					}
				} else if strings.HasPrefix(line, "event:") {
					ev = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
				} else if strings.HasPrefix(line, "data:") && ev == "terminal" {
					t := time.Now().UTC()
					termMu.Lock()
					termTimes[s.id] = t
					termMu.Unlock()
					received.Add(1)
					return
				}
			}
		}(s)
	}

	select {
	case <-allConnected:
	case <-time.After(15 * time.Second):
	}
	time.Sleep(500 * time.Millisecond)

	redisClients := redisConnectedClients(ctx, rdb)
	pubsubChs, _ := rdb.PubSubChannels(ctx, "leetgo:submission:terminal*").Result()
	apiMem := containerMem("leetgo-api-1")

	// Unpause judge-worker so submissions drain and trigger SSE pushes.
	if err := runShell("docker", "unpause", "leetgo-judge-worker-1"); err != nil {
		return fmt.Errorf("unpause judge-worker: %w", err)
	}
	unpaused = true

	sseWG.Wait()

	// Drain any stragglers that hit the 20s SSE stream window.
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		var qd int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE state = 'queued' AND created_at >= $1`, start).Scan(&qd)
		if qd == 0 {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}

	ids := make([]string, 0, len(subs))
	for _, s := range subs {
		if s.id != "" {
			ids = append(ids, s.id)
		}
	}
	var pushMS []float64
	if len(ids) > 0 {
		rows, err := pool.Query(ctx, `SELECT id, judged_at FROM submission WHERE id = ANY($1) AND judged_at IS NOT NULL`, ids)
		if err == nil {
			for rows.Next() {
				var id string
				var ja time.Time
				if rows.Scan(&id, &ja) == nil {
					if tt, ok := termTimes[id]; ok {
						pushMS = append(pushMS, max(msBetween(ja, tt), 0))
					}
				}
			}
			rows.Close()
		}
	}

	fmt.Printf("=== S4 SSE label=%s n=%d ===\n", *label, *n)
	fmt.Printf("connected=%d/%d conn_errs=%d direct_terminal_received=%d/%d\n", connected.Load(), *n, connErrs.Load(), received.Load(), len(ids))
	fmt.Printf("redis_connected_clients=%d pubsub_channels=%d api_mem=%s\n", redisClients, len(pubsubChs), apiMem)
	printStats("sse_push_ms", pushMS)
	return checkSQLInvariants(ctx, pool, start)
}

func cmdS5Fault(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("s5-fault", flag.ExitOnError)
	scenario := fs.String("scenario", "all", "all|f1|f2|f4|f5")
	baseURL := fs.String("base", defaultBaseURL, "base URL")
	_ = fs.Parse(args)

	pool, err := openPG(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()
	users, err := loadBenchUsers(ctx, pool)
	if err != nil {
		return err
	}
	client := newHTTPClient(20 * time.Second)

	runF1 := func() error {
		fmt.Println("--- F1: kill -9 judge-worker mid-flight ---")
		start := time.Now().UTC()
		var ids []string
		for i := 1; i <= 20; i++ {
			u := users[(i-1)%len(users)]
			id, _, _, _, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", int64(time.Now().UnixNano())+int64(i)), fmt.Sprintf("f1-%d-%d", start.UnixNano(), i))
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		time.Sleep(150 * time.Millisecond)
		if err := runShell("docker", "kill", "-s", "SIGKILL", "leetgo-judge-worker-1"); err != nil {
			return err
		}
		tKill := time.Now()
		time.Sleep(1 * time.Second)
		if err := runShell("docker", "compose", "--profile", "app", "start", "judge-worker"); err != nil {
			return err
		}
		if err := waitAllTerminal(ctx, pool, ids, 60*time.Second); err != nil {
			return err
		}
		recoverDur := time.Since(tKill)
		var ac, total int
		_ = pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE verdict='AC') FROM submission WHERE id = ANY($1)`, ids).Scan(&total, &ac)
		fmt.Printf("F1 result: total=%d ac=%d recover_time=%.2fs\n", total, ac, recoverDur.Seconds())
		return checkSQLInvariants(ctx, pool, start)
	}

	runF2 := func() error {
		fmt.Println("--- F2: stop go-judge -> DLQ failed/SE -> recover ---")
		start := time.Now().UTC()
		if err := runShell("docker", "compose", "--profile", "app", "stop", "go-judge"); err != nil {
			return err
		}
		tStop := time.Now()
		var seIDs []string
		for i := 1; i <= 5; i++ {
			u := users[(10+i)%len(users)]
			id, _, _, _, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", int64(time.Now().UnixNano())+int64(i)), fmt.Sprintf("f2-%d-%d", start.UnixNano(), i))
			if err != nil {
				return err
			}
			seIDs = append(seIDs, id)
		}
		if err := waitAllTerminal(ctx, pool, seIDs, 120*time.Second); err != nil {
			_ = runShell("docker", "compose", "--profile", "app", "start", "go-judge")
			return err
		}
		seSettle := time.Since(tStop)
		var seCount int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE id = ANY($1) AND state='failed' AND verdict='SE'`, seIDs).Scan(&seCount)
		if err := runShell("docker", "compose", "--profile", "app", "start", "go-judge"); err != nil {
			return err
		}
		waitServiceHealthy("leetgo-go-judge-1", 30*time.Second)
		var recIDs []string
		tRec := time.Now()
		for i := 1; i <= 3; i++ {
			u := users[(20+i)%len(users)]
			id, _, _, _, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", int64(time.Now().UnixNano())+int64(i)), fmt.Sprintf("f2r-%d-%d", start.UnixNano(), i))
			if err != nil {
				return err
			}
			recIDs = append(recIDs, id)
		}
		if err := waitAllTerminal(ctx, pool, recIDs, 60*time.Second); err != nil {
			return err
		}
		var recAC int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE id = ANY($1) AND verdict='AC'`, recIDs).Scan(&recAC)
		fmt.Printf("F2 result: dlq_se=%d/%d settle_time=%.2fs recovered_ac=%d/%d recovery_drain=%.2fs\n", seCount, len(seIDs), seSettle.Seconds(), recAC, len(recIDs), time.Since(tRec).Seconds())
		return checkSQLInvariants(ctx, pool, start)
	}

	runF4 := func() error {
		fmt.Println("--- F4: restart rabbitmq during submissions ---")
		start := time.Now().UTC()
		var ids []string
		var mu sync.Mutex
		var subErrs int
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 1; i <= 20; i++ {
				u := users[(30+i)%len(users)]
				id, _, _, _, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", int64(time.Now().UnixNano())+int64(i)), fmt.Sprintf("f4-%d-%d", start.UnixNano(), i))
				if err != nil {
					mu.Lock()
					subErrs++
					mu.Unlock()
				} else {
					mu.Lock()
					ids = append(ids, id)
					mu.Unlock()
				}
				time.Sleep(500 * time.Millisecond)
			}
		}()
		time.Sleep(2 * time.Second)
		tRestart := time.Now()
		if err := runShell("docker", "compose", "restart", "rabbitmq"); err != nil {
			return err
		}
		wg.Wait()
		if err := waitAllTerminal(ctx, pool, ids, 120*time.Second); err != nil {
			return err
		}
		var ac int
		_ = pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE id = ANY($1) AND verdict='AC'`, ids).Scan(&ac)
		fmt.Printf("F4 result: submitted=%d submit_errs=%d ac=%d catchup_time=%.2fs\n", len(ids), subErrs, ac, time.Since(tRestart).Seconds())
		return checkSQLInvariants(ctx, pool, start)
	}

	runF5 := func() error {
		fmt.Println("--- F5: stop redis (fail-closed 503 + in-flight unaffected) ---")
		start := time.Now().UTC()
		// Pause worker, queue 1 job, stop redis, verify API 503, unpause worker and verify queued job still completes!
		if err := runShell("docker", "pause", "leetgo-judge-worker-1"); err != nil {
			return err
		}
		u := users[50]
		qID, _, _, _, err := postSubmission(ctx, client, *baseURL, u.Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", time.Now().UnixNano()), fmt.Sprintf("f5q-%d", start.UnixNano()))
		if err != nil {
			_ = runShell("docker", "unpause", "leetgo-judge-worker-1")
			return err
		}
		if err := runShell("docker", "compose", "stop", "redis"); err != nil {
			_ = runShell("docker", "unpause", "leetgo-judge-worker-1")
			return err
		}
		_, subStatus, _, _, _ := postSubmission(ctx, client, *baseURL, users[51].Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", time.Now().UnixNano()), fmt.Sprintf("f5s-%d", start.UnixNano()))
		runBody, _ := json.Marshal(map[string]any{"slug": defaultSlug, "mode": "stdin_stdout", "sampleNumber": 1, "source": pyACCode})
		runReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, *baseURL+"/v1/runs", bytes.NewReader(runBody))
		runReq.Header.Set("Content-Type", "application/json")
		runReq.Header.Set("Authorization", "Bearer "+users[52].Token)
		runResp, runErr := client.Do(runReq)
		runStatus := 0
		if runErr == nil {
			runStatus = runResp.StatusCode
			runResp.Body.Close()
		}
		// Unpause worker while Redis is STILL down.
		_ = runShell("docker", "unpause", "leetgo-judge-worker-1")
		errWait := waitAllTerminal(ctx, pool, []string{qID}, 30*time.Second)
		var qVerdict string
		_ = pool.QueryRow(ctx, `SELECT COALESCE(verdict,'') FROM submission WHERE id=$1`, qID).Scan(&qVerdict)
		// Restart Redis and verify recovery.
		tStartR := time.Now()
		if err := runShell("docker", "compose", "start", "redis"); err != nil {
			return err
		}
		waitServiceHealthy("leetgo-redis-1", 30*time.Second)
		recID, recStatus, _, _, _ := postSubmission(ctx, client, *baseURL, users[53].Token, defaultSlug, "stdin_stdout", "python", makeCode("python", "AC", time.Now().UnixNano()), fmt.Sprintf("f5r-%d", start.UnixNano()))
		if recID != "" {
			_ = waitAllTerminal(ctx, pool, []string{recID}, 30*time.Second)
		}
		var recVerdict string
		if recID != "" {
			_ = pool.QueryRow(ctx, `SELECT COALESCE(verdict,'') FROM submission WHERE id=$1`, recID).Scan(&recVerdict)
		}
		fmt.Printf("F5 result: redis_down_submit_status=%d redis_down_run_status=%d queued_job_verdict=%s (err=%v) recover_status=%d recover_verdict=%s recover_time=%.2fs\n",
			subStatus, runStatus, qVerdict, errWait, recStatus, recVerdict, time.Since(tStartR).Seconds())
		return checkSQLInvariants(ctx, pool, start)
	}

	switch *scenario {
	case "f1":
		return runF1()
	case "f2":
		return runF2()
	case "f4":
		return runF4()
	case "f5":
		return runF5()
	case "all":
		for _, fn := range []func() error{runF1, runF2, runF4, runF5} {
			if err := fn(); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unknown scenario %q", *scenario)
	}
}

func waitAllTerminal(ctx context.Context, pool *pgxpool.Pool, ids []string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var pending int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE id = ANY($1) AND state NOT IN ('judged','failed')`, ids).Scan(&pending); err == nil && pending == 0 {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for %d submissions to reach terminal state", len(ids))
}

func checkSQLInvariants(ctx context.Context, pool *pgxpool.Pool, start time.Time) error {
	var queued, unpub int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM submission WHERE state = 'queued' AND created_at >= $1`, start).Scan(&queued); err != nil {
		return err
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM judge_job WHERE published_at IS NULL AND created_at >= $1`, start).Scan(&unpub); err != nil {
		return err
	}
	fmt.Printf("SQL_INVARIANTS queued=%d unpublished=%d\n", queued, unpub)
	if queued != 0 || unpub != 0 {
		return fmt.Errorf("invariants violated: queued=%d unpublished=%d", queued, unpub)
	}
	return nil
}

func rmqDepth() (ready, unack int) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(envOr("RMQ_API_URL", defaultRMQAPI))
	if err != nil {
		return -1, -1
	}
	defer resp.Body.Close()
	var parsed struct {
		Ready int `json:"messages_ready"`
		Unack int `json:"messages_unacknowledged"`
	}
	if json.NewDecoder(resp.Body).Decode(&parsed) != nil {
		return -1, -1
	}
	return parsed.Ready, parsed.Unack
}

func fetchWorkerLogs(since time.Time) map[string]workerLog {
	cmd := exec.Command("docker", "compose", "--profile", "app", "logs", "--no-log-prefix", "--since", since.Format(time.RFC3339), "judge-worker")
	out, err := cmd.Output()
	res := map[string]workerLog{}
	if err != nil {
		return res
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		idx := strings.IndexByte(line, '{')
		if idx < 0 {
			continue
		}
		var header struct {
			Msg string `json:"msg"`
		}
		if json.Unmarshal([]byte(line[idx:]), &header) != nil || header.Msg != "judge result reported" {
			continue
		}
		var wl workerLog
		if json.Unmarshal([]byte(line[idx:]), &wl) == nil && wl.SubmissionID != "" {
			res[wl.SubmissionID] = wl
		}
	}
	return res
}

func redisConnectedClients(ctx context.Context, rdb *redis.Client) int {
	info, err := rdb.Info(ctx, "clients").Result()
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(info, "\n") {
		if strings.HasPrefix(line, "connected_clients:") {
			n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "connected_clients:")))
			return n
		}
	}
	return -1
}

func containerMem(name string) string {
	out, err := exec.Command("docker", "stats", "--no-stream", "--format", "{{.MemUsage}}", name).Output()
	if err != nil {
		return "n/a"
	}
	return strings.TrimSpace(string(out))
}

func waitServiceHealthy(name string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		out, err := exec.Command("docker", "inspect", "--format", "{{.State.Health.Status}}", name).Output()
		if err == nil && strings.TrimSpace(string(out)) == "healthy" {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func runShell(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = io.Discard
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w (%s)", name, strings.Join(args, " "), err, strings.TrimSpace(errBuf.String()))
	}
	return nil
}

func msBetween(a, b time.Time) float64 {
	return float64(b.Sub(a).Microseconds()) / 1000.0
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func printStats(name string, vals []float64) {
	if len(vals) == 0 {
		return
	}
	cp := slices.Clone(vals)
	sort.Float64s(cp)
	var sum float64
	for _, v := range cp {
		sum += v
	}
	fmt.Printf("  %-24s n=%-3d avg=%7.1f  p50=%7.1f  p95=%7.1f  p99=%7.1f  max=%7.1f\n",
		name, len(cp), sum/float64(len(cp)), percentile(cp, 50), percentile(cp, 95), percentile(cp, 99), cp[len(cp)-1])
}

// Keep unused imports check clean if needed.
var _ = filepath.Join
