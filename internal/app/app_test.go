package app_test

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/aogallo/attendance-api/internal/app"
	"github.com/aogallo/attendance-api/internal/auth"
	"github.com/aogallo/attendance-api/internal/organization"
)

type verifier struct {
	err   error
	calls int
}

func (v *verifier) Verify(_ context.Context, token string) (auth.Principal, error) {
	v.calls++
	if token != "valid" && v.err == nil {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	return auth.Principal{Issuer: "issuer", Subject: "subject", SessionID: "session"}, v.err
}

type sessions struct {
	err   error
	calls int
}

func (s *sessions) Verify(context.Context, auth.Principal) error { s.calls++; return s.err }

type repository struct {
	calls    int
	identity organization.Identity
}

func (r *repository) Create(_ context.Context, identity organization.Identity, _, _ string) (organization.Organization, error) {
	r.calls++
	r.identity = identity
	return organization.Organization{}, organization.ErrForbidden
}
func TestAdministrativeGuards(t *testing.T) {
	for _, tt := range []struct {
		name, authorization  string
		tokenErr, sessionErr error
		status, calls        int
	}{
		{"missing bearer", "", nil, nil, 401, 0},
		{"wrong scheme", "Basic valid", nil, nil, 401, 0},
		{"invalid bearer", "Bearer invalid", nil, nil, 401, 0},
		{"password only", "Bearer valid", auth.ErrMFARequired, nil, 403, 0},
		{"key service unavailable", "Bearer valid", auth.ErrUnavailable, nil, 503, 0},
		{"expired session", "Bearer valid", nil, auth.ErrUnauthenticated, 401, 0},
		{"session enforcement unavailable", "Bearer valid", nil, auth.ErrUnavailable, 503, 0},
		{"unexpected verifier error", "Bearer valid", errors.New("secret"), nil, 503, 0},
		{"no platform role", "Bearer valid", nil, nil, 403, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repository{}
			tokens := &verifier{err: tt.tokenErr}
			session := &sessions{err: tt.sessionErr}
			h, err := app.NewHandler(repo, tokens, session)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("POST", "/api/v1/organizations", strings.NewReader(`{"name":"School","initialAdministratorEmail":"a@example.com"}`))
			req.Header.Set("Authorization", tt.authorization)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tt.status || repo.calls != tt.calls || strings.Contains(w.Body.String(), "secret") {
				t.Fatalf("status=%d calls=%d body=%s", w.Code, repo.calls, w.Body.String())
			}
			if tt.calls > 0 && repo.identity != (organization.Identity{Issuer: "issuer", Subject: "subject"}) {
				t.Fatalf("repository identity=%+v", repo.identity)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing no-store")
			}
			if tt.status == 401 && w.Header().Get("WWW-Authenticate") == "" {
				t.Fatal("missing bearer challenge")
			}
		})
	}
}
func TestPendingRuntimeCannotWrite(t *testing.T) {
	repo := &repository{}
	h, err := app.NewHandler(repo, app.PendingTokenVerifier{}, app.PendingSessionVerifier{})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/organizations", strings.NewReader(`{"name":"School","initialAdministratorEmail":"a@example.com"}`))
	req.Header.Set("Authorization", "Bearer any-development-token")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 503 || repo.calls != 0 {
		t.Fatalf("status=%d calls=%d", w.Code, repo.calls)
	}
}

func TestEmbeddedDocumentation(t *testing.T) {
	contract, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	repo, tokens, session := &repository{}, &verifier{}, &sessions{}
	h, err := app.NewHandler(repo, tokens, session)
	if err != nil {
		t.Fatal(err)
	}
	// Documentation must work from the binary, not from the process directory.
	t.Chdir(t.TempDir())
	for _, tt := range []struct{ path, media, content string }{
		{"/docs/", "text/html", "./swagger-initializer.js"},
		{"/docs/swagger-ui.css", "text/css", ".swagger-ui"},
		{"/docs/swagger-ui-bundle.js", "text/javascript", "SwaggerUIBundle"},
		{"/docs/swagger-initializer.js", "text/javascript", "supportedSubmitMethods: []"},
		{"/docs/openapi.yaml", "application/yaml", "openapi: 3.1.0"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tt.path, nil))
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), tt.media) || !strings.Contains(w.Body.String(), tt.content) {
			t.Fatalf("%s status=%d media=%s body prefix=%.100s", tt.path, w.Code, w.Header().Get("Content-Type"), w.Body.String())
		}
		if tt.path == "/docs/openapi.yaml" && !bytes.Equal(w.Body.Bytes(), contract) {
			t.Fatal("served contract differs from source")
		}
		if tt.path == "/docs/" && (strings.Contains(w.Body.String(), "https://") || strings.Contains(w.Body.String(), "http://")) {
			t.Fatal("external UI assets")
		}
		if tt.path == "/docs/swagger-initializer.js" {
			for _, setting := range []string{"tryItOutEnabled: false", "validatorUrl: null", "queryConfigEnabled: false", "./openapi.yaml"} {
				if !strings.Contains(w.Body.String(), setting) {
					t.Fatalf("missing setting %s", setting)
				}
			}
		}
	}
	for _, path := range []string{"/docs/.env", "/docs/not-found.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Fatalf("unexpected docs path %s: %d", path, w.Code)
		}
	}
	if tokens.calls != 0 || session.calls != 0 || repo.calls != 0 {
		t.Fatal("documentation invoked administrative dependencies")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/docs", nil))
	if w.Code != 301 || w.Header().Get("Location") != "/docs/" {
		t.Fatal("missing canonical docs redirect")
	}
}

func TestMandatoryDependencies(t *testing.T) {
	if _, err := app.NewHandler(nil, &verifier{}, &sessions{}); err == nil {
		t.Fatal("nil repository accepted")
	}
	if _, err := app.NewHandler(&repository{}, nil, &sessions{}); err == nil {
		t.Fatal("nil token verifier accepted")
	}
	if _, err := app.NewHandler(&repository{}, &verifier{}, nil); err == nil {
		t.Fatal("nil session verifier accepted")
	}
}
func TestRouteAndMethod(t *testing.T) {
	h, err := app.NewHandler(&repository{}, &verifier{}, &sessions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		method, path string
		status       int
	}{{"GET", "/api/v1/organizations", 405}, {"POST", "/organizations", 404}, {"POST", "/v2/organizations", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
		if w.Code != tt.status {
			t.Fatalf("%s %s: %d", tt.method, tt.path, w.Code)
		}
	}
}
