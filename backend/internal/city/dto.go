package city

import (
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// Response is the storefront projection: one resolved language, no editorial
// metadata. Keeping it separate from AdminResponse means an inactive city or
// an untranslated field can never leak onto a public page without passing
// through both the query and the mapping layer.
type Response struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Name string    `json:"name"`
}

// AdminResponse carries both languages, because the editor has to see and
// change each one.
type AdminResponse struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	NameRu    string    `json:"name_ru"`
	NameKk    string    `json:"name_kk"`
	SortOrder int32     `json:"sort_order"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpdateRequest is the only write the panel can make. Names and slugs are
// reference data owned by the migration, so they are absent here on purpose:
// there is no request shape that can rename a city or free its slug.
type UpdateRequest struct {
	SortOrder int32 `json:"sort_order" validate:"gte=0,lte=10000"`
	IsActive  bool  `json:"is_active"`
}

func toResponse(row db.City, lang locale.Locale) Response {
	return Response{
		ID:   row.ID,
		Slug: row.Slug,
		Name: locale.Pick(lang, row.NameRu, row.NameKk),
	}
}

func toAdminResponse(row db.City) AdminResponse {
	return AdminResponse{
		ID:        row.ID,
		Slug:      row.Slug,
		NameRu:    row.NameRu,
		NameKk:    row.NameKk,
		SortOrder: row.SortOrder,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
