package product

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/logger"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
)

type Repository interface {
	ListProducts(ctx context.Context, arg db.ListProductsParams) ([]db.ListProductsRow, error)
	GetProductBySlug(ctx context.Context, slug string) (db.GetProductBySlugRow, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (db.GetProductByIDRow, error)
	ListFeaturedProducts(ctx context.Context, lim int32) ([]db.ListFeaturedProductsRow, error)
	ListRelatedProducts(ctx context.Context, arg db.ListRelatedProductsParams) ([]db.ListRelatedProductsRow, error)
	GetPriceRange(ctx context.Context) (db.GetPriceRangeRow, error)
	ProductSlugExists(ctx context.Context, arg db.ProductSlugExistsParams) (bool, error)
	CreateProduct(ctx context.Context, arg db.CreateProductParams) (uuid.UUID, error)
	UpdateProduct(ctx context.Context, arg db.UpdateProductParams) (uuid.UUID, error)
	DeleteProduct(ctx context.Context, id uuid.UUID) (int64, error)
	ListProductImages(ctx context.Context, productID uuid.UUID) ([]db.ProductImage, error)
	ListImagesForProducts(ctx context.Context, ids []uuid.UUID) ([]db.ProductImage, error)
	GetProductImage(ctx context.Context, id uuid.UUID) (db.ProductImage, error)
	AddProductImage(ctx context.Context, arg db.AddProductImageParams) (db.ProductImage, error)
	DeleteProductImage(ctx context.Context, id uuid.UUID) (int64, error)
	GetCategoryByID(ctx context.Context, id uuid.UUID) (db.Category, error)
}

// txRunner lets the service group multi-statement work atomically without
// depending on the concrete store type.
type txRunner interface {
	ExecTx(ctx context.Context, fn func(*db.Queries) error) error
}

// fileRemover is the slice of storage needed to clean up orphaned images.
type fileRemover interface {
	Delete(ctx context.Context, path string) error
}

// Filter is the resolved set of catalog filters. Nil means "not filtered",
// which maps directly onto the nullable query parameters.
type Filter struct {
	CategoryID      *uuid.UUID
	MinPrice        *int64
	MaxPrice        *int64
	InStock         *bool
	Featured        *bool
	Search          *string
	Sort            string
	IncludeInactive bool
}

type Service struct {
	repo    Repository
	tx      txRunner
	storage fileRemover
	urls    urlBuilder
}

func NewService(repo Repository, tx txRunner, storage fileRemover, urls urlBuilder) *Service {
	return &Service{repo: repo, tx: tx, storage: storage, urls: urls}
}

// List returns a page of catalog cards.
func (s *Service) List(
	ctx context.Context, filter Filter, page pagination.Params, lang locale.Locale,
) ([]ListItem, pagination.Meta, error) {
	rows, err := s.query(ctx, filter, page)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	images, err := s.imagesByProduct(ctx, productIDs(rows), lang)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	items := make([]ListItem, 0, len(rows))
	for _, row := range rows {
		item := toListItem(row, lang, s.urls)
		item.Images = images[row.ID]
		items = append(items, item)
	}
	return items, pagination.NewMeta(page, totalFrom(rows)), nil
}

// ListAdmin returns a page for the admin table, including hidden products.
func (s *Service) ListAdmin(
	ctx context.Context, filter Filter, page pagination.Params,
) ([]AdminListItem, pagination.Meta, error) {
	filter.IncludeInactive = true

	rows, err := s.query(ctx, filter, page)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	items := make([]AdminListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toAdminListItem(row, s.urls))
	}
	return items, pagination.NewMeta(page, totalFrom(rows)), nil
}

func (s *Service) query(ctx context.Context, filter Filter, page pagination.Params) ([]db.ListProductsRow, error) {
	sort := filter.Sort
	if !validSort(sort) {
		sort = SortNewest
	}

	// An empty or whitespace-only search must not become a filter that
	// matches nothing.
	var search *string
	if filter.Search != nil {
		if trimmed := strings.TrimSpace(*filter.Search); trimmed != "" {
			search = &trimmed
		}
	}

	rows, err := s.repo.ListProducts(ctx, db.ListProductsParams{
		IncludeInactive: filter.IncludeInactive,
		CategoryID:      filter.CategoryID,
		MinPrice:        filter.MinPrice,
		MaxPrice:        filter.MaxPrice,
		InStock:         filter.InStock,
		Featured:        filter.Featured,
		Search:          search,
		Sort:            sort,
		Lim:             page.Limit(),
		Off:             page.Offset(),
	})
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list products: %w", err))
	}
	return rows, nil
}

// totalFrom reads the window-function count carried on every row. An empty
// page means no matches at all, hence zero.
func productIDs(rows []db.ListProductsRow) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func totalFrom(rows []db.ListProductsRow) int64 {
	if len(rows) == 0 {
		return 0
	}
	return rows[0].TotalCount
}

// GetBySlug returns a product page.
func (s *Service) GetBySlug(ctx context.Context, slug string, lang locale.Locale) (Detail, error) {
	row, err := s.repo.GetProductBySlug(ctx, slug)
	if err != nil {
		if database.IsNoRows(err) {
			return Detail{}, apperr.NotFound("product")
		}
		return Detail{}, apperr.Internal(fmt.Errorf("get product: %w", err))
	}

	// A hidden product is reported as missing so that an unpublished item's
	// existence is not discoverable by guessing slugs.
	if !row.IsActive {
		return Detail{}, apperr.NotFound("product")
	}

	images, err := s.repo.ListProductImages(ctx, row.ID)
	if err != nil {
		return Detail{}, apperr.Internal(fmt.Errorf("list product images: %w", err))
	}

	imageViews := toImageViews(images, lang, s.urls)

	primaryImage := ""
	if len(imageViews) > 0 {
		primaryImage = imageViews[0].URL
	}

	return Detail{
		ListItem: ListItem{
			ID:           row.ID,
			Slug:         row.Slug,
			Name:         locale.Pick(lang, row.NameRu, row.NameKk),
			Price:        row.Price,
			OldPrice:     row.OldPrice,
			ImageURL:     primaryImage,
			CategorySlug: row.CategorySlug,
			CategoryName: locale.Pick(lang, row.CategoryNameRu, row.CategoryNameKk),
			InStock:      row.StockQuantity > 0,
			IsFeatured:   row.IsFeatured,
			RatingAvg:    row.RatingAvg,
			ReviewCount:  row.ReviewCount,
		},
		Description:   locale.Pick(lang, row.DescriptionRu, row.DescriptionKk),
		SKU:           row.Sku,
		StockQuantity: row.StockQuantity,
		Attributes:    localiseAttributes(row.Attributes, lang),
		Images:        imageViews,
	}, nil
}

// GetAdmin returns the full editable record.
func (s *Service) GetAdmin(ctx context.Context, id uuid.UUID) (AdminDetail, error) {
	row, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		if database.IsNoRows(err) {
			return AdminDetail{}, apperr.NotFound("product")
		}
		return AdminDetail{}, apperr.Internal(fmt.Errorf("get product: %w", err))
	}

	images, err := s.repo.ListProductImages(ctx, id)
	if err != nil {
		return AdminDetail{}, apperr.Internal(fmt.Errorf("list product images: %w", err))
	}

	return AdminDetail{
		ID:            row.ID,
		Slug:          row.Slug,
		CategoryID:    row.CategoryID,
		SKU:           row.Sku,
		NameRu:        row.NameRu,
		NameKk:        row.NameKk,
		DescriptionRu: row.DescriptionRu,
		DescriptionKk: row.DescriptionKk,
		Price:         row.Price,
		OldPrice:      row.OldPrice,
		StockQuantity: row.StockQuantity,
		IsActive:      row.IsActive,
		IsFeatured:    row.IsFeatured,
		Attributes:    decodeAttributes(row.Attributes),
		Images:        toImageAdminViews(images, s.urls),
		RatingAvg:     row.RatingAvg,
		ReviewCount:   row.ReviewCount,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}, nil
}

// Featured backs the homepage selection.
func (s *Service) Featured(ctx context.Context, limit int, lang locale.Locale) ([]ListItem, error) {
	rows, err := s.repo.ListFeaturedProducts(ctx, int32(limit))
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list featured products: %w", err))
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	images, err := s.imagesByProduct(ctx, ids, lang)
	if err != nil {
		return nil, err
	}

	items := make([]ListItem, 0, len(rows))
	for _, row := range rows {
		item := featuredToListItem(row, lang, s.urls)
		item.Images = images[row.ID]
		items = append(items, item)
	}
	return items, nil
}

// Related backs the "you may also like" block on a product page.
func (s *Service) Related(ctx context.Context, slug string, limit int, lang locale.Locale) ([]ListItem, error) {
	row, err := s.repo.GetProductBySlug(ctx, slug)
	if err != nil {
		if database.IsNoRows(err) {
			return nil, apperr.NotFound("product")
		}
		return nil, apperr.Internal(fmt.Errorf("get product: %w", err))
	}

	rows, err := s.repo.ListRelatedProducts(ctx, db.ListRelatedProductsParams{
		CategoryID: row.CategoryID,
		ExcludeID:  row.ID,
		Lim:        int32(limit),
	})
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list related products: %w", err))
	}

	ids := make([]uuid.UUID, 0, len(rows))
	for _, related := range rows {
		ids = append(ids, related.ID)
	}
	images, err := s.imagesByProduct(ctx, ids, lang)
	if err != nil {
		return nil, err
	}

	items := make([]ListItem, 0, len(rows))
	for _, related := range rows {
		item := relatedToListItem(related, lang, s.urls)
		item.Images = images[related.ID]
		items = append(items, item)
	}
	return items, nil
}

// imagesByProduct fetches every photo attached to the given products in one
// round trip, keyed by product ID for the callers above. products may be
// empty, returning an empty map with no query at all.
func (s *Service) imagesByProduct(
	ctx context.Context, ids []uuid.UUID, lang locale.Locale,
) (map[uuid.UUID][]ImageView, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	images, err := s.repo.ListImagesForProducts(ctx, ids)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list images for products: %w", err))
	}

	byProduct := make(map[uuid.UUID][]ImageView, len(ids))
	for _, image := range images {
		byProduct[image.ProductID] = append(byProduct[image.ProductID], ImageView{
			ID:  image.ID,
			URL: s.urls.URL(image.Path),
			Alt: locale.Pick(lang, image.AltRu, image.AltKk),
		})
	}
	return byProduct, nil
}

// PriceRange bounds the catalog's price filter.
func (s *Service) PriceRange(ctx context.Context) (PriceRange, error) {
	row, err := s.repo.GetPriceRange(ctx)
	if err != nil {
		return PriceRange{}, apperr.Internal(fmt.Errorf("get price range: %w", err))
	}
	return PriceRange{Min: row.MinPrice, Max: row.MaxPrice}, nil
}

func (s *Service) Create(ctx context.Context, req SaveRequest) (AdminDetail, error) {
	params, err := s.buildParams(ctx, req, uuid.Nil)
	if err != nil {
		return AdminDetail{}, err
	}

	id, err := s.repo.CreateProduct(ctx, db.CreateProductParams{
		Slug:          params.slug,
		CategoryID:    req.CategoryID,
		Sku:           params.sku,
		NameRu:        params.nameRu,
		NameKk:        params.nameKk,
		DescriptionRu: strings.TrimSpace(req.DescriptionRu),
		DescriptionKk: strings.TrimSpace(req.DescriptionKk),
		Price:         req.Price,
		OldPrice:      req.OldPrice,
		StockQuantity: req.StockQuantity,
		IsActive:      req.IsActive,
		IsFeatured:    req.IsFeatured,
		Attributes:    params.attributes,
	})
	if err != nil {
		return AdminDetail{}, s.writeError(err)
	}

	return s.GetAdmin(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req SaveRequest) (AdminDetail, error) {
	params, err := s.buildParams(ctx, req, id)
	if err != nil {
		return AdminDetail{}, err
	}

	if _, err := s.repo.UpdateProduct(ctx, db.UpdateProductParams{
		ID:            id,
		Slug:          params.slug,
		CategoryID:    req.CategoryID,
		Sku:           params.sku,
		NameRu:        params.nameRu,
		NameKk:        params.nameKk,
		DescriptionRu: strings.TrimSpace(req.DescriptionRu),
		DescriptionKk: strings.TrimSpace(req.DescriptionKk),
		Price:         req.Price,
		OldPrice:      req.OldPrice,
		StockQuantity: req.StockQuantity,
		IsActive:      req.IsActive,
		IsFeatured:    req.IsFeatured,
		Attributes:    params.attributes,
	}); err != nil {
		if database.IsNoRows(err) {
			return AdminDetail{}, apperr.NotFound("product")
		}
		return AdminDetail{}, s.writeError(err)
	}

	return s.GetAdmin(ctx, id)
}

// Delete removes a product and then its image files.
//
// The database row goes first: if file cleanup fails, the result is an
// orphaned file, which is harmless. Deleting files first would risk a product
// row pointing at images that no longer exist.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	images, err := s.repo.ListProductImages(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("list product images: %w", err))
	}

	deleted, err := s.repo.DeleteProduct(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("delete product: %w", err))
	}
	if deleted == 0 {
		return apperr.NotFound("product")
	}

	s.removeFiles(ctx, images)
	return nil
}

func (s *Service) AddImage(ctx context.Context, productID uuid.UUID, req AddImageRequest) (ImageAdminView, error) {
	if _, err := s.repo.GetProductByID(ctx, productID); err != nil {
		if database.IsNoRows(err) {
			return ImageAdminView{}, apperr.NotFound("product")
		}
		return ImageAdminView{}, apperr.Internal(fmt.Errorf("get product: %w", err))
	}

	image, err := s.repo.AddProductImage(ctx, db.AddProductImageParams{
		ProductID: productID,
		Path:      strings.TrimSpace(req.Path),
		AltRu:     strings.TrimSpace(req.AltRu),
		AltKk:     strings.TrimSpace(req.AltKk),
		SortOrder: req.SortOrder,
	})
	if err != nil {
		return ImageAdminView{}, apperr.Internal(fmt.Errorf("add product image: %w", err))
	}

	return ImageAdminView{
		ID:        image.ID,
		Path:      image.Path,
		URL:       s.urls.URL(image.Path),
		AltRu:     image.AltRu,
		AltKk:     image.AltKk,
		SortOrder: image.SortOrder,
	}, nil
}

// DeleteImage removes one image and its file.
func (s *Service) DeleteImage(ctx context.Context, imageID uuid.UUID) error {
	image, err := s.repo.GetProductImage(ctx, imageID)
	if err != nil {
		if database.IsNoRows(err) {
			return apperr.NotFound("image")
		}
		return apperr.Internal(fmt.Errorf("get product image: %w", err))
	}

	if _, err := s.repo.DeleteProductImage(ctx, imageID); err != nil {
		return apperr.Internal(fmt.Errorf("delete product image: %w", err))
	}

	s.removeFiles(ctx, []db.ProductImage{image})
	return nil
}

// ReorderImages rewrites the display order in one transaction, so a failure
// halfway through cannot leave the gallery in a half-reordered state.
func (s *Service) ReorderImages(ctx context.Context, productID uuid.UUID, req ReorderImagesRequest) error {
	current, err := s.repo.ListProductImages(ctx, productID)
	if err != nil {
		return apperr.Internal(fmt.Errorf("list product images: %w", err))
	}

	belongs := make(map[uuid.UUID]bool, len(current))
	for _, image := range current {
		belongs[image.ID] = true
	}

	// Every id must belong to this product, or a caller could renumber
	// another product's gallery through this endpoint.
	for _, id := range req.ImageIDs {
		if !belongs[id] {
			return apperr.ValidationFields("invalid image order", map[string]string{
				"image_ids": "contains an image that does not belong to this product",
			})
		}
	}

	err = s.tx.ExecTx(ctx, func(queries *db.Queries) error {
		for position, id := range req.ImageIDs {
			if _, err := queries.UpdateProductImageOrder(ctx, db.UpdateProductImageOrderParams{
				ID:        id,
				SortOrder: int32(position),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return apperr.Internal(fmt.Errorf("reorder product images: %w", err))
	}
	return nil
}

// buildParams normalises and cross-validates the fields the database cannot
// check on its own.
type saveParams struct {
	slug       string
	nameRu     string
	nameKk     string
	sku        *string
	attributes []byte
}

func (s *Service) buildParams(ctx context.Context, req SaveRequest, excludeID uuid.UUID) (saveParams, error) {
	slug := strings.TrimSpace(req.Slug)

	exists, err := s.repo.ProductSlugExists(ctx, db.ProductSlugExistsParams{
		Slug:      slug,
		ExcludeID: excludeID,
	})
	if err != nil {
		return saveParams{}, apperr.Internal(fmt.Errorf("check product slug: %w", err))
	}
	if exists {
		return saveParams{}, slugTaken()
	}

	// The schema enforces old_price > price, but a constraint violation would
	// surface as a 500; catching it here names the field instead.
	if req.OldPrice != nil && *req.OldPrice <= req.Price {
		return saveParams{}, apperr.ValidationFields("invalid discount", map[string]string{
			"old_price": "must be greater than the current price",
		})
	}

	if _, err := s.repo.GetCategoryByID(ctx, req.CategoryID); err != nil {
		if database.IsNoRows(err) {
			return saveParams{}, apperr.ValidationFields("invalid category", map[string]string{
				"category_id": "no category with this id exists",
			})
		}
		return saveParams{}, apperr.Internal(fmt.Errorf("get category: %w", err))
	}

	// The column is NOT NULL with a '[]' default, so nil must be encoded as an
	// empty array rather than as JSON null.
	attributes := req.Attributes
	if attributes == nil {
		attributes = []Attribute{}
	}
	encoded, err := json.Marshal(attributes)
	if err != nil {
		return saveParams{}, apperr.Internal(fmt.Errorf("encode attributes: %w", err))
	}

	// An empty SKU string would collide with other blank SKUs under the
	// unique index; NULL is the correct representation of "not set".
	sku := req.SKU
	if sku != nil {
		if trimmed := strings.TrimSpace(*sku); trimmed == "" {
			sku = nil
		} else {
			sku = &trimmed
		}
	}

	return saveParams{
		slug:       slug,
		nameRu:     strings.TrimSpace(req.NameRu),
		nameKk:     strings.TrimSpace(req.NameKk),
		sku:        sku,
		attributes: encoded,
	}, nil
}

func (s *Service) writeError(err error) error {
	if database.IsUniqueViolation(err) {
		if strings.Contains(database.ConstraintName(err), "sku") {
			return apperr.ValidationFields("sku is already in use", map[string]string{
				"sku": "another product already uses this SKU",
			})
		}
		return slugTaken()
	}
	if database.IsForeignKeyViolation(err) {
		return apperr.ValidationFields("invalid category", map[string]string{
			"category_id": "no category with this id exists",
		})
	}
	return apperr.Internal(fmt.Errorf("write product: %w", err))
}

// removeFiles deletes image files best-effort. A failure is logged rather
// than returned: the database change has already succeeded, and failing the
// request now would tell the admin the delete did not work when it did.
func (s *Service) removeFiles(ctx context.Context, images []db.ProductImage) {
	for _, image := range images {
		if err := s.storage.Delete(ctx, image.Path); err != nil {
			logger.FromContext(ctx).Warn("failed to delete product image file",
				slog.String("path", image.Path),
				slog.String("error", err.Error()),
			)
		}
	}
}

func slugTaken() error {
	return apperr.ValidationFields("slug is already in use", map[string]string{
		"slug": "another product already uses this slug",
	})
}
