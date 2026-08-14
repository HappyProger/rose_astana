package telegram

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/Madoha/gulder.kz/backend/internal/notification"
)

// Messages are written in Russian: they are read by shop staff, whose working
// language the admin panel already uses.

// paymentMethodLabels renders the stored enum for a human.
var paymentMethodLabels = map[string]string{
	"kaspi":         "Kaspi перевод",
	"bank_transfer": "Банковский перевод",
	"google_pay":    "Google Pay",
	"apple_pay":     "Apple Pay",

	// No longer offered — the shop has no courier of its own — but orders
	// taken before that still have to render.
	"cash":             "Наличными курьеру",
	"card_on_delivery": "Картой курьеру",
}

// statusLabels renders the stored order status for a human.
var statusLabels = map[string]string{
	"new":        "новый",
	"confirmed":  "принят",
	"assembling": "собирается",
	"delivering": "в доставке",
	"completed":  "выполнен",
	"cancelled":  "отменён",
}

func statusLabel(status string) string {
	if label, ok := statusLabels[status]; ok {
		return label
	}
	return status
}

func paymentLabel(method string) string {
	if label, ok := paymentMethodLabels[method]; ok {
		return label
	}
	return method
}

// RenderNewOrder builds the HTML message for a new order.
//
// Every value that came from a customer is HTML-escaped. A name or comment
// containing "<b>" would otherwise break the markup, and Telegram would
// reject the whole message — losing the notification for a real order.
func RenderNewOrder(order notification.NewOrder) string {
	var b strings.Builder

	fmt.Fprintf(&b, "🌷 <b>Новый заказ %s</b>\n\n", html.EscapeString(order.OrderNumber))

	fmt.Fprintf(&b, "<b>Клиент:</b> %s\n", html.EscapeString(order.CustomerName))
	fmt.Fprintf(&b, "<b>Телефон:</b> %s\n", html.EscapeString(order.Phone))
	if order.Email != "" {
		fmt.Fprintf(&b, "<b>Email:</b> %s\n", html.EscapeString(order.Email))
	}

	if order.IsGift {
		b.WriteString("\n🎁 <b>Подарок</b>\n")
		fmt.Fprintf(&b, "<b>Получатель:</b> %s\n", html.EscapeString(order.RecipientName))
		fmt.Fprintf(&b, "<b>Телефон получателя:</b> %s\n", html.EscapeString(order.RecipientPhone))
	}

	b.WriteString("\n")
	fmt.Fprintf(&b, "<b>Доставка:</b> %s\n", html.EscapeString(order.Address))
	fmt.Fprintf(&b, "<b>Дата:</b> %s, %s\n",
		order.DeliveryDate.Format("02.01.2006"), html.EscapeString(order.TimeSlot))
	fmt.Fprintf(&b, "<b>Оплата:</b> %s\n", html.EscapeString(paymentLabel(order.PaymentMethod)))

	if comment := strings.TrimSpace(order.Comment); comment != "" {
		fmt.Fprintf(&b, "\n<b>Комментарий:</b>\n%s\n", html.EscapeString(comment))
	}

	b.WriteString("\n<b>Состав заказа:</b>\n")
	for _, item := range order.Items {
		fmt.Fprintf(&b, "• %s × %d — %s ₸\n",
			html.EscapeString(item.Name), item.Quantity, formatMoney(item.Total))
	}

	b.WriteString("\n")
	fmt.Fprintf(&b, "Товары: %s ₸\n", formatMoney(order.Subtotal))
	if order.DeliveryFee > 0 {
		fmt.Fprintf(&b, "Доставка: %s ₸\n", formatMoney(order.DeliveryFee))
	}
	fmt.Fprintf(&b, "<b>Итого: %s ₸</b>\n", formatMoney(order.Total))

	if order.AdminURL != "" {
		fmt.Fprintf(&b, "\n%s", html.EscapeString(order.AdminURL))
	}

	return b.String()
}

// RenderStatusChanged builds the short HTML message for a status move. Staff
// are already looking at the order cards with their buttons; this is the
// confirmation that travels to everyone subscribed to status changes.
func RenderStatusChanged(sc notification.StatusChanged) string {
	return fmt.Sprintf("🌷 Заказ <b>%s</b> — статус: <b>%s</b>",
		html.EscapeString(sc.OrderNumber), html.EscapeString(statusLabel(sc.Status)))
}

// formatMoney groups thousands with a non-breaking space, which is the
// convention for tenge and keeps the amount on one line in a chat bubble.
func formatMoney(amount int64) string {
	digits := strconv.FormatInt(amount, 10)

	negative := strings.HasPrefix(digits, "-")
	digits = strings.TrimPrefix(digits, "-")

	var groups []string
	for len(digits) > 3 {
		groups = append([]string{digits[len(digits)-3:]}, groups...)
		digits = digits[:len(digits)-3]
	}
	groups = append([]string{digits}, groups...)

	formatted := strings.Join(groups, " ")
	if negative {
		return "-" + formatted
	}
	return formatted
}
