package review

import (
	"time"

	"github.com/go-chi/chi/v5"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
)

// Review submission is a spam target, so it gets a tight budget of its own.
const (
	submitAttempts = 5
	submitWindow   = time.Hour
)

func (h *Handler) RegisterPublicRoutes(r chi.Router, manager *authcore.Manager) {
	r.Route("/reviews", func(r chi.Router) {
		r.Get("/", h.List)

		// OptionalAuth links the review to an account when one is signed in,
		// without requiring it — most customers order as guests.
		r.With(
			middleware.OptionalAuth(manager),
			middleware.RateLimitStrict(submitAttempts, submitWindow),
		).Post("/", h.Create)
	})

	// Product-scoped reads live under the product path, where the frontend
	// naturally looks for them.
	r.Get("/products/{slug}/reviews", h.ListForProduct)
	r.Get("/products/{slug}/reviews/breakdown", h.Breakdown)
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/reviews", func(r chi.Router) {
		r.Get("/", h.ListAdmin)
		r.Patch("/{id}/approve", h.SetApproved)
		r.Delete("/{id}", h.Delete)
	})
}
