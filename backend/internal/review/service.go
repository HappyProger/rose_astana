package review

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
)

type Repository interface {
	CreateReview(ctx context.Context, arg db.CreateReviewParams) (db.Review, error)
	GetReviewByID(ctx context.Context, id uuid.UUID) (db.Review, error)
	ListApprovedProductReviews(ctx context.Context, arg db.ListApprovedProductReviewsParams) ([]db.ListApprovedProductReviewsRow, error)
	ListApprovedReviews(ctx context.Context, arg db.ListApprovedReviewsParams) ([]db.ListApprovedReviewsRow, error)
	ListReviewsAdmin(ctx context.Context, arg db.ListReviewsAdminParams) ([]db.ListReviewsAdminRow, error)
	SetReviewApproved(ctx context.Context, arg db.SetReviewApprovedParams) (db.Review, error)
	DeleteReview(ctx context.Context, id uuid.UUID) (int64, error)
	GetProductRatingBreakdown(ctx context.Context, productID *uuid.UUID) ([]db.GetProductRatingBreakdownRow, error)
	GetProductBySlug(ctx context.Context, slug string) (db.GetProductBySlugRow, error)
}

type CreateRequest struct {
	// ProductSlug is optional: omitting it files the review against the shop
	// rather than a product.
	ProductSlug *string `json:"product_slug" validate:"omitempty,slug,max=140"`
	AuthorName  string  `json:"author_name"  validate:"required,min=2,max=120"`
	Rating      int16   `json:"rating"       validate:"required,gte=1,lte=5"`
	Body        string  `json:"body"         validate:"required,min=10,max=2000"`
}

type ApproveRequest struct {
	IsApproved bool `json:"is_approved"`
}

type Response struct {
	ID          uuid.UUID `json:"id"`
	AuthorName  string    `json:"author_name"`
	Rating      int16     `json:"rating"`
	Body        string    `json:"body"`
	ProductSlug *string   `json:"product_slug,omitempty"`
	ProductName string    `json:"product_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// AdminResponse adds the moderation state.
type AdminResponse struct {
	Response
	IsApproved bool `json:"is_approved"`
}

// RatingBreakdown is the star histogram on a product page.
type RatingBreakdown struct {
	Rating int16 `json:"rating"`
	Total  int64 `json:"total"`
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create records a review, unapproved.
//
// Reviews are public input, so nothing appears on the site until an
// administrator approves it. Returning the row unchanged tells the frontend
// to show a "submitted for moderation" message rather than the review itself.
func (s *Service) Create(
	ctx context.Context, req CreateRequest, userID *uuid.UUID,
) (Response, error) {
	var productID *uuid.UUID

	if req.ProductSlug != nil {
		product, err := s.repo.GetProductBySlug(ctx, *req.ProductSlug)
		if err != nil {
			if database.IsNoRows(err) {
				return Response{}, apperr.ValidationFields("unknown product", map[string]string{
					"product_slug": "no product with this slug exists",
				})
			}
			return Response{}, apperr.Internal(fmt.Errorf("get product: %w", err))
		}
		productID = &product.ID
	}

	row, err := s.repo.CreateReview(ctx, db.CreateReviewParams{
		ProductID:  productID,
		UserID:     userID,
		AuthorName: strings.TrimSpace(req.AuthorName),
		Rating:     req.Rating,
		Body:       strings.TrimSpace(req.Body),
		IsApproved: false,
	})
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("create review: %w", err))
	}

	return Response{
		ID:         row.ID,
		AuthorName: row.AuthorName,
		Rating:     row.Rating,
		Body:       row.Body,
		CreatedAt:  row.CreatedAt,
	}, nil
}

// ListForProduct returns approved reviews of one product.
func (s *Service) ListForProduct(
	ctx context.Context, slug string, page pagination.Params,
) ([]Response, pagination.Meta, error) {
	product, err := s.repo.GetProductBySlug(ctx, slug)
	if err != nil {
		if database.IsNoRows(err) {
			return nil, pagination.Meta{}, apperr.NotFound("product")
		}
		return nil, pagination.Meta{}, apperr.Internal(fmt.Errorf("get product: %w", err))
	}

	rows, err := s.repo.ListApprovedProductReviews(ctx, db.ListApprovedProductReviewsParams{
		ProductID: &product.ID,
		Lim:       page.Limit(),
		Off:       page.Offset(),
	})
	if err != nil {
		return nil, pagination.Meta{}, apperr.Internal(fmt.Errorf("list product reviews: %w", err))
	}

	items := make([]Response, 0, len(rows))
	total := int64(0)
	for i, row := range rows {
		if i == 0 {
			total = row.TotalCount
		}
		items = append(items, Response{
			ID:         row.ID,
			AuthorName: row.AuthorName,
			Rating:     row.Rating,
			Body:       row.Body,
			CreatedAt:  row.CreatedAt,
		})
	}
	return items, pagination.NewMeta(page, total), nil
}

// List returns approved reviews for the public /reviews page.
func (s *Service) List(
	ctx context.Context, onlyShop *bool, page pagination.Params, lang locale.Locale,
) ([]Response, pagination.Meta, error) {
	rows, err := s.repo.ListApprovedReviews(ctx, db.ListApprovedReviewsParams{
		OnlyShop: onlyShop,
		Lim:      page.Limit(),
		Off:      page.Offset(),
	})
	if err != nil {
		return nil, pagination.Meta{}, apperr.Internal(fmt.Errorf("list reviews: %w", err))
	}

	items := make([]Response, 0, len(rows))
	total := int64(0)
	for i, row := range rows {
		if i == 0 {
			total = row.TotalCount
		}

		item := Response{
			ID:          row.ID,
			AuthorName:  row.AuthorName,
			Rating:      row.Rating,
			Body:        row.Body,
			ProductSlug: row.ProductSlug,
			CreatedAt:   row.CreatedAt,
		}
		// Product columns are NULL for shop-wide reviews, which is why they
		// are dereferenced only when present.
		if row.ProductNameRu != nil && row.ProductNameKk != nil {
			item.ProductName = locale.Pick(lang, *row.ProductNameRu, *row.ProductNameKk)
		}
		items = append(items, item)
	}
	return items, pagination.NewMeta(page, total), nil
}

// ListAdmin returns the moderation queue.
func (s *Service) ListAdmin(
	ctx context.Context, approved *bool, productID *uuid.UUID, page pagination.Params,
) ([]AdminResponse, pagination.Meta, error) {
	rows, err := s.repo.ListReviewsAdmin(ctx, db.ListReviewsAdminParams{
		Approved:  approved,
		ProductID: productID,
		Lim:       page.Limit(),
		Off:       page.Offset(),
	})
	if err != nil {
		return nil, pagination.Meta{}, apperr.Internal(fmt.Errorf("list reviews: %w", err))
	}

	items := make([]AdminResponse, 0, len(rows))
	total := int64(0)
	for i, row := range rows {
		if i == 0 {
			total = row.TotalCount
		}

		item := AdminResponse{
			Response: Response{
				ID:          row.ID,
				AuthorName:  row.AuthorName,
				Rating:      row.Rating,
				Body:        row.Body,
				ProductSlug: row.ProductSlug,
				CreatedAt:   row.CreatedAt,
			},
			IsApproved: row.IsApproved,
		}
		if row.ProductNameRu != nil {
			item.ProductName = *row.ProductNameRu
		}
		items = append(items, item)
	}
	return items, pagination.NewMeta(page, total), nil
}

// SetApproved publishes or unpublishes a review. The database trigger
// recomputes the product's rating either way.
func (s *Service) SetApproved(ctx context.Context, id uuid.UUID, approved bool) (AdminResponse, error) {
	row, err := s.repo.SetReviewApproved(ctx, db.SetReviewApprovedParams{
		ID:         id,
		IsApproved: approved,
	})
	if err != nil {
		if database.IsNoRows(err) {
			return AdminResponse{}, apperr.NotFound("review")
		}
		return AdminResponse{}, apperr.Internal(fmt.Errorf("set review approved: %w", err))
	}

	return AdminResponse{
		Response: Response{
			ID:         row.ID,
			AuthorName: row.AuthorName,
			Rating:     row.Rating,
			Body:       row.Body,
			CreatedAt:  row.CreatedAt,
		},
		IsApproved: row.IsApproved,
	}, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	deleted, err := s.repo.DeleteReview(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("delete review: %w", err))
	}
	if deleted == 0 {
		return apperr.NotFound("review")
	}
	return nil
}

// Breakdown returns the star histogram for a product.
func (s *Service) Breakdown(ctx context.Context, slug string) ([]RatingBreakdown, error) {
	product, err := s.repo.GetProductBySlug(ctx, slug)
	if err != nil {
		if database.IsNoRows(err) {
			return nil, apperr.NotFound("product")
		}
		return nil, apperr.Internal(fmt.Errorf("get product: %w", err))
	}

	rows, err := s.repo.GetProductRatingBreakdown(ctx, &product.ID)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("get rating breakdown: %w", err))
	}

	breakdown := make([]RatingBreakdown, 0, len(rows))
	for _, row := range rows {
		breakdown = append(breakdown, RatingBreakdown{Rating: row.Rating, Total: row.Total})
	}
	return breakdown, nil
}
