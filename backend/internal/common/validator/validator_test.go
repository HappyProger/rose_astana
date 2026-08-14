package validator

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

type sample struct {
	Email string `json:"email"      validate:"required,email"`
	Phone string `json:"phone"      validate:"required,phone_kz"`
	Slug  string `json:"slug"       validate:"required,slug"`
	Name  string `json:"name"       validate:"required,min=2,max=10"`
	Count int    `json:"item_count" validate:"gte=1,lte=5"`
}

func valid() sample {
	return sample{
		Email: "customer@example.kz",
		Phone: "+77011234567",
		Slug:  "buket-nezhnost",
		Name:  "Айгуль",
		Count: 2,
	}
}

func TestStructAcceptsValidInput(t *testing.T) {
	if err := New().Struct(valid()); err != nil {
		t.Fatalf("valid input was rejected: %v", err)
	}
}

func TestPhoneKZ(t *testing.T) {
	v := New()

	for _, phone := range []string{"+77011234567", "+77771234567"} {
		s := valid()
		s.Phone = phone
		if err := v.Struct(s); err != nil {
			t.Errorf("valid phone %q was rejected: %v", phone, err)
		}
	}

	for _, phone := range []string{
		"87011234567",     // local format, missing +7
		"+7701123456",     // one digit short
		"+770112345678",   // one digit long
		"+7 701 123 4567", // spaces
		"+79011234567x",   // trailing junk
		"not a phone",
	} {
		s := valid()
		s.Phone = phone
		if err := v.Struct(s); err == nil {
			t.Errorf("invalid phone %q was accepted", phone)
		}
	}
}

func TestSlug(t *testing.T) {
	v := New()

	for _, slug := range []string{"roses", "buket-nezhnost", "51-roz", "a1"} {
		s := valid()
		s.Slug = slug
		if err := v.Struct(s); err != nil {
			t.Errorf("valid slug %q was rejected: %v", slug, err)
		}
	}

	for _, slug := range []string{
		"Roses",          // uppercase
		"buket_nezhnost", // underscore
		"-leading",
		"trailing-",
		"double--hyphen",
		"с-кириллицей",
		"with space",
		"../traversal",
	} {
		s := valid()
		s.Slug = slug
		if err := v.Struct(s); err == nil {
			t.Errorf("invalid slug %q was accepted", slug)
		}
	}
}

// Field keys must match the JSON names the client sent, so the frontend can
// attach each message to the right input.
func TestStructReportsJSONFieldNames(t *testing.T) {
	err := New().Struct(sample{})
	if err == nil {
		t.Fatal("an empty struct passed validation")
	}

	var appErr *apperr.Error
	if !asAppErr(err, &appErr) {
		t.Fatalf("error %v is not an *apperr.Error", err)
	}
	if appErr.Kind != apperr.KindValidation {
		t.Errorf("kind = %q, want %q", appErr.Kind, apperr.KindValidation)
	}

	for _, field := range []string{"email", "phone", "slug", "name", "item_count"} {
		if _, ok := appErr.Fields[field]; !ok {
			t.Errorf("field %q missing from %v", field, appErr.Fields)
		}
	}

	// Go field names must not leak; the client never saw them.
	for _, goName := range []string{"Email", "Phone", "ItemCount"} {
		if _, ok := appErr.Fields[goName]; ok {
			t.Errorf("Go field name %q leaked into the response", goName)
		}
	}
}

// Every failure is collected, so a form can be corrected in one pass rather
// than one field per submit.
func TestStructReportsAllFailuresAtOnce(t *testing.T) {
	err := New().Struct(sample{Email: "nope", Phone: "123", Slug: "Bad Slug", Name: "x", Count: 99})

	var appErr *apperr.Error
	if !asAppErr(err, &appErr) {
		t.Fatalf("error %v is not an *apperr.Error", err)
	}
	if len(appErr.Fields) != 5 {
		t.Errorf("reported %d fields, want 5: %v", len(appErr.Fields), appErr.Fields)
	}
}

func TestBindJSONRejectsUnknownFields(t *testing.T) {
	body := `{"email":"a@b.kz","phone":"+77011234567","slug":"a","name":"ab","item_count":1,"role":"admin"}`
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")

	var dst sample
	err := New().BindJSON(r, &dst)
	if err == nil {
		t.Fatal("an unknown field was silently ignored")
	}

	var appErr *apperr.Error
	if !asAppErr(err, &appErr) {
		t.Fatalf("error %v is not an *apperr.Error", err)
	}
	// This is the check that stops a client smuggling a privileged field
	// into a request the handler happens to decode into a wider struct.
	if _, ok := appErr.Fields["role"]; !ok {
		t.Errorf("the unknown field was not named: %v", appErr.Fields)
	}
}

func TestBindJSONRejectsWrongContentType(t *testing.T) {
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(`{}`))
	r.Header.Set("Content-Type", "text/plain")

	var dst sample
	if err := New().BindJSON(r, &dst); !apperr.IsKind(err, apperr.KindUnsupported) {
		t.Errorf("error = %v, want unsupported media type", err)
	}
}

func TestBindJSONAcceptsCharsetParameter(t *testing.T) {
	body := `{"email":"a@b.kz","phone":"+77011234567","slug":"a","name":"ab","item_count":1}`
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json; charset=utf-8")

	var dst sample
	if err := New().BindJSON(r, &dst); err != nil {
		t.Errorf("a charset parameter caused a rejection: %v", err)
	}
}

func TestBindJSONReportsMalformedBody(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"empty", ""},
		{"truncated", `{"email":`},
		{"not an object", `[1,2,3]`},
		{"trailing value", `{"email":"a@b.kz"}{"email":"c@d.kz"}`},
	} {
		r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")

		var dst sample
		if err := New().BindJSON(r, &dst); err == nil {
			t.Errorf("%s: malformed body was accepted", tc.name)
		}
	}
}

func TestBindJSONReportsTypeMismatch(t *testing.T) {
	body := `{"email":"a@b.kz","phone":"+77011234567","slug":"a","name":"ab","item_count":"two"}`
	r := httptest.NewRequestWithContext(context.Background(), "POST", "/", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")

	var dst sample
	err := New().BindJSON(r, &dst)
	if err == nil {
		t.Fatal("a string in an integer field was accepted")
	}

	var appErr *apperr.Error
	if !asAppErr(err, &appErr) {
		t.Fatalf("error %v is not an *apperr.Error", err)
	}
	if _, ok := appErr.Fields["item_count"]; !ok {
		t.Errorf("the offending field was not named: %v", appErr.Fields)
	}
}

func asAppErr(err error, target **apperr.Error) bool {
	return errors.As(err, target)
}
