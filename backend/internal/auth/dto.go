package auth

import (
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
)

// The min=8/max=72 bounds repeated across the password fields below are a
// meaningful floor and bcrypt's input limit respectively; exceeding 72 bytes
// would be silently truncated by the hash, so it is rejected instead.

type RegisterRequest struct {
	Email    string `json:"email"     validate:"required,email,max=255"`
	Password string `json:"password"  validate:"required,min=8,max=72"`
	FullName string `json:"full_name" validate:"required,min=2,max=120"`
	Phone    string `json:"phone"     validate:"required,phone_kz"`
}

type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,max=72"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" validate:"required,min=2,max=120"`
	Phone    string `json:"phone"     validate:"required,phone_kz"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required,max=72"`
	NewPassword     string `json:"new_password"     validate:"required,min=8,max=72"`
}

// UserResponse is the public projection of a user. PasswordHash is absent by
// construction rather than by remembering to strip it.
type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	FullName  string    `json:"full_name"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

// AuthResponse is returned on register, login and refresh.
//
// It carries the access token only. The refresh token travels in an httpOnly
// cookie set by the handler, where JavaScript — and therefore any XSS on the
// storefront — cannot read it.
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	// ExpiresIn is seconds until expiry, which is what OAuth clients expect
	// and what a browser can act on without trusting its own clock.
	ExpiresIn int64        `json:"expires_in"`
	User      UserResponse `json:"user"`
}

// session bundles what the handler needs after a successful authentication:
// the JSON body plus the refresh token it must place in a cookie.
type session struct {
	response       AuthResponse
	refreshToken   string
	refreshExpires time.Time
}

func toUserResponse(user db.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		FullName:  user.FullName,
		Phone:     user.Phone,
		CreatedAt: user.CreatedAt,
	}
}
