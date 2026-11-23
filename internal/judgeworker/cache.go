package judgeworker

import (
	"container/list"
	"slices"
	"sync"

	"github.com/hualinli/leetgo/internal/judge"
)

const DefaultCacheBytes int64 = 64 << 20

type cacheEntry struct {
	versionID string
	cases     []judge.TestCase
	size      int64
}

// CaseCache 按不可变 problem_version_id 维护只读测试数据的字节上限 LRU 缓存。
type CaseCache struct {
	mu       sync.Mutex
	maxBytes int64
	used     int64
	order    *list.List
	entries  map[string]*list.Element
}

// NewCaseCache 创建按估算字节数淘汰的只读测试用例缓存；maxBytes <= 0 时禁用缓存。
func NewCaseCache(maxBytes int64) *CaseCache {
	return &CaseCache{
		maxBytes: maxBytes,
		order:    list.New(),
		entries:  make(map[string]*list.Element),
	}
}

func (c *CaseCache) Get(versionID string) ([]judge.TestCase, bool) {
	if c == nil || c.maxBytes <= 0 {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.entries[versionID]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(elem)
	return elem.Value.(*cacheEntry).cases, true
}

func (c *CaseCache) Put(versionID string, cases []judge.TestCase) {
	if c == nil || c.maxBytes <= 0 {
		return
	}
	size := int64(len(versionID)+64) + caseSliceBytes(cases)
	if size > c.maxBytes {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.entries[versionID]; ok {
		c.order.MoveToFront(elem)
		return
	}

	entry := &cacheEntry{
		versionID: versionID,
		cases:     slices.Clone(cases),
		size:      size,
	}
	elem := c.order.PushFront(entry)
	c.entries[versionID] = elem
	c.used += size

	for c.used > c.maxBytes {
		tail := c.order.Back()
		if tail == nil {
			break
		}
		c.order.Remove(tail)
		evicted := tail.Value.(*cacheEntry)
		delete(c.entries, evicted.versionID)
		c.used -= evicted.size
	}
}

func caseSliceBytes(cases []judge.TestCase) int64 {
	var total int64
	for _, tc := range cases {
		total += int64(len(tc.Kind)+len(tc.Input)+len(tc.Expected)) + 64
	}
	return total
}
