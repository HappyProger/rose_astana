package auth

import (
	"time"

	"github.com/go-chi/chi/v5"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
)

// Credential endpoints get their own tight budget on top of the global rate
// limit. Ten attempts per minute is generous for a person typing a password
// and useless for credential stuffing.
const (
	credentialAttempts = 10
	credentialWindow   = time.Minute
)

// RegisterRoutes mounts the auth feature under the router it is given.
//
// The feature owns its own routing, so adding an endpoint never means editing
// a central route table that every other feature also touches.
func (h *Handler) RegisterRoutes(r chi.Router, manager *authcore.Manager) {
	r.Route("/auth", func(r chi.Router) {
		// Public, and rate limited per IP and endpoint.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RateLimitStrict(credentialAttempts, credentialWindow))

			r.Post("/register", h.Register)
			r.Post("/login", h.Login)
			r.Post("/refresh", h.Refresh)
		})

		// Logout only needs the cookie, so it stays outside the authenticated
		// group: an expired access token must not stop someone signing out.
		r.Post("/logout", h.Logout)

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(manager))

			r.Get("/me", h.Me)
			r.Patch("/me", h.UpdateProfile)
			r.Put("/password", h.ChangePassword)
			r.Post("/logout-all", h.LogoutAll)
		})
	})
}
