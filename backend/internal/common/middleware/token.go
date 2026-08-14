package middleware

import (
	"crypto/subtle"
	"net/http"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
)

// RequireInternalToken guards routes only the bot process may call.
//
// The credential is a shared secret configured on both sides under
// BOT_INTERNAL_TOKEN, carried in a dedicated header. It is deliberately not a
// browser credential: the header is not a CORS-safelisted one, so a cross-site
// request cannot set it, and the comparison is constant-time against a fixed
// secret. An empty configured token fails closed — the route simply never
// accepts a call.
func RequireInternalToken(token, header string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get(header)
			if token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
				response.Error(w, r, apperr.Unauthorized(""))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
