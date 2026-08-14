// Package apperr defines the single error type that crosses layer
// boundaries. Services return *apperr.Error describing what went wrong in
// domain terms; the HTTP layer is the only place that translates that into a
// status code. Handlers therefore never build status codes by hand, and a new
// transport (gRPC, a worker) can reuse the same errors unchanged.
//
// The package is named apperr rather than errors so that files importing it
// can still use the standard library's errors package without aliasing.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Kind classifies an error. It is also the machine-readable code sent to
// clients, so the frontend can branch on it without parsing messages.
type Kind string

const (
	KindValidation   Kind = "validation_error"
	KindNotFound     Kind = "not_found"
	KindUnauthorized Kind = "unauthorized"
	KindForbidden    Kind = "forbidden"
	KindConflict     Kind = "conflict"
	KindTooLarge     Kind = "payload_too_large"
	KindUnsupported  Kind = "unsupported_media_type"
	KindRateLimited  Kind = "rate_limited"
	KindInternal     Kind = "internal_error"
)

// Error is a domain error safe to expose to clients.
//
// Message is always client-facing; anything sensitive belongs in cause, which
// is logged but never serialised.
type Error struct {
	Kind    Kind
	Message string
	// Fields carries per-field validation messages, keyed by the JSON field
	// name so the frontend can attach them to the right input.
	Fields map[string]string
	cause  error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Kind, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

// Unwrap exposes the underlying cause to errors.Is and errors.As.
func (e *Error) Unwrap() error { return e.cause }

// HTTPStatus maps the kind onto a response code. Keeping the mapping here
// means handlers stay free of transport trivia.
func (e *Error) HTTPStatus() int {
	switch e.Kind {
	case KindValidation:
		return http.StatusBadRequest
	case KindNotFound:
		return http.StatusNotFound
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindConflict:
		return http.StatusConflict
	case KindTooLarge:
		return http.StatusRequestEntityTooLarge
	case KindUnsupported:
		return http.StatusUnsupportedMediaType
	case KindRateLimited:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// WithCause attaches a non-public underlying error for logging.
func (e *Error) WithCause(err error) *Error {
	e.cause = err
	return e
}

func Validation(message string) *Error {
	return &Error{Kind: KindValidation, Message: message}
}

// ValidationFields reports one or more per-field problems at once, so a form
// can highlight every invalid input in a single round trip.
func ValidationFields(message string, fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Message: message, Fields: fields}
}

// NotFound phrases the message from the resource name, keeping wording
// consistent across every feature.
func NotFound(resource string) *Error {
	return &Error{Kind: KindNotFound, Message: resource + " not found"}
}

func Unauthorized(message string) *Error {
	if message == "" {
		message = "authentication required"
	}
	return &Error{Kind: KindUnauthorized, Message: message}
}

func Forbidden(message string) *Error {
	if message == "" {
		message = "you do not have access to this resource"
	}
	return &Error{Kind: KindForbidden, Message: message}
}

func Conflict(message string) *Error {
	return &Error{Kind: KindConflict, Message: message}
}

func TooLarge(message string) *Error {
	return &Error{Kind: KindTooLarge, Message: message}
}

func Unsupported(message string) *Error {
	return &Error{Kind: KindUnsupported, Message: message}
}

func RateLimited(message string) *Error {
	if message == "" {
		message = "too many requests, please slow down"
	}
	return &Error{Kind: KindRateLimited, Message: message}
}

// Internal wraps an unexpected failure. The caller's error is preserved for
// the logs while clients only ever see a generic message, so an internal
// failure can never leak a query, a path or a driver detail.
func Internal(err error) *Error {
	return &Error{
		Kind:    KindInternal,
		Message: "internal server error",
		cause:   err,
	}
}

// From normalises any error into an *Error. Anything that is not already a
// domain error is treated as internal, which makes the HTTP layer's job a
// total function rather than a series of type checks.
func From(err error) *Error {
	if err == nil {
		return nil
	}

	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal(err)
}

// IsKind reports whether err is a domain error of the given kind.
func IsKind(err error, kind Kind) bool {
	var appErr *Error
	return errors.As(err, &appErr) && appErr.Kind == kind
}
