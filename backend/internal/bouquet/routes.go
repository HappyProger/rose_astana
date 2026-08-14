package bouquet

import (
	"time"

	"github.com/go-chi/chi/v5"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
)

// Assembling writes a row and runs a handful of queries, so it gets a tighter
// budget than plain browsing — a script hammering the constructor would
// otherwise fill custom_bouquets with abandoned compositions.
const (
	assembleAttempts = 30
	assembleWindow   = 10 * time.Minute
)

func (h *Handler) RegisterPublicRoutes(r chi.Router, manager *authcore.Manager) {
	r.Route("/bouquet", func(r chi.Router) {
		r.Get("/options", h.Options)

		// OptionalAuth so the assembled bouquet lands in the signed-in
		// customer's cart when there is one, and in a guest cart otherwise.
		r.With(
			middleware.OptionalAuth(manager),
			middleware.RateLimitStrict(assembleAttempts, assembleWindow),
		).Post("/", h.Assemble)
	})
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/flowers", func(r chi.Router) {
		r.Get("/", h.ListFlowers)
		r.Post("/", h.CreateFlower)
		r.Put("/{id}", h.UpdateFlower)
		r.Delete("/{id}", h.DeleteFlower)
	})

	r.Route("/wrappings", func(r chi.Router) {
		r.Get("/", h.ListWrappings)
		r.Post("/", h.CreateWrapping)
		r.Put("/{id}", h.UpdateWrapping)
		r.Delete("/{id}", h.DeleteWrapping)
	})
}
