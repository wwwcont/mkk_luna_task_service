package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"sync"
)

var registerOnce sync.Once

var (
	HTTPRequestsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total HTTP requests",
	}, []string{"method", "route", "status"})

	HTTPRequestsByClassTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_by_class_total",
		Help: "Total HTTP requests by status class",
	}, []string{"method", "route", "class"})

	HTTPRequestDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration",
		Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2, 5},
	}, []string{"method", "route"})

	HTTPInFlightRequests = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "http_in_flight_requests",
		Help: "Current number of in-flight requests",
	})

	AppErrorsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "app_errors_total",
		Help: "Application errors",
	}, []string{"layer", "code"})

	DBQueryDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "db_query_duration_seconds",
		Help:    "DB query duration",
		Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2},
	}, []string{"operation"})

	DBQueriesTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "db_queries_total",
		Help: "DB queries total",
	}, []string{"operation", "result"})

	RedisOpsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "redis_ops_total",
		Help: "Redis operations total",
	}, []string{"op", "result"})

	RedisOpDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "redis_op_duration_seconds",
		Help:    "Redis operation duration",
		Buckets: []float64{0.0005, 0.001, 0.002, 0.005, 0.01, 0.05, 0.1},
	}, []string{"op"})
)

func InitMetrics() {
	registerOnce.Do(func() {
		prometheus.MustRegister(
			HTTPRequestsTotal,
			HTTPRequestsByClassTotal,
			HTTPRequestDurationSeconds,
			HTTPInFlightRequests,
			AppErrorsTotal,
			DBQueryDurationSeconds,
			DBQueriesTotal,
			RedisOpsTotal,
			RedisOpDurationSeconds,
		)
	})
}
