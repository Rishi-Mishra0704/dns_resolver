// Package metrics holds the Prometheus metrics and the HTTP server that exposes them.
package metrics

import (
	"net/http"
	"net/http/pprof"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// QueryDuration records how long queries take to answer, labelled by result.
var QueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "dns_query_duration_seconds",
	Help:    "Time to answer a query",
	Buckets: prometheus.ExponentialBuckets(0.00001, 2, 20), // 10µs to about 5s
}, []string{"result"}) // hit, miss or error

// ServeMetrics serves /metrics over HTTP on addr. It only returns on error.
func ServeMetrics(addr string) error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	return http.ListenAndServe(addr, mux)
}
