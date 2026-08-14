package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/notification"
	"github.com/Madoha/gulder.kz/backend/internal/telegram"
)

// defaultEvents is what a newly subscribed chat receives. The admin panel can
// narrow it later; onboarding should never need to decide anything.
var defaultEvents = []string{notification.EventNewOrder, notification.EventStatusChange}

// OutboxStore is the slice of the database the queue worker needs.
type OutboxStore interface {
	ClaimPendingOutbox(ctx context.Context, lim int32) ([]db.NotificationOutbox, error)
	MarkOutboxSent(ctx context.Context, id int64) error
	FailOutbox(ctx context.Context, arg db.FailOutboxParams) error
	ListActiveSubscribers(ctx context.Context) ([]db.BotSubscriber, error)
	UpsertSubscriber(ctx context.Context, arg db.UpsertSubscriberParams) (db.BotSubscriber, error)
	InsertSubscriberPending(ctx context.Context, arg db.InsertSubscriberPendingParams) (db.BotSubscriber, error)
	GetSubscriberByChatID(ctx context.Context, chatID string) (db.BotSubscriber, error)
	UpdateSubscriber(ctx context.Context, arg db.UpdateSubscriberParams) (db.BotSubscriber, error)
}

// Worker drains the notification outbox and sends each event to the chats
// subscribed to its type. It is the consumer half of the queue: producers —
// checkout, status changes — only write rows and notify.
type Worker struct {
	store  OutboxStore
	client *telegram.Client
	log    *slog.Logger
	cfg    config.Bot

	// wake is pinged by the Postgres LISTEN channel so a freshly written
	// event is sent within a second rather than on the next poll tick.
	wake chan struct{}
}

func NewWorker(
	store OutboxStore,
	client *telegram.Client,
	log *slog.Logger,
	cfg config.Bot,
) *Worker {
	return &Worker{
		store:  store,
		client: client,
		log:    log,
		cfg:    cfg,
		wake:   make(chan struct{}, 1),
	}
}

// Wake returns the channel a fresh outbox row pokes, so the worker need not
// wait out its poll interval.
func (w *Worker) Wake() chan struct{} { return w.wake }

// Run loops until ctx is done: polls the queue on a timer and instantly on a
// wake-up, and re-sends anything a previous run left pending.
func (w *Worker) Run(ctx context.Context) {
	log := w.log.With(slog.String("worker", "outbox"))

	ticker := time.NewTicker(w.cfg.OutboxInterval)
	defer ticker.Stop()

	for {
		if err := w.drain(ctx); err != nil {
			log.Error("failed to drain notification outbox", slog.String("error", err.Error()))
		}

		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		case <-ticker.C:
		}
	}
}

// drain delivers up to maxClaim pending events. One uncooperative event (say,
// a subscriber that no longer exists) must not block the rest of the batch.
func (w *Worker) drain(ctx context.Context) error {
	const maxClaim = 50

	rows, err := w.store.ClaimPendingOutbox(ctx, maxClaim)
	if err != nil {
		return fmt.Errorf("claim pending events: %w", err)
	}

	subs, err := w.store.ListActiveSubscribers(ctx)
	if err != nil {
		return fmt.Errorf("list active subscribers: %w", err)
	}

	var errs []error
	for _, row := range rows {
		if err := w.deliver(ctx, row, subs); err != nil {
			errs = append(errs, fmt.Errorf("event %d (%s): %w", row.ID, row.EventType, err))
		}
	}
	return errors.Join(errs...)
}

// deliver renders one event and sends it to the matching subscribers.
func (w *Worker) deliver(ctx context.Context, row db.NotificationOutbox, subs []db.BotSubscriber) error {
	send := func(targets []db.BotSubscriber, text string, markup json.RawMessage) error {
		var errs []error
		delivered := 0
		for _, sub := range targets {
			if !hasEvent(sub.Events, row.EventType) {
				continue
			}
			if err := w.sendWithTimeout(ctx, sub.ChatID, text, markup); err != nil {
				errs = append(errs, fmt.Errorf("chat %s: %w", sub.ChatID, err))
				continue
			}
			delivered++
		}

		// A queue row is retired once at least one subscriber got it; an
		// event will not re-fanout over one dead chat and spam the rest.
		if delivered == 0 && len(errs) > 0 {
			return errors.Join(errs...)
		}
		for _, err := range errs {
			w.log.Warn("notification partially delivered",
				slog.String("event_type", row.EventType),
				slog.String("error", err.Error()))
		}
		return nil
	}

	var err error
	switch row.EventType {
	case notification.EventNewOrder:
		var order notification.NewOrder
		if err = json.Unmarshal(row.Payload, &order); err == nil {
			err = send(subs, telegram.RenderNewOrder(order), orderKeyboard(order.OrderID))
		}
	case notification.EventStatusChange:
		var sc notification.StatusChanged
		if err = json.Unmarshal(row.Payload, &sc); err == nil {
			err = send(subs, telegram.RenderStatusChanged(sc), nil)
		}
	default:
		w.log.Warn("unknown outbox event type", slog.String("event_type", row.EventType))
	}

	if err != nil {
		return w.fail(ctx, row, err)
	}
	return w.store.MarkOutboxSent(ctx, row.ID)
}

func (w *Worker) fail(ctx context.Context, row db.NotificationOutbox, cause error) error {
	errText := cause.Error()
	if len(errText) > 400 {
		errText = errText[:400]
	}

	// Back off exponentially: each retry waits longer, bounded by the attempts
	// budget from config.
	backoff := int32(w.cfg.Backoff.Seconds()) * (row.Attempts + 1)
	if backoff < 1 {
		backoff = 1
	}
	if backoff > 3600 {
		backoff = 3600
	}

	return w.store.FailOutbox(ctx, db.FailOutboxParams{
		ID:          row.ID,
		LastError:   &errText,
		MaxAttempts: int32(w.cfg.MaxAttempts),
		Backoff:     backoff,
	})
}

// sendWithTimeout guards the whole Telegram round trip so a hung chat API
// cannot stall the queue indefinitely.
func (w *Worker) sendWithTimeout(ctx context.Context, chatID, text string, markup json.RawMessage) error {
	sendCtx, cancel := context.WithTimeout(ctx, w.cfg.PollTimeout)
	defer cancel()
	return w.client.SendMessageWithMarkup(sendCtx, chatID, text, markup)
}

func hasEvent(events []string, event string) bool {
	for _, e := range events {
		if e == event {
			return true
		}
	}
	return false
}
