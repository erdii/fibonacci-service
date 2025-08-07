package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	GeneratedFibonacciNumberCounter = promauto.NewCounter(prometheus.CounterOpts{
		Name: "fibonacci_generated_numbers_total",
		Help: "The total amount of generated fibonacci numbers",
	})
	TotalRequestsCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "fibonacci_requests_total",
			Help: "Total number of fibonacci requests by HTTP code. Code will be 200 on cache hit and 201 on cache miss.",
		},
		[]string{"code"},
	)
	RequestDurations = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "fibonacci_request_durations",
			Help:    "Duration histograms of fibonacci requests by HTTP code. Code will be 200 on cache hit and 201 on cache miss.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"code"},
	)
)
