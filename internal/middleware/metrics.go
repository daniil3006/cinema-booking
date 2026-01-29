package middleware

import (
	"cinema-booking/internal/metrics"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w}

		next.ServeHTTP(rw, r)

		end := time.Since(start).Seconds()

		metrics.HttpRequestsTotal.WithLabelValues(
			r.Method,
			chi.RouteContext(r.Context()).RoutePattern(),
			strconv.Itoa(rw.status)).Inc()

		metrics.HttpRequestsDuration.WithLabelValues(
			r.Method,
			chi.RouteContext(r.Context()).RoutePattern()).Observe(end)
	})
}
