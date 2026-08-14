package category

import "github.com/go-chi/chi/v5"

// RegisterPublicRoutes mounts the storefront endpoints.
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Route("/categories", func(r chi.Router) {
		r.Get("/", h.List)
		r.Get("/{slug}", h.GetBySlug)
	})
}

// RegisterAdminRoutes mounts the management endpoints.
//
// The caller supplies a router that already carries the admin guard, so this
// feature cannot accidentally publish a write endpoint without it.
func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/categories", func(r chi.Router) {
		r.Get("/", h.ListAdmin)
		r.Post("/", h.Create)
		r.Get("/{id}", h.GetAdmin)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}
