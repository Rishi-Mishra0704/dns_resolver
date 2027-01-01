package server

import (
	"dns_resolver/resolver"
	"sync"
)

// call is one lookup in progress. res and err may only be read after done is closed.
type call struct {
	done chan struct{} // closed when the answer is ready
	res  resolver.Result
	err  error
}

// flightGroup makes sure only one lookup runs at a time for each key.
type flightGroup struct {
	mu    sync.Mutex
	calls map[cacheKey]*call // lookups in progress
}

// newFlightGroup returns an empty flightGroup.
func newFlightGroup() *flightGroup {
	return &flightGroup{calls: make(map[cacheKey]*call)}
}

// Do runs lookup, or if one is already running for key, waits and returns that one's result.
func (g *flightGroup) Do(key cacheKey, lookup func() (resolver.Result, error)) (resolver.Result, error) {
	g.mu.Lock()
	if c, ok := g.calls[key]; ok { // someone's already on it, wait for them
		g.mu.Unlock()
		<-c.done
		return c.res, c.err
	}
	c := &call{done: make(chan struct{})}
	g.calls[key] = c
	g.mu.Unlock()

	c.res, c.err = lookup() // no lock held here

	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	close(c.done) // wakes everyone waiting
	return c.res, c.err
}
