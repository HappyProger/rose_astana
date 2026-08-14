package middleware

import (
	"net/http"
	"time"

	"github.com/go-chi/httprate"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
)

// Limits are enforced in-process with a sliding window. That is the right
// trade for a single-instance deployment and avoids pulling in Redis purely
// to count requests. Running several replicas would make the effective limit
// per-replica, which is the point at which a shared counter starts to earn
// its keep.

// RateLimit caps requests per client IP across the API.
func RateLimit(requests int, window time.Duration) func(http.Handler) http.Handler {
	return httprate.Limit(
		requests,
		window,
		httprate.WithKeyFuncs(httprate.KeyByRealIP),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			response.Error(w, r, apperr.RateLimited(""))
		}),
	)
}

// RateLimitStrict is for endpoints where a request is expensive or where
// repetition is itself the attack: sign-in and token refresh (credential
// stuffing), review and order submission (spam).
//
// The key includes the endpoint, so exhausting the sign-in budget does not
// also lock the caller out of checkout.
func RateLimitStrict(requests int, window time.Duration) func(http.Handler) http.Handler {
	return httprate.Limit(
		requests,
		window,
		httprate.WithKeyFuncs(httprate.KeyByRealIP, httprate.KeyByEndpoint),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			response.Error(w, r, apperr.RateLimited(
				"too many attempts, please try again in a few minutes"))
		}),
	)
}
