package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

type responseWriterDelegator struct {
	http.ResponseWriter
	statusCode  int
	wroteStatus bool
}

func (rw *responseWriterDelegator) WriteHeader(statusCode int) {
	rw.wroteStatus = true
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriterDelegator) Write(b []byte) (int, error) {
	if !rw.wroteStatus {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriterDelegator{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r)

		slog.Info("request",
			"request_id", r.Context().Value(RequestIdKey),
			"status_code", rw.statusCode,
			"http_method", r.Method,
			"url", r.URL.String(),
			"duration", time.Since(start).String())
	})
}
