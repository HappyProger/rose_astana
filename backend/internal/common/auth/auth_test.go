package auth

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

const testSecret = "test-secret-that-is-long-enough-for-hs256"

func testManager(t *testing.T) *Manager {
	t.Helper()
	return NewManager(config.JWT{
		Secret:     testSecret,
		Issuer:     "gulder.kz",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
	})
}

func TestAccessTokenRoundTrip(t *testing.T) {
	manager := testManager(t)
	userID := uuid.New()

	token, expiresAt, err := manager.GenerateAccess(userID, RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	if !expiresAt.After(time.Now()) {
		t.Errorf("expiry %v is not in the future", expiresAt)
	}

	identity, err := manager.ParseAccess(token)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}

	if identity.UserID != userID {
		t.Errorf("user id = %v, want %v", identity.UserID, userID)
	}
	if identity.Role != RoleAdmin {
		t.Errorf("role = %q, want %q", identity.Role, RoleAdmin)
	}
	if !identity.IsAdmin() {
		t.Error("IsAdmin() = false for an admin token")
	}
}

// A token signed with a different key must be rejected. This is the check
// that stands between the admin panel and anyone who can craft a JWT.
func TestParseAccessRejectsForeignSignature(t *testing.T) {
	issuer := testManager(t)
	token, _, err := issuer.GenerateAccess(uuid.New(), RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	attacker := NewManager(config.JWT{
		Secret:    "a-completely-different-secret-value-32ch",
		Issuer:    "gulder.kz",
		AccessTTL: 15 * time.Minute,
	})

	if _, err := attacker.ParseAccess(token); err == nil {
		t.Fatal("a token signed with another key was accepted")
	}
}

// The "none" algorithm is the classic JWT bypass: an unsigned token whose
// claims say whatever the attacker wants. Pinning the accepted methods to
// HMAC is what prevents it, so it is worth an explicit test.
func TestParseAccessRejectsNoneAlgorithm(t *testing.T) {
	manager := testManager(t)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   uuid.NewString(),
			Issuer:    "gulder.kz",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		Role: RoleAdmin,
	}

	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("build unsigned token: %v", err)
	}

	if _, err := manager.ParseAccess(unsigned); err == nil {
		t.Fatal("an alg=none token was accepted")
	}
}

func TestParseAccessRejectsExpiredToken(t *testing.T) {
	// A negative TTL produces a token that was already expired when issued.
	manager := NewManager(config.JWT{
		Secret:    testSecret,
		Issuer:    "gulder.kz",
		AccessTTL: -time.Minute,
	})

	token, _, err := manager.GenerateAccess(uuid.New(), RoleCustomer)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	_, err = manager.ParseAccess(token)
	if err == nil {
		t.Fatal("an expired token was accepted")
	}

	// Clients rely on this distinction to know they should refresh rather
	// than send the user back to the sign-in form.
	if !apperr.IsKind(err, apperr.KindUnauthorized) {
		t.Errorf("error kind = %v, want unauthorized", err)
	}
	if !strings.Contains(err.Error(), "expired") {
		t.Errorf("error %q does not mention expiry", err)
	}
}

func TestParseAccessRejectsWrongIssuer(t *testing.T) {
	other := NewManager(config.JWT{
		Secret:    testSecret,
		Issuer:    "someone-else",
		AccessTTL: time.Hour,
	})

	token, _, err := other.GenerateAccess(uuid.New(), RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	if _, err := testManager(t).ParseAccess(token); err == nil {
		t.Fatal("a token from another issuer was accepted")
	}
}

func TestGenerateAccessTokensAreUnique(t *testing.T) {
	manager := testManager(t)
	userID := uuid.New()

	first, _, err := manager.GenerateAccess(userID, RoleCustomer)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}
	second, _, err := manager.GenerateAccess(userID, RoleCustomer)
	if err != nil {
		t.Fatalf("GenerateAccess: %v", err)
	}

	// The jti claim makes each token individually identifiable, which is what
	// would allow revoking one session without touching the others.
	if first == second {
		t.Error("two tokens for the same user are byte-identical; jti is not unique")
	}
}

func TestRefreshTokenIsRandomAndHashed(t *testing.T) {
	manager := testManager(t)

	plain, hash, expiresAt, err := manager.GenerateRefresh()
	if err != nil {
		t.Fatalf("GenerateRefresh: %v", err)
	}

	if plain == "" || hash == "" {
		t.Fatal("GenerateRefresh returned an empty token or hash")
	}
	if plain == hash {
		t.Fatal("the stored hash equals the plaintext token")
	}
	if !expiresAt.After(time.Now()) {
		t.Errorf("expiry %v is not in the future", expiresAt)
	}

	if got := HashRefreshToken(plain); got != hash {
		t.Errorf("HashRefreshToken is not deterministic: %q vs %q", got, hash)
	}

	other, _, _, err := manager.GenerateRefresh()
	if err != nil {
		t.Fatalf("GenerateRefresh: %v", err)
	}
	if other == plain {
		t.Error("two refresh tokens collided; the source is not random")
	}
}

func TestPasswordHashing(t *testing.T) {
	const password = "correct horse battery staple"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if hash == password {
		t.Fatal("the password was stored in plaintext")
	}
	if !VerifyPassword(hash, password) {
		t.Error("VerifyPassword rejected the correct password")
	}
	if VerifyPassword(hash, "wrong password") {
		t.Error("VerifyPassword accepted an incorrect password")
	}

	// bcrypt salts every hash, so the same password must not produce the same
	// digest twice — otherwise identical passwords would be visible in a dump.
	second, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == second {
		t.Error("hashing the same password twice produced identical output")
	}
}

// bcrypt ignores input past 72 bytes. Accepting a longer password would make
// two different passwords interchangeable, so it must be refused outright.
func TestHashPasswordRejectsOversizedInput(t *testing.T) {
	_, err := HashPassword(strings.Repeat("a", maxPasswordBytes+1))
	if err == nil {
		t.Fatal("a password longer than bcrypt's limit was accepted")
	}
	if !apperr.IsKind(err, apperr.KindValidation) {
		t.Errorf("error kind = %v, want validation", err)
	}
}

func TestIdentityContextRoundTrip(t *testing.T) {
	want := Identity{UserID: uuid.New(), Role: RoleAdmin}

	ctx := WithIdentity(context.Background(), want)

	got, ok := IdentityFromContext(ctx)
	if !ok {
		t.Fatal("IdentityFromContext found nothing after WithIdentity")
	}
	if got != want {
		t.Errorf("identity = %+v, want %+v", got, want)
	}
}

func TestIdentityFromEmptyContext(t *testing.T) {
	if _, ok := IdentityFromContext(context.Background()); ok {
		t.Error("IdentityFromContext reported an identity on a bare context")
	}

	if _, err := MustIdentityFromContext(context.Background()); err == nil {
		t.Error("MustIdentityFromContext returned no error on a bare context")
	}
}

func TestRoleValid(t *testing.T) {
	for _, tc := range []struct {
		role Role
		want bool
	}{
		{RoleAdmin, true},
		{RoleCustomer, true},
		{Role(""), false},
		{Role("superuser"), false},
		{Role("ADMIN"), false},
	} {
		if got := tc.role.Valid(); got != tc.want {
			t.Errorf("Role(%q).Valid() = %v, want %v", tc.role, got, tc.want)
		}
	}
}
