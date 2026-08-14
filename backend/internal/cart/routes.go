package cart

import (
	"github.com/go-chi/chi/v5"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
)

// RegisterRoutes mounts the cart endpoints.
//
// Everything except merge runs under OptionalAuth: guests and signed-in users
// share the same endpoints, and the handler picks the cart owner from
// whichever identification is present.
func (h *Handler) RegisterRoutes(r chi.Router, manager *authcore.Manager) {
	r.Route("/cart", func(r chi.Router) {
		r.Use(middleware.OptionalAuth(manager))

		r.Get("/", h.Get)
		r.Delete("/", h.Clear)
		r.Post("/items", h.AddItem)
		r.Put("/items/{product_id}", h.UpdateItem)
		r.Delete("/items/{product_id}", h.RemoveItem)

		// Assembled bouquets get their own paths rather than sharing the item
		// ones: a bouquet id passed to a product endpoint would silently match
		// nothing, which is a confusing way to learn you used the wrong route.
		r.Put("/bouquets/{bouquet_id}", h.UpdateBouquet)
		r.Delete("/bouquets/{bouquet_id}", h.RemoveBouquet)

		// Merging needs a definite user, so this one requires a token.
		r.With(middleware.RequireAuth(manager)).Post("/merge", h.Merge)
	})
}
