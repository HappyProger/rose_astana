package pagination

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestFromRequestDefaults(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/products", nil)

	got := FromRequest(r, DefaultPerPage)
	if got.Page != DefaultPage || got.PerPage != DefaultPerPage {
		t.Errorf("params = %+v, want page %d per_page %d", got, DefaultPage, DefaultPerPage)
	}
}

// A malformed page number is clamped rather than rejected: it is not worth
// failing a catalog request over, and a 400 here would be a poor experience
// for a hand-edited URL.
func TestFromRequestClampsBadInput(t *testing.T) {
	for _, tc := range []struct {
		query       string
		wantPage    int
		wantPerPage int
	}{
		{"?page=0", DefaultPage, DefaultPerPage},
		{"?page=-5", DefaultPage, DefaultPerPage},
		{"?page=abc", DefaultPage, DefaultPerPage},
		{"?per_page=0", DefaultPage, DefaultPerPage},
		{"?per_page=-1", DefaultPage, DefaultPerPage},
		{"?per_page=notanumber", DefaultPage, DefaultPerPage},
		{"?page=3&per_page=25", 3, 25},
	} {
		r := httptest.NewRequestWithContext(context.Background(), "GET", "/products"+tc.query, nil)

		got := FromRequest(r, DefaultPerPage)
		if got.Page != tc.wantPage || got.PerPage != tc.wantPerPage {
			t.Errorf("%s: params = %+v, want page %d per_page %d",
				tc.query, got, tc.wantPage, tc.wantPerPage)
		}
	}
}

// Without this cap, per_page=1000000 is a one-request denial of service.
func TestFromRequestCapsPerPage(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/products?per_page=100000", nil)

	if got := FromRequest(r, DefaultPerPage); got.PerPage != MaxPerPage {
		t.Errorf("per_page = %d, want it capped at %d", got.PerPage, MaxPerPage)
	}
}

func TestFromRequestRejectsAbsurdDefault(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/products", nil)

	// A caller passing a nonsensical default must not be able to bypass the
	// cap through the back door.
	if got := FromRequest(r, MaxPerPage*10); got.PerPage != DefaultPerPage {
		t.Errorf("per_page = %d, want the safe default %d", got.PerPage, DefaultPerPage)
	}
}

func TestLimitAndOffset(t *testing.T) {
	for _, tc := range []struct {
		page, perPage  int
		wantLim, wantO int32
	}{
		{1, 12, 12, 0},
		{2, 12, 12, 12},
		{5, 20, 20, 80},
	} {
		p := Params{Page: tc.page, PerPage: tc.perPage}

		if got := p.Limit(); got != tc.wantLim {
			t.Errorf("page %d/%d: Limit() = %d, want %d", tc.page, tc.perPage, got, tc.wantLim)
		}
		if got := p.Offset(); got != tc.wantO {
			t.Errorf("page %d/%d: Offset() = %d, want %d", tc.page, tc.perPage, got, tc.wantO)
		}
	}
}

func TestNewMeta(t *testing.T) {
	for _, tc := range []struct {
		name      string
		page      int
		perPage   int
		total     int64
		wantPages int
		wantNext  bool
		wantPrev  bool
	}{
		{"first of three", 1, 10, 25, 3, true, false},
		{"middle", 2, 10, 25, 3, true, true},
		{"last, partial", 3, 10, 25, 3, false, true},
		{"exact multiple", 2, 10, 20, 2, false, true},
		{"single page", 1, 10, 4, 1, false, false},
		{"empty result", 1, 10, 0, 0, false, false},
		{"page beyond the end", 9, 10, 5, 1, false, true},
	} {
		meta := NewMeta(Params{Page: tc.page, PerPage: tc.perPage}, tc.total)

		if meta.TotalPages != tc.wantPages {
			t.Errorf("%s: total_pages = %d, want %d", tc.name, meta.TotalPages, tc.wantPages)
		}
		if meta.HasNext != tc.wantNext {
			t.Errorf("%s: has_next = %v, want %v", tc.name, meta.HasNext, tc.wantNext)
		}
		if meta.HasPrev != tc.wantPrev {
			t.Errorf("%s: has_prev = %v, want %v", tc.name, meta.HasPrev, tc.wantPrev)
		}
		if meta.Total != tc.total {
			t.Errorf("%s: total = %d, want %d", tc.name, meta.Total, tc.total)
		}
	}
}

// An empty first page must not advertise a previous page for the UI to link
// to, which a naive page > 1 check would get wrong only for later pages.
func TestNewMetaEmptyResultHasNoNavigation(t *testing.T) {
	meta := NewMeta(Params{Page: 1, PerPage: 12}, 0)

	if meta.HasNext || meta.HasPrev {
		t.Errorf("empty result advertises navigation: %+v", meta)
	}
}
