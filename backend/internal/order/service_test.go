package order

import (
	"errors"
	"strings"
	"testing"
	"time"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/settings"
)

func testPolicy() settings.Delivery {
	return settings.Delivery{
		Fee:          2000,
		FreeFrom:     30000,
		TimeSlots:    []string{"09:00-12:00", "12:00-15:00", "15:00-18:00", "18:00-21:00"},
		MinLeadHours: 3,
		MaxDaysAhead: 60,
	}
}

// dateIn returns a YYYY-MM-DD string offset from today in Almaty time, which
// is the timezone the validator compares against.
func dateIn(days int) string {
	return time.Now().In(almaty).AddDate(0, 0, days).Format(deliveryDateLayout)
}

func TestParseDeliveryDateAcceptsNearFuture(t *testing.T) {
	got, err := parseDeliveryDate(dateIn(3), "12:00-15:00", testPolicy())
	if err != nil {
		t.Fatalf("parseDeliveryDate: %v", err)
	}

	if want := dateIn(3); got.Format(deliveryDateLayout) != want {
		t.Errorf("date = %s, want %s", got.Format(deliveryDateLayout), want)
	}
}

func TestParseDeliveryDateRejectsPast(t *testing.T) {
	_, err := parseDeliveryDate(dateIn(-1), "12:00-15:00", testPolicy())
	if err == nil {
		t.Fatal("a delivery date in the past was accepted")
	}
	assertFieldError(t, err, "delivery_date")
}

func TestParseDeliveryDateRejectsTooFarAhead(t *testing.T) {
	policy := testPolicy()

	_, err := parseDeliveryDate(dateIn(policy.MaxDaysAhead+1), "12:00-15:00", policy)
	if err == nil {
		t.Fatal("a delivery date beyond the booking window was accepted")
	}
	assertFieldError(t, err, "delivery_date")
}

func TestParseDeliveryDateRejectsMalformed(t *testing.T) {
	for _, value := range []string{"07.08.2026", "2026-13-45", "tomorrow", ""} {
		if _, err := parseDeliveryDate(value, "12:00-15:00", testPolicy()); err == nil {
			t.Errorf("malformed date %q was accepted", value)
		}
	}
}

// Same-day orders must respect the lead time: a florist cannot assemble and
// dispatch a bouquet for a slot that has already begun.
func TestParseDeliveryDateEnforcesSameDayLeadTime(t *testing.T) {
	policy := testPolicy()
	now := time.Now().In(almaty)

	// A slot whose start hour has already passed today can never satisfy a
	// positive lead time.
	elapsedSlot := "00:00-01:00"

	_, err := parseDeliveryDate(dateIn(0), elapsedSlot, policy)
	if now.Hour() == 0 {
		// Between midnight and 01:00 the slot has not passed, so there is
		// nothing to assert; skipping keeps the test from being flaky.
		t.Skip("test is not meaningful during the first hour of the day")
	}
	if err == nil {
		t.Fatal("a same-day slot that already started was accepted")
	}
	assertFieldError(t, err, "delivery_time_slot")
}

// A slot label the parser cannot read must not silently reject the order;
// the lead-time rule is skipped rather than guessed at.
func TestParseDeliveryDateSkipsLeadTimeForUnparsableSlot(t *testing.T) {
	if _, err := parseDeliveryDate(dateIn(0), "any time", testPolicy()); err != nil {
		t.Fatalf("an unparsable slot label caused a rejection: %v", err)
	}
}

func TestSlotStartHour(t *testing.T) {
	for _, tc := range []struct {
		slot     string
		wantHour int
		wantOK   bool
	}{
		{"09:00-12:00", 9, true},
		{"18:00-21:00", 18, true},
		{"00:00-01:00", 0, true},
		{" 15:00 - 18:00", 15, true},
		{"morning", 0, false},
		{"25:00-26:00", 0, false},
		{"09:00", 0, false},
		{"", 0, false},
	} {
		hour, ok := slotStartHour(tc.slot)
		if ok != tc.wantOK {
			t.Errorf("slotStartHour(%q) ok = %v, want %v", tc.slot, ok, tc.wantOK)
			continue
		}
		if ok && hour != tc.wantHour {
			t.Errorf("slotStartHour(%q) = %d, want %d", tc.slot, hour, tc.wantHour)
		}
	}
}

func TestNormaliseEmail(t *testing.T) {
	upper := "  Customer@Example.KZ  "
	got := normaliseEmail(&upper)
	if got == nil || *got != "customer@example.kz" {
		t.Errorf("normaliseEmail = %v, want customer@example.kz", got)
	}

	// A blank string is not an email address; storing "" would violate the
	// intent of a nullable column.
	blank := "   "
	if got := normaliseEmail(&blank); got != nil {
		t.Errorf("normaliseEmail(whitespace) = %v, want nil", *got)
	}

	if got := normaliseEmail(nil); got != nil {
		t.Errorf("normaliseEmail(nil) = %v, want nil", *got)
	}
}

func TestValidStatus(t *testing.T) {
	for _, status := range []string{
		StatusNew, StatusConfirmed, StatusAssembling,
		StatusDelivering, StatusCompleted, StatusCancelled,
	} {
		if !validStatus(status) {
			t.Errorf("validStatus(%q) = false, want true", status)
		}
	}

	for _, status := range []string{"", "shipped", "NEW", "deleted"} {
		if validStatus(status) {
			t.Errorf("validStatus(%q) = true, want false", status)
		}
	}
}

func assertFieldError(t *testing.T, err error, field string) {
	t.Helper()

	if !apperr.IsKind(err, apperr.KindValidation) {
		t.Fatalf("error kind = %v, want validation", err)
	}

	var appErr *apperr.Error
	if !asAppError(err, &appErr) {
		t.Fatalf("error %v is not an *apperr.Error", err)
	}

	if _, ok := appErr.Fields[field]; !ok {
		t.Errorf("error fields %v do not mention %q", appErr.Fields, field)
	}
}

func asAppError(err error, target **apperr.Error) bool {
	return errors.As(err, target)
}

// Guards against a message that leaks internals to a customer.
func TestValidationMessagesAreUserFacing(t *testing.T) {
	_, err := parseDeliveryDate("not-a-date", "12:00-15:00", testPolicy())
	if err == nil {
		t.Fatal("expected an error")
	}

	for _, forbidden := range []string{"sql", "pgx", "panic", "goroutine"} {
		if strings.Contains(strings.ToLower(err.Error()), forbidden) {
			t.Errorf("validation message leaks %q: %s", forbidden, err)
		}
	}
}
