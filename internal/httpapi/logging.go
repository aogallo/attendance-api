package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
)

// WithRequestLogging generates request correlation server-side and never logs
// request headers, bodies, query strings, provider errors or raw unrecognized paths.
func WithRequestLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw [16]byte
		_, _ = rand.Read(raw[:])
		id := hex.EncodeToString(raw[:])
		w.Header().Set("X-Request-ID", id)
		recorder := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		operation := r.Pattern
		if operation == "" {
			operation = "unmatched"
		}
		status := recorder.status
		if status == 0 {
			status = 200
		}
		logger.Info("HTTP request", "operation", operation, "request_id", id, "status", status)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(body)
}
