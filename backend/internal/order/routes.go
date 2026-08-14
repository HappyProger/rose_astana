package order

import (
	"time"

	"github.com/go-chi/chi/v5"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
)

// Checkout is rate limited on its own budget: it writes stock, sends a
// notification and creates a row, so it is the most expensive public endpoint
// and the most attractive one to spam.
const (
	checkoutAttempts = 10
	checkoutWindow   = 10 * time.Minute
)

func (h *Handler) RegisterPublicRoutes(r chi.Router, manager *authcore.Manager) {
	r.Route("/orders", func(r chi.Router) {
		// OptionalAuth so a signed-in customer's order is linked to their
		// account while guests can still check out.
		r.With(
			middleware.OptionalAuth(manager),
			middleware.RateLimitStrict(checkoutAttempts, checkoutWindow),
		).Post("/", h.Checkout)

		r.With(middleware.RateLimitStrict(20, time.Minute)).Get("/track", h.Track)
	})
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/orders", func(r chi.Router) {
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)
		r.Patch("/{id}/status", h.UpdateStatus)
	})

	r.Route("/dashboard", func(r chi.Router) {
		r.Get("/stats", h.Stats)
		r.Get("/revenue", h.Revenue)
		r.Get("/top-products", h.TopProducts)
	})
}

// RegisterBotRoutes exposes the status change the Telegram buttons invoke. It
// is mounted separately from the admin tree and guarded by the internal bot
// token, because the bot has no admin JWT.
func (h *Handler) RegisterBotRoutes(r chi.Router) {
	r.Route("/orders", func(r chi.Router) {
		r.Patch("/{id}/status", h.UpdateStatus)
	})
}
