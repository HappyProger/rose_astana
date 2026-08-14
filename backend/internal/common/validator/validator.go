// Package validator wraps go-playground/validator so that a failed check
// becomes an *apperr.Error carrying per-field messages keyed by JSON field
// name. Handlers then never inspect validation internals, and the frontend
// receives field keys that match the payload it sent.
//
// Messages are canonical English. They are a safety net: the frontend runs
// the same rules through Zod and renders localised text for the cases a user
// actually hits, so duplicating an i18n catalogue in the API would add a
// second source of truth for no gain.
package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

// Kazakh mobile numbers in the canonical form the frontend normalises to
// before submitting: +7 followed by ten digits.
var phoneKZPattern = regexp.MustCompile(`^\+7\d{10}$`)

// URL-safe slug: lowercase letters, digits and single hyphens between them.
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Validator struct {
	validate *validator.Validate
}

func New() *Validator {
	v := validator.New(validator.WithRequiredStructEnabled())

	// Report the JSON name rather than the Go field name, so "customer_phone"
	// in the error matches "customer_phone" in the request body.
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return field.Name
		}
		return name
	})

	// Errors are ignored: both names are literals registered at startup, so a
	// failure here is a programming mistake that the first test run catches.
	_ = v.RegisterValidation("phone_kz", func(fl validator.FieldLevel) bool {
		return phoneKZPattern.MatchString(fl.Field().String())
	})
	_ = v.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return slugPattern.MatchString(fl.Field().String())
	})

	return &Validator{validate: v}
}

// Struct validates s and returns nil or a validation *apperr.Error listing
// every field that failed, so a form can be corrected in one pass.
func (v *Validator) Struct(s any) error {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	// An invalid argument (nil, or a non-struct) is a bug in the caller, not
	// bad user input, so it must not be reported as a 400.
	var invalid *validator.InvalidValidationError
	if ok := asInvalid(err, &invalid); ok {
		return apperr.Internal(fmt.Errorf("validator misuse: %w", err))
	}

	var fieldErrors validator.ValidationErrors
	if !asFieldErrors(err, &fieldErrors) {
		return apperr.Internal(err)
	}

	fields := make(map[string]string, len(fieldErrors))
	for _, fe := range fieldErrors {
		fields[fe.Field()] = message(fe)
	}

	return apperr.ValidationFields("request contains invalid fields", fields)
}

// message renders one field failure into a sentence a developer (or a user,
// as a fallback) can act on without knowing the tag vocabulary.
func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "field is required"
	case "email":
		return "must be a valid email address"
	case "phone_kz":
		return "must be a Kazakhstan phone number in +7XXXXXXXXXX format"
	case "slug":
		return "must contain only lowercase letters, digits and hyphens"
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("must be at least %s characters long", fe.Param())
		}
		return fmt.Sprintf("must be at least %s", fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("must be at most %s characters long", fe.Param())
		}
		return fmt.Sprintf("must be at most %s", fe.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be %s or greater", fe.Param())
	case "lt":
		return fmt.Sprintf("must be less than %s", fe.Param())
	case "lte":
		return fmt.Sprintf("must be %s or less", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", strings.ReplaceAll(fe.Param(), " ", ", "))
	case "uuid", "uuid4":
		return "must be a valid UUID"
	case "url":
		return "must be a valid URL"
	case "eqfield":
		return fmt.Sprintf("must match %s", fe.Param())
	case "dive":
		return "contains an invalid entry"
	default:
		return fmt.Sprintf("failed the %q rule", fe.Tag())
	}
}

// The two helpers below keep the errors.As calls out of Struct's body, where
// they would obscure the flow.

func asInvalid(err error, target **validator.InvalidValidationError) bool {
	return errors.As(err, target)
}

func asFieldErrors(err error, target *validator.ValidationErrors) bool {
	return errors.As(err, target)
}
