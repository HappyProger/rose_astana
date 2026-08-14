// Package config loads and validates all runtime configuration from the
// environment. Nothing else in the application reads os.Getenv directly:
// a single typed struct makes the full set of knobs discoverable and lets
// startup fail loudly on a bad value instead of at first use.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Environment names the deployment mode. It gates behaviour that must differ
// between a developer laptop and production (secret strictness, log format).
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvProduction  Environment = "production"
	EnvTest        Environment = "test"
)

func (e Environment) IsProduction() bool { return e == EnvProduction }

// Config is the fully resolved configuration for one process.
type Config struct {
	App        App
	HTTP       HTTP
	Database   Database
	JWT        JWT
	Storage    Storage
	Telegram   Telegram
	Bot        Bot
	CORS       CORS
	Revalidate Revalidate
}

// Revalidate is the webhook that tells the Next.js panel to drop the
// storefront data cache after an admin edit (see frontend/src/app/api/revalidate).
// Storefront pages revalidate on a timer, which leaves a freshly edited price
// invisible to visitors for up to a minute; this call makes it land at once.
type Revalidate struct {
	// Enabled is false unless a URL and a secret are both present.
	Enabled bool
	// URL is the panel's webhook endpoint, e.g. http://web:3000/api/revalidate.
	URL string
	// Secret keys a POST to that endpoint so it cannot be invoked from the
	// public internet.
	Secret  string
	Timeout time.Duration
}

type App struct {
	Name    string
	Env     Environment
	Version string
	// BaseURL is the public origin of the API, used to build absolute URLs
	// for uploaded files and Swagger metadata.
	BaseURL string
	// SwaggerEnabled exposes the interactive API docs. On by default outside
	// production, where publishing the full API surface is opt-in.
	SwaggerEnabled bool
}

type HTTP struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration

	// RateLimit applies per client IP across the whole API. Auth endpoints
	// add their own stricter limiter on top.
	RateLimitRequests int
	RateLimitWindow   time.Duration
}

type Database struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	ConnectTimeout  time.Duration
}

type JWT struct {
	Secret     string
	Issuer     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type Storage struct {
	// Driver selects the storage implementation. Only "local" ships today;
	// the interface exists so an object-store driver can be added without
	// touching business code.
	Driver string
	// LocalPath is the filesystem root for uploads when Driver == "local".
	LocalPath string
	// PublicPrefix is the URL path uploads are served under.
	PublicPrefix string

	// PublicBaseURL is the origin prepended to stored file paths.
	//
	// Empty — the default — produces root-relative URLs like
	// "/uploads/products/…". That is deliberate: an absolute URL naming the
	// API host is only correct for a browser on the same machine. Anything
	// server-side that has to fetch the file — Next.js optimising an image,
	// for instance — resolves that host inside its own container, where it
	// points at itself. A relative URL lets each consumer resolve it against
	// the origin it is actually talking to.
	//
	// Set it when files are served from a CDN or object store on their own
	// domain, which is the case this indirection exists for.
	PublicBaseURL string

	MaxFileSize int64
	AllowedMIME []string
}

type Telegram struct {
	// Enabled is false when no bot token is configured; the bot process then
	// exits immediately instead of polling Telegram for updates.
	Enabled  bool
	BotToken string
	Timeout  time.Duration
}

// Bot configures how the bot process and the API talk to each other. The
// internal endpoints it guards are callable only from the bot, never from a
// browser, so the shared secret lives under BOT_INTERNAL_TOKEN on both sides.
type Bot struct {
	// APIURL is the internal base URL of the api service the bot buttons call,
	// e.g. http://api:8080/api/v1 in the compose network.
	APIURL string
	// InternalToken authenticates those calls. Empty disables the routes.
	InternalToken string
	// TokenHeader carries the shared secret on those calls.
	TokenHeader string
	// PollTimeout is how long getUpdates holds a long-poll connection open.
	PollTimeout time.Duration
	// OutboxInterval is the fallback queue poll when a LISTEN wake-up is not
	// available; the database's NOTIFY delivers fresh events instantly.
	OutboxInterval time.Duration
	// MaxAttempts and Backoff bound how long a failing event keeps being
	// retried and how fast.
	MaxAttempts int
	Backoff     time.Duration
	// AdminPassword lets a chat approve its own subscription from inside
	// Telegram: /approve <password> proves the person holds the admin
	// password. Empty disables self-approval and leaves the panel as the only
	// gate.
	AdminPassword string
}

type CORS struct {
	AllowedOrigins []string
}

// Load reads configuration from the environment, applying defaults suited to
// local development. A .env file in the working directory is loaded first if
// present, but real environment variables always win.
func Load() (*Config, error) {
	// Missing .env is normal in containers and CI, so the error is ignored;
	// a malformed one still surfaces through the values it failed to set.
	_ = godotenv.Load()

	env := Environment(stringEnv("APP_ENV", string(EnvDevelopment)))

	cfg := &Config{
		App: App{
			Name:    stringEnv("APP_NAME", "gulder-api"),
			Env:     env,
			Version: stringEnv("APP_VERSION", "dev"),
			BaseURL: strings.TrimRight(stringEnv("APP_BASE_URL", "http://localhost:8080"), "/"),

			SwaggerEnabled: boolEnv("SWAGGER_ENABLED", !env.IsProduction()),
		},
		HTTP: HTTP{
			Port:              intEnv("HTTP_PORT", 8080),
			ReadTimeout:       durationEnv("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:      durationEnv("HTTP_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:       durationEnv("HTTP_IDLE_TIMEOUT", 120*time.Second),
			ShutdownTimeout:   durationEnv("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
			RateLimitRequests: intEnv("RATE_LIMIT_REQUESTS", 120),
			RateLimitWindow:   durationEnv("RATE_LIMIT_WINDOW", time.Minute),
		},
		Database: Database{
			URL:             stringEnv("DATABASE_URL", ""),
			MaxConns:        int32(intEnv("DATABASE_MAX_CONNS", 20)),
			MinConns:        int32(intEnv("DATABASE_MIN_CONNS", 2)),
			MaxConnLifetime: durationEnv("DATABASE_MAX_CONN_LIFETIME", time.Hour),
			MaxConnIdleTime: durationEnv("DATABASE_MAX_CONN_IDLE_TIME", 30*time.Minute),
			ConnectTimeout:  durationEnv("DATABASE_CONNECT_TIMEOUT", 5*time.Second),
		},
		JWT: JWT{
			Secret:     stringEnv("JWT_SECRET", ""),
			Issuer:     stringEnv("JWT_ISSUER", "gulder.kz"),
			AccessTTL:  durationEnv("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL: durationEnv("JWT_REFRESH_TTL", 30*24*time.Hour),
		},
		Storage: Storage{
			Driver:        stringEnv("STORAGE_DRIVER", "local"),
			LocalPath:     stringEnv("STORAGE_LOCAL_PATH", "./uploads"),
			PublicPrefix:  "/" + strings.Trim(stringEnv("STORAGE_PUBLIC_PREFIX", "/uploads"), "/"),
			PublicBaseURL: strings.TrimRight(stringEnv("STORAGE_PUBLIC_BASE_URL", ""), "/"),
			MaxFileSize:   int64(intEnv("STORAGE_MAX_FILE_SIZE", 5*1024*1024)),
			AllowedMIME: sliceEnv("STORAGE_ALLOWED_MIME",
				[]string{"image/jpeg", "image/png", "image/webp", "image/avif"}),
		},
		Telegram: Telegram{
			BotToken: stringEnv("TELEGRAM_BOT_TOKEN", ""),
			Timeout:  durationEnv("TELEGRAM_TIMEOUT", 10*time.Second),
		},
		Bot: Bot{
			APIURL:         strings.TrimRight(stringEnv("BOT_API_URL", "http://localhost:8080/api/v1"), "/"),
			InternalToken:  stringEnv("BOT_INTERNAL_TOKEN", ""),
			TokenHeader:    strings.TrimSpace(stringEnv("BOT_TOKEN_HEADER", "X-Bot-Token")),
			PollTimeout:    durationEnv("BOT_POLL_TIMEOUT", 30*time.Second),
			OutboxInterval: durationEnv("BOT_OUTBOX_INTERVAL", 5*time.Second),
			MaxAttempts:    intEnv("BOT_MAX_ATTEMPTS", 10),
			Backoff:        durationEnv("BOT_BACKOFF", 30*time.Second),
			AdminPassword:  stringEnv("BOT_ADMIN_PASSWORD", ""),
		},
		CORS: CORS{
			AllowedOrigins: sliceEnv("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
		},
		Revalidate: Revalidate{
			URL:     stringEnv("REVALIDATE_URL", ""),
			Secret:  stringEnv("REVALIDATE_SECRET", ""),
			Timeout: durationEnv("REVALIDATE_TIMEOUT", 5*time.Second),
		},
	}

	// Telegram stays off unless a bot token is configured. The bot process
	// has nothing to poll without it, so it exits at startup rather than
	// running a useless update loop.
	cfg.Telegram.Enabled = cfg.Telegram.BotToken != ""

	// Revalidation stays off unless it is fully configured, for the same
	// reason: half a webhook would silently fail or run unauthenticated.
	cfg.Revalidate.Enabled = cfg.Revalidate.URL != "" && cfg.Revalidate.Secret != ""

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	var problems []string

	if c.Database.URL == "" {
		problems = append(problems, "DATABASE_URL is required")
	}

	switch c.App.Env {
	case EnvDevelopment, EnvProduction, EnvTest:
	default:
		problems = append(problems, fmt.Sprintf(
			"APP_ENV %q is invalid (expected development, production or test)", c.App.Env))
	}

	// A weak or absent signing key defeats the whole auth system, so this is
	// enforced rather than defaulted. Development gets a clear error too.
	switch {
	case c.JWT.Secret == "":
		problems = append(problems, "JWT_SECRET is required")
	case len(c.JWT.Secret) < 32:
		problems = append(problems, "JWT_SECRET must be at least 32 characters")
	}

	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		problems = append(problems, fmt.Sprintf("HTTP_PORT %d is out of range", c.HTTP.Port))
	}

	if c.Database.MaxConns < c.Database.MinConns {
		problems = append(problems, "DATABASE_MAX_CONNS must be >= DATABASE_MIN_CONNS")
	}

	if c.Storage.Driver != "local" {
		problems = append(problems, fmt.Sprintf(
			"STORAGE_DRIVER %q is not supported (only \"local\" is implemented)", c.Storage.Driver))
	}

	if c.Storage.MaxFileSize <= 0 {
		problems = append(problems, "STORAGE_MAX_FILE_SIZE must be positive")
	}

	if len(c.Storage.AllowedMIME) == 0 {
		problems = append(problems, "STORAGE_ALLOWED_MIME must list at least one type")
	}

	// A wildcard origin combined with credentialed requests would let any
	// site drive the API as a signed-in admin.
	if c.App.Env.IsProduction() {
		for _, origin := range c.CORS.AllowedOrigins {
			if origin == "*" {
				problems = append(problems, "CORS_ALLOWED_ORIGINS must not be \"*\" in production")
				break
			}
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf("invalid configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return nil
}
