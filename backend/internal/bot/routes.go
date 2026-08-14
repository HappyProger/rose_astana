package bot

import "github.com/go-chi/chi/v5"

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Route("/bot-subscribers", func(r chi.Router) {
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}
