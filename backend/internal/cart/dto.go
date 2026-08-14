package cart

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// maxItemQuantity caps a single line. A florist assembles bouquets by hand, so
// an order of ten thousand of one item is a mistake or an attack rather than a
// sale.
const maxItemQuantity = 99

// Kind discriminates the two things a cart line can hold.
const (
	KindProduct = "product"
	KindBouquet = "bouquet"
)

// CompositionLine is one stem type in an assembled bouquet, resolved to the
// reader's language.
type CompositionLine struct {
	Name     string `json:"name"`
	Quantity int32  `json:"quantity"`
	Total    int64  `json:"total"`
}

type Item struct {
	// Kind tells the client which endpoints act on this line and whether to
	// render a composition.
	Kind string `json:"kind"`

	// Exactly one of these is set, matching Kind. They are separate fields
	// rather than one polymorphic id so that a client cannot accidentally
	// pass a bouquet id to a product endpoint and have it silently miss.
	ProductID *uuid.UUID `json:"product_id,omitempty"`
	BouquetID *uuid.UUID `json:"bouquet_id,omitempty"`

	Slug     string `json:"slug,omitempty"`
	Name     string `json:"name"`
	ImageURL string `json:"image_url,omitempty"`

	Price    int64  `json:"price"`
	OldPrice *int64 `json:"old_price,omitempty"`
	Quantity int32  `json:"quantity"`
	Total    int64  `json:"total"`

	// StockQuantity is meaningful for products only; a bouquet's availability
	// depends on every stem in it and is settled at checkout.
	StockQuantity int32 `json:"stock_quantity,omitempty"`

	// Available is false when a product was hidden or sold out after it was
	// added. The line stays visible so the customer understands why the total
	// changed, rather than having items vanish silently.
	Available bool `json:"available"`

	// Composition is the stem breakdown, for bouquet lines only.
	Composition []CompositionLine `json:"composition,omitempty"`
	Wrapping    string            `json:"wrapping,omitempty"`

	// addedAt orders the merged list; not serialised.
	addedAt time.Time `json:"-"`
}

type Response struct {
	Items []Item `json:"items"`
	// Subtotal counts available lines only, so it always matches what
	// checkout will actually charge.
	Subtotal  int64 `json:"subtotal"`
	ItemCount int32 `json:"item_count"`
	// HasUnavailable tells the UI to show a warning before checkout.
	HasUnavailable bool `json:"has_unavailable"`
}

type AddItemRequest struct {
	ProductID uuid.UUID `json:"product_id" validate:"required"`
	Quantity  int32     `json:"quantity"   validate:"required,gt=0,lte=99"`
}

type AddBouquetRequest struct {
	BouquetID uuid.UUID `json:"bouquet_id" validate:"required"`
	Quantity  int32     `json:"quantity"   validate:"required,gt=0,lte=99"`
}

type UpdateItemRequest struct {
	Quantity int32 `json:"quantity" validate:"required,gt=0,lte=99"`
}

type urlBuilder interface {
	URL(path string) string
}

// What an assembled bouquet is called when its wrapping does not name it.
// The same words the order snapshot writes, so a line keeps its label from
// the cart through to the order.
const (
	customBouquetNameRu = "Букет ручной сборки"
	customBouquetNameKk = "Қолмен жиналған шоқ"
)

// storedComposition mirrors the jsonb the bouquet feature writes. It is
// re-declared here rather than imported so the cart does not depend on the
// bouquet package for a value it only reads.
type storedComposition struct {
	Flowers []struct {
		NameRu   string `json:"name_ru"`
		NameKk   string `json:"name_kk"`
		Quantity int32  `json:"quantity"`
		Total    int64  `json:"total"`
	} `json:"flowers"`
	WrappingNameRu string `json:"wrapping_name_ru"`
	WrappingNameKk string `json:"wrapping_name_kk"`
}

// toResponse merges product and bouquet lines into one list ordered by when
// each was added, which is the order the customer put them in.
func toResponse(
	products []db.ListCartItemsRow,
	bouquets []db.ListCartBouquetsRow,
	lang locale.Locale,
	urls urlBuilder,
) Response {
	items := make([]Item, 0, len(products)+len(bouquets))

	for _, row := range products {
		// product_id became nullable when cart lines gained the option of
		// holding an assembled bouquet. This query filters those out, so a nil
		// here would mean the filter was edited away — skipping is the safe
		// response, a dereference would panic.
		if row.ProductID == nil {
			continue
		}

		productID := *row.ProductID
		item := Item{
			Kind:          KindProduct,
			ProductID:     &productID,
			Slug:          row.ProductSlug,
			Name:          locale.Pick(lang, row.ProductNameRu, row.ProductNameKk),
			Price:         row.ProductPrice,
			OldPrice:      row.ProductOldPrice,
			Quantity:      row.Quantity,
			Total:         row.ProductPrice * int64(row.Quantity),
			StockQuantity: row.ProductStock,
			Available:     row.ProductIsActive && row.ProductStock >= row.Quantity,
			addedAt:       row.CreatedAt,
		}
		if row.ProductImage != "" {
			item.ImageURL = urls.URL(row.ProductImage)
		}
		items = append(items, item)
	}

	for _, row := range bouquets {
		if row.BouquetID == nil {
			continue
		}

		bouquetID := *row.BouquetID

		// The wrapping names the line. A bouquet assembled without wrapping
		// has none, so it falls back to the same label the order snapshot
		// uses rather than showing an empty line.
		name := locale.Pick(lang, row.WrappingNameRu, row.WrappingNameKk)
		if name == "" {
			name = locale.Pick(lang, customBouquetNameRu, customBouquetNameKk)
		}

		item := Item{
			Kind:      KindBouquet,
			BouquetID: &bouquetID,
			Name:      name,
			Price:     row.Total,
			Quantity:  row.Quantity,
			Total:     row.Total * int64(row.Quantity),
			// The price and composition were frozen when the bouquet was
			// assembled, so the line is always sellable at the agreed price;
			// whether the stems are still in stock is settled at checkout.
			Available: true,
			Wrapping:  locale.Pick(lang, row.WrappingNameRu, row.WrappingNameKk),
			addedAt:   row.CreatedAt,
		}
		if row.WrappingImage != "" {
			item.ImageURL = urls.URL(row.WrappingImage)
		}
		item.Composition = decodeComposition(row.Composition, lang)
		items = append(items, item)
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].addedAt.Before(items[j].addedAt)
	})

	out := Response{Items: items}
	for _, item := range items {
		if item.Available {
			out.Subtotal += item.Total
			out.ItemCount += item.Quantity
		} else {
			out.HasUnavailable = true
		}
	}
	return out
}

// decodeComposition renders the stored snapshot for display. A snapshot that
// will not parse yields no breakdown rather than an error: the line still has
// a price and a name, and the cart must not fail to render over it.
func decodeComposition(raw []byte, lang locale.Locale) []CompositionLine {
	if len(raw) == 0 {
		return nil
	}

	var stored storedComposition
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil
	}

	lines := make([]CompositionLine, 0, len(stored.Flowers))
	for _, flower := range stored.Flowers {
		lines = append(lines, CompositionLine{
			Name:     locale.Pick(lang, flower.NameRu, flower.NameKk),
			Quantity: flower.Quantity,
			Total:    flower.Total,
		})
	}
	return lines
}
