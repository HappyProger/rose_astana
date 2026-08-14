package auth

import (
	"context"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
)

// Repository is the slice of persistence this feature needs.
//
// It is declared here, at the point of use, rather than next to the
// implementation: the service depends on exactly these ten methods and can be
// tested against a fake, while *database.Store satisfies it implicitly by
// embedding the generated queries.
type Repository interface {
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (db.User, error)
	UpdateUserProfile(ctx context.Context, arg db.UpdateUserProfileParams) (db.User, error)
	UpdateUserPassword(ctx context.Context, arg db.UpdateUserPasswordParams) error

	CreateRefreshToken(ctx context.Context, arg db.CreateRefreshTokenParams) (db.RefreshToken, error)
	GetActiveRefreshToken(ctx context.Context, tokenHash string) (db.GetActiveRefreshTokenRow, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) (int64, error)
	RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) (int64, error)
	DeleteStaleRefreshTokens(ctx context.Context) (int64, error)
}
