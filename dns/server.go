package dns

import (
	"bytes"
	"dns_resolver/metrics"
	"errors"
	"log"
	"net"
	"strings"
	"time"
)

// State shared by all client requests.
var (
	cache  = NewCache()
	flight = newFlightGroup() // joins identical lookups that arrive together
)

// Serve answers DNS queries over UDP on addr, each in its own goroutine. It only returns on error.
func Serve(addr string) error {
	conn, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	log.Println("listening on", addr)

	buf := make([]byte, 512)
	for {
		n, client, err := conn.ReadFrom(buf)
		if errors.Is(err, net.ErrClosed) {
			return err
		}
		if err != nil {
			log.Println("read:", err)
			continue
		}
		packet := bytes.Clone(buf[:n])
		go func() {
			if reply := handle(packet); reply != nil {
				conn.WriteTo(reply, client)
			}
		}()
	}
}

// handle answers one query from the cache or by resolving it. It returns nil if the packet should be ignored.
func handle(query []byte) []byte {
	h, err := ParseHeader(query)
	if err != nil || h.IsReply() || h.QDCount != 1 {
		return nil // junk, ignore it
	}
	q, end, err := ParseQuestion(query)
	if err != nil {
		return nil
	}

	start := time.Now()

	key := cacheKey{strings.ToLower(q.Name), q.Type}
	res, hit, refresh := cache.Get(q.Name, q.Type)
	result := "hit"
	if refresh {
		go flight.Do(key, func() (Result, error) {
			return resolveAndStore(q.Name, q.Type)
		})
	}
	if !hit {
		result = "miss"
		res, err = flight.Do(key, func() (Result, error) {
			if res, ok, _ := cache.Get(q.Name, q.Type); ok {
				return res, nil // someone finished just before us
			}
			return resolveAndStore(q.Name, q.Type)
		})
		if err != nil {
			result = "error"
			if res, hit, _ = cache.Get(q.Name, q.Type); !hit { // no old answer to fall back on
				res = Result{RCode: RCodeServerFailure}
			}
		}
	}

	metrics.QueryDuration.WithLabelValues(result).Observe(time.Since(start).Seconds())

	return BuildReply(query, q, end, res)
}

// resolveAndStore looks a name up and caches the answer, or marks the old one as failed to refresh.
func resolveAndStore(name string, qtype uint16) (Result, error) {
	log.Printf("resolving %s type %d", name, qtype)
	res, err := Resolve(name, qtype)
	if err != nil {
		log.Println("failed:", name, err)
		cache.MarkFailed(name, qtype)
		return res, err
	}
	cache.Set(name, qtype, res)
	return res, nil
}
