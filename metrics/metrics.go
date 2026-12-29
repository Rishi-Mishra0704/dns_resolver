package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var QueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "dns_query_duration_seconds",
	Help:    "Time to answer a query",
	Buckets: prometheus.ExponentialBuckets(0.00001, 2, 20), // 10µs to about 5s
}, []string{"result"}) // hit, miss or error

func ServeMetrics(addr string) error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	return http.ListenAndServe(addr, mux)
}
