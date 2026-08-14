// Package locale resolves which language a request wants and picks the
// matching value out of a bilingual pair.
//
// Content is stored in both languages (name_ru / name_kk). Public endpoints
// return a single resolved string so the storefront receives exactly what it
// renders, while admin endpoints return both because an editor has to see and
// change each one.
package locale

import (
	"net/http"
	"strings"
)

type Locale string

const (
	RU Locale = "ru"
	KK Locale = "kk"

	// Default is Russian: it is the working language of the shop and of the
	// admin panel, and it is what an unlabelled request should get.
	Default = RU
)

func (l Locale) Valid() bool { return l == RU || l == KK }

// FromRequest resolves the locale from an explicit ?lang= parameter first,
// then from Accept-Language.
//
// The query parameter wins because it is what the frontend's router sets from
// the URL segment the user actually navigated to; the browser header is only
// a hint about their general preference.
func FromRequest(r *http.Request) Locale {
	if requested := Parse(r.URL.Query().Get("lang")); requested.Valid() {
		return requested
	}

	if header := r.Header.Get("Accept-Language"); header != "" {
		// Entries look like "kk-KZ;q=0.9". Only the primary subtag matters,
		// and the list is already in the client's order of preference.
		for _, entry := range strings.Split(header, ",") {
			tag := strings.TrimSpace(strings.SplitN(entry, ";", 2)[0])
			if parsed := Parse(strings.SplitN(tag, "-", 2)[0]); parsed.Valid() {
				return parsed
			}
		}
	}

	return Default
}

// Parse normalises a language string, returning an invalid locale for
// anything unrecognised so callers can fall back deliberately.
func Parse(value string) Locale {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ru":
		return RU
	case "kk", "kz":
		return KK
	default:
		return ""
	}
}

// Pick returns the value for the locale.
//
// It falls back to Russian when the Kazakh translation is empty, so a
// half-translated product shows a real name rather than a blank space. The
// alternative — rendering nothing — looks like a broken page to the visitor.
func Pick(l Locale, ru, kk string) string {
	if l == KK && strings.TrimSpace(kk) != "" {
		return kk
	}
	return ru
}
