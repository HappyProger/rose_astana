package bouquet

import (
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// A bouquet has to be assemblable by hand and recognisable as a bouquet, so
// the constructor refuses the degenerate ends of the range rather than letting
// a florist discover them on the order sheet.
const (
	minStemsPerBouquet = 3
	maxStemsPerBouquet = 201
	maxFlowerTypes     = 12
)

// FlowerOption is one entry in the storefront palette.
type FlowerOption struct {
	ID       uuid.UUID `json:"id"`
	Slug     string    `json:"slug"`
	Name     string    `json:"name"`
	Price    int64     `json:"price"`
	ImageURL string    `json:"image_url,omitempty"`
	// ColorHex renders a swatch when a photo has not been uploaded yet, so the
	// palette still reads as a palette.
	ColorHex string `json:"color_hex,omitempty"`
	// Stems in stock. Shown to the customer and used to cap the stepper.
	StockQuantity int32 `json:"stock_quantity"`
	MinPerBouquet int32 `json:"min_per_bouquet"`
	MaxPerBouquet int32 `json:"max_per_bouquet"`
}

type WrappingOption struct {
	ID          uuid.UUID `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Price       int64     `json:"price"`
	ImageURL    string    `json:"image_url,omitempty"`
}

// Options is everything the constructor needs to render, in one response:
// two round trips for one screen is one too many.
type Options struct {
	Flowers   []FlowerOption   `json:"flowers"`
	Wrappings []WrappingOption `json:"wrappings"`
	// Bounds the UI enforces so a rejected bouquet is a rare surprise rather
	// than the normal way to learn the rules.
	MinStems int `json:"min_stems"`
	MaxStems int `json:"max_stems"`
	MaxTypes int `json:"max_types"`
}

// AssembleRequest is the customer's bouquet.
//
// WrappingID is a pointer because wrapping is optional: null (or absent) means
// the stems as they are, at no extra charge.
type AssembleRequest struct {
	Items      []AssembleItem `json:"items"       validate:"required,min=1,max=12,dive"`
	WrappingID *uuid.UUID     `json:"wrapping_id"`
}

type AssembleItem struct {
	FlowerID uuid.UUID `json:"flower_id" validate:"required"`
	Quantity int32     `json:"quantity"  validate:"required,gt=0,lte=201"`
}

// CompositionLine is one stem type as stored in the bouquet's snapshot.
//
// Names are copied in rather than referenced: this is what the florist
// assembles from and what the order shows years later, and it has to stay
// readable after the flower row is renamed or deleted.
type CompositionLine struct {
	FlowerID uuid.UUID `json:"flower_id"`
	NameRu   string    `json:"name_ru"`
	NameKk   string    `json:"name_kk"`
	Quantity int32     `json:"quantity"`
	Price    int64     `json:"unit_price"`
	Total    int64     `json:"total"`
}

// Composition is the full snapshot, wrapping included.
type Composition struct {
	Flowers        []CompositionLine `json:"flowers"`
	WrappingNameRu string            `json:"wrapping_name_ru"`
	WrappingNameKk string            `json:"wrapping_name_kk"`
	WrappingPrice  int64             `json:"wrapping_price"`
}

// AssembledBouquet is what the customer gets back after assembling.
type AssembledBouquet struct {
	ID            uuid.UUID `json:"id"`
	FlowersTotal  int64     `json:"flowers_total"`
	WrappingPrice int64     `json:"wrapping_price"`
	Total         int64     `json:"total"`
	StemCount     int32     `json:"stem_count"`
}

// --- admin -------------------------------------------------------------------

type AdminFlower struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	NameRu        string    `json:"name_ru"`
	NameKk        string    `json:"name_kk"`
	Price         int64     `json:"price"`
	StockQuantity int32     `json:"stock_quantity"`
	ImagePath     *string   `json:"image_path,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	ColorHex      string    `json:"color_hex"`
	MinPerBouquet int32     `json:"min_per_bouquet"`
	MaxPerBouquet int32     `json:"max_per_bouquet"`
	IsActive      bool      `json:"is_active"`
	SortOrder     int32     `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
}

type SaveFlowerRequest struct {
	Slug          string  `json:"slug"            validate:"required,slug,max=120"`
	NameRu        string  `json:"name_ru"         validate:"required,max=160"`
	NameKk        string  `json:"name_kk"         validate:"required,max=160"`
	Price         int64   `json:"price"           validate:"required,gt=0"`
	StockQuantity int32   `json:"stock_quantity"  validate:"gte=0"`
	ImagePath     *string `json:"image_path"      validate:"omitempty,max=400"`
	ColorHex      string  `json:"color_hex"       validate:"omitempty,hexcolor"`
	MinPerBouquet int32   `json:"min_per_bouquet" validate:"gte=1,lte=201"`
	MaxPerBouquet int32   `json:"max_per_bouquet" validate:"gte=1,lte=201"`
	IsActive      bool    `json:"is_active"`
	SortOrder     int32   `json:"sort_order"      validate:"gte=0,lte=10000"`
}

type AdminWrapping struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	NameRu        string    `json:"name_ru"`
	NameKk        string    `json:"name_kk"`
	DescriptionRu string    `json:"description_ru"`
	DescriptionKk string    `json:"description_kk"`
	Price         int64     `json:"price"`
	ImagePath     *string   `json:"image_path,omitempty"`
	ImageURL      string    `json:"image_url,omitempty"`
	IsActive      bool      `json:"is_active"`
	SortOrder     int32     `json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
}

type SaveWrappingRequest struct {
	Slug          string  `json:"slug"           validate:"required,slug,max=120"`
	NameRu        string  `json:"name_ru"        validate:"required,max=160"`
	NameKk        string  `json:"name_kk"        validate:"required,max=160"`
	DescriptionRu string  `json:"description_ru" validate:"max=1000"`
	DescriptionKk string  `json:"description_kk" validate:"max=1000"`
	Price         int64   `json:"price"          validate:"gte=0"`
	ImagePath     *string `json:"image_path"     validate:"omitempty,max=400"`
	IsActive      bool    `json:"is_active"`
	SortOrder     int32   `json:"sort_order"     validate:"gte=0,lte=10000"`
}

type urlBuilder interface {
	URL(path string) string
}

func toFlowerOption(row db.Flower, lang locale.Locale, urls urlBuilder) FlowerOption {
	return FlowerOption{
		ID:            row.ID,
		Slug:          row.Slug,
		Name:          locale.Pick(lang, row.NameRu, row.NameKk),
		Price:         row.Price,
		ImageURL:      optionalURL(row.ImagePath, urls),
		ColorHex:      row.ColorHex,
		StockQuantity: row.StockQuantity,
		MinPerBouquet: row.MinPerBouquet,
		MaxPerBouquet: row.MaxPerBouquet,
	}
}

func toWrappingOption(row db.Wrapping, lang locale.Locale, urls urlBuilder) WrappingOption {
	return WrappingOption{
		ID:          row.ID,
		Slug:        row.Slug,
		Name:        locale.Pick(lang, row.NameRu, row.NameKk),
		Description: locale.Pick(lang, row.DescriptionRu, row.DescriptionKk),
		Price:       row.Price,
		ImageURL:    optionalURL(row.ImagePath, urls),
	}
}

func toAdminFlower(row db.Flower, urls urlBuilder) AdminFlower {
	return AdminFlower{
		ID:            row.ID,
		Slug:          row.Slug,
		NameRu:        row.NameRu,
		NameKk:        row.NameKk,
		Price:         row.Price,
		StockQuantity: row.StockQuantity,
		ImagePath:     row.ImagePath,
		ImageURL:      optionalURL(row.ImagePath, urls),
		ColorHex:      row.ColorHex,
		MinPerBouquet: row.MinPerBouquet,
		MaxPerBouquet: row.MaxPerBouquet,
		IsActive:      row.IsActive,
		SortOrder:     row.SortOrder,
		CreatedAt:     row.CreatedAt,
	}
}

func toAdminWrapping(row db.Wrapping, urls urlBuilder) AdminWrapping {
	return AdminWrapping{
		ID:            row.ID,
		Slug:          row.Slug,
		NameRu:        row.NameRu,
		NameKk:        row.NameKk,
		DescriptionRu: row.DescriptionRu,
		DescriptionKk: row.DescriptionKk,
		Price:         row.Price,
		ImagePath:     row.ImagePath,
		ImageURL:      optionalURL(row.ImagePath, urls),
		IsActive:      row.IsActive,
		SortOrder:     row.SortOrder,
		CreatedAt:     row.CreatedAt,
	}
}

func optionalURL(path *string, urls urlBuilder) string {
	if path == nil || *path == "" {
		return ""
	}
	return urls.URL(*path)
}
