package database

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PostgreSQL SQLSTATE codes worth reacting to. Matching on these rather than
// on message text keeps the checks stable across server versions and locales.
const (
	codeUniqueViolation     = "23505"
	codeForeignKeyViolation = "23503"
	codeCheckViolation      = "23514"
	codeNotNullViolation    = "23502"
)

// IsNoRows reports whether a query returned nothing. Services translate this
// into a domain not-found error rather than leaking the driver's sentinel.
func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

// IsUniqueViolation reports a duplicate key. Letting the database decide is
// race-free, unlike a SELECT-then-INSERT check that two requests can both
// pass before either writes.
func IsUniqueViolation(err error) bool {
	return hasCode(err, codeUniqueViolation)
}

// IsForeignKeyViolation reports a reference to a row that does not exist, or
// a delete blocked by a dependent row.
func IsForeignKeyViolation(err error) bool {
	return hasCode(err, codeForeignKeyViolation)
}

// IsCheckViolation reports a value rejected by a CHECK constraint, such as a
// negative quantity or an unrecognised status.
func IsCheckViolation(err error) bool {
	return hasCode(err, codeCheckViolation)
}

// IsNotNullViolation reports a missing required column.
func IsNotNullViolation(err error) bool {
	return hasCode(err, codeNotNullViolation)
}

// ConstraintName returns the constraint a violation refers to, so a service
// can tell which of several unique indexes was hit. It is empty when the
// error is not a Postgres constraint error.
func ConstraintName(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.ConstraintName
	}
	return ""
}

func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
