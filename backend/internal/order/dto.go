package order

import (
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// Kazakhstan moved to a single UTC+5 zone in 2024 and observes no DST, so a
// fixed offset is exact. It is used instead of a named zone to avoid
// depending on a tzdata database being present in a scratch container.
var almaty = time.FixedZone("Asia/Almaty", 5*60*60)

const deliveryDateLayout = "2006-01-02"

// Order statuses, mirroring the CHECK constraint on orders.status.
const (
	StatusNew        = "new"
	StatusConfirmed  = "confirmed"
	StatusAssembling = "assembling"
	StatusDelivering = "delivering"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
)

func validStatus(status string) bool {
	switch status {
	case StatusNew, StatusConfirmed, StatusAssembling, StatusDelivering, StatusCompleted, StatusCancelled:
		return true
	default:
		return false
	}
}

type CheckoutRequest struct {
	CustomerName  string  `json:"customer_name"  validate:"required,min=2,max=120"`
	CustomerPhone string  `json:"customer_phone" validate:"required,phone_kz"`
	CustomerEmail *string `json:"customer_email" validate:"omitempty,email,max=255"`

	DeliveryAddress string `json:"delivery_address" validate:"required,min=5,max=500"`
	// DeliveryDate is a calendar date, YYYY-MM-DD, in Almaty time.
	DeliveryDate     string `json:"delivery_date"      validate:"required,len=10"`
	DeliveryTimeSlot string `json:"delivery_time_slot" validate:"required,max=40"`

	PaymentMethod string `json:"payment_method" validate:"required,oneof=kaspi bank_transfer google_pay apple_pay"`
	Comment       string `json:"comment"        validate:"max=1000"`

	// A gift order carries the recipient's details instead of the buyer's.
	// The required_if rules leave the fields free when the order is for the
	// buyer; omitempty keeps min/phone checks from firing on those blanks.
	IsGift         bool   `json:"is_gift"`
	RecipientName  string `json:"recipient_name"  validate:"required_if=IsGift true,omitempty,min=2,max=120"`
	RecipientPhone string `json:"recipient_phone" validate:"required_if=IsGift true,omitempty,phone_kz"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=new confirmed assembling delivering completed cancelled"`
}

type ItemResponse struct {
	ProductID *uuid.UUID `json:"product_id,omitempty"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	ImageURL  string     `json:"image_url,omitempty"`
	UnitPrice int64      `json:"unit_price"`
	Quantity  int32      `json:"quantity"`
	Total     int64      `json:"total"`
}

type Response struct {
	ID          uuid.UUID `json:"id"`
	OrderNumber string    `json:"order_number"`
	Status      string    `json:"status"`

	CustomerName  string  `json:"customer_name"`
	CustomerPhone string  `json:"customer_phone"`
	CustomerEmail *string `json:"customer_email,omitempty"`

	DeliveryAddress  string `json:"delivery_address"`
	DeliveryDate     string `json:"delivery_date"`
	DeliveryTimeSlot string `json:"delivery_time_slot"`
	PaymentMethod    string `json:"payment_method"`
	Comment          string `json:"comment,omitempty"`

	// Gift details are only meaningful for a gift order; the response keeps
	// them flat so the frontend never has to guess.
	IsGift         bool   `json:"is_gift"`
	RecipientName  string `json:"recipient_name,omitempty"`
	RecipientPhone string `json:"recipient_phone,omitempty"`

	Subtotal    int64 `json:"subtotal"`
	DeliveryFee int64 `json:"delivery_fee"`
	Total       int64 `json:"total"`

	Items     []ItemResponse `json:"items"`
	CreatedAt time.Time      `json:"created_at"`
}

// ListItem is a row in the admin orders table. It omits the line items, which
// are only loaded when one order is opened.
//
// NotificationStatus mirrors the newest new_order announcement in the
// notification outbox: "sent", "pending" or "failed". An empty string means
// the order predates the bot and was never announced.
type ListItem struct {
	ID               uuid.UUID `json:"id"`
	OrderNumber      string    `json:"order_number"`
	Status           string    `json:"status"`
	CustomerName     string    `json:"customer_name"`
	CustomerPhone    string    `json:"customer_phone"`
	IsGift           bool      `json:"is_gift"`
	DeliveryDate     string    `json:"delivery_date"`
	DeliveryTimeSlot string    `json:"delivery_time_slot"`
	Total            int64     `json:"total"`
	Notification     string    `json:"notification_status"`
	CreatedAt        time.Time `json:"created_at"`
}

// Stats backs the admin dashboard.
type Stats struct {
	NewOrders        int64 `json:"new_orders"`
	OrdersToday      int64 `json:"orders_today"`
	TotalOrders      int64 `json:"total_orders"`
	RevenueThisMonth int64 `json:"revenue_this_month"`
	RevenueTotal     int64 `json:"revenue_total"`
	AverageOrder     int64 `json:"average_order"`
	PendingReviews   int64 `json:"pending_reviews"`
}

type RevenuePoint struct {
	Day     string `json:"day"`
	Orders  int64  `json:"orders"`
	Revenue int64  `json:"revenue"`
}

type TopProduct struct {
	ProductID *uuid.UUID `json:"product_id,omitempty"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	UnitsSold int64      `json:"units_sold"`
	Revenue   int64      `json:"revenue"`
}

type urlBuilder interface {
	URL(path string) string
}

func toResponse(row db.Order, items []db.OrderItem, lang locale.Locale, urls urlBuilder) Response {
	return Response{
		ID:               row.ID,
		OrderNumber:      row.OrderNumber,
		Status:           row.Status,
		CustomerName:     row.CustomerName,
		CustomerPhone:    row.CustomerPhone,
		CustomerEmail:    row.CustomerEmail,
		DeliveryAddress:  row.DeliveryAddress,
		DeliveryDate:     row.DeliveryDate.Format(deliveryDateLayout),
		DeliveryTimeSlot: row.DeliveryTimeSlot,
		PaymentMethod:    row.PaymentMethod,
		Comment:          row.Comment,
		IsGift:           row.IsGift,
		RecipientName:    row.RecipientName,
		RecipientPhone:   row.RecipientPhone,
		Subtotal:         row.Subtotal,
		DeliveryFee:      row.DeliveryFee,
		Total:            row.Total,
		Items:            toItemResponses(items, lang, urls),
		CreatedAt:        row.CreatedAt,
	}
}

func toItemResponses(items []db.OrderItem, lang locale.Locale, urls urlBuilder) []ItemResponse {
	out := make([]ItemResponse, 0, len(items))
	for _, item := range items {
		view := ItemResponse{
			ProductID: item.ProductID,
			// The snapshot is used rather than the live product name, so a
			// past order always reads as it did when it was placed.
			Name:      locale.Pick(lang, item.ProductNameRu, item.ProductNameKk),
			Slug:      item.ProductSlug,
			UnitPrice: item.UnitPrice,
			Quantity:  item.Quantity,
			Total:     item.Total,
		}
		if item.ProductImage != nil && *item.ProductImage != "" {
			view.ImageURL = urls.URL(*item.ProductImage)
		}
		out = append(out, view)
	}
	return out
}

func toListItem(row db.ListOrdersRow) ListItem {
	return ListItem{
		ID:               row.ID,
		OrderNumber:      row.OrderNumber,
		Status:           row.Status,
		CustomerName:     row.CustomerName,
		CustomerPhone:    row.CustomerPhone,
		IsGift:           row.IsGift,
		DeliveryDate:     row.DeliveryDate.Format(deliveryDateLayout),
		DeliveryTimeSlot: row.DeliveryTimeSlot,
		Total:            row.Total,
		Notification:     row.NotificationStatus,
		CreatedAt:        row.CreatedAt,
	}
}
