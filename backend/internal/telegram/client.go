// Package telegram delivers notifications through the Telegram Bot API.
//
// It implements notification.Notifier and is the only package in the codebase
// that knows Telegram exists.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const apiBaseURL = "https://api.telegram.org"

// maxErrorBody bounds how much of an error response is read. The API returns
// small JSON errors; without a limit a misrouted response could stream
// indefinitely into memory.
const maxErrorBody = 4 << 10

// Client is a minimal Bot API client. Only sendMessage is implemented,
// because that is all this application needs — a full SDK would be a
// dependency to maintain for one endpoint.
type Client struct {
	token      string
	httpClient *http.Client
}

func NewClient(token string, timeout time.Duration) *Client {
	return &Client{
		token: token,
		httpClient: &http.Client{
			// Without a timeout a hung Telegram would hold a checkout
			// request open until the server's own write timeout fires.
			Timeout: timeout,
		},
	}
}

// Token exposes the shared secret to callers that build Bot API URLs
// themselves (getUpdates), keeping the token out of the struct's package.
func (c *Client) Token() string { return c.token }

type sendMessageRequest struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode,omitempty"`
	// Link previews would turn an admin deep link into a large card that
	// buries the order details.
	DisableWebPagePreview bool            `json:"disable_web_page_preview"`
	ReplyMarkup           json.RawMessage `json:"reply_markup,omitempty"`
}

type apiResponse struct {
	OK          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
}

// SendMessage posts one message to a chat without any inline keyboard.
func (c *Client) SendMessage(ctx context.Context, chatID, text string) error {
	return c.SendMessageWithMarkup(ctx, chatID, text, nil)
}

// SendMessageWithMarkup posts one message to a chat, optionally carrying an
// inline keyboard. The structured messages an order review produces go through
// this route; plain acknowledgements use SendMessage.
func (c *Client) SendMessageWithMarkup(ctx context.Context, chatID, text string, markup json.RawMessage) error {
	payload, err := json.Marshal(sendMessageRequest{
		ChatID:                chatID,
		Text:                  text,
		ParseMode:             "HTML",
		DisableWebPagePreview: true,
		ReplyMarkup:           markup,
	})
	if err != nil {
		return fmt.Errorf("encode telegram request: %w", err)
	}

	parsed, err := c.post(ctx, "sendMessage", payload)
	if err != nil {
		return err
	}
	if !parsed.OK {
		return fmt.Errorf("telegram rejected the message: %s (code %d)",
			parsed.Description, parsed.ErrorCode)
	}
	return nil
}

type editMessageReplyMarkupRequest struct {
	ChatID      string          `json:"chat_id"`
	MessageID   int64           `json:"message_id"`
	ReplyMarkup json.RawMessage `json:"reply_markup"`
}

// EditMessageReplyMarkup replaces the inline keyboard of an already-delivered
// message. The bot uses it so a button that was just pressed disappears from
// the order card instead of leaving two actions live on a done decision.
func (c *Client) EditMessageReplyMarkup(ctx context.Context, chatID string, messageID int64, markup json.RawMessage) error {
	payload, err := json.Marshal(editMessageReplyMarkupRequest{
		ChatID:      chatID,
		MessageID:   messageID,
		ReplyMarkup: markup,
	})
	if err != nil {
		return fmt.Errorf("encode telegram request: %w", err)
	}

	parsed, err := c.post(ctx, "editMessageReplyMarkup", payload)
	if err != nil {
		return err
	}
	if !parsed.OK {
		return fmt.Errorf("telegram rejected the markup edit: %s (code %d)",
			parsed.Description, parsed.ErrorCode)
	}
	return nil
}

type answerCallbackQueryRequest struct {
	CallbackQueryID string `json:"callback_query_id"`
	Text            string `json:"text,omitempty"`
	// ShowAlert shows the text as a modal instead of a toast.
	ShowAlert bool `json:"show_alert"`
}

// AnswerCallbackQuery acknowledges a button press. With no text the toast is
// just a spinner; the staff want to know the outcome of their tap, so the
// caller passes a one-line summary.
func (c *Client) AnswerCallbackQuery(ctx context.Context, callbackID, text string, showAlert bool) error {
	payload, err := json.Marshal(answerCallbackQueryRequest{
		CallbackQueryID: callbackID,
		Text:            text,
		ShowAlert:       showAlert,
	})
	if err != nil {
		return fmt.Errorf("encode callback answer: %w", err)
	}

	parsed, err := c.post(ctx, "answerCallbackQuery", payload)
	if err != nil {
		return err
	}
	if !parsed.OK {
		return fmt.Errorf("telegram rejected the callback answer: %s (code %d)",
			parsed.Description, parsed.ErrorCode)
	}
	return nil
}

// post sends one Bot API request and folds a transport failure into an error.
// The token is in the URL path, as the Bot API requires, so the request URL
// must never be logged. A non-JSON body means something other than the API
// answered, e.g. a captive portal or proxy; the status code is the useful
// signal then.
func (c *Client) post(ctx context.Context, method string, payload []byte) (*apiResponse, error) {
	endpoint := fmt.Sprintf("%s/bot%s/%s", apiBaseURL, c.token, method)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build telegram request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call telegram: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))

	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("telegram returned status %d with an unreadable body", resp.StatusCode)
	}
	return &parsed, nil
}
