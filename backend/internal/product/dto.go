package product

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// Sort keys accepted by the catalog. The value reaches SQL as a string, so it
// is checked against this list before use; the CASE expression in the query
// would silently fall back to the default for anything unrecognised, which
// would look to the user like the sort control is broken.
const (
	SortNewest    = "newest"
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"
	SortRating    = "rating"
	SortPopular   = "popular"
	SortName      = "name"
)

func validSort(sort string) bool {
	switch sort {
	case SortNewest, SortPriceAsc, SortPriceDesc, SortRating, SortPopular, SortName:
		return true
	default:
		return false
	}
}

// Attribute is one characteristic as stored in the attributes jsonb column:
// bouquet height, stem count, packaging. Free-form per product, which is why
// it lives in jsonb rather than in columns.
type Attribute struct {
	Key     string `json:"key"      validate:"required,max=60"`
	LabelRu string `json:"label_ru" validate:"required,max=120"`
	LabelKk string `json:"label_kk" validate:"required,max=120"`
	ValueRu string `json:"value_ru" validate:"required,max=300"`
	ValueKk string `json:"value_kk" validate:"required,max=300"`
}

// AttributeView is the resolved, single-language form shown on a product page.
type AttributeView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
}

type ImageView struct {
	ID  uuid.UUID `json:"id"`
	URL string    `json:"url"`
	Alt string    `json:"alt"`
}

type ImageAdminView struct {
	ID        uuid.UUID `json:"id"`
	Path      string    `json:"path"`
	URL       string    `json:"url"`
	AltRu     string    `json:"alt_ru"`
	AltKk     string    `json:"alt_kk"`
	SortOrder int32     `json:"sort_order"`
}

// ListItem is a catalog card.
type ListItem struct {
	ID           uuid.UUID   `json:"id"`
	Slug         string      `json:"slug"`
	Name         string      `json:"name"`
	Price        int64       `json:"price"`
	OldPrice     *int64      `json:"old_price,omitempty"`
	ImageURL     string      `json:"image_url,omitempty"`
	Images       []ImageView `json:"images,omitempty"`
	CategorySlug string      `json:"category_slug"`
	CategoryName string      `json:"category_name"`
	InStock      bool        `json:"in_stock"`
	IsFeatured   bool        `json:"is_featured"`
	RatingAvg    float64     `json:"rating_avg"`
	ReviewCount  int32       `json:"review_count"`
}

// Detail is the product page.
type Detail struct {
	ListItem
	Description   string          `json:"description"`
	SKU           *string         `json:"sku,omitempty"`
	StockQuantity int32           `json:"stock_quantity"`
	Attributes    []AttributeView `json:"attributes"`
	Images        []ImageView     `json:"images"`
}

// AdminListItem and AdminDetail carry both languages and the editorial flags.
type AdminListItem struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	NameRu        string    `json:"name_ru"`
	NameKk        string    `json:"name_kk"`
	Price         int64     `json:"price"`
	OldPrice      *int64    `json:"old_price,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	CategoryID    uuid.UUID `json:"category_id"`
	CategorySlug  string    `json:"category_slug"`
	CategoryName  string    `json:"category_name"`
	StockQuantity int32     `json:"stock_quantity"`
	IsActive      bool      `json:"is_active"`
	IsFeatured    bool      `json:"is_featured"`
	RatingAvg     float64   `json:"rating_avg"`
	ReviewCount   int32     `json:"review_count"`
	CreatedAt     time.Time `json:"created_at"`
}

type AdminDetail struct {
	ID            uuid.UUID        `json:"id"`
	Slug          string           `json:"slug"`
	CategoryID    uuid.UUID        `json:"category_id"`
	SKU           *string          `json:"sku,omitempty"`
	NameRu        string           `json:"name_ru"`
	NameKk        string           `json:"name_kk"`
	DescriptionRu string           `json:"description_ru"`
	DescriptionKk string           `json:"description_kk"`
	Price         int64            `json:"price"`
	OldPrice      *int64           `json:"old_price,omitempty"`
	StockQuantity int32            `json:"stock_quantity"`
	IsActive      bool             `json:"is_active"`
	IsFeatured    bool             `json:"is_featured"`
	Attributes    []Attribute      `json:"attributes"`
	Images        []ImageAdminView `json:"images"`
	RatingAvg     float64          `json:"rating_avg"`
	ReviewCount   int32            `json:"review_count"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

type SaveRequest struct {
	Slug          string      `json:"slug"           validate:"required,slug,max=140"`
	CategoryID    uuid.UUID   `json:"category_id"    validate:"required"`
	SKU           *string     `json:"sku"            validate:"omitempty,max=60"`
	NameRu        string      `json:"name_ru"        validate:"required,max=200"`
	NameKk        string      `json:"name_kk"        validate:"required,max=200"`
	DescriptionRu string      `json:"description_ru" validate:"max=5000"`
	DescriptionKk string      `json:"description_kk" validate:"max=5000"`
	Price         int64       `json:"price"          validate:"required,gt=0"`
	OldPrice      *int64      `json:"old_price"      validate:"omitempty,gt=0"`
	StockQuantity int32       `json:"stock_quantity" validate:"gte=0"`
	IsActive      bool        `json:"is_active"`
	IsFeatured    bool        `json:"is_featured"`
	Attributes    []Attribute `json:"attributes"     validate:"omitempty,max=30,dive"`
}

type AddImageRequest struct {
	Path      string `json:"path"       validate:"required,max=400"`
	AltRu     string `json:"alt_ru"     validate:"max=200"`
	AltKk     string `json:"alt_kk"     validate:"max=200"`
	SortOrder int32  `json:"sort_order" validate:"gte=0,lte=1000"`
}

type ReorderImagesRequest struct {
	// ImageIDs in their new display order. The first is the primary image.
	ImageIDs []uuid.UUID `json:"image_ids" validate:"required,min=1,max=30"`
}

// PriceRange bounds the catalog's price filter.
type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

type urlBuilder interface {
	URL(path string) string
}

// decodeAttributes reads the jsonb column.
//
// A malformed or empty value yields an empty slice rather than an error: a
// product page must still render if one product's attributes were corrupted
// by a manual database edit.
func decodeAttributes(raw []byte) []Attribute {
	if len(raw) == 0 {
		return nil
	}

	var attributes []Attribute
	if err := json.Unmarshal(raw, &attributes); err != nil {
		return nil
	}
	return attributes
}

func localiseAttributes(raw []byte, lang locale.Locale) []AttributeView {
	attributes := decodeAttributes(raw)

	views := make([]AttributeView, 0, len(attributes))
	for _, attribute := range attributes {
		views = append(views, AttributeView{
			Key:   attribute.Key,
			Label: locale.Pick(lang, attribute.LabelRu, attribute.LabelKk),
			Value: locale.Pick(lang, attribute.ValueRu, attribute.ValueKk),
		})
	}
	return views
}

func toListItem(row db.ListProductsRow, lang locale.Locale, urls urlBuilder) ListItem {
	return ListItem{
		ID:           row.ID,
		Slug:         row.Slug,
		Name:         locale.Pick(lang, row.NameRu, row.NameKk),
		Price:        row.Price,
		OldPrice:     row.OldPrice,
		ImageURL:     optionalURL(row.PrimaryImage, urls),
		CategorySlug: row.CategorySlug,
		CategoryName: locale.Pick(lang, row.CategoryNameRu, row.CategoryNameKk),
		InStock:      row.StockQuantity > 0,
		IsFeatured:   row.IsFeatured,
		RatingAvg:    row.RatingAvg,
		ReviewCount:  row.ReviewCount,
	}
}

func toAdminListItem(row db.ListProductsRow, urls urlBuilder) AdminListItem {
	return AdminListItem{
		ID:            row.ID,
		Slug:          row.Slug,
		NameRu:        row.NameRu,
		NameKk:        row.NameKk,
		Price:         row.Price,
		OldPrice:      row.OldPrice,
		ImageURL:      optionalURL(row.PrimaryImage, urls),
		CategoryID:    row.CategoryID,
		CategorySlug:  row.CategorySlug,
		CategoryName:  row.CategoryNameRu,
		StockQuantity: row.StockQuantity,
		IsActive:      row.IsActive,
		IsFeatured:    row.IsFeatured,
		RatingAvg:     row.RatingAvg,
		ReviewCount:   row.ReviewCount,
		CreatedAt:     row.CreatedAt,
	}
}

func featuredToListItem(row db.ListFeaturedProductsRow, lang locale.Locale, urls urlBuilder) ListItem {
	return ListItem{
		ID:           row.ID,
		Slug:         row.Slug,
		Name:         locale.Pick(lang, row.NameRu, row.NameKk),
		Price:        row.Price,
		OldPrice:     row.OldPrice,
		ImageURL:     optionalURL(row.PrimaryImage, urls),
		CategorySlug: row.CategorySlug,
		CategoryName: locale.Pick(lang, row.CategoryNameRu, row.CategoryNameKk),
		InStock:      row.StockQuantity > 0,
		IsFeatured:   row.IsFeatured,
		RatingAvg:    row.RatingAvg,
		ReviewCount:  row.ReviewCount,
	}
}

func relatedToListItem(row db.ListRelatedProductsRow, lang locale.Locale, urls urlBuilder) ListItem {
	return ListItem{
		ID:           row.ID,
		Slug:         row.Slug,
		Name:         locale.Pick(lang, row.NameRu, row.NameKk),
		Price:        row.Price,
		OldPrice:     row.OldPrice,
		ImageURL:     optionalURL(row.PrimaryImage, urls),
		CategorySlug: row.CategorySlug,
		CategoryName: locale.Pick(lang, row.CategoryNameRu, row.CategoryNameKk),
		InStock:      row.StockQuantity > 0,
		IsFeatured:   row.IsFeatured,
		RatingAvg:    row.RatingAvg,
		ReviewCount:  row.ReviewCount,
	}
}

func toImageViews(rows []db.ProductImage, lang locale.Locale, urls urlBuilder) []ImageView {
	views := make([]ImageView, 0, len(rows))
	for _, row := range rows {
		views = append(views, ImageView{
			ID:  row.ID,
			URL: urls.URL(row.Path),
			Alt: locale.Pick(lang, row.AltRu, row.AltKk),
		})
	}
	return views
}

func toImageAdminViews(rows []db.ProductImage, urls urlBuilder) []ImageAdminView {
	views := make([]ImageAdminView, 0, len(rows))
	for _, row := range rows {
		views = append(views, ImageAdminView{
			ID:        row.ID,
			Path:      row.Path,
			URL:       urls.URL(row.Path),
			AltRu:     row.AltRu,
			AltKk:     row.AltKk,
			SortOrder: row.SortOrder,
		})
	}
	return views
}

func optionalURL(path string, urls urlBuilder) string {
	if path == "" {
		return ""
	}
	return urls.URL(path)
}
