// Package api assembles the HTTP router from the feature modules.
//
// This is the only place that knows the full route map. Each feature still
// owns its own paths through its RegisterRoutes method; this package decides
// where those trees are mounted and which middleware guards them.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/Madoha/gulder.kz/backend/internal/auth"
	"github.com/Madoha/gulder.kz/backend/internal/bot"
	"github.com/Madoha/gulder.kz/backend/internal/bouquet"
	"github.com/Madoha/gulder.kz/backend/internal/cart"
	"github.com/Madoha/gulder.kz/backend/internal/category"
	"github.com/Madoha/gulder.kz/backend/internal/city"
	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/middleware"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/order"
	"github.com/Madoha/gulder.kz/backend/internal/product"
	"github.com/Madoha/gulder.kz/backend/internal/revalidate"
	"github.com/Madoha/gulder.kz/backend/internal/review"
	"github.com/Madoha/gulder.kz/backend/internal/settings"
	"github.com/Madoha/gulder.kz/backend/internal/upload"
)

// jsonBodyLimit is the ceiling for ordinary API requests. File uploads raise
// it for their own route only.
const jsonBodyLimit = 1 << 20 // 1 MiB

// requestTimeout bounds how long any single handler may run. It sits below
// the server's write timeout so a slow handler produces a clean 504 rather
// than a severed connection.
const requestTimeout = 20 * time.Second

// Handlers are the feature entry points the router mounts.
type Handlers struct {
	Auth     *auth.Handler
	Category *category.Handler
	City     *city.Handler
	Product  *product.Handler
	Cart     *cart.Handler
	Order    *order.Handler
	Review   *review.Handler
	Settings *settings.Handler
	Upload   *upload.Handler
	Bouquet  *bouquet.Handler
	Bot      *bot.Handler
}

// Deps is everything the router needs beyond the handlers themselves.
type Deps struct {
	Config      *config.Config
	Logger      *slog.Logger
	TokenMgr    *authcore.Manager
	Health      *HealthHandler
	Revalidate  *revalidate.Client
	Handlers    Handlers
	UploadsRoot string
}

// NewRouter builds the complete HTTP handler.
func NewRouter(deps Deps) http.Handler {
	r := chi.NewRouter()

	// Order matters. RequestID runs first so every later log line and error
	// response can carry it; Recoverer wraps the handlers so a panic anywhere
	// downstream still produces a response.
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestLogger(deps.Logger))
	r.Use(middleware.Recoverer)
	r.Use(middleware.SecureHeaders)
	r.Use(cors.Handler(corsOptions(deps.Config)))
	r.Use(chimw.Compress(5))
	r.Use(chimw.Timeout(requestTimeout))

	// Probes are mounted before the rate limiter: an orchestrator polling
	// readiness must never be throttled into reporting a healthy service as
	// down.
	r.Get("/health", deps.Health.Live)
	r.Get("/ready", deps.Health.Ready)

	mountUploads(r, deps)
	mountSwagger(r, deps)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.RateLimit(
			deps.Config.HTTP.RateLimitRequests,
			deps.Config.HTTP.RateLimitWindow,
		))
		r.Use(middleware.BodyLimit(jsonBodyLimit))

		mountPublic(r, deps)
		mountBotInternal(r, deps)
		mountAdmin(r, deps)
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, r, apperr.NotFound("endpoint"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, r, apperr.Validation("this method is not allowed on this endpoint"))
	})

	return r
}

func mountPublic(r chi.Router, deps Deps) {
	h := deps.Handlers

	h.Auth.RegisterRoutes(r, deps.TokenMgr)
	h.Category.RegisterPublicRoutes(r)
	h.City.RegisterPublicRoutes(r)
	h.Product.RegisterPublicRoutes(r)
	h.Cart.RegisterRoutes(r, deps.TokenMgr)
	h.Order.RegisterPublicRoutes(r, deps.TokenMgr)
	h.Review.RegisterPublicRoutes(r, deps.TokenMgr)
	h.Settings.RegisterPublicRoutes(r)
	h.Bouquet.RegisterPublicRoutes(r, deps.TokenMgr)
}

// mountAdmin puts every management endpoint behind one guard.
//
// Authorisation is applied here, at the subtree, rather than inside each
// feature. A new admin endpoint is therefore protected by default — the
// failure mode of forgetting a middleware is a route that does not compile
// into the tree, not one that is silently public.
func mountAdmin(r chi.Router, deps Deps) {
	r.Route("/admin", func(r chi.Router) {
		r.Use(middleware.RequireAdmin(deps.TokenMgr))
		// After an admin write lands, tell the panel to drop its storefront
		// cache so the change is visible on the site immediately. Sits here,
		// guarded like the rest of the subtree, so a public checkout does not
		// end up purging the cache it did not change.
		if deps.Revalidate != nil && deps.Revalidate.Enabled() {
			r.Use(deps.Revalidate.PurgeAfterWrite)
		}

		h := deps.Handlers
		h.Category.RegisterAdminRoutes(r)
		h.City.RegisterAdminRoutes(r)
		h.Product.RegisterAdminRoutes(r)
		h.Order.RegisterAdminRoutes(r)
		h.Review.RegisterAdminRoutes(r)
		h.Settings.RegisterAdminRoutes(r)
		h.Upload.RegisterAdminRoutes(r)
		h.Bouquet.RegisterAdminRoutes(r)
		h.Bot.RegisterAdminRoutes(r)
	})
}

// mountBotInternal exposes the endpoints the bot process calls on the API.
//
// Nothing here speaks a browser language: the routes are guarded by the shared
// BOT_INTERNAL_TOKEN, never by a JWT, and they exist so the bot can move an
// order forward when its buttons are pressed.
func mountBotInternal(r chi.Router, deps Deps) {
	if deps.Config.Bot.InternalToken == "" {
		return
	}

	r.Route("/bot", func(r chi.Router) {
		r.Use(middleware.RequireInternalToken(
			deps.Config.Bot.InternalToken, deps.Config.Bot.TokenHeader))
		deps.Handlers.Order.RegisterBotRoutes(r)
	})
}

// mountUploads serves stored files.
//
// In production a reverse proxy or CDN should serve this directory directly;
// the Go handler exists so local development needs no extra moving parts.
func mountUploads(r chi.Router, deps Deps) {
	if deps.UploadsRoot == "" {
		return
	}

	prefix := deps.Config.Storage.PublicPrefix
	fileServer := http.StripPrefix(prefix, http.FileServer(http.Dir(deps.UploadsRoot)))

	r.Route(prefix, func(r chi.Router) {
		r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
			// Uploaded content is served with nosniff already set by
			// SecureHeaders. A long cache is safe because stored filenames
			// are UUIDs and therefore immutable.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			fileServer.ServeHTTP(w, r)
		})
	})
}

func corsOptions(cfg *config.Config) cors.Options {
	return cors.Options{
		AllowedOrigins: cfg.CORS.AllowedOrigins,
		AllowedMethods: []string{
			http.MethodGet, http.MethodPost, http.MethodPut,
			http.MethodPatch, http.MethodDelete, http.MethodOptions,
		},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "Accept-Language"},
		ExposedHeaders: []string{"X-Request-Id"},
		// Required so the browser sends the refresh and cart cookies. It is
		// the reason config rejects a wildcard origin in production.
		AllowCredentials: true,
		MaxAge:           300,
	}
}
