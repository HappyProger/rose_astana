// Package logger builds the application's structured logger and carries it
// through request context. It wraps log/slog rather than a third-party
// library: slog is in the standard library, has no dependency cost, and its
// Handler interface leaves the door open to swap the backend later.
package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

// Format selects the output encoding.
type Format string

const (
	// FormatJSON is what log aggregators expect in production.
	FormatJSON Format = "json"
	// FormatText is readable on a developer's terminal.
	FormatText Format = "text"
)

type Options struct {
	Level  slog.Level
	Format Format
	// AddSource records file:line on every record. Useful while developing,
	// measurably expensive under load.
	AddSource bool
}

// New builds a logger writing to stdout. Container runtimes collect stdout,
// so writing anywhere else would only hide the logs.
func New(opts Options) *slog.Logger {
	handlerOpts := &slog.HandlerOptions{
		Level:     opts.Level,
		AddSource: opts.AddSource,
	}

	var handler slog.Handler
	if opts.Format == FormatText {
		handler = slog.NewTextHandler(os.Stdout, handlerOpts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, handlerOpts)
	}

	return slog.New(handler)
}

// ParseLevel maps a configuration string onto a slog level, falling back to
// info for anything unrecognised so a typo cannot silence the logs.
func ParseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// ctxKey is unexported so no other package can collide with this context key.
type ctxKey struct{}

// WithContext stores a logger — typically one already annotated with the
// request ID — for handlers deeper in the stack to pick up.
func WithContext(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, log)
}

// FromContext returns the request-scoped logger, or the default logger when
// called outside a request. It never returns nil, so callers can log
// unconditionally without a guard.
func FromContext(ctx context.Context) *slog.Logger {
	if log, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok && log != nil {
		return log
	}
	return slog.Default()
}
