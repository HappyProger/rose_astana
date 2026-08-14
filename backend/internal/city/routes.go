package city

import "github.com/go-chi/chi/v5"

// RegisterPublicRoutes mounts the storefront endpoints.
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/cities", h.List)
}

// RegisterAdminRoutes mounts the management endpoints.
//
// The caller supplies a router that already carries the admin guard, so this
// feature cannot accidentally publish a write endpoint without it.
func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	// No POST and no DELETE: the city list is reference data from a migration,
	// and the panel only toggles visibility and order.
	r.Route("/cities", func(r chi.Router) {
		r.Get("/", h.ListAdmin)
		r.Put("/{id}", h.Update)
	})
}
