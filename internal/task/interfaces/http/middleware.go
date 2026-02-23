package http

import (
	"net/http"
	"strconv"
	"time"

	"task-service/internal/observability"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	bytes      int
}

func newResponseRecorder(w http.ResponseWriter) *responseRecorder {
	return &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rw *responseRecorder) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseRecorder) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

func ObservabilityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := newResponseRecorder(w)
		observability.HTTPInFlightRequests.Inc()
		defer observability.HTTPInFlightRequests.Dec()

		next.ServeHTTP(rw, r)

		route := r.URL.Path
		if rc := chi.RouteContext(r.Context()); rc != nil {
			if rp := rc.RoutePattern(); rp != "" {
				route = rp
			}
		}

		status := strconv.Itoa(rw.statusCode)
		statusClass := strconv.Itoa(rw.statusCode/100) + "xx"
		observability.HTTPRequestsTotal.WithLabelValues(r.Method, route, status).Inc()
		observability.HTTPRequestsByClassTotal.WithLabelValues(r.Method, route, statusClass).Inc()
		observability.HTTPRequestDurationSeconds.WithLabelValues(r.Method, route).Observe(time.Since(start).Seconds())
		if rw.statusCode >= http.StatusBadRequest {
			observability.AppErrorsTotal.WithLabelValues("http", status).Inc()
		}

		requestID := RequestIDFromContext(r.Context())
		testRunID := r.Header.Get("X-Test-Run")
		userID, hasUser := UserIDFromContext(r.Context())
		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("test_run", testRunID),
			zap.String("method", r.Method),
			zap.String("route", route),
			zap.Int("status", rw.statusCode),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			zap.String("remote_addr", r.RemoteAddr),
			zap.String("user_agent", r.UserAgent()),
		}
		if hasUser {
			fields = append(fields, zap.Int64("user_id", userID))
		}

		if rw.statusCode >= http.StatusInternalServerError {
			observability.Logger.Error("request failed", fields...)
		} else if rw.statusCode >= http.StatusBadRequest {
			observability.Logger.Warn("request client error", fields...)
		} else {
			observability.Logger.Info("request completed", fields...)
		}
	})
}

func MetricsHandler() http.Handler {
	return promhttp.Handler()
}
