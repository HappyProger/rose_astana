package settings

import "time"

// Known setting keys. Content that an owner edits without a developer lives
// here rather than in migrations, so adding a phone number is not a deploy.
const (
	KeyContacts = "contacts"
	KeyDelivery = "delivery"
	KeyHero     = "home_hero"
	KeySEO      = "seo"
	KeySocial   = "social"
)

// Delivery drives checkout pricing and the date/time picker.
type Delivery struct {
	// Fee in tenge, charged when the subtotal is below FreeFrom.
	Fee int64 `json:"fee"`
	// FreeFrom is the subtotal at which delivery becomes free. Zero disables
	// free delivery entirely.
	FreeFrom int64 `json:"free_from"`
	// TimeSlots the customer can choose, as displayed, e.g. "10:00-12:00".
	TimeSlots []string `json:"time_slots"`
	// MinLeadHours is how far ahead an order must be placed. A florist needs
	// time to assemble and dispatch a bouquet.
	MinLeadHours int `json:"min_lead_hours"`
	// MaxDaysAhead bounds how far into the future an order may be scheduled.
	MaxDaysAhead int `json:"max_days_ahead"`
}

// defaultDelivery is used when the row has never been written. Returning
// working defaults means a fresh installation can take an order before
// anyone has opened the settings page.
func defaultDelivery() Delivery {
	return Delivery{
		Fee:          2000,
		FreeFrom:     30000,
		TimeSlots:    []string{"09:00-12:00", "12:00-15:00", "15:00-18:00", "18:00-21:00"},
		MinLeadHours: 3,
		MaxDaysAhead: 60,
	}
}

// FeeFor returns what to charge for delivery on a given subtotal.
func (d Delivery) FeeFor(subtotal int64) int64 {
	if d.FreeFrom > 0 && subtotal >= d.FreeFrom {
		return 0
	}
	return d.Fee
}

// HasSlot reports whether a chosen time slot is one the shop offers.
func (d Delivery) HasSlot(slot string) bool {
	for _, candidate := range d.TimeSlots {
		if candidate == slot {
			return true
		}
	}
	return false
}

type Contacts struct {
	Phone          string `json:"phone"`
	PhoneSecondary string `json:"phone_secondary"`
	WhatsApp       string `json:"whatsapp"`
	Email          string `json:"email"`
	AddressRu      string `json:"address_ru"`
	AddressKk      string `json:"address_kk"`
	HoursRu        string `json:"hours_ru"`
	HoursKk        string `json:"hours_kk"`
	MapURL         string `json:"map_url"`
}

func defaultContacts() Contacts {
	return Contacts{
		Phone:     "+77000000000",
		Email:     "hello@gulder.kz",
		AddressRu: "Алматы",
		AddressKk: "Алматы",
		HoursRu:   "Ежедневно 09:00 – 21:00",
		HoursKk:   "Күн сайын 09:00 – 21:00",
	}
}

type Social struct {
	Instagram string `json:"instagram"`
	Telegram  string `json:"telegram"`
	TikTok    string `json:"tiktok"`
	Facebook  string `json:"facebook"`
}

// SEO holds the site-wide metadata defaults the frontend falls back to.
type SEO struct {
	TitleRu       string `json:"title_ru"`
	TitleKk       string `json:"title_kk"`
	DescriptionRu string `json:"description_ru"`
	DescriptionKk string `json:"description_kk"`
	OGImage       string `json:"og_image"`
}

func defaultSEO() SEO {
	return SEO{
		TitleRu:       "Gulder.kz — доставка цветов",
		TitleKk:       "Gulder.kz — гүл жеткізу",
		DescriptionRu: "Свежие букеты с доставкой. Авторские композиции, розы, пионы, подарки.",
		DescriptionKk: "Жаңа гүл шоқтарын жеткізу. Авторлық композициялар, раушан, пион, сыйлықтар.",
	}
}

// Hero is the homepage's opening block: a headline, a line under it and one
// photograph.
//
// It lives in settings rather than in a table of its own because there is
// exactly one of it. The shop that needed a scheduled carousel of campaign
// banners turned out to need a headline it could correct without a developer,
// and that is a single row of editable content.
type Hero struct {
	TitleRu    string `json:"title_ru"`
	TitleKk    string `json:"title_kk"`
	SubtitleRu string `json:"subtitle_ru"`
	SubtitleKk string `json:"subtitle_kk"`
	// ImagePath is provider-relative, like every other stored image, so moving
	// to a CDN later does not rewrite the row.
	ImagePath string `json:"image_path"`
	// ImageURL is filled in by the service on read and ignored on write.
	ImageURL string `json:"image_url,omitempty"`
}

// PublicResponse is everything the storefront needs in one request, so the
// footer and checkout do not each fetch a separate key.
type PublicResponse struct {
	Contacts Contacts `json:"contacts"`
	Delivery Delivery `json:"delivery"`
	Hero     Hero     `json:"hero"`
	Social   Social   `json:"social"`
	SEO      SEO      `json:"seo"`
}

// Entry is one raw key/value pair for the admin editor.
type Entry struct {
	Key       string    `json:"key"`
	Value     any       `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpdateRequest writes one key. The value is free-form JSON because each key
// has its own shape; the service validates the known ones.
type UpdateRequest struct {
	Value any `json:"value" validate:"required"`
}
