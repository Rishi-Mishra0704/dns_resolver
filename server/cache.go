package server

import (
	"dns_resolver/resolver"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Cache limits.
const (
	maxCacheTTL = 86400           // never keep anything longer than a day, in seconds
	retryEvery  = 5 * time.Second // wait between refresh attempts
	staleFor    = time.Hour       // how long an expired answer may be used if refreshing fails
	staleTTL    = 30              // TTL given to clients with an expired answer, in seconds
)

// cacheKey identifies a question. The name must be lowercase, since DNS names ignore case.
type cacheKey struct {
	name  string
	qtype uint16
}

// cacheEntry is a cached result and the time span it is good for.
type cacheEntry struct {
	res         resolver.Result
	stored      time.Time
	expires     time.Time
	nextRefresh atomic.Int64 // unix nanoseconds, when the next refresh may start
	failed      atomic.Bool  // true if the last refresh failed
}

// Cache stores lookup results until their TTL runs out. It is safe for concurrent use.
type Cache struct {
	mu      sync.RWMutex
	entries map[cacheKey]*cacheEntry
}

// NewCache returns an empty Cache.
func NewCache() *Cache {
	return &Cache{entries: make(map[cacheKey]*cacheEntry)}
}

// Get returns the cached result with its TTLs reduced by its age. An expired result is only
// returned if refreshing it failed, and for at most staleFor. refresh tells this caller, and
// no other, to refresh the entry.
func (c *Cache) Get(name string, qtype uint16) (res resolver.Result, hit, refresh bool) {
	c.mu.RLock()
	e, ok := c.entries[cacheKey{strings.ToLower(name), qtype}]
	c.mu.RUnlock()
	if !ok {
		return resolver.Result{}, false, false
	}

	now := time.Now()
	expired := !now.Before(e.expires)
	if expired && (!e.failed.Load() || now.After(e.expires.Add(staleFor))) {
		return resolver.Result{}, false, false
	}

	age := uint32(now.Sub(e.stored).Seconds())
	res = e.res
	res.Records = slices.Clone(e.res.Records)
	if expired {
		res.TTL = staleTTL
		for i := range res.Records {
			res.Records[i].TTL = staleTTL
		}
	} else {
		res.TTL -= age
		for i := range res.Records {
			res.Records[i].TTL -= age
		}
	}

	next := e.nextRefresh.Load()
	refresh = now.UnixNano() >= next &&
		e.nextRefresh.CompareAndSwap(next, now.Add(retryEvery).UnixNano())

	if refresh {
		e.failed.Store(true) // until the refresh succeeds, the old answer can be used
	}
	return res, true, refresh
}

// Set stores a result for its TTL, up to maxCacheTTL. A result with TTL 0 is not stored.
func (c *Cache) Set(name string, qtype uint16, res resolver.Result) {
	if res.TTL == 0 {
		return
	}
	res.TTL = min(res.TTL, maxCacheTTL)
	ttl := time.Duration(res.TTL) * time.Second
	// refresh in the last 10%, at least 2s early, but never before the halfway point
	early := min(max(ttl/10, 2*time.Second), ttl/2)
	now := time.Now()

	e := &cacheEntry{res: res, stored: now, expires: now.Add(ttl)}
	e.nextRefresh.Store(now.Add(ttl - early).UnixNano())

	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey{strings.ToLower(name), qtype}] = e
}

// MarkFailed records that a refresh failed, so the old result may be used after it expires.
func (c *Cache) MarkFailed(name string, qtype uint16) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if e, ok := c.entries[cacheKey{strings.ToLower(name), qtype}]; ok {
		e.failed.Store(true)
	}
}
