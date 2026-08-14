package validator

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

// maxJSONBody bounds a decoded request body independently of the global body
// limit middleware, so a JSON endpoint stays protected even if it is ever
// mounted without it.
const maxJSONBody = 1 << 20 // 1 MiB

// BindJSON decodes the request body into dst and validates it, returning a
// ready-to-write *apperr.Error on any failure.
//
// Unknown fields are rejected rather than ignored: silently dropping a
// misspelled field is how a client ends up believing it set something it did
// not. Malformed JSON is reported with the offending position so the caller
// can find it without guessing.
func (v *Validator) BindJSON(r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" {
		// Strip any "; charset=utf-8" parameter before comparing.
		mediaType := strings.TrimSpace(strings.SplitN(ct, ";", 2)[0])
		if !strings.EqualFold(mediaType, "application/json") {
			return apperr.Unsupported("Content-Type must be application/json")
		}
	}

	decoder := json.NewDecoder(io.LimitReader(r.Body, maxJSONBody))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return decodeError(err)
	}

	// A second JSON value after the first means the client sent something
	// other than the single object this endpoint accepts.
	if decoder.More() {
		return apperr.Validation("request body must contain exactly one JSON object")
	}

	return v.Struct(dst)
}

func decodeError(err error) error {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError

	switch {
	case errors.Is(err, io.EOF):
		return apperr.Validation("request body must not be empty")

	case errors.As(err, &syntaxErr):
		return apperr.Validation(
			fmt.Sprintf("request body contains malformed JSON at position %d", syntaxErr.Offset),
		)

	case errors.As(err, &typeErr):
		if typeErr.Field != "" {
			return apperr.ValidationFields("request contains invalid fields", map[string]string{
				typeErr.Field: fmt.Sprintf("must be of type %s", typeErr.Type),
			})
		}
		return apperr.Validation("request body contains a value of the wrong type")

	// The decoder reports unknown fields only as a plain error string, so
	// matching on the prefix is the only way to surface the field name.
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return apperr.ValidationFields("request contains unknown fields", map[string]string{
			field: "unknown field",
		})

	case errors.Is(err, io.ErrUnexpectedEOF):
		return apperr.Validation("request body contains incomplete JSON")

	default:
		return apperr.Validation("request body could not be decoded")
	}
}
