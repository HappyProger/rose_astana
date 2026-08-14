// Package httpx parses values out of a request's path and query string.
//
// The optional getters return pointers because that is exactly what sqlc
// generates for nullable query parameters: an absent filter stays nil and
// collapses to a no-op in SQL, with no sentinel value to misinterpret.
package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

// UUIDParam reads a required UUID from the URL path.
//
// A malformed id is a client mistake, so it is reported as a 400 rather than
// being passed to the database to fail there.
func UUIDParam(r *http.Request, name string) (uuid.UUID, error) {
	raw := chi.URLParam(r, name)
	if raw == "" {
		return uuid.Nil, apperr.ValidationFields("missing path parameter", map[string]string{
			name: "is required",
		})
	}

	parsed, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperr.ValidationFields("invalid path parameter", map[string]string{
			name: "must be a valid UUID",
		})
	}
	return parsed, nil
}

// SlugParam reads a required slug from the URL path.
func SlugParam(r *http.Request, name string) (string, error) {
	slug := strings.TrimSpace(chi.URLParam(r, name))
	if slug == "" {
		return "", apperr.ValidationFields("missing path parameter", map[string]string{
			name: "is required",
		})
	}
	return slug, nil
}

// QueryString returns a trimmed query value, or nil when absent or blank.
func QueryString(r *http.Request, name string) *string {
	value := strings.TrimSpace(r.URL.Query().Get(name))
	if value == "" {
		return nil
	}
	return &value
}

// QueryUUID returns an optional UUID filter. A malformed value is an error
// rather than being ignored, because silently returning unfiltered results
// looks to the user like the filter did nothing.
func QueryUUID(r *http.Request, name string) (*uuid.UUID, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}

	parsed, err := uuid.Parse(raw)
	if err != nil {
		return nil, apperr.ValidationFields("invalid query parameter", map[string]string{
			name: "must be a valid UUID",
		})
	}
	return &parsed, nil
}

// QueryInt64 returns an optional integer filter.
func QueryInt64(r *http.Request, name string) (*int64, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, apperr.ValidationFields("invalid query parameter", map[string]string{
			name: "must be a whole number",
		})
	}
	return &parsed, nil
}

// QueryInt reads an optional integer with a fallback, clamped to [minimum,
// maximum]. Used for bounded knobs such as "how many related products".
func QueryInt(r *http.Request, name string, fallback, minimum, maximum int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return min(max(parsed, minimum), maximum)
}

// QueryBool returns an optional tri-state filter: nil means "no preference",
// which is different from an explicit false.
func QueryBool(r *http.Request, name string) (*bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}

	parsed, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, apperr.ValidationFields("invalid query parameter", map[string]string{
			name: "must be true or false",
		})
	}
	return &parsed, nil
}
