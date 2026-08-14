package category

import (
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// Response is the storefront projection: one resolved language, no editorial
// metadata. Keeping it separate from AdminResponse means a draft category or
// an untranslated field can never leak onto a public page.
type Response struct {
	ID           uuid.UUID  `json:"id"`
	Slug         string     `json:"slug"`
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	ImageURL     string     `json:"image_url,omitempty"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	SortOrder    int32      `json:"sort_order"`
	ProductCount int64      `json:"product_count"`
}

// AdminResponse carries both languages, because the editor has to see and
// change each one.
type AdminResponse struct {
	ID            uuid.UUID  `json:"id"`
	Slug          string     `json:"slug"`
	NameRu        string     `json:"name_ru"`
	NameKk        string     `json:"name_kk"`
	DescriptionRu string     `json:"description_ru"`
	DescriptionKk string     `json:"description_kk"`
	ImagePath     *string    `json:"image_path,omitempty"`
	ImageURL      string     `json:"image_url,omitempty"`
	ParentID      *uuid.UUID `json:"parent_id,omitempty"`
	SortOrder     int32      `json:"sort_order"`
	IsActive      bool       `json:"is_active"`
	ProductCount  int64      `json:"product_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// SaveRequest is the body for both create and update. One shape for both
// keeps the admin form and its validation rules in a single place; a partial
// update would need a separate patch type with pointer fields.
type SaveRequest struct {
	Slug          string     `json:"slug"           validate:"required,slug,max=120"`
	NameRu        string     `json:"name_ru"        validate:"required,max=160"`
	NameKk        string     `json:"name_kk"        validate:"required,max=160"`
	DescriptionRu string     `json:"description_ru" validate:"max=2000"`
	DescriptionKk string     `json:"description_kk" validate:"max=2000"`
	ImagePath     *string    `json:"image_path"     validate:"omitempty,max=400"`
	ParentID      *uuid.UUID `json:"parent_id"`
	SortOrder     int32      `json:"sort_order"     validate:"gte=0,lte=10000"`
	IsActive      bool       `json:"is_active"`
}

// urlBuilder is the one thing this feature needs from storage. Depending on
// the method rather than on the Storage interface keeps the coupling minimal
// and the service trivial to test.
type urlBuilder interface {
	URL(path string) string
}

func toResponse(row db.ListActiveCategoriesRow, lang locale.Locale, urls urlBuilder) Response {
	return Response{
		ID:           row.ID,
		Slug:         row.Slug,
		Name:         locale.Pick(lang, row.NameRu, row.NameKk),
		Description:  locale.Pick(lang, row.DescriptionRu, row.DescriptionKk),
		ImageURL:     imageURL(row.ImagePath, urls),
		ParentID:     row.ParentID,
		SortOrder:    row.SortOrder,
		ProductCount: row.ProductCount,
	}
}

func toAdminResponse(row db.ListAllCategoriesRow, urls urlBuilder) AdminResponse {
	return AdminResponse{
		ID:            row.ID,
		Slug:          row.Slug,
		NameRu:        row.NameRu,
		NameKk:        row.NameKk,
		DescriptionRu: row.DescriptionRu,
		DescriptionKk: row.DescriptionKk,
		ImagePath:     row.ImagePath,
		ImageURL:      imageURL(row.ImagePath, urls),
		ParentID:      row.ParentID,
		SortOrder:     row.SortOrder,
		IsActive:      row.IsActive,
		ProductCount:  row.ProductCount,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}

// entityToAdminResponse converts a plain row, used after create and update
// where no product count has been computed.
func entityToAdminResponse(row db.Category, urls urlBuilder) AdminResponse {
	return AdminResponse{
		ID:            row.ID,
		Slug:          row.Slug,
		NameRu:        row.NameRu,
		NameKk:        row.NameKk,
		DescriptionRu: row.DescriptionRu,
		DescriptionKk: row.DescriptionKk,
		ImagePath:     row.ImagePath,
		ImageURL:      imageURL(row.ImagePath, urls),
		ParentID:      row.ParentID,
		SortOrder:     row.SortOrder,
		IsActive:      row.IsActive,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}

// entityToResponse converts a plain row for the storefront detail endpoint.
func entityToResponse(row db.Category, lang locale.Locale, urls urlBuilder) Response {
	return Response{
		ID:          row.ID,
		Slug:        row.Slug,
		Name:        locale.Pick(lang, row.NameRu, row.NameKk),
		Description: locale.Pick(lang, row.DescriptionRu, row.DescriptionKk),
		ImageURL:    imageURL(row.ImagePath, urls),
		ParentID:    row.ParentID,
		SortOrder:   row.SortOrder,
	}
}

func imageURL(path *string, urls urlBuilder) string {
	if path == nil || *path == "" {
		return ""
	}
	return urls.URL(*path)
}
