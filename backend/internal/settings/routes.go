package settings

import "github.com/go-chi/chi/v5"

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/settings", h.Public)
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/settings", func(r chi.Router) {
		r.Get("/", h.List)
		r.Put("/{key}", h.Update)
	})
}
