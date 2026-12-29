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

	res, hit := cache.Get(q.Name, q.Type)
	result := "hit"
	if !hit {
		result = "miss"
		key := cacheKey{strings.ToLower(q.Name), q.Type}
		res, err = flight.Do(key, func() (Result, error) {
			if res, ok := cache.Get(q.Name, q.Type); ok {
				return res, nil // someone finished just before us
			}
			log.Printf("resolving %s type %d", q.Name, q.Type)
			res, err := Resolve(q.Name, q.Type)
			if err == nil {
				cache.Set(q.Name, q.Type, res)
			}
			return res, err
		})
		if err != nil {
			log.Println(q.Name, err)
			res = Result{RCode: RCodeServerFailure}
			result = "error"
		}
	}

	metrics.QueryDuration.WithLabelValues(result).Observe(time.Since(start).Seconds())

	return BuildReply(query, q, end, res)
}
