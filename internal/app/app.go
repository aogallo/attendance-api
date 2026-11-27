// Package app explicitly wires application services and HTTP routing.
package app

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/aogallo/attendance-api/internal/apidocs"
	"github.com/aogallo/attendance-api/internal/auth"
	"github.com/aogallo/attendance-api/internal/httpapi"
	"github.com/aogallo/attendance-api/internal/organization"
)

func NewHandler(
	repository organization.Repository,
	tokens auth.TokenVerifier,
	sessions auth.SessionVerifier,
) (http.Handler, error) {
	if repository == nil {
		return nil, errors.New("repository is required")
	}
	authenticator, err := auth.NewAuthenticator(tokens, sessions)
	if err != nil {
		return nil, err
	}
	controller := organization.NewController(
		organization.NewService(repository),
	)
	mux := http.NewServeMux()
	organization.RegisterRoutes(
		mux,
		controller,
		func(next http.Handler) http.Handler {
			return guard(authenticator, next)
		},
	)
	apidocs.RegisterRoutes(mux)
	return mux, nil
}

func guard(tokens auth.TokenVerifier, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("Authorization")
		fields := strings.Fields(r.Header.Get("Authorization"))
		if len(values) != 1 || len(fields) != 2 ||
			!strings.EqualFold(fields[0], "Bearer") {
			httpapi.WriteProblem(w, 401, "unauthenticated", nil)
			return
		}
		principal, err := tokens.Verify(r.Context(), fields[1])
		if err != nil {
			switch {
			case errors.Is(err, auth.ErrUnauthenticated):
				httpapi.WriteProblem(w, 401, "unauthenticated", nil)
			case errors.Is(err, auth.ErrMFARequired):
				httpapi.WriteProblem(w, 403, "mfa_required", nil)
			default:
				httpapi.WriteProblem(w, 503, "dependency_unavailable", nil)
			}
			return
		}
		ctx := organization.WithIdentity(
			r.Context(),
			organization.Identity{
				Issuer:  principal.Issuer,
				Subject: principal.Subject,
			},
		)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// PendingTokenVerifier keeps the local executable non-operational until provider/session
// integration is authorized and implemented in P2. It never accepts a development token.
type PendingTokenVerifier struct{}

func (PendingTokenVerifier) Verify(
	context.Context,
	string,
) (auth.Principal, error) {
	return auth.Principal{}, auth.ErrUnavailable
}

// PendingSessionVerifier is explicitly deny-only, not a default permissive verifier.
type PendingSessionVerifier struct{}

func (PendingSessionVerifier) Verify(context.Context, auth.Principal) error {
	return auth.ErrUnavailable
}
