package dns

import "sync"

type call struct {
	done chan struct{} // closed when the answer is ready
	res  Result
	err  error
}

type flightGroup struct {
	mu    sync.Mutex
	calls map[cacheKey]*call
}

func newFlightGroup() *flightGroup {
	return &flightGroup{calls: make(map[cacheKey]*call)}
}

func (g *flightGroup) Do(key cacheKey, lookup func() (Result, error)) (Result, error) {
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
