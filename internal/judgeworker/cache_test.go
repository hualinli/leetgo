package judgeworker

import (
	"fmt"
	"sync"
	"testing"

	"github.com/hualinli/leetgo/internal/judge"
)

func TestCaseCacheLRUEvictionAndPromotion(t *testing.T) {
	// 单条用例估算大小：len("hidden")(6) + len("1")(1) + len("2")(1) + 64 = 72；
	// 加上 versionID("v1")(2) + 64 = 66，每个版本合计 138 字节。
	entry := []judge.TestCase{{Kind: "hidden", Ordinal: 1, Input: "1", Expected: "2"}}
	singleSize := int64(len("v1")+64) + caseSliceBytes(entry)
	cache := NewCaseCache(singleSize * 2)

	cache.Put("v1", entry)
	cache.Put("v2", entry)

	// 命中 v1 后提升为最新访问，继续放入 v3 应淘汰最久未用的 v2。
	if got, ok := cache.Get("v1"); !ok || len(got) != 1 {
		t.Fatalf("expected v1 cache hit, got ok=%t len=%d", ok, len(got))
	}
	cache.Put("v3", entry)

	if _, ok := cache.Get("v2"); ok {
		t.Fatal("expected v2 to be evicted as LRU")
	}
	if _, ok := cache.Get("v1"); !ok {
		t.Fatal("expected v1 to stay cached after promotion")
	}
	if _, ok := cache.Get("v3"); !ok {
		t.Fatal("expected v3 to be cached")
	}

	// 重复写入已存在版本只刷新热度，不重复占用容量也不淘汰其他项。
	cache.Put("v1", entry)
	if _, ok := cache.Get("v3"); !ok {
		t.Fatal("expected duplicate Put on v1 not to evict v3")
	}

	// 单个超大条目直接跳过缓存，且不清空已有缓存项。
	oversized := []judge.TestCase{{Kind: "hidden", Ordinal: 1, Input: string(make([]byte, 512)), Expected: "1"}}
	cache.Put("v-big", oversized)
	if _, ok := cache.Get("v-big"); ok {
		t.Fatal("expected oversized entry not to be cached")
	}
	if _, ok := cache.Get("v1"); !ok {
		t.Fatal("expected oversized Put not to evict existing v1")
	}
	if _, ok := cache.Get("v3"); !ok {
		t.Fatal("expected oversized Put not to evict existing v3")
	}
}

func TestCaseCacheDisabledAndConcurrent(t *testing.T) {
	entry := []judge.TestCase{{Kind: "sample", Ordinal: 1, Input: "1", Expected: "1"}}

	disabled := NewCaseCache(0)
	disabled.Put("v1", entry)
	if _, ok := disabled.Get("v1"); ok {
		t.Fatal("expected disabled cache not to store entries")
	}

	cache := NewCaseCache(DefaultCacheBytes)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 50 {
				key := fmt.Sprintf("v-%d-%d", g%3, i%10)
				cache.Put(key, entry)
				_, _ = cache.Get(key)
			}
		})
	}
	wg.Wait()
}
