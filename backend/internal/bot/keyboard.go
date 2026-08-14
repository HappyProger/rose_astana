package bot

import (
	"encoding/json"
	"fmt"
)

// orderKeyboard returns the inline keyboard attached to a new-order message.
// callback_data is compact and namespace-prefixed so a stray press from an old
// card can never collide with another action type.
func orderKeyboard(orderID string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(
		`{"inline_keyboard":[[{"text":"✅ Принять","callback_data":"order:%s:confirm"},{"text":"❌ Отменить","callback_data":"order:%s:cancel"}]]}`,
		orderID, orderID))
}

// remainingOrderKeyboard returns the order card keyboard with the just-pressed
// action removed, so a card never keeps offering the step that already
// happened. pressed is the callback action word ("confirm" or "cancel").
func remainingOrderKeyboard(orderID, pressed string) json.RawMessage {
	if pressed == "confirm" {
		return json.RawMessage(fmt.Sprintf(
			`{"inline_keyboard":[[{"text":"❌ Отменить","callback_data":"order:%s:cancel"}]]}`, orderID))
	}
	return json.RawMessage(fmt.Sprintf(
		`{"inline_keyboard":[[{"text":"✅ Принять","callback_data":"order:%s:confirm"}]]}`, orderID))
}
