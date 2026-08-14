// Package middleware holds the cross-cutting HTTP concerns: request logging,
// panic recovery, security headers and body limits. Chi's own middleware is
// used where it already does the job well (request ID, real IP, compression,
// timeouts); these are the pieces that need to speak the application's own
// logging and error conventions.
package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/logger"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
)

// RequestLogger logs one line per completed request and puts a logger
// pre-tagged with the request ID into the context, so everything a handler
// logs can be correlated back to the request that caused it.
func RequestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			requestLog := log.With(
				slog.String("request_id", middleware.GetReqID(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
			)

			ctx := logger.WithContext(r.Context(), requestLog)
			r = r.WithContext(ctx)

			// WrapResponseWriter records the status and byte count without
			// the handler having to cooperate.
			wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			next.ServeHTTP(wrapped, r)

			status := wrapped.Status()
			attrs := []any{
				slog.Int("status", status),
				slog.Int("bytes", wrapped.BytesWritten()),
				slog.Duration("duration", time.Since(start)),
				slog.String("remote_ip", r.RemoteAddr),
			}

			// Severity follows the status class so that filtering on level
			// surfaces real faults rather than routine 404s.
			switch {
			case status >= http.StatusInternalServerError:
				requestLog.Error("request completed", attrs...)
			case status >= http.StatusBadRequest:
				requestLog.Warn("request completed", attrs...)
			default:
				requestLog.Info("request completed", attrs...)
			}
		})
	}
}

// Recoverer converts a panic into a 500 instead of letting it kill the
// connection, and logs the stack so the bug is actually diagnosable.
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			// net/http panics with ErrAbortHandler to abandon a connection
			// on purpose. Swallowing it would break that contract.
			if abortErr, ok := recovered.(error); ok && errors.Is(abortErr, http.ErrAbortHandler) {
				panic(recovered)
			}

			logger.FromContext(r.Context()).Error("recovered from panic",
				slog.Any("panic", recovered),
				slog.String("stack", string(debug.Stack())),
			)

			// The panic value may contain internals, so the client is told
			// only that something failed; the detail stays in the log.
			response.Error(w, r, apperr.Internal(nil))
		}()

		next.ServeHTTP(w, r)
	})
}

// SecureHeaders sets the response headers that harden a browser client.
//
// HSTS is deliberately absent: it belongs on the TLS-terminating proxy, and
// sending it from a plaintext origin would be ignored anyway.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()

		// Stops a browser from second-guessing our Content-Type, which is
		// what turns an uploaded file into a script in the worst case.
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Cross-Origin-Resource-Policy", "same-site")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		next.ServeHTTP(w, r)
	})
}

// BodyLimit rejects oversized request bodies before a handler reads them.
//
// MaxBytesReader is applied regardless of Content-Length, because that header
// is a claim by the client rather than a fact; the declared length is only
// used to fail fast with a clear message.
func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if declared := r.Header.Get("Content-Length"); declared != "" {
				if length, err := strconv.ParseInt(declared, 10, 64); err == nil && length > maxBytes {
					response.Error(w, r, apperr.TooLarge("request body is too large"))
					return
				}
			}

			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
