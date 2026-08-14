package settings

import (
	"strings"
	"testing"
)

func TestDeliveryFeeFor(t *testing.T) {
	policy := Delivery{Fee: 2000, FreeFrom: 30000}

	for _, tc := range []struct {
		name     string
		subtotal int64
		want     int64
	}{
		{"below threshold", 29999, 2000},
		{"exactly at threshold", 30000, 0},
		{"above threshold", 45000, 0},
		{"empty basket", 0, 2000},
	} {
		if got := policy.FeeFor(tc.subtotal); got != tc.want {
			t.Errorf("%s: FeeFor(%d) = %d, want %d", tc.name, tc.subtotal, got, tc.want)
		}
	}
}

// FreeFrom = 0 must mean "never free" rather than "always free", which is
// what a naive >= comparison against zero would produce.
func TestDeliveryFeeForWithoutFreeThreshold(t *testing.T) {
	policy := Delivery{Fee: 1500, FreeFrom: 0}

	for _, subtotal := range []int64{0, 1, 1_000_000} {
		if got := policy.FeeFor(subtotal); got != 1500 {
			t.Errorf("FeeFor(%d) = %d, want 1500 when free delivery is disabled", subtotal, got)
		}
	}
}

func TestDeliveryHasSlot(t *testing.T) {
	policy := Delivery{TimeSlots: []string{"09:00-12:00", "12:00-15:00"}}

	if !policy.HasSlot("12:00-15:00") {
		t.Error("HasSlot rejected an offered slot")
	}

	// Anything not on the list must be refused: the slot string is written
	// straight into the order and read by staff.
	for _, slot := range []string{"03:00-04:00", "", "12:00 - 15:00", "12:00-15:00 "} {
		if policy.HasSlot(slot) {
			t.Errorf("HasSlot(%q) = true for a slot the shop does not offer", slot)
		}
	}
}

func TestDefaultsAreUsable(t *testing.T) {
	delivery := defaultDelivery()

	if len(delivery.TimeSlots) == 0 {
		t.Error("the default policy offers no delivery slots, so checkout could never succeed")
	}
	if delivery.MaxDaysAhead <= 0 {
		t.Error("the default policy allows no future dates")
	}
	if delivery.Fee < 0 || delivery.FreeFrom < 0 {
		t.Error("the default policy contains a negative amount")
	}

	// Every default slot must satisfy HasSlot, or a customer picking one from
	// the UI would be rejected at checkout.
	for _, slot := range delivery.TimeSlots {
		if !delivery.HasSlot(slot) {
			t.Errorf("default slot %q is not accepted by HasSlot", slot)
		}
	}
}

func TestValidateKnownKeyRejectsBadDelivery(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"wrong shape", `{"fee":"free"}`},
		{"negative fee", `{"fee":-100,"time_slots":["09:00-12:00"],"max_days_ahead":30}`},
		{"no slots", `{"fee":2000,"time_slots":[],"max_days_ahead":30}`},
		{"zero window", `{"fee":2000,"time_slots":["09:00-12:00"],"max_days_ahead":0}`},
	} {
		if err := validateKnownKey(KeyDelivery, []byte(tc.value)); err == nil {
			t.Errorf("%s: invalid delivery settings were accepted", tc.name)
		}
	}
}

func TestValidateKnownKeyAcceptsValidDelivery(t *testing.T) {
	valid := `{"fee":2000,"free_from":30000,"time_slots":["09:00-12:00"],"min_lead_hours":3,"max_days_ahead":60}`
	if err := validateKnownKey(KeyDelivery, []byte(valid)); err != nil {
		t.Errorf("valid delivery settings were rejected: %v", err)
	}
}

func TestValidateKnownKeyRejectsOversizedHero(t *testing.T) {
	long := strings.Repeat("я", heroTitleMax+1)

	if err := validateKnownKey(KeyHero, []byte(`{"title_ru":"`+long+`"}`)); err == nil {
		t.Error("a hero title past the limit was accepted")
	}

	// Multi-byte copy must be measured in runes: 200 Cyrillic characters are
	// 400 bytes, and a byte-length check would reject a title that fits.
	fits := strings.Repeat("я", heroTitleMax)
	if err := validateKnownKey(KeyHero, []byte(`{"title_ru":"`+fits+`"}`)); err != nil {
		t.Errorf("a hero title exactly at the limit was rejected: %v", err)
	}
}

func TestValidateKnownKeyRejectsBadHeroShape(t *testing.T) {
	if err := validateKnownKey(KeyHero, []byte(`{"title_ru":42}`)); err == nil {
		t.Error("a hero with a number for a title was accepted")
	}
}

// image_url is derived from the stored path on every read. Accepting one on
// write would freeze whatever host the panel happened to be on into the row.
func TestHeroImageURLIsDerivedNotStored(t *testing.T) {
	hero := Hero{ImagePath: "hero/2026/08/x.webp", ImageURL: "https://stale.example/x.webp"}
	service := NewService(nil, prefixURLs("/uploads/"))

	if got := service.withImageURL(hero); got.ImageURL != "/uploads/hero/2026/08/x.webp" {
		t.Errorf("withImageURL = %q, want the path resolved by storage", got.ImageURL)
	}

	// No photo means no URL, however the row was written.
	if got := service.withImageURL(Hero{ImageURL: "https://stale.example/x.webp"}); got.ImageURL != "" {
		t.Errorf("withImageURL on a hero without a photo = %q, want empty", got.ImageURL)
	}
}

type prefixURLs string

func (p prefixURLs) URL(path string) string { return string(p) + path }

// The settings table is intentionally open so the frontend can add a section
// without a backend release.
func TestValidateKnownKeyAllowsUnknownKeys(t *testing.T) {
	if err := validateKnownKey("homepage_layout", []byte(`{"anything":true}`)); err != nil {
		t.Errorf("an unknown key was rejected: %v", err)
	}
}

func TestDecodeOrFallsBack(t *testing.T) {
	fallback := Delivery{Fee: 999}

	if got := decodeOr(nil, fallback); got.Fee != 999 {
		t.Errorf("decodeOr(nil) = %d, want the fallback", got.Fee)
	}
	if got := decodeOr([]byte("{not json"), fallback); got.Fee != 999 {
		t.Errorf("decodeOr(corrupt) = %d, want the fallback", got.Fee)
	}
	if got := decodeOr([]byte(`{"fee":1234}`), fallback); got.Fee != 1234 {
		t.Errorf("decodeOr(valid) = %d, want 1234", got.Fee)
	}
}
