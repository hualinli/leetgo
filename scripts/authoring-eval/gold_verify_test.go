//go:build eval

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	agentv1 "github.com/hualinli/leetgo/api/agent/v1"
	problemv1 "github.com/hualinli/leetgo/api/problem/v1"
	"github.com/hualinli/leetgo/internal/agent/authoring"
	"github.com/hualinli/leetgo/internal/biz"
	"github.com/hualinli/leetgo/internal/judge"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type goldBundle struct {
	slug        string
	contract    map[string]any
	brutePy     string
	optimalGo   string
	samples     []string
	edges       []string
	generatorPy string
	blindGo     string
}

type scriptedModel struct {
	replies []string
	idx     int
}

func (m *scriptedModel) Generate(_ context.Context, _ []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	if m.idx >= len(m.replies) {
		return nil, fmt.Errorf("unexpected extra model call %d", m.idx)
	}
	r := m.replies[m.idx]
	m.idx++
	return &schema.Message{Role: schema.Assistant, Content: r}, nil
}

func (m *scriptedModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, fmt.Errorf("stream not used")
}

func (m *scriptedModel) BindTools([]*schema.ToolInfo) error { return nil }

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestHot100GoldBaselineRealGoJudge(t *testing.T) {
	addr := strings.TrimSpace(os.Getenv("LEETGO_TEST_GO_JUDGE"))
	if addr == "" {
		addr = "127.0.0.1:5051"
	}
	token := os.Getenv("GO_JUDGE_TOKEN")
	if token == "" {
		token = "leetgo-dev-judge-token"
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial go-judge: %v", err)
	}
	defer conn.Close()

	runner := judge.NewRunnerWithSlots(conn, token, "/usr/bin/python3", 2)
	bySlug := make(map[string]biz.AuthoringPreset, 100)
	for _, p := range biz.Hot100Presets() {
		bySlug[p.Slug] = p
	}

	bundles := hot100GoldBundles()
	if len(bundles) != 10 {
		t.Fatalf("expected 10 gold bundles, got %d", len(bundles))
	}

	var passed int
	for _, b := range bundles {
		preset, ok := bySlug[b.slug]
		if !ok {
			t.Fatalf("unknown slug %s", b.slug)
		}
		authorM := &scriptedModel{
			replies: []string{
				mustJSON(b.contract),
				mustJSON(map[string]any{"brute_python": b.brutePy, "optimal_go": b.optimalGo}),
				mustJSON(map[string]any{"sample_inputs": b.samples, "edge_inputs": b.edges, "generator_python": b.generatorPy}),
			},
		}
		blindM := &scriptedModel{
			replies: []string{
				mustJSON(map[string]any{"language": "go", "source": b.blindGo}),
			},
		}
		p, err := authoring.NewPipeline(nil, nil, authoring.NewJudgeSandbox(runner), authorM, blindM, authoring.Config{
			ModelName:       "frontier-gold",
			BlindModelName:  "frontier-gold",
			MaxRepairRounds: 0,
			TotalTimeout:    60 * time.Second,
		})
		if err != nil {
			t.Fatalf("NewPipeline(%s): %v", b.slug, err)
		}
		started := time.Now()
		st, err := p.Run(context.Background(), &agentv1.AuthoringJob{
			Id:         "gold-" + b.slug,
			Prompt:     preset.Prompt,
			Difficulty: problemv1.Difficulty(preset.Difficulty),
			Tags:       preset.Tags,
			ExtraNotes: preset.ExtraNotes,
		})
		if err != nil {
			t.Errorf("[%s] Run error: %v", b.slug, err)
			continue
		}
		t.Logf("#%02d %-40s archetype=%-12s status=%-16s s4=%v(%d+%d,%dB,max=%dms) s6=%v(%s) dur=%dms",
			preset.Rank, b.slug, preset.Archetype, st.FinalStatus,
			st.S4Passed, st.SmallCasesMatched, st.LargeCasesPassed, st.TotalCaseBytes, st.OptimalMaxTimeMS,
			st.S6BlindPassed, st.S6BlindVerdict, time.Since(started).Milliseconds())
		if st.FinalStatus != "ready_for_review" {
			t.Errorf("[%s] expected ready_for_review, got %s (err=%s, s6=%s)", b.slug, st.FinalStatus, st.FinalError, st.S6BlindDetail)
			continue
		}
		passed++
	}
	if passed != 10 {
		t.Fatalf("gold baseline passed %d/10", passed)
	}
}

func hot100GoldBundles() []goldBundle {
	return []goldBundle{
		// 1. two-sum (standard)
		{
			slug: "two-sum",
			contract: map[string]any{
				"slug": "two-sum", "title": "两数之和", "difficulty": 1, "tags": []string{"哈希表", "数组"},
				"archetype": "standard", "brute_max_n": 80, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n给定整数数组 $a_0..a_{n-1}$ 与目标 $target$，求 $i<j$ 使 $a_i+a_j=target$，多解取最小 $i$（再取最小 $j$），无解输出 `-1`。",
				"input_format": "n target; a_0..a_{n-1}", "output_format": "i j or -1", "constraints": "n<=1e5", "edge_rules": "int64",
			},
			brutePy: `import sys
d = list(map(int, sys.stdin.read().split()))
n, t = d[0], d[1]
a = d[2:2+n]
for i in range(n):
    for j in range(i+1, n):
        if a[i] + a[j] == t:
            print(i, j)
            sys.exit(0)
print(-1)
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int; var t int64
	if _, err := fmt.Fscan(in, &n, &t); err != nil { return }
	a := make([]int64, n)
	pos := make(map[int64][]int, n)
	for i := 0; i < n; i++ { fmt.Fscan(in, &a[i]); pos[a[i]] = append(pos[a[i]], i) }
	for i := 0; i < n; i++ {
		if list, ok := pos[t-a[i]]; ok {
			for _, j := range list {
				if j > i { fmt.Println(i, j); return }
			}
		}
	}
	fmt.Println(-1)
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n int; var t int64
	if _, err := fmt.Fscan(in, &n, &t); err != nil { return }
	a := make([]int64, n)
	for i := 0; i < n; i++ { fmt.Fscan(in, &a[i]) }
	last := make(map[int64]int, n)
	for i := n - 1; i >= 0; i-- { last[a[i]] = i }
	// 扫一遍保持最小 j：对重复值存最小大于 i 的下标
	first := make(map[int64]int, n)
	second := make(map[int64]int, n)
	for i, v := range a {
		if _, ok := first[v]; !ok { first[v] = i } else if _, ok2 := second[v]; !ok2 { second[v] = i }
	}
	for i, v := range a {
		need := t - v
		if need == v {
			if j, ok := second[v]; ok && j > i { fmt.Println(i, j); return }
		} else if j, ok := first[need]; ok && j > i {
			fmt.Println(i, j); return
		}
	}
	fmt.Println(-1)
}
`,
			samples: []string{"4 9\n2 7 11 15\n", "3 6\n3 2 4\n"},
			edges:   []string{"2 6\n3 3\n", "1 0\n0\n", "3 2000000000\n1000000000 0 1000000000\n"},
			generatorPy: `import random, sys
m, s = sys.stdin.read().split()
r = random.Random(int(s))
n = r.randint(5, 40) if m == "small" else 4000
a = [r.randint(-1000, 1000) for _ in range(n)]
i, j = r.sample(range(n), 2)
t = a[i] + a[j] if int(s) % 2 == 1 else 9999999
print(n, t)
print(" ".join(map(str, a)))
`,
		},
		// 2. group-anagrams (multi_answer)
		{
			slug: "group-anagrams",
			contract: map[string]any{
				"slug": "group-anagrams", "title": "字母异位词分组", "difficulty": 2, "tags": []string{"哈希表", "字符串"},
				"archetype": "multi_answer", "brute_max_n": 40, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n将小写字符串按字母异位词分组；每组内字典序升序，组间按首串字典序升序，每组一行。",
				"input_format": "n; n strings", "output_format": "groups", "constraints": "n<=1e4", "edge_rules": "sorted",
			},
			brutePy: `import sys
toks = sys.stdin.read().split()
n = int(toks[0])
arr = toks[1:1+n]
used = [False]*n
groups = []
for i in range(n):
    if used[i]: continue
    key = sorted(arr[i])
    g = []
    for j in range(i, n):
        if not used[j] and sorted(arr[j]) == key:
            used[j] = True
            g.append(arr[j])
    g.sort()
    groups.append(g)
groups.sort(key=lambda g: g[0])
for g in groups:
    print(" ".join(g))
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os"; "sort"; "strings")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil { return }
	mp := make(map[[26]int][]string)
	for i := 0; i < n; i++ {
		var s string; fmt.Fscan(in, &s)
		var cnt [26]int
		for j := 0; j < len(s); j++ { cnt[s[j]-'a']++ }
		mp[cnt] = append(mp[cnt], s)
	}
	groups := make([][]string, 0, len(mp))
	for _, g := range mp { sort.Strings(g); groups = append(groups, g) }
	sort.Slice(groups, func(i, j int) bool { return groups[i][0] < groups[j][0] })
	for _, g := range groups { fmt.Fprintln(out, strings.Join(g, " ")) }
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os"; "slices"; "strings")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil { return }
	mp := map[string][]string{}
	for i := 0; i < n; i++ {
		var s string; fmt.Fscan(in, &s)
		b := []byte(s); slices.Sort(b)
		k := string(b)
		mp[k] = append(mp[k], s)
	}
	var groups [][]string
	for _, g := range mp { slices.Sort(g); groups = append(groups, g) }
	slices.SortFunc(groups, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	for _, g := range groups { fmt.Fprintln(out, strings.Join(g, " ")) }
}
`,
			samples: []string{"6\neat tea tan ate nat bat\n", "1\na\n"},
			edges:   []string{"3\nab ba ab\n", "2\naaa aaa\n"},
			generatorPy: `import random, sys
m, s = sys.stdin.read().split()
r = random.Random(int(s))
n = r.randint(5, 25) if m == "small" else 3000
bases = ["".join(r.choices("abcde", k=r.randint(2, 5))) for _ in range(max(3, n//4))]
arr = []
for _ in range(n):
    ch = list(r.choice(bases))
    r.shuffle(ch)
    arr.append("".join(ch))
print(n)
print(" ".join(arr))
`,
		},
		// 3. three-sum (multi_answer)
		{
			slug: "three-sum",
			contract: map[string]any{
				"slug": "three-sum", "title": "三数之和", "difficulty": 2, "tags": []string{"双指针", "排序"},
				"archetype": "multi_answer", "brute_max_n": 25, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n找出所有和为 0 且不重复的三元组，组内升序、组间字典序升序输出，无解输出 `EMPTY`。",
				"input_format": "n; a_0..a_{n-1}", "output_format": "triplets or EMPTY", "constraints": "n<=3000", "edge_rules": "EMPTY",
			},
			brutePy: `import sys
d = list(map(int, sys.stdin.read().split()))
n = d[0]; a = d[1:1+n]
ans = set()
for i in range(n):
    for j in range(i+1, n):
        for k in range(j+1, n):
            if a[i]+a[j]+a[k] == 0:
                ans.add(tuple(sorted((a[i], a[j], a[k]))))
if not ans:
    print("EMPTY")
else:
    for t in sorted(ans):
        print(t[0], t[1], t[2])
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os"; "sort")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil { return }
	a := make([]int, n)
	for i := 0; i < n; i++ { fmt.Fscan(in, &a[i]) }
	sort.Ints(a)
	cnt := 0
	for i := 0; i < n; i++ {
		if i > 0 && a[i] == a[i-1] { continue }
		l, r := i+1, n-1
		for l < r {
			s := a[i] + a[l] + a[r]
			if s == 0 {
				fmt.Fprintln(out, a[i], a[l], a[r]); cnt++
				l++; r--
				for l < r && a[l] == a[l-1] { l++ }
				for l < r && a[r] == a[r+1] { r-- }
			} else if s < 0 { l++ } else { r-- }
		}
	}
	if cnt == 0 { fmt.Fprintln(out, "EMPTY") }
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os"; "slices")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var n int
	if _, err := fmt.Fscan(in, &n); err != nil { return }
	a := make([]int, n)
	for i := 0; i < n; i++ { fmt.Fscan(in, &a[i]) }
	slices.Sort(a)
	found := false
	for i := 0; i < n-2; i++ {
		if i > 0 && a[i] == a[i-1] { continue }
		l, r := i+1, n-1
		for l < r {
			sum := a[i] + a[l] + a[r]
			if sum < 0 { l++ } else if sum > 0 { r-- } else {
				fmt.Fprintln(out, a[i], a[l], a[r]); found = true
				for l < r && a[l] == a[l+1] { l++ }
				for l < r && a[r] == a[r-1] { r-- }
				l++; r--
			}
		}
	}
	if !found { fmt.Fprintln(out, "EMPTY") }
}
`,
			samples: []string{"6\n-1 0 1 2 -1 -4\n", "3\n0 1 1\n"},
			edges:   []string{"3\n0 0 0\n", "2\n0 0\n", "5\n-2 0 1 1 2\n"},
			generatorPy: `import random, sys
m, s = sys.stdin.read().split()
r = random.Random(int(s))
n = r.randint(6, 22) if m == "small" else 600
a = [r.randint(-30, 30) for _ in range(n)]
print(n)
print(" ".join(map(str, a)))
`,
		},
		// 4. lru-cache (design)
		{
			slug: "lru-cache",
			contract: map[string]any{
				"slug": "lru-cache", "title": "LRU 缓存", "difficulty": 2, "tags": []string{"设计", "链表", "哈希表"},
				"archetype": "design", "brute_max_n": 60, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n实现容量为 `cap` 的 LRU 缓存，支持 `PUT k v` 与 `GET k`（不存在输出 `-1`）。",
				"input_format": "cap Q; Q ops", "output_format": "one int per GET", "constraints": "Q<=1e5", "edge_rules": "cap>=1",
			},
			brutePy: `import sys
lines = sys.stdin.read().strip().splitlines()
cap, q = map(int, lines[0].split())
order = []
vals = {}
out = []
for line in lines[1:1+q]:
    p = line.split()
    if p[0] == "GET":
        k = int(p[1])
        if k not in vals:
            out.append("-1")
        else:
            order.remove(k); order.append(k)
            out.append(str(vals[k]))
    else:
        k, v = int(p[1]), int(p[2])
        if k in vals:
            order.remove(k)
        elif len(order) == cap:
            old = order.pop(0); del vals[old]
        order.append(k); vals[k] = v
print("\n".join(out) if out else "EMPTY")
`,
			optimalGo: `package main
import ("bufio"; "container/list"; "fmt"; "os")
type entry struct { k, v int }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var capN, q int
	if _, err := fmt.Fscan(in, &capN, &q); err != nil { return }
	ll := list.New()
	mp := make(map[int]*list.Element, capN)
	printed := false
	for i := 0; i < q; i++ {
		var op string; fmt.Fscan(in, &op)
		if op == "GET" {
			var k int; fmt.Fscan(in, &k)
			printed = true
			if el, ok := mp[k]; ok {
				ll.MoveToFront(el)
				fmt.Fprintln(out, el.Value.(*entry).v)
			} else { fmt.Fprintln(out, -1) }
		} else {
			var k, v int; fmt.Fscan(in, &k, &v)
			if el, ok := mp[k]; ok {
				el.Value.(*entry).v = v; ll.MoveToFront(el)
			} else {
				if ll.Len() == capN {
					back := ll.Back()
					delete(mp, back.Value.(*entry).k)
					ll.Remove(back)
				}
				mp[k] = ll.PushFront(&entry{k, v})
			}
		}
	}
	if !printed { fmt.Fprintln(out, "EMPTY") }
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os")
type node struct { k, v int; prev, next *node }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var capN, q int
	if _, err := fmt.Fscan(in, &capN, &q); err != nil { return }
	head, tail := &node{}, &node{}
	head.next, tail.prev = tail, head
	rm := func(x *node) { x.prev.next = x.next; x.next.prev = x.prev }
	add := func(x *node) { x.next = head.next; x.prev = head; head.next.prev = x; head.next = x }
	mp := make(map[int]*node, capN)
	got := false
	for i := 0; i < q; i++ {
		var op string; fmt.Fscan(in, &op)
		if op == "GET" {
			var k int; fmt.Fscan(in, &k); got = true
			if x, ok := mp[k]; ok { rm(x); add(x); fmt.Fprintln(out, x.v) } else { fmt.Fprintln(out, -1) }
		} else {
			var k, v int; fmt.Fscan(in, &k, &v)
			if x, ok := mp[k]; ok { x.v = v; rm(x); add(x) } else {
				if len(mp) == capN { old := tail.prev; rm(old); delete(mp, old.k) }
				x := &node{k: k, v: v}; add(x); mp[k] = x
			}
		}
	}
	if !got { fmt.Fprintln(out, "EMPTY") }
}
`,
			samples: []string{"2 9\nPUT 1 1\nPUT 2 2\nGET 1\nPUT 3 3\nGET 2\nPUT 4 4\nGET 1\nGET 3\nGET 4\n"},
			edges:   []string{"1 4\nPUT 1 10\nPUT 2 20\nGET 1\nGET 2\n", "2 2\nPUT 1 5\nPUT 1 9\n"},
			generatorPy: `import random, sys
m, s = sys.stdin.read().split()
r = random.Random(int(s))
cap = r.randint(2, 6) if m == "small" else 50
q = r.randint(15, 50) if m == "small" else 3000
print(cap, q)
for _ in range(q):
    if r.random() < 0.55:
        print("PUT", r.randint(1, cap*2), r.randint(1, 1000))
    else:
        print("GET", r.randint(1, cap*2))
`,
		},
		// 5. linked-list-cycle-ii (linked_list)
		{
			slug: "linked-list-cycle-ii",
			contract: map[string]any{
				"slug": "linked-list-cycle-ii", "title": "环形链表 II", "difficulty": 2, "tags": []string{"链表", "双指针"},
				"archetype": "linked_list", "brute_max_n": 100, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n给定 n 节点链表及尾节点指向下标 pos（-1 无环），构造链表后求环入口 0-based 下标（无环输出 -1）。",
				"input_format": "n pos; n vals", "output_format": "idx or -1", "constraints": "n<=1e5", "edge_rules": "n=0 -> -1",
			},
			brutePy: `import sys
d = list(map(int, sys.stdin.read().split()))
n, pos = d[0], d[1]
if n == 0:
    print(-1); sys.exit(0)
class Node:
    def __init__(self, idx, val):
        self.idx = idx; self.val = val; self.next = None
nodes = [Node(i, d[2+i]) for i in range(n)]
for i in range(n-1): nodes[i].next = nodes[i+1]
if pos >= 0: nodes[-1].next = nodes[pos]
seen = set(); cur = nodes[0]
while cur:
    if cur in seen: print(cur.idx); sys.exit(0)
    seen.add(cur); cur = cur.next
print(-1)
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os")
type Node struct { idx, val int; next *Node }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, pos int
	if _, err := fmt.Fscan(in, &n, &pos); err != nil || n == 0 { fmt.Println(-1); return }
	nodes := make([]Node, n)
	for i := 0; i < n; i++ { fmt.Fscan(in, &nodes[i].val); nodes[i].idx = i }
	for i := 0; i < n-1; i++ { nodes[i].next = &nodes[i+1] }
	if pos >= 0 { nodes[n-1].next = &nodes[pos] }
	slow, fast := &nodes[0], &nodes[0]
	for fast != nil && fast.next != nil {
		slow = slow.next; fast = fast.next.next
		if slow == fast {
			p := &nodes[0]
			for p != slow { p = p.next; slow = slow.next }
			fmt.Println(p.idx); return
		}
	}
	fmt.Println(-1)
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os")
type ListNode struct { id, v int; next *ListNode }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var n, pos int
	if _, err := fmt.Fscan(in, &n, &pos); err != nil || n == 0 { fmt.Println(-1); return }
	ns := make([]*ListNode, n)
	for i := 0; i < n; i++ { var v int; fmt.Fscan(in, &v); ns[i] = &ListNode{id: i, v: v} }
	for i := 0; i+1 < n; i++ { ns[i].next = ns[i+1] }
	if pos >= 0 { ns[n-1].next = ns[pos] }
	s, f := ns[0], ns[0]
	for f != nil && f.next != nil {
		s = s.next; f = f.next.next
		if s == f {
			h := ns[0]
			for h != s { h = h.next; s = s.next }
			fmt.Println(h.id); return
		}
	}
	fmt.Println(-1)
}
`,
			samples: []string{"4 1\n3 2 0 -4\n", "1 -1\n1\n"},
			edges:   []string{"0 -1\n", "1 0\n5\n", "3 2\n1 2 3\n"},
			generatorPy: `import random, sys
m, s = sys.stdin.read().split()
r = random.Random(int(s))
n = r.randint(5, 40) if m == "small" else 4000
pos = -1 if int(s) % 3 == 0 else r.randint(0, n-1)
print(n, pos)
print(" ".join(str(r.randint(-100, 100)) for _ in range(n)))
`,
		},
		// 6. binary-tree-level-order-traversal (tree)
		{
			slug: "binary-tree-level-order-traversal",
			contract: map[string]any{
				"slug": "binary-tree-level-order-traversal", "title": "二叉树的层序遍历", "difficulty": 2, "tags": []string{"二叉树", "BFS"},
				"archetype": "tree", "brute_max_n": 80, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n给定层序序列化数组（m 后跟 m 个整数或 null），按层输出节点值，空树输出 EMPTY。",
				"input_format": "m; m tokens", "output_format": "levels or EMPTY", "constraints": "m<=1e5", "edge_rules": "m=0 -> EMPTY",
			},
			brutePy: `import sys
from collections import deque
toks = sys.stdin.read().split()
m = int(toks[0])
if m == 0 or toks[1] == "null":
    print("EMPTY"); sys.exit(0)
arr = toks[1:1+m]
class N:
    def __init__(self, v): self.v = v; self.l = None; self.r = None
root = N(int(arr[0])); q = deque([root]); idx = 1
while q and idx < m:
    cur = q.popleft()
    if idx < m and arr[idx] != "null": cur.l = N(int(arr[idx])); q.append(cur.l)
    idx += 1
    if idx < m and arr[idx] != "null": cur.r = N(int(arr[idx])); q.append(cur.r)
    idx += 1
levels = []
def dfs(u, d):
    if not u: return
    if d == len(levels): levels.append([])
    levels[d].append(str(u.v))
    dfs(u.l, d+1); dfs(u.r, d+1)
dfs(root, 0)
for lv in levels: print(" ".join(lv))
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os"; "strconv"; "strings")
type Node struct { v int; l, r *Node }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil || m == 0 { fmt.Fprintln(out, "EMPTY"); return }
	toks := make([]string, m)
	for i := 0; i < m; i++ { fmt.Fscan(in, &toks[i]) }
	if toks[0] == "null" { fmt.Fprintln(out, "EMPTY"); return }
	rv, _ := strconv.Atoi(toks[0])
	root := &Node{v: rv}
	q := []*Node{root}
	for idx := 1; len(q) > 0 && idx < m; {
		u := q[0]; q = q[1:]
		if idx < m && toks[idx] != "null" { v, _ := strconv.Atoi(toks[idx]); u.l = &Node{v: v}; q = append(q, u.l) }
		idx++
		if idx < m && toks[idx] != "null" { v, _ := strconv.Atoi(toks[idx]); u.r = &Node{v: v}; q = append(q, u.r) }
		idx++
	}
	cur := []*Node{root}
	for len(cur) > 0 {
		var next []*Node
		row := make([]string, 0, len(cur))
		for _, u := range cur {
			row = append(row, strconv.Itoa(u.v))
			if u.l != nil { next = append(next, u.l) }
			if u.r != nil { next = append(next, u.r) }
		}
		fmt.Fprintln(out, strings.Join(row, " "))
		cur = next
	}
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os"; "strconv")
type T struct { v int; l, r *T }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	var m int
	if _, err := fmt.Fscan(in, &m); err != nil || m == 0 { fmt.Fprintln(out, "EMPTY"); return }
	a := make([]string, m)
	for i := 0; i < m; i++ { fmt.Fscan(in, &a[i]) }
	if a[0] == "null" { fmt.Fprintln(out, "EMPTY"); return }
	v0, _ := strconv.Atoi(a[0])
	root := &T{v: v0}
	q := []*T{root}
	i := 1
	for len(q) > 0 && i < m {
		u := q[0]; q = q[1:]
		if i < m && a[i] != "null" { v, _ := strconv.Atoi(a[i]); u.l = &T{v: v}; q = append(q, u.l) }
		i++
		if i < m && a[i] != "null" { v, _ := strconv.Atoi(a[i]); u.r = &T{v: v}; q = append(q, u.r) }
		i++
	}
	bfs := []*T{root}
	for len(bfs) > 0 {
		sz := len(bfs)
		for k := 0; k < sz; k++ {
			if k > 0 { fmt.Fprint(out, " ") }
			fmt.Fprint(out, bfs[k].v)
			if bfs[k].l != nil { bfs = append(bfs, bfs[k].l) }
			if bfs[k].r != nil { bfs = append(bfs, bfs[k].r) }
		}
		fmt.Fprintln(out)
		bfs = bfs[sz:]
	}
}
`,
			samples: []string{"7\n3 9 20 null null 15 7\n", "1\n1\n"},
			edges:   []string{"0\n", "5\n1 null 2 null 3\n"},
			generatorPy: `import random, sys
m_mode, s = sys.stdin.read().split()
r = random.Random(int(s))
nodes = r.randint(5, 30) if m_mode == "small" else 2500
toks = [str(r.randint(-100, 100))]
active = 1; created = 1
while active > 0 and created < nodes:
    next_act = 0
    for _ in range(active):
        for _side in range(2):
            if created < nodes and (r.random() < 0.65 or (next_act == 0 and created < nodes)):
                toks.append(str(r.randint(-100, 100)))
                created += 1; next_act += 1
            else:
                toks.append("null")
    active = next_act
while toks and toks[-1] == "null": toks.pop()
print(len(toks))
print(" ".join(toks))
`,
		},
		// 7. lowest-common-ancestor-of-a-binary-tree (tree)
		{
			slug: "lowest-common-ancestor-of-a-binary-tree",
			contract: map[string]any{
				"slug": "lowest-common-ancestor-of-a-binary-tree", "title": "二叉树的最近公共祖先", "difficulty": 2, "tags": []string{"二叉树", "DFS"},
				"archetype": "tree", "brute_max_n": 60, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n给定节点值互异的二叉树层序数组与两个一定存在的节点值 p, q，输出最近公共祖先的值。",
				"input_format": "m; m tokens; p q", "output_format": "lca val", "constraints": "m<=1e5", "edge_rules": "p!=q exist",
			},
			brutePy: `import sys
from collections import deque
toks = sys.stdin.read().split()
m = int(toks[0])
arr = toks[1:1+m]
p, qv = int(toks[1+m]), int(toks[2+m])
class N:
    def __init__(self, v): self.v = v; self.l = None; self.r = None
root = N(int(arr[0])); dq = deque([root]); idx = 1
while dq and idx < m:
    u = dq.popleft()
    if idx < m and arr[idx] != "null": u.l = N(int(arr[idx])); dq.append(u.l)
    idx += 1
    if idx < m and arr[idx] != "null": u.r = N(int(arr[idx])); dq.append(u.r)
    idx += 1
parent = {root.v: None}
st = [root]
while st:
    u = st.pop()
    if u.l: parent[u.l.v] = u.v; st.append(u.l)
    if u.r: parent[u.r.v] = u.v; st.append(u.r)
anc = set()
cur = p
while cur is not None: anc.add(cur); cur = parent[cur]
cur = qv
while cur not in anc: cur = parent[cur]
print(cur)
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os"; "strconv")
type Node struct { v int; l, r *Node }
func lca(u *Node, p, q int) *Node {
	if u == nil || u.v == p || u.v == q { return u }
	L, R := lca(u.l, p, q), lca(u.r, p, q)
	if L != nil && R != nil { return u }
	if L != nil { return L }
	return R
}
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int; fmt.Fscan(in, &m)
	a := make([]string, m)
	for i := 0; i < m; i++ { fmt.Fscan(in, &a[i]) }
	var p, qv int; fmt.Fscan(in, &p, &qv)
	rv, _ := strconv.Atoi(a[0])
	root := &Node{v: rv}
	dq := []*Node{root}
	for i := 1; len(dq) > 0 && i < m; {
		u := dq[0]; dq = dq[1:]
		if i < m && a[i] != "null" { v, _ := strconv.Atoi(a[i]); u.l = &Node{v: v}; dq = append(dq, u.l) }
		i++
		if i < m && a[i] != "null" { v, _ := strconv.Atoi(a[i]); u.r = &Node{v: v}; dq = append(dq, u.r) }
		i++
	}
	fmt.Println(lca(root, p, qv).v)
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os"; "strconv")
type N struct { v int; l, r *N }
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m int; fmt.Fscan(in, &m)
	a := make([]string, m)
	for i := 0; i < m; i++ { fmt.Fscan(in, &a[i]) }
	var p, qv int; fmt.Fscan(in, &p, &qv)
	rv, _ := strconv.Atoi(a[0])
	root := &N{v: rv}
	q := []*N{root}
	for i := 1; len(q) > 0 && i < m; {
		u := q[0]; q = q[1:]
		if i < m && a[i] != "null" { v, _ := strconv.Atoi(a[i]); u.l = &N{v: v}; q = append(q, u.l) }
		i++
		if i < m && a[i] != "null" { v, _ := strconv.Atoi(a[i]); u.r = &N{v: v}; q = append(q, u.r) }
		i++
	}
	var dfs func(*N) *N
	dfs = func(u *N) *N {
		if u == nil || u.v == p || u.v == qv { return u }
		l, r := dfs(u.l), dfs(u.r)
		if l != nil && r != nil { return u }
		if l != nil { return l }
		return r
	}
	fmt.Println(dfs(root).v)
}
`,
			samples: []string{"11\n3 5 1 6 2 0 8 null null 7 4\n5 1\n", "11\n3 5 1 6 2 0 8 null null 7 4\n5 4\n"},
			edges:   []string{"2\n1 2\n1 2\n", "5\n10 null 20 null 30\n20 30\n"},
			generatorPy: `import random, sys
m_mode, s = sys.stdin.read().split()
r = random.Random(int(s))
nodes = r.randint(5, 30) if m_mode == "small" else 2000
vals = list(range(1, nodes+1))
r.shuffle(vals)
toks = [str(vals[0])]
used_vals = [vals[0]]
active = 1; created = 1
while active > 0 and created < nodes:
    next_act = 0
    for _ in range(active):
        for _side in range(2):
            if created < nodes and (r.random() < 0.7 or next_act == 0):
                toks.append(str(vals[created])); used_vals.append(vals[created])
                created += 1; next_act += 1
            else:
                toks.append("null")
    active = next_act
while toks and toks[-1] == "null": toks.pop()
p, q = r.sample(used_vals, 2)
print(len(toks))
print(" ".join(toks))
print(p, q)
`,
		},
		// 8. coin-change (standard with exponential brute -> brute_max_n!)
		{
			slug: "coin-change",
			contract: map[string]any{
				"slug": "coin-change", "title": "零钱兑换", "difficulty": 2, "tags": []string{"动态规划", "背包"},
				"archetype": "standard", "brute_max_n": 12, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n给定 m 种硬币面额和总金额 amount，求凑成 amount 的最少硬币数（凑不出输出 -1）。",
				"input_format": "m amount; m coins", "output_format": "min coins or -1", "constraints": "amount<=1e4", "edge_rules": "amount=0->0",
			},
			brutePy: `import sys
from functools import lru_cache
d = list(map(int, sys.stdin.read().split()))
m, amt = d[0], d[1]
coins = sorted(set(d[2:2+m]))
INF = 10**9
@lru_cache(None)
def dfs(rem):
    if rem == 0: return 0
    if rem < 0: return INF
    best = INF
    for c in coins:
        v = dfs(rem - c) + 1
        if v < best: best = v
    return best
ans = dfs(amt)
print(-1 if ans >= INF else ans)
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, amt int
	if _, err := fmt.Fscan(in, &m, &amt); err != nil { return }
	coins := make([]int, m)
	for i := 0; i < m; i++ { fmt.Fscan(in, &coins[i]) }
	const inf = 1 << 30
	dp := make([]int, amt+1)
	for i := 1; i <= amt; i++ { dp[i] = inf }
	for _, c := range coins {
		for x := c; x <= amt; x++ {
			if dp[x-c]+1 < dp[x] { dp[x] = dp[x-c] + 1 }
		}
	}
	if dp[amt] >= inf { fmt.Println(-1) } else { fmt.Println(dp[amt]) }
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, amt int
	if _, err := fmt.Fscan(in, &m, &amt); err != nil { return }
	c := make([]int, m)
	for i := 0; i < m; i++ { fmt.Fscan(in, &c[i]) }
	dp := make([]int, amt+1)
	for i := 1; i <= amt; i++ { dp[i] = amt + 1 }
	for x := 1; x <= amt; x++ {
		for _, v := range c {
			if v <= x && dp[x-v]+1 < dp[x] { dp[x] = dp[x-v] + 1 }
		}
	}
	if dp[amt] > amt { fmt.Println(-1) } else { fmt.Println(dp[amt]) }
}
`,
			samples: []string{"3 11\n1 2 5\n", "1 3\n2\n"},
			edges:   []string{"1 0\n1\n", "3 6\n1 3 4\n"},
			generatorPy: `import random, sys
mode, s = sys.stdin.read().split()
r = random.Random(int(s))
if mode == "small":
    m = r.randint(2, 4); amt = r.randint(5, 18)
    coins = r.sample(range(1, 10), m)
else:
    m = 10; amt = 8000
    coins = r.sample(range(1, 50), m)
print(m, amt)
print(" ".join(map(str, coins)))
`,
		},
		// 9. n-queens (multi_answer + backtracking)
		{
			slug: "n-queens",
			contract: map[string]any{
				"slug": "n-queens", "title": "N 皇后", "difficulty": 3, "tags": []string{"回溯"},
				"archetype": "multi_answer", "brute_max_n": 6, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n求 N 皇后全部解，每行输出 0-based 列下标 $c_0..c_{n-1}$，按字典序升序，无解输出 `EMPTY`。",
				"input_format": "n", "output_format": "solutions or EMPTY", "constraints": "1<=n<=9", "edge_rules": "n=2,3->EMPTY",
			},
			brutePy: `import itertools, sys
n = int(sys.stdin.read().strip())
res = []
for p in itertools.permutations(range(n)):
    if len({r+c for r,c in enumerate(p)}) == n and len({r-c for r,c in enumerate(p)}) == n:
        res.append(" ".join(map(str, p)))
print("\n".join(res) if res else "EMPTY")
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "os"; "strconv"; "strings")
func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil { return }
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	cols := make([]bool, n)
	d1 := make([]bool, 2*n)
	d2 := make([]bool, 2*n)
	cur := make([]string, n)
	cnt := 0
	var dfs func(int)
	dfs = func(r int) {
		if r == n { fmt.Fprintln(out, strings.Join(cur, " ")); cnt++; return }
		for c := 0; c < n; c++ {
			if cols[c] || d1[r+c] || d2[r-c+n] { continue }
			cols[c], d1[r+c], d2[r-c+n] = true, true, true
			cur[r] = strconv.Itoa(c)
			dfs(r + 1)
			cols[c], d1[r+c], d2[r-c+n] = false, false, false
		}
	}
	dfs(0)
	if cnt == 0 { fmt.Fprintln(out, "EMPTY") }
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os")
func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil { return }
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()
	pos := make([]int, n)
	found := false
	var bt func(r, col, d1, d2 int)
	bt = func(r, col, d1, d2 int) {
		if r == n {
			found = true
			for i := 0; i < n; i++ { if i > 0 { fmt.Fprint(out, " ") }; fmt.Fprint(out, pos[i]) }
			fmt.Fprintln(out)
			return
		}
		for c := 0; c < n; c++ {
			b := 1 << c
			if (col&b) != 0 || (d1&(1<<(r+c))) != 0 || (d2&(1<<(r-c+n))) != 0 { continue }
			pos[r] = c
			bt(r+1, col|b, d1|(1<<(r+c)), d2|(1<<(r-c+n)))
		}
	}
	bt(0, 0, 0, 0)
	if !found { fmt.Fprintln(out, "EMPTY") }
}
`,
			samples: []string{"4\n", "1\n"},
			edges:   []string{"2\n", "3\n"},
			generatorPy: `import sys
mode, s = sys.stdin.read().split()
seed = int(s)
if mode == "small":
    print([4, 5, 6, 3][(seed-1) % 4])
else:
    print(8 if seed == 1 else 9)
`,
		},
		// 10. median-of-two-sorted-arrays (float)
		{
			slug: "median-of-two-sorted-arrays",
			contract: map[string]any{
				"slug": "median-of-two-sorted-arrays", "title": "寻找两个正序数组的中位数", "difficulty": 3, "tags": []string{"二分查找", "分治"},
				"archetype": "float", "brute_max_n": 100, "time_limit_ms": 2000, "memory_limit_kb": 65536,
				"statement_md": "## 题目描述\n给定两个升序数组（至少一个非空），输出合并后的中位数，保留 1 位小数 `%.1f`。",
				"input_format": "m n; a; b", "output_format": "%.1f", "constraints": "m+n<=2e5", "edge_rules": "one empty",
			},
			brutePy: `import sys
d = list(map(int, sys.stdin.read().split()))
m, n = d[0], d[1]
arr = sorted(d[2:2+m] + d[2+m:2+m+n])
k = len(arr)
ans = arr[k//2] if k % 2 == 1 else (arr[k//2-1] + arr[k//2]) / 2.0
print(f"{ans:.1f}")
`,
			optimalGo: `package main
import ("bufio"; "fmt"; "math"; "os")
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil { return }
	a := make([]int, m); b := make([]int, n)
	for i := 0; i < m; i++ { fmt.Fscan(in, &a[i]) }
	for i := 0; i < n; i++ { fmt.Fscan(in, &b[i]) }
	if m > n { a, b = b, a; m, n = n, m }
	lo, hi, half := 0, m, (m+n+1)/2
	for lo <= hi {
		i := (lo + hi) / 2
		j := half - i
		aL, aR := math.MinInt, math.MaxInt
		bL, bR := math.MinInt, math.MaxInt
		if i > 0 { aL = a[i-1] }
		if i < m { aR = a[i] }
		if j > 0 { bL = b[j-1] }
		if j < n { bR = b[j] }
		if aL <= bR && bL <= aR {
			maxL := aL; if bL > maxL { maxL = bL }
			if (m+n)%2 == 1 { fmt.Printf("%.1f\n", float64(maxL)); return }
			minR := aR; if bR < minR { minR = bR }
			fmt.Printf("%.1f\n", float64(maxL+minR)/2.0); return
		} else if aL > bR { hi = i - 1 } else { lo = i + 1 }
	}
}
`,
			blindGo: `package main
import ("bufio"; "fmt"; "os")
func kth(a, b []int, k int) int {
	for {
		if len(a) == 0 { return b[k-1] }
		if len(b) == 0 { return a[k-1] }
		if k == 1 { if a[0] < b[0] { return a[0] }; return b[0] }
		i := k / 2; if i > len(a) { i = len(a) }
		j := k / 2; if j > len(b) { j = len(b) }
		if a[i-1] <= b[j-1] { a = a[i:]; k -= i } else { b = b[j:]; k -= j }
	}
}
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	var m, n int
	if _, err := fmt.Fscan(in, &m, &n); err != nil { return }
	a := make([]int, m); b := make([]int, n)
	for i := 0; i < m; i++ { fmt.Fscan(in, &a[i]) }
	for i := 0; i < n; i++ { fmt.Fscan(in, &b[i]) }
	tot := m + n
	if tot%2 == 1 { fmt.Printf("%.1f\n", float64(kth(a, b, tot/2+1))) } else {
		fmt.Printf("%.1f\n", float64(kth(a, b, tot/2)+kth(a, b, tot/2+1))/2.0)
	}
}
`,
			samples: []string{"2 1\n1 3\n2\n", "2 2\n1 2\n3 4\n"},
			edges:   []string{"0 1\n5\n", "2 0\n-5 -1\n"},
			generatorPy: `import random, sys
mode, s = sys.stdin.read().split()
r = random.Random(int(s))
m = r.randint(1, 30) if mode == "small" else 2000
n = r.randint(1, 30) if mode == "small" else 2000
a = sorted(r.randint(-10000, 10000) for _ in range(m))
b = sorted(r.randint(-10000, 10000) for _ in range(n))
print(m, n)
print(" ".join(map(str, a)))
print(" ".join(map(str, b)))
`,
		},
	}
}
