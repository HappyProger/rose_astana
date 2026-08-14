// Package auth implements the token and password primitives shared by the
// whole application: issuing and verifying access tokens, minting opaque
// refresh tokens, hashing passwords, and carrying the caller's identity
// through request context.
//
// It knows nothing about users, storage or HTTP. The auth feature builds the
// sign-in flow on top of it, and middleware uses it to authenticate requests.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

// Role enumerates the authorisation levels. The values match the CHECK
// constraint on users.role.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleCustomer Role = "customer"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleCustomer }

// bcryptCost is above the library default of 10. Password verification is
// deliberately slow; 12 keeps sign-in imperceptible to a human while making
// offline cracking of a leaked hash substantially more expensive.
const bcryptCost = 12

// bcrypt silently ignores everything past 72 bytes, which would make two
// different long passwords interchangeable. Rejecting is the honest response.
const maxPasswordBytes = 72

// Claims is the access-token payload. Role travels inside the token so
// authorising a request needs no database round trip.
type Claims struct {
	jwt.RegisteredClaims
	Role Role `json:"role"`
}

// Identity is the authenticated caller, as recovered from a valid token.
type Identity struct {
	UserID uuid.UUID
	Role   Role
}

func (i Identity) IsAdmin() bool { return i.Role == RoleAdmin }

// Manager issues and verifies tokens.
type Manager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewManager(cfg config.JWT) *Manager {
	return &Manager{
		secret:     []byte(cfg.Secret),
		issuer:     cfg.Issuer,
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

func (m *Manager) AccessTTL() time.Duration  { return m.accessTTL }
func (m *Manager) RefreshTTL() time.Duration { return m.refreshTTL }

// GenerateAccess signs a short-lived access token for the user.
//
// The token carries a unique ID (jti) so an individual token can be
// blacklisted later without changing the token format.
func (m *Manager) GenerateAccess(userID uuid.UUID, role Role) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(m.accessTTL)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    m.issuer,
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		Role: role,
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

// ParseAccess verifies a token and returns the identity it asserts.
//
// The allowed signing method is pinned to HMAC. Without that check an
// attacker could present a token signed with "none", or an RS256 token whose
// "key" is our public secret, and the library would accept it.
func (m *Manager) ParseAccess(tokenString string) (Identity, error) {
	var claims Claims

	_, err := jwt.ParseWithClaims(tokenString, &claims,
		func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		// An expired token is worth distinguishing: the client should refresh
		// rather than send the user back to the sign-in form.
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Identity{}, apperr.Unauthorized("access token has expired")
		}
		return Identity{}, apperr.Unauthorized("invalid access token").WithCause(err)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Identity{}, apperr.Unauthorized("invalid access token subject").WithCause(err)
	}

	if !claims.Role.Valid() {
		return Identity{}, apperr.Unauthorized("invalid access token role")
	}

	return Identity{UserID: userID, Role: claims.Role}, nil
}

// GenerateRefresh mints an opaque refresh token.
//
// Refresh tokens are random strings rather than JWTs: they must be revocable,
// which means a database lookup on every use, and once a lookup is required a
// self-describing token buys nothing. Only the hash is stored, so a database
// dump yields no usable tokens.
func (m *Manager) GenerateRefresh() (plaintext, hash string, expiresAt time.Time, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", time.Time{}, fmt.Errorf("generate refresh token: %w", err)
	}

	plaintext = base64.RawURLEncoding.EncodeToString(raw)
	return plaintext, HashRefreshToken(plaintext), time.Now().Add(m.refreshTTL), nil
}

// HashRefreshToken derives the stored form of a refresh token.
//
// Plain SHA-256 is correct here, unlike for passwords: the input is 256 bits
// of entropy from a CSPRNG, so there is no dictionary to attack and a slow
// hash would only add latency to every refresh.
func HashRefreshToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// HashPassword derives a bcrypt hash for storage.
func HashPassword(plaintext string) (string, error) {
	if len(plaintext) > maxPasswordBytes {
		return "", apperr.Validation(
			fmt.Sprintf("password must not exceed %d bytes", maxPasswordBytes))
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword reports whether the plaintext matches the stored hash.
// The boolean return keeps callers from treating a wrong password as an
// infrastructure failure.
func VerifyPassword(hash, plaintext string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext)) == nil
}

type ctxKey struct{}

// WithIdentity attaches the authenticated caller to the request context.
func WithIdentity(ctx context.Context, identity Identity) context.Context {
	return context.WithValue(ctx, ctxKey{}, identity)
}

// IdentityFromContext returns the authenticated caller, if any. Endpoints
// that allow guests use the boolean; protected ones sit behind middleware
// that has already rejected anonymous requests.
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	identity, ok := ctx.Value(ctxKey{}).(Identity)
	return identity, ok
}

// MustIdentityFromContext returns the caller for handlers mounted behind
// RequireAuth, where absence would be a routing mistake rather than a
// client error.
func MustIdentityFromContext(ctx context.Context) (Identity, error) {
	identity, ok := IdentityFromContext(ctx)
	if !ok {
		return Identity{}, apperr.Unauthorized("")
	}
	return identity, nil
}
