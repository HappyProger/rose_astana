package middleware

import (
	"net/http"
	"strings"

	"github.com/Madoha/gulder.kz/backend/internal/common/auth"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
)

// Access tokens are read from the Authorization header only, never from a
// cookie. Because the browser does not attach them automatically, no
// cross-site request can act on a signed-in user's behalf, which removes CSRF
// from the entire authenticated API. The refresh token does live in a cookie,
// and its endpoint carries its own SameSite and Origin protections.

// RequireAuth rejects anonymous requests and attaches the caller's identity.
func RequireAuth(manager *auth.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := bearerToken(r)
			if err != nil {
				response.Error(w, r, err)
				return
			}

			identity, err := manager.ParseAccess(token)
			if err != nil {
				response.Error(w, r, err)
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), identity)))
		})
	}
}

// RequireAdmin allows only administrators through.
//
// It authenticates as well as authorises rather than assuming RequireAuth ran
// first: a route accidentally mounted with only this middleware still fails
// closed instead of treating every caller as an anonymous admin.
func RequireAdmin(manager *auth.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identity, ok := auth.IdentityFromContext(r.Context())
			if !ok {
				token, err := bearerToken(r)
				if err != nil {
					response.Error(w, r, err)
					return
				}
				if identity, err = manager.ParseAccess(token); err != nil {
					response.Error(w, r, err)
					return
				}
			}

			if !identity.IsAdmin() {
				response.Error(w, r, apperr.Forbidden("administrator access required"))
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), identity)))
		})
	}
}

// OptionalAuth attaches an identity when a valid token is present and lets the
// request through either way.
//
// Used by endpoints that serve guests and signed-in users alike — the cart,
// checkout, review submission. An invalid token is treated as anonymous
// rather than as an error, so an expired session degrades to guest browsing
// instead of a wall of failures.
func OptionalAuth(manager *auth.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := bearerToken(r)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			identity, err := manager.ParseAccess(token)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), identity)))
		})
	}
}

// bearerToken extracts the credential from an Authorization header.
func bearerToken(r *http.Request) (string, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", apperr.Unauthorized("")
	}

	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", apperr.Unauthorized("authorization header must use the Bearer scheme")
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return "", apperr.Unauthorized("authorization header is missing a token")
	}
	return token, nil
}
