package httpapi_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aogallo/attendance-api/internal/httpapi"
)

func TestRequestLoggingExcludesSecrets(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/organizations", func(w http.ResponseWriter, r *http.Request) { httpapi.WriteProblem(w, 401, "unauthenticated", nil) })
	handler := httpapi.WithRequestLogging(logger, mux)
	req := httptest.NewRequest("POST", "/api/v1/organizations?token=query-secret", strings.NewReader(`{"password":"body-secret"}`))
	req.Header.Set("Authorization", "Bearer token-secret")
	req.Header.Set("X-Request-ID", "client-secret")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	id := w.Header().Get("X-Request-ID")
	if len(id) != 32 || id == "client-secret" {
		t.Fatalf("request id=%q", id)
	}
	if strings.Contains(logs.String(), "secret") {
		t.Fatalf("leaked data: %s", logs.String())
	}
	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["operation"] != "POST /api/v1/organizations" || entry["request_id"] != id || entry["status"] != float64(401) || entry["level"] != "INFO" || entry["time"] == nil {
		t.Fatalf("entry=%v", entry)
	}
}
