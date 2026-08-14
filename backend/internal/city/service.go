package city

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// Repository is the persistence this feature needs.
//
// There is no create and no delete: the city list is reference data shipped by
// a migration, and the panel only decides which of those cities the shop
// serves.
type Repository interface {
	ListActiveCities(ctx context.Context) ([]db.City, error)
	ListAllCities(ctx context.Context) ([]db.City, error)
	UpdateCityVisibility(ctx context.Context, arg db.UpdateCityVisibilityParams) (db.City, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// List returns the cities a visitor may pick from.
func (s *Service) List(ctx context.Context, lang locale.Locale) ([]Response, error) {
	rows, err := s.repo.ListActiveCities(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list cities: %w", err))
	}

	out := make([]Response, 0, len(rows))
	for _, row := range rows {
		out = append(out, toResponse(row, lang))
	}
	return out, nil
}

// ListAll returns every city, including hidden ones, for the admin panel.
func (s *Service) ListAll(ctx context.Context) ([]AdminResponse, error) {
	rows, err := s.repo.ListAllCities(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list all cities: %w", err))
	}

	out := make([]AdminResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAdminResponse(row))
	}
	return out, nil
}

// Update changes a city's visibility and its place in the picker.
func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (AdminResponse, error) {
	row, err := s.repo.UpdateCityVisibility(ctx, db.UpdateCityVisibilityParams{
		ID:        id,
		SortOrder: req.SortOrder,
		IsActive:  req.IsActive,
	})
	if err != nil {
		if database.IsNoRows(err) {
			return AdminResponse{}, apperr.NotFound("city")
		}
		return AdminResponse{}, apperr.Internal(fmt.Errorf("update city: %w", err))
	}

	return toAdminResponse(row), nil
}
