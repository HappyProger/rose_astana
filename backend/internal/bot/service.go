// Package bot owns the Telegram integration: who is subscribed to what, the
// admin panel managing those subscriptions, and the worker that drains the
// notification outbox and handles Telegram updates. It is the only place that
// knows the Bot API exists beyond the thin transport in internal/telegram.
package bot

import (
	"context"
	"fmt"
	"strings"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/notification"
)

// allowedEvents is the closed set of event types an admin can subscribe a
// chat to. It mirrors the CHECK constraint on bot_subscribers.events' contents
// only loosely (the column stores them as text[]), so listing them here keeps
// the admin API from ever accepting a typo.
var allowedEvents = map[string]bool{
	notification.EventNewOrder:     true,
	notification.EventStatusChange: true,
}

type SubscriberRepository interface {
	ListSubscribers(ctx context.Context) ([]db.BotSubscriber, error)
	GetSubscriberByChatID(ctx context.Context, chatID string) (db.BotSubscriber, error)
	UpsertSubscriber(ctx context.Context, arg db.UpsertSubscriberParams) (db.BotSubscriber, error)
	UpdateSubscriber(ctx context.Context, arg db.UpdateSubscriberParams) (db.BotSubscriber, error)
	DeleteSubscriber(ctx context.Context, id int64) (int64, error)
}

// SubscriberService manages who receives notifications.
type SubscriberService struct {
	repo SubscriberRepository
}

func NewSubscriberService(repo SubscriberRepository) *SubscriberService {
	return &SubscriberService{repo: repo}
}

// Subscriber is the wire model for the admin panel.
type Subscriber struct {
	ID     int64    `json:"id"`
	ChatID string   `json:"chat_id"`
	Name   string   `json:"name"`
	Kind   string   `json:"kind"`
	Events []string `json:"events"`
	Active bool     `json:"active"`
}

type SubscriberRequest struct {
	ChatID string   `json:"chat_id"`
	Name   string   `json:"name,omitempty"`
	Kind   string   `json:"kind"`
	Events []string `json:"events"`
	Active *bool    `json:"active"`
}

func (s *SubscriberService) List(ctx context.Context) ([]Subscriber, error) {
	rows, err := s.repo.ListSubscribers(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list bot subscribers: %w", err))
	}

	out := make([]Subscriber, 0, len(rows))
	for _, row := range rows {
		out = append(out, toSubscriber(row))
	}
	return out, nil
}

// Create registers a chat (a group's ID, or a user id the bot already spoke
// to) and subscribes it to the requested events.
func (s *SubscriberService) Create(ctx context.Context, req SubscriberRequest) (Subscriber, error) {
	if err := validateSubscriber(req, true); err != nil {
		return Subscriber{}, err
	}

	active := true
	if req.Active != nil {
		active = *req.Active
	}
	events := req.Events
	if len(events) == 0 {
		events = []string{notification.EventNewOrder, notification.EventStatusChange}
	}

	row, err := s.repo.UpsertSubscriber(ctx, db.UpsertSubscriberParams{
		ChatID: req.ChatID,
		Name:   req.Name,
		Kind:   req.Kind,
		Events: events,
	})
	if err != nil {
		return Subscriber{}, apperr.Internal(fmt.Errorf("create bot subscriber: %w", err))
	}
	if !active {
		return s.updateActive(ctx, row, active)
	}
	return toSubscriber(row), nil
}

// Update edits an existing subscription. ChatID is immutable and Active is
// optional; a nil Active leaves the current flag untouched.
func (s *SubscriberService) Update(ctx context.Context, id int64, req SubscriberRequest) (Subscriber, error) {
	if err := validateSubscriber(req, false); err != nil {
		return Subscriber{}, err
	}

	events := req.Events
	if len(events) == 0 {
		events = []string{notification.EventNewOrder, notification.EventStatusChange}
	}

	row, err := s.repo.UpdateSubscriber(ctx, db.UpdateSubscriberParams{
		ID:     id,
		Name:   req.Name,
		Kind:   req.Kind,
		Events: events,
		Active: true,
	})
	if err != nil {
		if database.IsNoRows(err) {
			return Subscriber{}, apperr.NotFound("subscriber")
		}
		return Subscriber{}, apperr.Internal(fmt.Errorf("update bot subscriber: %w", err))
	}

	if req.Active != nil {
		return s.updateActive(ctx, row, *req.Active)
	}
	return toSubscriber(row), nil
}

func (s *SubscriberService) updateActive(ctx context.Context, row db.BotSubscriber, active bool) (Subscriber, error) {
	updated, err := s.repo.UpdateSubscriber(ctx, db.UpdateSubscriberParams{
		ID:     row.ID,
		Name:   row.Name,
		Kind:   row.Kind,
		Events: row.Events,
		Active: active,
	})
	if err != nil {
		return Subscriber{}, apperr.Internal(fmt.Errorf("update bot subscriber: %w", err))
	}
	return toSubscriber(updated), nil
}

func (s *SubscriberService) Delete(ctx context.Context, id int64) error {
	affected, err := s.repo.DeleteSubscriber(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("delete bot subscriber: %w", err))
	}
	if affected == 0 {
		return apperr.NotFound("subscriber")
	}
	return nil
}

func validateSubscriber(req SubscriberRequest, requireChatID bool) error {
	fields := map[string]string{}

	if requireChatID && strings.TrimSpace(req.ChatID) == "" {
		fields["chat_id"] = "is required"
	}
	if req.ChatID != "" && len(req.ChatID) > 100 {
		fields["chat_id"] = "must be at most 100 characters"
	}
	if len(req.Name) > 200 {
		fields["name"] = "must be at most 200 characters"
	}
	if req.Kind != "user" && req.Kind != "group" {
		fields["kind"] = "must be one of user or group"
	}
	for _, event := range req.Events {
		if !allowedEvents[event] {
			fields["events"] = fmt.Sprintf("%q is not a known event type", event)
			break
		}
	}

	if len(fields) > 0 {
		return apperr.ValidationFields("invalid subscriber", fields)
	}
	return nil
}

func toSubscriber(row db.BotSubscriber) Subscriber {
	return Subscriber{
		ID:     row.ID,
		ChatID: row.ChatID,
		Name:   row.Name,
		Kind:   row.Kind,
		Events: row.Events,
		Active: row.Active,
	}
}
