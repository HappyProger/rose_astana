package category

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

// Repository is the persistence this feature needs.
type Repository interface {
	ListActiveCategories(ctx context.Context) ([]db.ListActiveCategoriesRow, error)
	ListAllCategories(ctx context.Context) ([]db.ListAllCategoriesRow, error)
	GetCategoryBySlug(ctx context.Context, slug string) (db.Category, error)
	GetCategoryByID(ctx context.Context, id uuid.UUID) (db.Category, error)
	CreateCategory(ctx context.Context, arg db.CreateCategoryParams) (db.Category, error)
	UpdateCategory(ctx context.Context, arg db.UpdateCategoryParams) (db.Category, error)
	DeleteCategory(ctx context.Context, id uuid.UUID) (int64, error)
	CountProductsInCategory(ctx context.Context, categoryID uuid.UUID) (int64, error)
	CategorySlugExists(ctx context.Context, arg db.CategorySlugExistsParams) (bool, error)
}

type Service struct {
	repo Repository
	urls urlBuilder
}

func NewService(repo Repository, urls urlBuilder) *Service {
	return &Service{repo: repo, urls: urls}
}

// List returns the categories a visitor may browse.
func (s *Service) List(ctx context.Context, lang locale.Locale) ([]Response, error) {
	rows, err := s.repo.ListActiveCategories(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list categories: %w", err))
	}

	out := make([]Response, 0, len(rows))
	for _, row := range rows {
		out = append(out, toResponse(row, lang, s.urls))
	}
	return out, nil
}

// ListAll returns every category, including hidden ones, for the admin panel.
func (s *Service) ListAll(ctx context.Context) ([]AdminResponse, error) {
	rows, err := s.repo.ListAllCategories(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list all categories: %w", err))
	}

	out := make([]AdminResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAdminResponse(row, s.urls))
	}
	return out, nil
}

// GetBySlug returns one category for a storefront page.
//
// An inactive category is reported as not found rather than as forbidden:
// telling an anonymous visitor that a hidden category exists is itself a
// small information leak.
func (s *Service) GetBySlug(ctx context.Context, slug string, lang locale.Locale) (Response, error) {
	row, err := s.repo.GetCategoryBySlug(ctx, slug)
	if err != nil {
		if database.IsNoRows(err) {
			return Response{}, apperr.NotFound("category")
		}
		return Response{}, apperr.Internal(fmt.Errorf("get category: %w", err))
	}

	if !row.IsActive {
		return Response{}, apperr.NotFound("category")
	}
	return entityToResponse(row, lang, s.urls), nil
}

// GetByID returns one category for the admin edit form.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (AdminResponse, error) {
	row, err := s.repo.GetCategoryByID(ctx, id)
	if err != nil {
		if database.IsNoRows(err) {
			return AdminResponse{}, apperr.NotFound("category")
		}
		return AdminResponse{}, apperr.Internal(fmt.Errorf("get category: %w", err))
	}
	return entityToAdminResponse(row, s.urls), nil
}

func (s *Service) Create(ctx context.Context, req SaveRequest) (AdminResponse, error) {
	if err := s.checkSlugAvailable(ctx, req.Slug, uuid.Nil); err != nil {
		return AdminResponse{}, err
	}
	if err := s.checkParent(ctx, req.ParentID, uuid.Nil); err != nil {
		return AdminResponse{}, err
	}

	row, err := s.repo.CreateCategory(ctx, db.CreateCategoryParams{
		Slug:          strings.TrimSpace(req.Slug),
		NameRu:        strings.TrimSpace(req.NameRu),
		NameKk:        strings.TrimSpace(req.NameKk),
		DescriptionRu: strings.TrimSpace(req.DescriptionRu),
		DescriptionKk: strings.TrimSpace(req.DescriptionKk),
		ImagePath:     req.ImagePath,
		ParentID:      req.ParentID,
		SortOrder:     req.SortOrder,
		IsActive:      req.IsActive,
	})
	if err != nil {
		// The pre-flight check above is for a friendly field error; this is
		// the one that actually holds under concurrent submits.
		if database.IsUniqueViolation(err) {
			return AdminResponse{}, slugTaken()
		}
		return AdminResponse{}, apperr.Internal(fmt.Errorf("create category: %w", err))
	}

	return entityToAdminResponse(row, s.urls), nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req SaveRequest) (AdminResponse, error) {
	if err := s.checkSlugAvailable(ctx, req.Slug, id); err != nil {
		return AdminResponse{}, err
	}
	if err := s.checkParent(ctx, req.ParentID, id); err != nil {
		return AdminResponse{}, err
	}

	row, err := s.repo.UpdateCategory(ctx, db.UpdateCategoryParams{
		ID:            id,
		Slug:          strings.TrimSpace(req.Slug),
		NameRu:        strings.TrimSpace(req.NameRu),
		NameKk:        strings.TrimSpace(req.NameKk),
		DescriptionRu: strings.TrimSpace(req.DescriptionRu),
		DescriptionKk: strings.TrimSpace(req.DescriptionKk),
		ImagePath:     req.ImagePath,
		ParentID:      req.ParentID,
		SortOrder:     req.SortOrder,
		IsActive:      req.IsActive,
	})
	if err != nil {
		if database.IsNoRows(err) {
			return AdminResponse{}, apperr.NotFound("category")
		}
		if database.IsUniqueViolation(err) {
			return AdminResponse{}, slugTaken()
		}
		return AdminResponse{}, apperr.Internal(fmt.Errorf("update category: %w", err))
	}

	return entityToAdminResponse(row, s.urls), nil
}

// Delete removes an empty category.
//
// Products reference categories with ON DELETE RESTRICT. Checking first turns
// what would be an opaque 500 from a constraint violation into an actionable
// message naming how many products are in the way.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	productCount, err := s.repo.CountProductsInCategory(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("count products in category: %w", err))
	}
	if productCount > 0 {
		return apperr.Conflict(fmt.Sprintf(
			"cannot delete a category that still contains %d product(s); move or delete them first",
			productCount))
	}

	deleted, err := s.repo.DeleteCategory(ctx, id)
	if err != nil {
		// A child category still pointing here, or another unforeseen
		// reference.
		if database.IsForeignKeyViolation(err) {
			return apperr.Conflict("cannot delete a category that is still referenced")
		}
		return apperr.Internal(fmt.Errorf("delete category: %w", err))
	}
	if deleted == 0 {
		return apperr.NotFound("category")
	}
	return nil
}

func (s *Service) checkSlugAvailable(ctx context.Context, slug string, excludeID uuid.UUID) error {
	exists, err := s.repo.CategorySlugExists(ctx, db.CategorySlugExistsParams{
		Slug:      strings.TrimSpace(slug),
		ExcludeID: excludeID,
	})
	if err != nil {
		return apperr.Internal(fmt.Errorf("check category slug: %w", err))
	}
	if exists {
		return slugTaken()
	}
	return nil
}

// checkParent validates the parent link before the database sees it.
//
// A category pointing at itself would render as an infinitely nested menu, and
// the schema's self-referencing foreign key cannot express that constraint.
func (s *Service) checkParent(ctx context.Context, parentID *uuid.UUID, selfID uuid.UUID) error {
	if parentID == nil {
		return nil
	}

	if *parentID == selfID {
		return apperr.ValidationFields("invalid parent category", map[string]string{
			"parent_id": "a category cannot be its own parent",
		})
	}

	parent, err := s.repo.GetCategoryByID(ctx, *parentID)
	if err != nil {
		if database.IsNoRows(err) {
			return apperr.ValidationFields("invalid parent category", map[string]string{
				"parent_id": "no category with this id exists",
			})
		}
		return apperr.Internal(fmt.Errorf("get parent category: %w", err))
	}

	// One level of nesting is what the storefront navigation renders, so a
	// deeper tree would silently not display.
	if parent.ParentID != nil {
		return apperr.ValidationFields("invalid parent category", map[string]string{
			"parent_id": "categories can only be nested one level deep",
		})
	}
	return nil
}

func slugTaken() error {
	return apperr.ValidationFields("slug is already in use", map[string]string{
		"slug": "another category already uses this slug",
	})
}
