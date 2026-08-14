package telegram

import (
	"strings"
	"testing"
	"time"

	"github.com/Madoha/gulder.kz/backend/internal/notification"
)

// nbsp is the separator formatMoney groups thousands with. It is a
// non-breaking space on purpose, so an amount never wraps mid-number in a
// chat bubble; the tests must expect exactly that character.
const nbsp = " "

func TestFormatMoney(t *testing.T) {
	for _, tc := range []struct {
		in   int64
		want string
	}{
		{0, "0"},
		{999, "999"},
		{1000, "1" + nbsp + "000"},
		{18500, "18" + nbsp + "500"},
		{121000, "121" + nbsp + "000"},
		{1234567, "1" + nbsp + "234" + nbsp + "567"},
		{-2000, "-2" + nbsp + "000"},
	} {
		if got := formatMoney(tc.in); got != tc.want {
			t.Errorf("formatMoney(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPaymentLabel(t *testing.T) {
	if got := paymentLabel("kaspi"); got != "Kaspi перевод" {
		t.Errorf("paymentLabel(kaspi) = %q", got)
	}
	// An unmapped value must still render something rather than an empty
	// field in the message the florist reads.
	if got := paymentLabel("crypto"); got != "crypto" {
		t.Errorf("paymentLabel(crypto) = %q, want the raw value", got)
	}
}

func sampleOrder() notification.NewOrder {
	return notification.NewOrder{
		OrderNumber:   "GLD-260807-0001",
		CustomerName:  "Айгуль Смагулова",
		Phone:         "+77011234567",
		Address:       "Алматы, пр. Достык 132",
		DeliveryDate:  time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC),
		TimeSlot:      "12:00-15:00",
		PaymentMethod: "kaspi",
		Subtotal:      37000,
		DeliveryFee:   0,
		Total:         37000,
		Items: []notification.OrderLine{
			{Name: "Букет «Нежность»", Quantity: 2, Total: 37000},
		},
		AdminURL: "https://gulder.kz/admin/orders/abc",
	}
}

func TestRenderNewOrderIncludesEssentials(t *testing.T) {
	message := RenderNewOrder(sampleOrder())

	for _, want := range []string{
		"GLD-260807-0001",
		"Айгуль Смагулова",
		"+77011234567",
		"Алматы, пр. Достык 132",
		"10.08.2026",
		"12:00-15:00",
		"Kaspi перевод",
		"Букет «Нежность»",
		"37" + nbsp + "000",
		"https://gulder.kz/admin/orders/abc",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("message is missing %q:\n%s", want, message)
		}
	}
}

// Free delivery should not render a zero line that invites the question
// "why is delivery zero?".
func TestRenderNewOrderOmitsZeroDeliveryFee(t *testing.T) {
	message := RenderNewOrder(sampleOrder())

	if strings.Contains(message, "Доставка: 0") {
		t.Errorf("a zero delivery fee was rendered:\n%s", message)
	}

	withFee := sampleOrder()
	withFee.DeliveryFee = 2000
	withFee.Total = 39000

	if !strings.Contains(RenderNewOrder(withFee), "Доставка: 2"+nbsp+"000") {
		t.Error("a non-zero delivery fee was not rendered")
	}
}

// The message is sent with parse_mode=HTML. Unescaped customer input would
// either break the markup — causing Telegram to reject the whole message and
// lose the notification for a real order — or inject markup of its own.
func TestRenderNewOrderEscapesCustomerInput(t *testing.T) {
	order := sampleOrder()
	order.CustomerName = `<b>Bold</b> & "quoted"`
	order.Address = `<script>alert(1)</script>`
	order.Comment = `5 < 10 & 10 > 5`
	order.Items[0].Name = `Букет <i>«Тест»</i>`

	message := RenderNewOrder(order)

	for _, injected := range []string{
		"<b>Bold</b>",
		"<script>",
		"</script>",
		"<i>«Тест»</i>",
	} {
		if strings.Contains(message, injected) {
			t.Errorf("unescaped input %q survived into the message:\n%s", injected, message)
		}
	}

	// The text itself must still be readable, just escaped.
	for _, escaped := range []string{"&lt;b&gt;Bold&lt;/b&gt;", "&amp;", "&lt;script&gt;"} {
		if !strings.Contains(message, escaped) {
			t.Errorf("expected escaped form %q in the message:\n%s", escaped, message)
		}
	}
}

func TestRenderNewOrderOmitsEmptyOptionalFields(t *testing.T) {
	order := sampleOrder()
	order.Comment = "   "
	order.Email = ""
	order.AdminURL = ""

	message := RenderNewOrder(order)

	if strings.Contains(message, "Комментарий") {
		t.Error("an empty comment produced a comment section")
	}
	if strings.Contains(message, "Email") {
		t.Error("an empty email produced an email line")
	}
	// A non-gift order must not render a gift block, not even with empty
	// recipient fields.
	if strings.Contains(message, "Подарок") {
		t.Error("a non-gift order rendered a gift section")
	}
}

func TestRenderNewOrderIncludesGiftDetails(t *testing.T) {
	order := sampleOrder()
	order.IsGift = true
	order.RecipientName = "Марат Батыров"
	order.RecipientPhone = "+77071234567"
	// The gift recipient names the note, not the buyer who paid.
	order.CustomerName = "Айгуль Смагулова"

	message := RenderNewOrder(order)

	for _, want := range []string{
		"🎁",
		"Подарок",
		"Марат Батыров",
		"+77071234567",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("gift message is missing %q:\n%s", want, message)
		}
	}

	// Gift details are customer input too: they must be escaped the same way.
	order.RecipientName = `<b>Recipient</b>`
	order.RecipientPhone = `+77071234567 & more`
	message = RenderNewOrder(order)
	if strings.Contains(message, "<b>Recipient</b>") {
		t.Errorf("unescaped recipient name survived into the message:\n%s", message)
	}
	if !strings.Contains(message, "&lt;b&gt;Recipient&lt;/b&gt;") {
		t.Errorf("recipient name was not escaped:\n%s", message)
	}
}
