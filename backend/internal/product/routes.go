package product

import "github.com/go-chi/chi/v5"

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Route("/products", func(r chi.Router) {
		r.Get("/", h.List)

		// Registered before /{slug} so chi does not treat these literal
		// segments as a product slug.
		r.Get("/featured", h.Featured)
		r.Get("/price-range", h.PriceRange)

		r.Get("/{slug}", h.GetBySlug)
		r.Get("/{slug}/related", h.Related)
	})
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/products", func(r chi.Router) {
		r.Get("/", h.ListAdmin)
		r.Post("/", h.Create)
		r.Get("/{id}", h.GetAdmin)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)

		r.Post("/{id}/images", h.AddImage)
		r.Put("/{id}/images/order", h.ReorderImages)
		r.Delete("/{id}/images/{image_id}", h.DeleteImage)
	})
}
