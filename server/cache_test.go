package server

import (
	"dns_resolver/dns"
	"dns_resolver/resolver"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

// These tests run inside synctest, which fakes the clock. time.Sleep returns at once.

const testName = "www.github.com"

func answer(ttl uint32) resolver.Result {
	return resolver.Result{TTL: ttl, Records: []dns.Record{{Name: testName, Type: dns.TypeA, Class: 1, TTL: ttl, Data: []byte{1, 2, 3, 4}}}}
}

func TestCacheCountsTTLDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set(testName, dns.TypeA, answer(60))
		time.Sleep(20 * time.Second)

		res, hit, refresh := c.Get("WWW.GitHub.com", dns.TypeA) // names ignore case
		assert.True(t, hit)
		assert.False(t, refresh)
		assert.Equal(t, uint32(40), res.TTL)
		assert.Equal(t, uint32(40), res.Records[0].TTL)

		_, hit, _ = c.Get(testName, dns.TypeAAAA)
		assert.False(t, hit, "another type is another question")
	})
}

func TestCacheExpires(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set(testName, dns.TypeA, answer(60))
		time.Sleep(60 * time.Second)

		_, hit, _ := c.Get(testName, dns.TypeA)
		assert.False(t, hit, "nobody tried to refresh it, so the old answer isn't allowed")
	})
}

func TestCacheStoresWithinLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set("zero.com", dns.TypeA, answer(0))
		_, hit, _ := c.Get("zero.com", dns.TypeA)
		assert.False(t, hit, "TTL 0 means don't keep it")

		c.Set("long.com", dns.TypeA, answer(7*maxCacheTTL))
		res, _, _ := c.Get("long.com", dns.TypeA)
		assert.Equal(t, uint32(maxCacheTTL), res.TTL)
	})
}

func TestCacheReturnsACopy(t *testing.T) {
	c := NewCache()
	c.Set(testName, dns.TypeA, answer(60))
	res, _, _ := c.Get(testName, dns.TypeA)
	res.Records[0].Name = "changed"

	res, _, _ = c.Get(testName, dns.TypeA)
	assert.Equal(t, testName, res.Records[0].Name)
}

func TestOnlyOneCallerRefreshes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set(testName, dns.TypeA, answer(60))

		time.Sleep(53 * time.Second)
		_, _, refresh := c.Get(testName, dns.TypeA)
		assert.False(t, refresh, "too early")

		time.Sleep(time.Second) // 54s, the last 10%
		var refreshes, misses atomic.Int32
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				_, hit, refresh := c.Get(testName, dns.TypeA)
				if refresh {
					refreshes.Add(1)
				}
				if !hit {
					misses.Add(1)
				}
			})
		}
		wg.Wait()
		assert.Equal(t, int32(1), refreshes.Load())
		assert.Equal(t, int32(0), misses.Load())
	})
}

// A refresh that hangs past the expiry once froze everyone: 288 failed queries and a p99 of 4.6s.
func TestOldAnswerWhileRefreshIsSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set(testName, dns.TypeA, answer(60))

		time.Sleep(54 * time.Second)
		_, _, refresh := c.Get(testName, dns.TypeA)
		assert.True(t, refresh)

		time.Sleep(8 * time.Second) // expired 2s ago, still no word from the refresh
		res, hit, _ := c.Get(testName, dns.TypeA)
		assert.True(t, hit)
		assert.Equal(t, uint32(staleTTL), res.TTL)
	})
}

func TestFailedRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set(testName, dns.TypeA, answer(60))
		time.Sleep(61 * time.Second)
		c.MarkFailed(testName, dns.TypeA)

		res, hit, refresh := c.Get(testName, dns.TypeA)
		assert.True(t, hit)
		assert.True(t, refresh)
		assert.Equal(t, uint32(staleTTL), res.TTL)
		assert.Equal(t, uint32(staleTTL), res.Records[0].TTL)

		time.Sleep(retryEvery - time.Second)
		_, _, refresh = c.Get(testName, dns.TypeA)
		assert.False(t, refresh, "don't hammer a server that's down")
		time.Sleep(time.Second)
		_, _, refresh = c.Get(testName, dns.TypeA)
		assert.True(t, refresh, "but do keep trying")

		time.Sleep(staleFor)
		_, hit, _ = c.Get(testName, dns.TypeA)
		assert.False(t, hit, "an old answer isn't used forever")
	})
}

func TestNewAnswerClearsTheFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache()
		c.Set(testName, dns.TypeA, answer(60))
		c.MarkFailed(testName, dns.TypeA)
		c.Set(testName, dns.TypeA, answer(60))

		time.Sleep(61 * time.Second)
		_, hit, _ := c.Get(testName, dns.TypeA)
		assert.False(t, hit)
	})
}
