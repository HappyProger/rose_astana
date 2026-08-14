package bot

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/telegram"
)

// Telegram update shapes. Only the fields this bot acts on are decoded.
type update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *updateMessage `json:"message"`
	CallbackQuery *callbackQuery `json:"callback_query"`
}

type updateMessage struct {
	Chat *updateChat `json:"chat"`
	From *updateUser `json:"from"`
	Text string      `json:"text"`
}

type updateChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type updateUser struct {
	FirstName string `json:"first_name"`
}

type callbackQuery struct {
	ID      string            `json:"id"`
	From    *updateUser       `json:"from"`
	Message *callbackMessage  `json:"message"`
	Data    string            `json:"data"`
}

// callbackMessage is the message an inline button is attached to. The bot
// needs enough of it to find the message again for a keyboard edit after the
// press is handled.
type callbackMessage struct {
	Chat      *updateChat `json:"chat"`
	MessageID int64       `json:"message_id"`
}

type getUpdatesResponse struct {
	OK     bool     `json:"ok"`
	Result []update `json:"result"`
}

// Bot runs the long-poll conversation side: it answers /start by registering
// the sender as a subscriber, and it turns inline button presses on order
// cards into calls to the API to move the order along.
type Bot struct {
	client     *telegram.Client
	store      OutboxStore
	cfg        config.Bot
	log        *slog.Logger
	httpClient *http.Client
}

func NewBot(
	client *telegram.Client,
	store OutboxStore,
	log *slog.Logger,
	cfg config.Bot,
) *Bot {
	return &Bot{
		client: client,
		store:  store,
		log:    log,
		cfg:    cfg,
		// The HTTP client timeout must exceed the getUpdates long-poll
		// duration: getUpdates holds the connection open for PollTimeout, so a
		// client timeout equal to it would abort every empty poll right before
		// Telegram's own timeout responds. The extra headroom absorbs that and
		// a slow-but-alive network edge.
		httpClient: &http.Client{Timeout: cfg.PollTimeout + 15*time.Second},
	}
}

// Run long-polls Telegram forever, or until ctx is cancelled. Each update is
// acknowledged (offset advanced) before it is handled, so a crash never
// refetches old updates forever; a redelivered update is harmless because both
// /start and the button handlers are idempotent.
func (b *Bot) Run(ctx context.Context) error {
	var offset int64

	for {
		updates, err := b.getUpdates(ctx, offset)
		if err != nil {
			if ctx.Err() != nil {
				return err
			}
			// A transient network error must not kill the bot; retry after
			// a pause.
			b.log.Warn("getUpdates failed", slog.String("error", err.Error()))
			time.Sleep(2 * time.Second)
			continue
		}

		for _, upd := range updates {
			offset = upd.UpdateID + 1
			b.log.Debug("telegram update",
				slog.Int64("update_id", upd.UpdateID),
				slog.Bool("has_message", upd.Message != nil),
				slog.Bool("has_callback", upd.CallbackQuery != nil))
			b.handle(ctx, upd)
		}
	}
}

func (b *Bot) getUpdates(ctx context.Context, offset int64) ([]update, error) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?timeout=%d&offset=%d&allowed_updates=%%5B%%22message%%22,%%22callback_query%%22%%5D",
		b.client.Token(), b.cfg.PollTimeout/time.Second, offset)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build getUpdates request: %w", err)
	}

	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call getUpdates: %w", err)
	}
	defer resp.Body.Close()

	var parsed getUpdatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode getUpdates response: %w", err)
	}
	if !parsed.OK {
		return nil, fmt.Errorf("getUpdates returned not-ok")
	}
	return parsed.Result, nil
}

// handle dispatches one update to the message or callback path.
func (b *Bot) handle(ctx context.Context, upd update) {
	if upd.CallbackQuery != nil {
		b.handleCallback(ctx, upd.CallbackQuery)
		return
	}
	if upd.Message != nil {
		b.handleMessage(ctx, upd.Message)
	}
}

// handleMessage routes the two commands the bot understands. Everything else
// is ignored: staying silent is friendlier than an error nobody asked for.
func (b *Bot) handleMessage(ctx context.Context, msg *updateMessage) {
	if msg.Chat == nil {
		return
	}
	text := strings.TrimSpace(msg.Text)
	chatID := strconv.FormatInt(msg.Chat.ID, 10)

	switch {
	case strings.HasPrefix(text, "/start"):
		b.handleStart(ctx, chatID, msg.Chat.Type, msg.From)
	case strings.HasPrefix(text, "/approve"):
		b.handleApprove(ctx, chatID, text)
	}
}

// handleStart registers a pending subscription request rather than an active
// one. Subscribing is no longer something a stranger can do by typing /start:
// the request must be approved in the panel or proven with the admin password.
func (b *Bot) handleStart(ctx context.Context, chatID, chatType string, from *updateUser) {
	kind := "user"
	if chatType != "" && chatType != "private" {
		kind = "group"
	}

	name := ""
	if from != nil {
		name = strings.TrimSpace(from.FirstName)
	}

	sub, err := b.store.GetSubscriberByChatID(ctx, chatID)
	switch {
	case err == nil && sub.Active:
		b.reply(ctx, chatID, "Вы уже подписаны на уведомления Gulder.kz.")
		return
	case err == nil:
		b.reply(ctx, chatID,
			"Ваша заявка ещё не подтверждена. Отправьте /approve <пароль> или дождитесь решения администратора.")
		return
	case !database.IsNoRows(err):
		b.log.Error("failed to read subscriber",
			slog.String("chat_id", chatID), slog.String("error", err.Error()))
		b.reply(ctx, chatID, "Что-то пошло не так, попробуйте позже.")
		return
	}

	if _, err := b.store.InsertSubscriberPending(ctx, db.InsertSubscriberPendingParams{
		ChatID: chatID,
		Name:   name,
		Kind:   kind,
		Events: defaultEvents,
	}); err != nil {
		b.log.Error("failed to register pending subscriber",
			slog.String("chat_id", chatID), slog.String("error", err.Error()))
		b.reply(ctx, chatID, "Не удалось отправить заявку, попробуйте позже.")
		return
	}

	if b.cfg.AdminPassword == "" {
		b.reply(ctx, chatID,
			"Заявка отправлена. Администратор подтвердит подписку в панели управления.")
		return
	}
	b.reply(ctx, chatID,
		"Заявка отправлена. Чтобы подтвердить её сразу, отправьте /approve <пароль>, или дождитесь решения администратора.")
}

// handleApprove lets a chat activate its own subscription by proving it holds
// the admin password. Constant-time comparison keeps the secret out of any
// timing side channel that a plain == would leak.
func (b *Bot) handleApprove(ctx context.Context, chatID, text string) {
	password := strings.TrimSpace(strings.TrimPrefix(text, "/approve"))

	if password == "" {
		b.reply(ctx, chatID, "Используйте: /approve <пароль>")
		return
	}
	if b.cfg.AdminPassword == "" {
		b.reply(ctx, chatID,
			"Подтверждение по паролю не настроено. Обратитесь к администратору.")
		return
	}

	sub, err := b.store.GetSubscriberByChatID(ctx, chatID)
	if err != nil {
		if database.IsNoRows(err) {
			b.reply(ctx, chatID, "Сначала отправьте /start, чтобы оставить заявку.")
			return
		}
		b.log.Error("failed to read subscriber for approval",
			slog.String("chat_id", chatID), slog.String("error", err.Error()))
		b.reply(ctx, chatID, "Что-то пошло не так, попробуйте позже.")
		return
	}
	if sub.Active {
		b.reply(ctx, chatID, "Ваша подписка уже подтверждена.")
		return
	}
	if subtle.ConstantTimeCompare([]byte(password), []byte(b.cfg.AdminPassword)) != 1 {
		b.reply(ctx, chatID, "Неверный пароль.")
		return
	}

	if _, err := b.store.UpdateSubscriber(ctx, db.UpdateSubscriberParams{
		ID:     sub.ID,
		Name:   sub.Name,
		Kind:   sub.Kind,
		Events: sub.Events,
		Active: true,
	}); err != nil {
		b.log.Error("failed to approve subscriber",
			slog.String("chat_id", chatID), slog.String("error", err.Error()))
		b.reply(ctx, chatID, "Не удалось подтвердить подписку, попробуйте позже.")
		return
	}

	b.log.Info("subscriber self-approved", slog.String("chat_id", chatID))
	b.reply(ctx, chatID, "Подписка подтверждена! Вы будете получать уведомления Gulder.kz.")
}

// reply sends a short one-off message and logs rather than returns the error:
// a chat that Telegram refuses to accept is not worth retrying here.
func (b *Bot) reply(ctx context.Context, chatID, text string) {
	msgCtx, cancel := context.WithTimeout(ctx, b.cfg.PollTimeout)
	defer cancel()
	if err := b.client.SendMessage(msgCtx, chatID, text); err != nil {
		b.log.Error("failed to send bot reply",
			slog.String("chat_id", chatID), slog.String("error", err.Error()))
	}
}

// handleCallback turns a button press into an order status change and reports
// the outcome back to the one who pressed it.
func (b *Bot) handleCallback(ctx context.Context, cq *callbackQuery) {
	if cq.ID == "" || !strings.HasPrefix(cq.Data, "order:") {
		return
	}

	parts := strings.Split(cq.Data, ":") // order:<id>:<action>
	if len(parts) != 3 {
		b.answer(ctx, cq, "Неизвестная команда", true)
		return
	}
	id, action := parts[1], parts[2]

	status, ok := map[string]string{
		"confirm": "confirmed",
		"cancel":  "cancelled",
	}[action]
	if !ok {
		b.answer(ctx, cq, "Неизвестная команда", true)
		return
	}

	b.log.Info("bot button pressed",
		slog.String("order_id", id), slog.String("status", status))

	if err := b.setOrderStatus(ctx, id, status); err != nil {
		b.log.Error("bot failed to change order status",
			slog.String("order_id", id), slog.String("error", err.Error()))
		b.answer(ctx, cq, "Не удалось изменить статус, попробуйте позже", true)
		return
	}

	b.answer(ctx, cq, "Заказ: "+statusLabelInternal(status), false)
	b.dropPressedButton(ctx, cq, action)
}

// dropPressedButton edits the order card so the button that was just pressed
// disappears and only the other action stays live. The card text is left
// untouched; changing the reply markup is all this step needs. A message that
// can no longer be edited (deleted, too old) is not worth alarming anyone.
func (b *Bot) dropPressedButton(ctx context.Context, cq *callbackQuery, pressed string) {
	if cq.Message == nil || cq.Message.Chat == nil {
		return
	}
	parts := strings.Split(cq.Data, ":") // order:<id>:<action>
	if len(parts) != 3 {
		return
	}

	editCtx, cancel := context.WithTimeout(ctx, b.cfg.PollTimeout)
	defer cancel()

	chatID := strconv.FormatInt(cq.Message.Chat.ID, 10)
	if err := b.client.EditMessageReplyMarkup(
		editCtx, chatID, cq.Message.MessageID, remainingOrderKeyboard(parts[1], pressed),
	); err != nil {
		b.log.Warn("failed to update order card buttons",
			slog.String("order_id", parts[1]), slog.String("error", err.Error()))
	}
}

// setOrderStatus calls the API's internal endpoint, which moves the order and
// enqueues the fanout event. The token header must match BOT_INTERNAL_TOKEN on
// the API side.
func (b *Bot) setOrderStatus(ctx context.Context, orderID, status string) error {
	body, err := json.Marshal(map[string]string{"status": status})
	if err != nil {
		return fmt.Errorf("encode status request: %w", err)
	}

	url := fmt.Sprintf("%s/bot/orders/%s/status", b.cfg.APIURL, orderID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("build status request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(b.cfg.TokenHeader, b.cfg.InternalToken)

	resp, err := b.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call api status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("api rejected status change (status %d)", resp.StatusCode)
	}
	return nil
}

func (b *Bot) answer(ctx context.Context, cq *callbackQuery, text string, alert bool) {
	ackCtx, cancel := context.WithTimeout(ctx, b.cfg.PollTimeout)
	defer cancel()
	if err := b.client.AnswerCallbackQuery(ackCtx, cq.ID, text, alert); err != nil {
		b.log.Warn("failed to answer callback query",
			slog.String("error", err.Error()))
	}
}

func statusLabelInternal(status string) string {
	switch status {
	case "confirmed":
		return "принят"
	case "cancelled":
		return "отменён"
	default:
		return status
	}
}
