// Package notification is the seam between business features and the
// channels that deliver messages.
//
// A feature that wants to announce something does not call Telegram (or email,
// or SMS) directly. It writes a self-contained event into the outbox queue
// inside the same transaction as the change it describes; the bot process
// drains that queue and hands each payload to a renderer. Adding another
// channel later means writing one more transport, not touching order code.
package notification

import "time"

// OrderLine is one purchased item as it should appear in a message.
type OrderLine struct {
	Name     string
	Quantity int32
	Total    int64
}

// NewOrder is the payload of a "new_order" outbox event.
//
// It is a self-contained value rather than an order ID: the bot renders a
// message without needing database access, and the message must describe the
// order as it was at the moment of purchase.
type NewOrder struct {
	OrderID       string
	OrderNumber   string
	CustomerName  string
	Phone         string
	Email         string
	Address       string
	DeliveryDate  time.Time
	TimeSlot      string
	PaymentMethod string
	Comment       string
	// IsGift marks an order that goes to a recipient instead of the buyer;
	// RecipientName and RecipientPhone are only meaningful when it is true.
	IsGift         bool
	RecipientName  string
	RecipientPhone string
	Subtotal       int64
	DeliveryFee    int64
	Total          int64
	Items          []OrderLine
	// AdminURL deep-links into the admin panel so staff can act in one click.
	AdminURL string
}

// StatusChanged is the payload of an "order_status_changed" outbox event.
// Status machines render their own short message from it.
type StatusChanged struct {
	OrderID     string
	OrderNumber string
	Status      string
}

// Event types written to the outbox. They double as the subscription keys a
// subscriber can opt into.
const (
	EventNewOrder     = "new_order"
	EventStatusChange = "order_status_changed"
)
