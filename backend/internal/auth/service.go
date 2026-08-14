package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

// dummyHash is a valid bcrypt hash of a value nobody knows.
//
// When sign-in is attempted for an address that does not exist, the password
// is still compared — against this — so a missing account and a wrong
// password take the same time. Skipping the comparison would let an attacker
// enumerate registered customers by measuring response latency.
const dummyHash = "$2a$12$LQV3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewYqEuqEGiRPfLNe"

// invalidCredentials is deliberately identical for both failure modes, so the
// response body reveals no more than the timing does.
func invalidCredentials() error {
	return apperr.Unauthorized("invalid email or password")
}

type Service struct {
	repo   Repository
	tokens *authcore.Manager
}

func NewService(repo Repository, tokens *authcore.Manager) *Service {
	return &Service{repo: repo, tokens: tokens}
}

// Register creates a customer account.
//
// The role is hardcoded rather than taken from the request: accepting it from
// the client would let anyone register themselves as an administrator.
// Administrators are provisioned by the seed command instead.
func (s *Service) Register(ctx context.Context, req RegisterRequest, meta requestMeta) (session, error) {
	passwordHash, err := authcore.HashPassword(req.Password)
	if err != nil {
		return session{}, err
	}

	user, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Email:        normaliseEmail(req.Email),
		PasswordHash: passwordHash,
		Role:         string(authcore.RoleCustomer),
		FullName:     strings.TrimSpace(req.FullName),
		Phone:        strings.TrimSpace(req.Phone),
	})
	if err != nil {
		// Letting the unique index decide avoids the race in a
		// check-then-insert, where two concurrent signups both see a free
		// address and one then fails with a raw constraint error.
		if database.IsUniqueViolation(err) {
			return session{}, apperr.Conflict("an account with this email already exists")
		}
		return session{}, apperr.Internal(fmt.Errorf("create user: %w", err))
	}

	return s.issueSession(ctx, user, meta)
}

// Login verifies credentials and starts a session.
func (s *Service) Login(ctx context.Context, req LoginRequest, meta requestMeta) (session, error) {
	user, err := s.repo.GetUserByEmail(ctx, normaliseEmail(req.Email))
	if err != nil {
		if database.IsNoRows(err) {
			// Burn the same time a real comparison would take.
			authcore.VerifyPassword(dummyHash, req.Password)
			return session{}, invalidCredentials()
		}
		return session{}, apperr.Internal(fmt.Errorf("get user by email: %w", err))
	}

	if !authcore.VerifyPassword(user.PasswordHash, req.Password) {
		return session{}, invalidCredentials()
	}

	// A deactivated account is reported as a distinct, non-enumerating
	// message: the credentials were correct, so this leaks nothing new.
	if !user.IsActive {
		return session{}, apperr.Forbidden("this account has been deactivated")
	}

	return s.issueSession(ctx, user, meta)
}

// Refresh exchanges a refresh token for a new pair, rotating the old one.
//
// Rotation means a stolen refresh token is usable at most once before the
// legitimate client's next refresh invalidates it.
func (s *Service) Refresh(ctx context.Context, refreshToken string, meta requestMeta) (session, error) {
	if refreshToken == "" {
		return session{}, apperr.Unauthorized("refresh token is missing")
	}

	row, err := s.repo.GetActiveRefreshToken(ctx, authcore.HashRefreshToken(refreshToken))
	if err != nil {
		// The query already filters out revoked and expired tokens, so "no
		// rows" covers every way a token can be unusable.
		if database.IsNoRows(err) {
			return session{}, apperr.Unauthorized("refresh token is invalid or has expired")
		}
		return session{}, apperr.Internal(fmt.Errorf("get refresh token: %w", err))
	}

	if _, err := s.repo.RevokeRefreshToken(ctx, row.RefreshToken.TokenHash); err != nil {
		return session{}, apperr.Internal(fmt.Errorf("revoke refresh token: %w", err))
	}

	return s.issueSession(ctx, row.User, meta)
}

// Logout revokes a single refresh token.
//
// An unknown token is not an error: signing out must succeed from the user's
// point of view whatever state the token was in.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}

	if _, err := s.repo.RevokeRefreshToken(ctx, authcore.HashRefreshToken(refreshToken)); err != nil {
		return apperr.Internal(fmt.Errorf("revoke refresh token: %w", err))
	}
	return nil
}

// LogoutAll ends every session for a user, on every device.
func (s *Service) LogoutAll(ctx context.Context, userID uuid.UUID) error {
	if _, err := s.repo.RevokeAllUserRefreshTokens(ctx, userID); err != nil {
		return apperr.Internal(fmt.Errorf("revoke all refresh tokens: %w", err))
	}
	return nil
}

// Me returns the signed-in user's profile.
func (s *Service) Me(ctx context.Context, userID uuid.UUID) (UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if database.IsNoRows(err) {
			return UserResponse{}, apperr.NotFound("user")
		}
		return UserResponse{}, apperr.Internal(fmt.Errorf("get user: %w", err))
	}
	return toUserResponse(user), nil
}

// UpdateProfile changes the name and phone on an account. Email is not
// editable here: changing it is an identity change that needs verification.
func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdateProfileRequest) (UserResponse, error) {
	user, err := s.repo.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		ID:       userID,
		FullName: strings.TrimSpace(req.FullName),
		Phone:    strings.TrimSpace(req.Phone),
	})
	if err != nil {
		if database.IsNoRows(err) {
			return UserResponse{}, apperr.NotFound("user")
		}
		return UserResponse{}, apperr.Internal(fmt.Errorf("update profile: %w", err))
	}
	return toUserResponse(user), nil
}

// ChangePassword re-verifies the current password and then ends every other
// session, so that changing a password after a suspected compromise actually
// locks the other party out.
func (s *Service) ChangePassword(ctx context.Context, userID uuid.UUID, req ChangePasswordRequest) error {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		if database.IsNoRows(err) {
			return apperr.NotFound("user")
		}
		return apperr.Internal(fmt.Errorf("get user: %w", err))
	}

	if !authcore.VerifyPassword(user.PasswordHash, req.CurrentPassword) {
		return apperr.ValidationFields("current password is incorrect", map[string]string{
			"current_password": "does not match your current password",
		})
	}

	if req.NewPassword == req.CurrentPassword {
		return apperr.ValidationFields("new password must differ", map[string]string{
			"new_password": "must be different from the current password",
		})
	}

	passwordHash, err := authcore.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: passwordHash,
	}); err != nil {
		return apperr.Internal(fmt.Errorf("update password: %w", err))
	}

	return s.LogoutAll(ctx, userID)
}

// PurgeStaleTokens drops expired and long-revoked rows. Called from a
// background sweep so refresh_tokens does not grow without bound.
func (s *Service) PurgeStaleTokens(ctx context.Context) (int64, error) {
	deleted, err := s.repo.DeleteStaleRefreshTokens(ctx)
	if err != nil {
		return 0, apperr.Internal(fmt.Errorf("purge refresh tokens: %w", err))
	}
	return deleted, nil
}

// issueSession mints the access/refresh pair for an authenticated user.
func (s *Service) issueSession(ctx context.Context, user db.User, meta requestMeta) (session, error) {
	role := authcore.Role(user.Role)
	if !role.Valid() {
		// Only reachable if the role column was edited outside the
		// application, which must not silently grant access.
		return session{}, apperr.Internal(fmt.Errorf("user %s has unknown role %q", user.ID, user.Role))
	}

	// The expiry timestamp is discarded: clients are told the lifetime in
	// seconds instead, which does not depend on their clock being correct.
	accessToken, _, err := s.tokens.GenerateAccess(user.ID, role)
	if err != nil {
		return session{}, apperr.Internal(err)
	}

	refreshPlain, refreshHash, refreshExpires, err := s.tokens.GenerateRefresh()
	if err != nil {
		return session{}, apperr.Internal(err)
	}

	if _, err := s.repo.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		UserID:    user.ID,
		TokenHash: refreshHash,
		UserAgent: meta.UserAgent,
		IpAddress: meta.IP,
		ExpiresAt: refreshExpires,
	}); err != nil {
		return session{}, apperr.Internal(fmt.Errorf("store refresh token: %w", err))
	}

	return session{
		response: AuthResponse{
			AccessToken: accessToken,
			TokenType:   "Bearer",
			ExpiresIn:   int64(s.tokens.AccessTTL().Seconds()),
			User:        toUserResponse(user),
		},
		refreshToken:   refreshPlain,
		refreshExpires: refreshExpires,
	}, nil
}

// requestMeta records where a session was started, for the account's device
// list and for investigating a compromise.
type requestMeta struct {
	UserAgent string
	IP        string
}

// normaliseEmail trims and lowercases so that a stray capital or space cannot
// create a second account for the same person. The column is citext, so this
// is about consistent storage rather than about matching.
func normaliseEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
