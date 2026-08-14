package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
)

// Bounds on the hero's copy. They mirror the admin form's own limits; this is
// the check that holds when something else calls the API.
const (
	heroTitleMax    = 200
	heroSubtitleMax = 400
)

type Repository interface {
	ListSettings(ctx context.Context) ([]db.Setting, error)
	GetSetting(ctx context.Context, key string) (db.Setting, error)
	UpsertSetting(ctx context.Context, arg db.UpsertSettingParams) (db.Setting, error)
}

// urlBuilder turns a stored image path into something a browser can request.
type urlBuilder interface {
	URL(path string) string
}

type Service struct {
	repo    Repository
	storage urlBuilder
}

func NewService(repo Repository, storage urlBuilder) *Service {
	return &Service{repo: repo, storage: storage}
}

// Public assembles everything the storefront needs in one response.
//
// Each key falls back to its default independently, so a missing or corrupt
// row degrades that one section rather than breaking the whole site.
func (s *Service) Public(ctx context.Context) (PublicResponse, error) {
	rows, err := s.repo.ListSettings(ctx)
	if err != nil {
		return PublicResponse{}, apperr.Internal(fmt.Errorf("list settings: %w", err))
	}

	stored := make(map[string][]byte, len(rows))
	for _, row := range rows {
		stored[row.Key] = row.Value
	}

	return PublicResponse{
		Contacts: decodeOr(stored[KeyContacts], defaultContacts()),
		Delivery: decodeOr(stored[KeyDelivery], defaultDelivery()),
		Hero:     s.withImageURL(decodeOr(stored[KeyHero], Hero{})),
		Social:   decodeOr(stored[KeySocial], Social{}),
		SEO:      decodeOr(stored[KeySEO], defaultSEO()),
	}, nil
}

// withImageURL resolves the hero's stored path for the browser. The path is
// what is stored; the URL is derived on every read, so it follows the storage
// backend rather than whatever host was configured on the day it was saved.
func (s *Service) withImageURL(hero Hero) Hero {
	if hero.ImagePath == "" || s.storage == nil {
		hero.ImageURL = ""
		return hero
	}
	hero.ImageURL = s.storage.URL(hero.ImagePath)
	return hero
}

// Delivery returns the checkout pricing and scheduling policy.
func (s *Service) Delivery(ctx context.Context) (Delivery, error) {
	row, err := s.repo.GetSetting(ctx, KeyDelivery)
	if err != nil {
		if database.IsNoRows(err) {
			return defaultDelivery(), nil
		}
		return Delivery{}, apperr.Internal(fmt.Errorf("get delivery settings: %w", err))
	}
	return decodeOr(row.Value, defaultDelivery()), nil
}

// List returns every stored key for the admin editor.
func (s *Service) List(ctx context.Context) ([]Entry, error) {
	rows, err := s.repo.ListSettings(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list settings: %w", err))
	}

	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		var value any
		// A row that will not decode is surfaced as a raw string rather than
		// hidden, so an admin can see and repair it.
		if err := json.Unmarshal(row.Value, &value); err != nil {
			value = string(row.Value)
		}
		entries = append(entries, Entry{Key: row.Key, Value: value, UpdatedAt: row.UpdatedAt})
	}
	return entries, nil
}

// Update writes one key.
//
// Known keys are decoded into their struct first: storing a delivery policy
// with a string where a number belongs would otherwise break checkout for
// every customer until someone noticed.
func (s *Service) Update(ctx context.Context, key string, value any) (Entry, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return Entry{}, apperr.Validation("value must be valid JSON")
	}

	if err := validateKnownKey(key, encoded); err != nil {
		return Entry{}, err
	}

	// image_url is derived from the path on every read. Storing whatever the
	// client happened to send would freeze today's host into the row and
	// survive a move to a CDN as a stale absolute URL.
	if key == KeyHero {
		var hero Hero
		if err := json.Unmarshal(encoded, &hero); err == nil {
			hero.ImageURL = ""
			if cleaned, err := json.Marshal(hero); err == nil {
				encoded = cleaned
				value = hero
			}
		}
	}

	row, err := s.repo.UpsertSetting(ctx, db.UpsertSettingParams{Key: key, Value: encoded})
	if err != nil {
		return Entry{}, apperr.Internal(fmt.Errorf("upsert setting: %w", err))
	}

	return Entry{Key: row.Key, Value: value, UpdatedAt: row.UpdatedAt}, nil
}

func validateKnownKey(key string, encoded []byte) error {
	switch key {
	case KeyDelivery:
		var delivery Delivery
		if err := json.Unmarshal(encoded, &delivery); err != nil {
			return apperr.Validation("value does not match the delivery settings shape")
		}
		if delivery.Fee < 0 || delivery.FreeFrom < 0 {
			return apperr.Validation("delivery amounts must not be negative")
		}
		if len(delivery.TimeSlots) == 0 {
			return apperr.Validation("at least one delivery time slot is required")
		}
		if delivery.MaxDaysAhead <= 0 {
			return apperr.Validation("max_days_ahead must be positive")
		}
	case KeyContacts:
		var contacts Contacts
		if err := json.Unmarshal(encoded, &contacts); err != nil {
			return apperr.Validation("value does not match the contacts shape")
		}
	case KeySocial:
		var social Social
		if err := json.Unmarshal(encoded, &social); err != nil {
			return apperr.Validation("value does not match the social links shape")
		}
	case KeySEO:
		var seo SEO
		if err := json.Unmarshal(encoded, &seo); err != nil {
			return apperr.Validation("value does not match the SEO shape")
		}
	case KeyHero:
		var hero Hero
		if err := json.Unmarshal(encoded, &hero); err != nil {
			return apperr.Validation("value does not match the hero shape")
		}
		// The headline is rendered as the page's h1 at display size; a
		// paragraph pasted into it would not wrap into anything readable.
		if utf8.RuneCountInString(hero.TitleRu) > heroTitleMax ||
			utf8.RuneCountInString(hero.TitleKk) > heroTitleMax {
			return apperr.Validation("hero title is too long")
		}
		if utf8.RuneCountInString(hero.SubtitleRu) > heroSubtitleMax ||
			utf8.RuneCountInString(hero.SubtitleKk) > heroSubtitleMax {
			return apperr.Validation("hero subtitle is too long")
		}
	}
	// Unknown keys are allowed through: the table is deliberately open so a
	// new frontend section does not require a backend release.
	return nil
}

// decodeOr unmarshals stored JSON, returning the fallback when the row is
// absent or unreadable.
func decodeOr[T any](raw []byte, fallback T) T {
	if len(raw) == 0 {
		return fallback
	}

	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return fallback
	}
	return value
}
