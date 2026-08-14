// Package pagination turns page/per_page query parameters into safe LIMIT and
// OFFSET values and describes the result set back to the client. Centralising
// it means every list endpoint paginates identically and none of them can be
// talked into returning the whole table.
package pagination

import (
	"net/http"
	"strconv"
)

const (
	DefaultPage    = 1
	DefaultPerPage = 12
	// MaxPerPage caps what a client can request. Without it, per_page=100000
	// is an easy way to exhaust memory on both ends.
	MaxPerPage = 100
)

// Params is a validated pagination request.
type Params struct {
	Page    int
	PerPage int
}

// FromRequest reads page and per_page from the query string. Malformed or
// out-of-range values are clamped rather than rejected: a bad page number is
// not worth failing a catalog request over.
func FromRequest(r *http.Request, defaultPerPage int) Params {
	if defaultPerPage <= 0 || defaultPerPage > MaxPerPage {
		defaultPerPage = DefaultPerPage
	}

	query := r.URL.Query()

	page := DefaultPage
	if parsed, err := strconv.Atoi(query.Get("page")); err == nil && parsed > 0 {
		page = parsed
	}

	perPage := defaultPerPage
	if parsed, err := strconv.Atoi(query.Get("per_page")); err == nil && parsed > 0 {
		perPage = min(parsed, MaxPerPage)
	}

	return Params{Page: page, PerPage: perPage}
}

// Limit is the row count for the SQL LIMIT clause.
func (p Params) Limit() int32 { return int32(p.PerPage) }

// Offset is the row count for the SQL OFFSET clause.
func (p Params) Offset() int32 { return int32((p.Page - 1) * p.PerPage) }

// Meta describes a page of results and travels in the response envelope.
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// NewMeta derives the page description from the params and the total row
// count reported by the query.
func NewMeta(p Params, total int64) Meta {
	totalPages := 0
	if total > 0 && p.PerPage > 0 {
		// Integer ceiling division: avoids a float round-trip that can be
		// off by one on large totals.
		totalPages = int((total + int64(p.PerPage) - 1) / int64(p.PerPage))
	}

	return Meta{
		Page:       p.Page,
		PerPage:    p.PerPage,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    p.Page < totalPages,
		HasPrev:    p.Page > 1 && total > 0,
	}
}
