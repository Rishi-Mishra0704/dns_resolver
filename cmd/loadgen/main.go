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

var names = []string{
	"www.github.com", "www.google.com", "en.wikipedia.org",
	"www.cloudflare.com", "www.reddit.com", "go.dev",
}

type job struct {
	name string
	at   time.Time // when it should have been sent
}

func main() {
	addr := flag.String("addr", "127.0.0.1:53", "server to test")
	qps := flag.Int("qps", 1000, "queries per second")
	length := flag.Duration("d", time.Minute, "how long to run")
	workers := flag.Int("workers", 64, "sockets to use")
	flag.Parse()

	// warm the cache, so the load stays on our server
	for _, name := range names {
		var err error
		for range 3 {
			if _, err = dns.SendQuery(*addr, dns.BuildQuery(1, name, dns.TypeA)); err == nil {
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
	for time.Since(begin) < *length {
		due := int(time.Since(begin).Seconds() * float64(*qps))
		for ; sent < due; sent++ {
			jobs <- job{names[sent%len(names)], time.Now()}
		}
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
		if _, err := conn.Write(dns.BuildQuery(id, j.name, dns.TypeA)); err != nil {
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

// waitFor skips late replies to older queries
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
