package locale

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Locale
	}{
		{"ru", RU},
		{"RU", RU},
		{"  ru  ", RU},
		{"kk", KK},
		{"kz", KK},
		{"KK", KK},
		{"en", ""},
		{"", ""},
		{"russian", ""},
	} {
		if got := Parse(tc.in); got != tc.want {
			t.Errorf("Parse(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// The query parameter wins because it reflects the URL the user actually
// navigated to, whereas the header is only a general preference.
func TestFromRequestPrefersQueryParameter(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/products?lang=kk", nil)
	r.Header.Set("Accept-Language", "ru-RU,ru;q=0.9")

	if got := FromRequest(r); got != KK {
		t.Errorf("locale = %q, want %q", got, KK)
	}
}

func TestFromRequestFallsBackToHeader(t *testing.T) {
	for _, tc := range []struct {
		header string
		want   Locale
	}{
		{"kk-KZ,kk;q=0.9,ru;q=0.8", KK},
		{"ru-RU,ru;q=0.9", RU},
		{"kk", KK},
		// An unsupported language falls through to the next entry.
		{"en-US,en;q=0.9,kk;q=0.8", KK},
		// Nothing recognisable at all falls back to the default.
		{"en-US,en;q=0.9", Default},
		{"", Default},
	} {
		r := httptest.NewRequestWithContext(context.Background(), "GET", "/products", nil)
		if tc.header != "" {
			r.Header.Set("Accept-Language", tc.header)
		}

		if got := FromRequest(r); got != tc.want {
			t.Errorf("Accept-Language %q: locale = %q, want %q", tc.header, got, tc.want)
		}
	}
}

func TestFromRequestIgnoresUnknownQueryValue(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), "GET", "/products?lang=fr", nil)
	r.Header.Set("Accept-Language", "kk")

	// An unrecognised ?lang= must not win; the header is the next best signal.
	if got := FromRequest(r); got != KK {
		t.Errorf("locale = %q, want %q", got, KK)
	}
}

func TestPick(t *testing.T) {
	const (
		ru = "Букет «Нежность»"
		kk = "«Нәзіктік» шоғы"
	)

	if got := Pick(RU, ru, kk); got != ru {
		t.Errorf("Pick(ru) = %q, want %q", got, ru)
	}
	if got := Pick(KK, ru, kk); got != kk {
		t.Errorf("Pick(kk) = %q, want %q", got, kk)
	}
}

// A half-translated product must show the Russian name rather than a blank
// space, which would look like a broken page.
func TestPickFallsBackWhenTranslationMissing(t *testing.T) {
	const ru = "Букет «Нежность»"

	for _, kk := range []string{"", "   ", "\t\n"} {
		if got := Pick(KK, ru, kk); got != ru {
			t.Errorf("Pick(kk, %q, %q) = %q, want the Russian fallback", ru, kk, got)
		}
	}
}

func TestValid(t *testing.T) {
	if !RU.Valid() || !KK.Valid() {
		t.Error("a supported locale reported itself invalid")
	}
	if Locale("").Valid() || Locale("en").Valid() {
		t.Error("an unsupported locale reported itself valid")
	}
}
