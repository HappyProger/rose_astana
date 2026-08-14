// Command api runs the Gulder.kz HTTP API.
//
//	@title						Gulder.kz API
//	@version					1.0
//	@description				Storefront and admin API for the Gulder.kz flower shop.
//	@BasePath					/api/v1
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Access token as "Bearer <token>".
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Madoha/gulder.kz/backend/internal/api"
	"github.com/Madoha/gulder.kz/backend/internal/auth"
	"github.com/Madoha/gulder.kz/backend/internal/bot"
	"github.com/Madoha/gulder.kz/backend/internal/bouquet"
	"github.com/Madoha/gulder.kz/backend/internal/cart"
	"github.com/Madoha/gulder.kz/backend/internal/category"
	"github.com/Madoha/gulder.kz/backend/internal/city"
	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/logger"
	"github.com/Madoha/gulder.kz/backend/internal/common/storage"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
	"github.com/Madoha/gulder.kz/backend/internal/order"
	"github.com/Madoha/gulder.kz/backend/internal/product"
	"github.com/Madoha/gulder.kz/backend/internal/revalidate"
	"github.com/Madoha/gulder.kz/backend/internal/review"
	"github.com/Madoha/gulder.kz/backend/internal/settings"
	"github.com/Madoha/gulder.kz/backend/internal/upload"
)

// healthCheck turns the binary into its own container health probe. The
// runtime image is distroless, so there is no shell, no curl and no wget to
// call — but the binary is always there.
var healthCheck = flag.Bool("health-check", false,
	"probe the local /health endpoint and exit 0 when healthy")

func main() {
	flag.Parse()

	if *healthCheck {
		os.Exit(probeHealth())
	}

	// run returns an error rather than calling os.Exit itself, so that every
	// deferred cleanup below actually executes before the process ends.
	if err := run(); err != nil {
		// The logger may not exist yet if configuration failed, so this one
		// message goes to stderr directly.
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := buildLogger(cfg)
	slog.SetDefault(log)

	log.Info("starting",
		slog.String("app", cfg.App.Name),
		slog.String("version", cfg.App.Version),
		slog.String("env", string(cfg.App.Env)),
	)

	// Signals are wired before anything expensive starts, so Ctrl-C during a
	// slow database connect still exits cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.Database, log)
	if err != nil {
		return err
	}
	defer pool.Close()

	store := database.NewStore(pool)

	// The upload origin is deliberately not the API's own base URL: see the
	// note on Storage.PublicBaseURL. Empty yields root-relative URLs, which
	// every consumer resolves against whichever origin it is talking to.
	fileStorage, err := storage.NewLocal(
		cfg.Storage.LocalPath, cfg.Storage.PublicPrefix, cfg.Storage.PublicBaseURL)
	if err != nil {
		return err
	}

	tokens := authcore.NewManager(cfg.JWT)
	validate := validator.New()

	revalidateClient := revalidate.New(cfg.Revalidate, log)
	if !revalidateClient.Enabled() {
		log.Warn("revalidation not configured; admin edits will not purge the storefront cache")
	}

	authService := auth.NewService(store, tokens)
	categoryService := category.NewService(store, fileStorage)
	cityService := city.NewService(store)
	productService := product.NewService(store, store, fileStorage, fileStorage)
	cartService := cart.NewService(store, fileStorage)
	settingsService := settings.NewService(store, fileStorage)
	reviewService := review.NewService(store)
	uploadService := upload.NewService(store, fileStorage, cfg.Storage)
	bouquetService := bouquet.NewService(store, store, fileStorage)
	botService := bot.NewSubscriberService(store)
	orderService := order.NewService(
		store, store, cartService, settingsService, fileStorage, cfg.App.BaseURL)

	cartHandler := cart.NewHandler(cartService, validate, cfg)

	router := api.NewRouter(api.Deps{
		Config:      cfg,
		Logger:      log,
		TokenMgr:    tokens,
		Health:      api.NewHealthHandler(pool, cfg.App.Version),
		UploadsRoot: fileStorage.Root(),
		Revalidate:  revalidateClient,
		Handlers: api.Handlers{
			Auth:     auth.NewHandler(authService, validate, cfg),
			Category: category.NewHandler(categoryService, validate),
			City:     city.NewHandler(cityService, validate),
			Product:  product.NewHandler(productService, validate),
			Cart:     cartHandler,
			Order:    order.NewHandler(orderService, validate),
			Review:   review.NewHandler(reviewService, validate),
			Settings: settings.NewHandler(settingsService, validate),
			Upload:   upload.NewHandler(uploadService, cfg.Storage),
			Bouquet:  bouquet.NewHandler(bouquetService, cartHandler, validate),
			Bot:      bot.NewHandler(botService, validate),
		},
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler: router,
		// These bound how long a single slow or malicious client can tie up
		// a connection. Without them a handful of stalled sockets can
		// exhaust the server.
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	maintenance := startMaintenance(ctx, log, authService)

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.Int("port", cfg.HTTP.Port))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	return shutdown(server, log, cfg.HTTP.ShutdownTimeout, maintenance)
}

// shutdown drains in-flight work: stop accepting requests, let the handlers
// that are already running finish, then stop the maintenance loop.
func shutdown(
	server *http.Server,
	log *slog.Logger,
	timeout time.Duration,
	maintenance func(),
) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		// Forcing the close loses in-flight responses, but leaving the
		// process hanging is worse; the deferred pool.Close still runs.
		log.Error("graceful shutdown timed out, closing connections",
			slog.String("error", err.Error()))
		_ = server.Close()
	}

	maintenance()

	log.Info("shutdown complete")
	return nil
}

// startMaintenance runs the periodic housekeeping the application needs, and
// returns a function that blocks until the loop has stopped.
//
// A ticker in-process is the right size for this: the two jobs are cheap and
// idempotent, and a separate scheduler would be infrastructure to operate for
// no benefit at this scale.
func startMaintenance(
	ctx context.Context, log *slog.Logger, auth *auth.Service,
) func() {
	const interval = 15 * time.Minute

	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runMaintenance(ctx, log, auth)
			}
		}
	}()

	return func() { <-stopped }
}

func runMaintenance(ctx context.Context, log *slog.Logger, auth *auth.Service) {
	jobCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	if deleted, err := auth.PurgeStaleTokens(jobCtx); err != nil {
		log.Error("failed to purge stale refresh tokens", slog.String("error", err.Error()))
	} else if deleted > 0 {
		log.Info("purged stale refresh tokens", slog.Int64("count", deleted))
	}
}

// probeHealth calls the local /health endpoint and returns a process exit
// code. It reads HTTP_PORT directly rather than loading the full config,
// because a probe must not fail merely because a secret is unset.
func probeHealth() int {
	port := 8080
	if raw := os.Getenv("HTTP_PORT"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			port = parsed
		}
	}

	client := &http.Client{Timeout: 3 * time.Second}

	req, err := http.NewRequestWithContext(
		context.Background(), http.MethodGet,
		fmt.Sprintf("http://127.0.0.1:%d/health", port), nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "health check failed: %v\n", err)
		return 1
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "health check failed: %v\n", err)
		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "health check returned status %d\n", resp.StatusCode)
		return 1
	}
	return 0
}

func buildLogger(cfg *config.Config) *slog.Logger {
	format := logger.FormatJSON
	addSource := false

	// A developer reads logs on a terminal; an aggregator reads JSON. Source
	// locations are useful while developing and measurably costly under load.
	if !cfg.App.Env.IsProduction() {
		format = logger.FormatText
		addSource = true
	}

	return logger.New(logger.Options{
		Level:     logger.ParseLevel(os.Getenv("LOG_LEVEL")),
		Format:    format,
		AddSource: addSource,
	})
}
