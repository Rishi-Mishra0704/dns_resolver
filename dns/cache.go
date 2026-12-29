package dns

import (
	"slices"
	"strings"
	"sync"
	"time"
)

const maxCacheTTL = 86400 // never keep anything longer than a day

type cacheKey struct {
	name  string
	qtype uint16
}

type cacheEntry struct {
	res     Result
	stored  time.Time
	expires time.Time
}

type Cache struct {
	mu      sync.RWMutex
	entries map[cacheKey]cacheEntry
}

func NewCache() *Cache {
	return &Cache{entries: make(map[cacheKey]cacheEntry)}
}

func (c *Cache) Get(name string, qtype uint16) (Result, bool) {
	c.mu.RLock()
	e, ok := c.entries[cacheKey{strings.ToLower(name), qtype}]
	c.mu.RUnlock()

	now := time.Now()
	if !ok || !now.Before(e.expires) {
		return Result{}, false
	}

	// count the TTLs down by how long we've had it
	age := uint32(now.Sub(e.stored).Seconds())
	res := e.res
	res.TTL -= age
	res.Records = slices.Clone(e.res.Records)
	for i := range res.Records {
		res.Records[i].TTL -= age
	}
	return res, true
}

func (c *Cache) Set(name string, qtype uint16, res Result) {
	if res.TTL == 0 {
		return
	}
	res.TTL = min(res.TTL, maxCacheTTL)
	now := time.Now()

	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey{strings.ToLower(name), qtype}] = cacheEntry{
		res:     res,
		stored:  now,
		expires: now.Add(time.Duration(res.TTL) * time.Second),
	}
}
