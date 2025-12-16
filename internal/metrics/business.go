package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	// URLsCreated tracks the total number of URLs created
	URLsCreated = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "url_shortener",
			Subsystem: "business",
			Name:      "urls_created_total",
			Help:      "Total number of URLs created",
		},
		[]string{"custom_code"},
	)

	// URLRedirects tracks the total number of redirects served
	URLRedirects = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "url_shortener",
			Subsystem: "business",
			Name:      "redirects_total",
			Help:      "Total number of redirects served",
		},
		[]string{"source"}, // cache or database
	)

	// RedirectDuration tracks the time taken to process redirect requests
	RedirectDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "url_shortener",
			Subsystem: "business",
			Name:      "redirect_duration_seconds",
			Help:      "Time taken to process redirect requests",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
		},
		[]string{"source", "result"}, // source: cache/database, result: success/error
	)

	// CacheOperations tracks cache operations
	CacheOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "url_shortener",
			Subsystem: "cache",
			Name:      "operations_total",
			Help:      "Total cache operations",
		},
		[]string{"operation", "result"}, // get/set, hit/miss/error
	)
)

func init() {
	// Register business metrics with Prometheus
	prometheus.MustRegister(URLsCreated, URLRedirects, RedirectDuration, CacheOperations)
}
