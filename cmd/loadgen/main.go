// Command loadgen sends DNS queries to a server at a steady rate and prints how fast it answers.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"slices"
	"sync"
	"time"

	"dns_resolver/dns"
)

// names are the names queried, in turn.
var names = []string{
	"www.github.com", "www.google.com", "en.wikipedia.org",
	"www.cloudflare.com", "www.reddit.com", "go.dev",
}

// job is one query for a worker to send.
type job struct {
	name string
	at   time.Time // when it should have been sent
}

// main warms the server's cache, runs the load, and prints the totals and latencies.
func main() {
	addr := flag.String("addr", "127.0.0.1:53", "server to test")
	qps := flag.Int("qps", 1000, "queries per second")
	length := flag.Duration("d", time.Minute, "how long to run")
	workers := flag.Int("workers", 64, "sockets to use")
	flag.Parse()

	// warm the cache, so the load stays on our server
	for _, name := range names {
		query, err := dns.BuildQuery(1, name, dns.TypeA)
		if err != nil {
			log.Fatal(err)
		}
		for range 3 {
			if _, err = dns.SendQuery(*addr, query); err == nil {
				break
			}
		}
		if err != nil {
			log.Fatalf("warming %s: %v", name, err)
		}
	}
	log.Printf("cache warm, sending %d qps for %s", *qps, *length)

	jobs := make(chan job, *qps)
	var mu sync.Mutex
	var took []time.Duration
	failed := 0

	var wg sync.WaitGroup
	for range *workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mine, bad := work(*addr, jobs)
			mu.Lock()
			took = append(took, mine...)
			failed += bad
			mu.Unlock()
		}()
	}

	// send in small batches every 10ms, one tick per query is too fine for Windows
	const tick = 10 * time.Millisecond
	begin := time.Now()
	sent := 0
	slept := begin // when we last went to sleep
	for time.Since(begin) < *length {
		now := time.Now()
		due := int(now.Sub(begin).Seconds() * float64(*qps))
		for ; sent < due; sent++ {
			// a full queue held this one up: count from when it was due.
			// otherwise we were only asleep, and that isn't the server's fault
			at := begin.Add(time.Duration(float64(sent) / float64(*qps) * float64(time.Second)))
			if at.After(slept) {
				at = now
			}
			jobs <- job{names[sent%len(names)], at}
		}
		slept = time.Now()
		time.Sleep(tick)
	}
	close(jobs)
	wg.Wait()

	if len(took) == 0 {
		log.Fatal("no replies at all")
	}
	slices.Sort(took)
	p := func(q float64) time.Duration { return took[int(q*float64(len(took)-1))] }
	fmt.Printf("sent %d  ok %d  failed %d\n", sent, len(took), failed)
	fmt.Printf("qps  %.0f\n", float64(len(took))/time.Since(begin).Seconds())
	fmt.Printf("p50  %s\np99  %s\nmax  %s\n", p(0.5), p(0.99), took[len(took)-1])
}

// work sends jobs over its own socket, one at a time, until the channel closes.
// It returns the latency of each good reply and the number of failures.
func work(addr string, jobs <-chan job) (took []time.Duration, failed int) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	buf := make([]byte, 512)
	for j := range jobs {
		id := uint16(rand.Uint32())
		conn.SetDeadline(time.Now().Add(time.Second))
		query, err := dns.BuildQuery(id, j.name, dns.TypeA)
		if err != nil {
			failed++
			continue
		}
		if _, err := conn.Write(query); err != nil {
			failed++
			continue
		}
		if !waitFor(conn, buf, id) {
			failed++
			continue
		}
		took = append(took, time.Since(j.at))
	}
	return took, failed
}

// waitFor reads until the reply with this id arrives, skipping late replies to older queries.
// It returns false on a read error, a timeout, or a reply that isn't RCodeOK.
func waitFor(conn net.Conn, buf []byte, id uint16) bool {
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return false
		}
		if n >= dns.HeaderSize && binary.BigEndian.Uint16(buf) == id {
			h, err := dns.ParseHeader(buf[:n])
			return err == nil && h.RCode() == dns.RCodeOK
		}
	}
}
