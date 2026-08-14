// Package response writes every HTTP response the API produces. Having a
// single writer is what makes the JSON envelope actually consistent — a
// handler cannot accidentally invent a different shape — and it is the one
// place that decides what an error is allowed to reveal to a client.
package response

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	chimw "github.com/go-chi/chi/v5/middleware"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/logger"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
)

// Envelope is the success shape: {"data": ..., "meta": {...}}.
// Meta is omitted for non-paginated responses.
type Envelope struct {
	Data any              `json:"data"`
	Meta *pagination.Meta `json:"meta,omitempty"`
}

// ErrorEnvelope is the failure shape: {"error": {"code", "message", "fields"}}.
// Clients branch on code, show message, and map fields onto form inputs.
type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    apperr.Kind       `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	// RequestID lets a user quote one string that finds the exact log entry.
	RequestID string `json:"request_id,omitempty"`
}

// JSON writes any value as a JSON response.
//
// The body is marshalled before the header is written: if encoding fails
// there is still time to send a 500, whereas streaming into the ResponseWriter
// would leave a truncated body under an already-committed 200.
func JSON(w http.ResponseWriter, r *http.Request, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		logger.FromContext(r.Context()).Error("failed to encode response body",
			slog.String("error", err.Error()))
		http.Error(w, `{"error":{"code":"internal_error","message":"internal server error"}}`,
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	// The client hanging up mid-write is normal, not an application fault,
	// so it is logged at debug level only.
	if _, err := w.Write(body); err != nil {
		logger.FromContext(r.Context()).Debug("failed to write response body",
			slog.String("error", err.Error()))
	}
}

// OK writes 200 with the value wrapped in the data envelope.
func OK(w http.ResponseWriter, r *http.Request, data any) {
	JSON(w, r, http.StatusOK, Envelope{Data: data})
}

// Created writes 201 with the value wrapped in the data envelope.
func Created(w http.ResponseWriter, r *http.Request, data any) {
	JSON(w, r, http.StatusCreated, Envelope{Data: data})
}

// NoContent writes 204 for successful deletes and other empty results.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// Paginated writes 200 with the page description attached as meta.
func Paginated(w http.ResponseWriter, r *http.Request, data any, meta pagination.Meta) {
	JSON(w, r, http.StatusOK, Envelope{Data: data, Meta: &meta})
}

// Error is the only path by which a failure reaches a client.
//
// Domain errors are reported as written by the service. Anything else is
// reduced to a generic 500 and the real cause goes to the log, so an
// unexpected failure cannot leak a SQL string, a filesystem path or a
// driver-level detail to the outside world.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	ctx := r.Context()
	log := logger.FromContext(ctx)

	// A client that hung up or a cancelled request has nobody left to answer,
	// and writing a 500 for it would pollute the error metrics.
	if errors.Is(ctx.Err(), context.Canceled) {
		log.Debug("request cancelled by client")
		return
	}

	appErr := apperr.From(err)
	status := appErr.HTTPStatus()

	attrs := []any{
		slog.String("code", string(appErr.Kind)),
		slog.String("error", appErr.Error()),
		slog.Int("status", status),
	}

	// 5xx means the server misbehaved and someone must look at it; 4xx is the
	// client's problem and stays at info so real faults remain visible.
	if status >= http.StatusInternalServerError {
		log.Error("request failed", attrs...)
	} else {
		log.Info("request rejected", attrs...)
	}

	JSON(w, r, status, ErrorEnvelope{
		Error: ErrorBody{
			Code:      appErr.Kind,
			Message:   appErr.Message,
			Fields:    appErr.Fields,
			RequestID: chimw.GetReqID(ctx),
		},
	})
}
