package upload

import (
	"github.com/go-chi/chi/v5"

	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
)

// RegisterAdminRoutes mounts the file endpoints.
//
// The upload route raises the body limit for itself only, so the rest of the
// API keeps a tight JSON-sized ceiling.
func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/uploads", func(r chi.Router) {
		r.Get("/", h.List)
		r.With(middleware.BodyLimit(h.MaxBody())).Post("/", h.Upload)
		r.Delete("/{id}", h.Delete)
	})
}
