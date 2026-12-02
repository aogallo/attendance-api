//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aogallo/attendance-api/internal/app"
	"github.com/aogallo/attendance-api/internal/auth"
	"github.com/aogallo/attendance-api/internal/organization"
	"github.com/aogallo/attendance-api/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

const issuer = "https://local-fixture.invalid/auth/v1"
const subject = "11111111-1111-4111-8111-111111111111"

// These fixtures are test-only; the executable has no token or role bypass.
type tokens struct{}

func (tokens) Verify(_ context.Context, token string) (auth.Principal, error) {
	if token == "password" {
		return auth.Principal{}, auth.ErrMFARequired
	}
	if token == "forged" {
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	sub := subject
	if token == "organization-admin" {
		sub = "22222222-2222-4222-8222-222222222222"
	}
	return auth.Principal{Issuer: issuer, Subject: sub, SessionID: token}, nil
}

type sessions struct{}

func (sessions) Verify(_ context.Context, p auth.Principal) error {
	if p.SessionID == "expired" || p.SessionID == "revoked" {
		return auth.ErrUnauthenticated
	}
	return nil
}
func TestOrganizationHTTPPersistence(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TEST_DATABASE_URL required; use make test-integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var database string
	if err = pool.QueryRow(ctx, "SELECT current_database()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	if database != "attendance_test" {
		t.Fatal("refusing non-test database")
	}
	// The test owns a fresh migrated DB. Never truncate or clean an existing database.
	var preexisting int
	if err = pool.QueryRow(ctx, "SELECT count(*) FROM administrative_identities").Scan(&preexisting); err != nil {
		t.Fatal(err)
	}
	if preexisting != 0 {
		t.Fatal("fixture database must be fresh")
	}
	_, err = pool.Exec(ctx, `INSERT INTO administrative_identities(id,issuer,subject) VALUES
 ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',$1,$2),
 ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',$1,'22222222-2222-4222-8222-222222222222')`, issuer, subject)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO platform_administrators(identity_id) VALUES('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa')`)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := app.NewHandler(postgres.NewOrganizationRepository(pool), tokens{}, sessions{})
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func() string {
		t.Helper()
		var state string
		err := pool.QueryRow(ctx, `SELECT json_build_array(
   (SELECT coalesce(json_agg(row_to_json(i) ORDER BY id),'[]') FROM administrative_identities i),
   (SELECT coalesce(json_agg(row_to_json(p) ORDER BY identity_id),'[]') FROM platform_administrators p),
   (SELECT coalesce(json_agg(row_to_json(o) ORDER BY id),'[]') FROM organizations o))::text`).Scan(&state)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	request := func(body, token string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/organizations", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("status=%d want=%d body=%s", w.Code, status, w.Body.String())
		}
		return w
	}
	const valid = `{"name":" Colegio ","initialAdministratorEmail":" Nonexistent+tag@EXAMPLE.COM "}`
	for _, tt := range []struct {
		name, body, token string
		status            int
	}{
		{"missing name", `{"initialAdministratorEmail":"a@example.com"}`, "platform", 422},
		{"NUL name", `{"name":"A\u0000B","initialAdministratorEmail":"a@example.com"}`, "platform", 422},
		{"missing email", `{"name":"School"}`, "platform", 422},
		{"anonymous", valid, "", 401},
		{"password only", valid, "password", 403},
		{"forged", valid, "forged", 401},
		{"organization scope", valid, "organization-admin", 403},
		{"expired session", valid, "expired", 401},
		{"revoked session", valid, "revoked", 401},
		{"claimed role", `{"name":"X","initialAdministratorEmail":"a@example.com","role":"platform_administrator"}`, "platform", 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := snapshot()
			request(tt.body, tt.token, tt.status)
			if after := snapshot(); after != before {
				t.Fatalf("rejected request changed state\nbefore=%s\nafter=%s", before, after)
			}
		})
	}
	w := request(valid, "platform", 201)
	var result organization.Organization
	if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Name != "Colegio" || result.InitialAdministratorEmail != "Nonexistent+tag@example.com" || result.AttendanceConfiguration != nil || result.CreatedAt.IsZero() {
		t.Fatalf("result=%+v", result)
	}
	var creator string
	var created, updated time.Time
	if err = pool.QueryRow(ctx, "SELECT created_by,created_at,updated_at FROM organizations WHERE id=$1", result.ID).Scan(&creator, &created, &updated); err != nil {
		t.Fatal(err)
	}
	if creator != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" || !created.Equal(updated) || !created.Equal(result.CreatedAt) {
		t.Fatal("creator/timestamps mismatch")
	}
	var identities, roles, count int
	if err = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM administrative_identities),(SELECT count(*) FROM platform_administrators),(SELECT count(*) FROM organizations)`).Scan(&identities, &roles, &count); err != nil {
		t.Fatal(err)
	}
	if identities != 2 || roles != 1 || count != 1 {
		t.Fatalf("unexpected side effects: %d/%d/%d", identities, roles, count)
	}
	// No name/email uniqueness rule or idempotency promise was approved.
	again := request(valid, "platform", 201)
	if strings.Contains(again.Body.String(), result.ID) {
		t.Fatal("duplicate POST reused id")
	}
	if _, err = pool.Exec(ctx, "DELETE FROM platform_administrators"); err != nil {
		t.Fatal(err)
	}
	before := snapshot()
	request(valid, "platform", 403)
	if snapshot() != before {
		t.Fatal("revoked assignment allowed mutation")
	}
	var tables string
	if err = pool.QueryRow(ctx, `SELECT string_agg(tablename,',' ORDER BY tablename) FROM pg_tables WHERE schemaname='public' AND tablename<>'flyway_schema_history'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != "administrative_identities,organizations,platform_administrators" {
		t.Fatal(fmt.Sprintf("unrequested tables: %s", tables))
	}
}
