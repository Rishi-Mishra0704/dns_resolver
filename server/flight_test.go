package server

import (
	"dns_resolver/dns"
	"dns_resolver/resolver"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFlightSharesOneLookup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newFlightGroup()
		key := cacheKey{testName, dns.TypeA}
		var lookups, wrong atomic.Int32
		lookup := func() (resolver.Result, error) {
			lookups.Add(1)
			time.Sleep(time.Second)
			return answer(60), nil
		}

		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() {
				if res, err := g.Do(key, lookup); err != nil || res.TTL != 60 {
					wrong.Add(1)
				}
			})
		}
		wg.Wait()
		assert.Equal(t, int32(1), lookups.Load())
		assert.Equal(t, int32(0), wrong.Load())

		g.Do(key, lookup)
		assert.Equal(t, int32(2), lookups.Load(), "once it's done, the next caller looks it up again")
	})
}

func TestFlightKeepsKeysApart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newFlightGroup()
		start := time.Now()
		var wg sync.WaitGroup
		for _, qtype := range []uint16{dns.TypeA, dns.TypeAAAA} {
			wg.Go(func() {
				g.Do(cacheKey{testName, qtype}, func() (resolver.Result, error) {
					time.Sleep(time.Second)
					return resolver.Result{}, nil
				})
			})
		}
		wg.Wait()
		assert.Equal(t, time.Second, time.Since(start), "a slow lookup must not hold up another one")
	})
}

func TestFlightSharesErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newFlightGroup()
		down := errors.New("down")
		var got atomic.Int32
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				_, err := g.Do(cacheKey{testName, dns.TypeA}, func() (resolver.Result, error) {
					time.Sleep(time.Second)
					return resolver.Result{}, down
				})
				if errors.Is(err, down) {
					got.Add(1)
				}
			})
		}
		wg.Wait()
		assert.Equal(t, int32(10), got.Load())
	})
}
