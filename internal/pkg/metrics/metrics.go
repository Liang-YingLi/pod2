// Package metrics 定义并上报 Prometheus 指标。
package metrics

import (
	"database/sql"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const DefaultAddr = ":9001"

var (
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pod2",
		Subsystem: "http",
		Name:      "requests_total",
		Help:      "Total number of HTTP requests.",
	}, []string{"route", "method", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "pod2",
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Help:      "HTTP request duration in seconds.",
		Buckets:   []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"route", "method"})

	dbQueriesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pod2",
		Subsystem: "db",
		Name:      "queries_total",
		Help:      "Total number of database queries.",
	}, []string{"operation", "result"})

	dbSlowQueriesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pod2",
		Subsystem: "db",
		Name:      "slow_queries_total",
		Help:      "Total number of database queries slower than the configured threshold.",
	}, []string{"operation"})

	dbQueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "pod2",
		Subsystem: "db",
		Name:      "query_duration_seconds",
		Help:      "Database query duration in seconds.",
		Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.2, 0.5, 1, 2, 5},
	}, []string{"operation"})

	jobRunsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "pod2",
		Subsystem: "job",
		Name:      "runs_total",
		Help:      "Total number of background job runs.",
	}, []string{"job_name", "result"})

	jobDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "pod2",
		Subsystem: "job",
		Name:      "duration_seconds",
		Help:      "Background job run duration in seconds.",
		Buckets:   []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5, 10, 30, 60},
	}, []string{"job_name"})

	jobLastSuccess = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "pod2",
		Subsystem: "job",
		Name:      "last_success_timestamp_seconds",
		Help:      "Unix timestamp of the last successful background job run.",
	}, []string{"job_name"})

	dbStatsOnce sync.Once
)

func Serve(addr string) error {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.ListenAndServe()
}

func ObserveHTTP(route, method string, status int, elapsed time.Duration) {
	httpRequestsTotal.WithLabelValues(route, method, strconv.Itoa(status)).Inc()
	httpRequestDuration.WithLabelValues(route, method).Observe(elapsed.Seconds())
}

func ObserveDBQuery(operation string, elapsed time.Duration, failed, slow bool) {
	result := "ok"
	if failed {
		result = "error"
	}
	dbQueriesTotal.WithLabelValues(operation, result).Inc()
	dbQueryDuration.WithLabelValues(operation).Observe(elapsed.Seconds())
	if slow {
		dbSlowQueriesTotal.WithLabelValues(operation).Inc()
	}
}

func ObserveJob(job string, start time.Time, success bool) {
	result := "ok"
	if !success {
		result = "error"
	}
	jobRunsTotal.WithLabelValues(job, result).Inc()
	jobDuration.WithLabelValues(job).Observe(time.Since(start).Seconds())
	if success {
		jobLastSuccess.WithLabelValues(job).SetToCurrentTime()
	}
}

func RegisterDBStats(db *sql.DB) {
	if db == nil {
		return
	}
	dbStatsOnce.Do(func() {
		stats := []struct {
			name  string
			help  string
			value func() float64
		}{
			{
				name:  "connections_open",
				help:  "Number of established database connections, including in-use and idle.",
				value: func() float64 { return float64(db.Stats().OpenConnections) },
			},
			{
				name:  "connections_in_use",
				help:  "Number of database connections currently in use.",
				value: func() float64 { return float64(db.Stats().InUse) },
			},
			{
				name:  "connections_idle",
				help:  "Number of idle database connections.",
				value: func() float64 { return float64(db.Stats().Idle) },
			},
			{
				name:  "connections_max_open",
				help:  "Maximum number of open database connections.",
				value: func() float64 { return float64(db.Stats().MaxOpenConnections) },
			},
		}
		for _, stat := range stats {
			prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
				Namespace: "pod2",
				Subsystem: "db",
				Name:      stat.name,
				Help:      stat.help,
			}, stat.value))
		}
	})
}
