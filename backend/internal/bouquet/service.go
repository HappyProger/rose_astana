package bouquet

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

type Repository interface {
	ListActiveFlowers(ctx context.Context) ([]db.Flower, error)
	ListAllFlowers(ctx context.Context) ([]db.Flower, error)
	GetFlowerByID(ctx context.Context, id uuid.UUID) (db.Flower, error)
	GetFlowersByIDs(ctx context.Context, ids []uuid.UUID) ([]db.Flower, error)
	FlowerSlugExists(ctx context.Context, arg db.FlowerSlugExistsParams) (bool, error)
	CreateFlower(ctx context.Context, arg db.CreateFlowerParams) (db.Flower, error)
	UpdateFlower(ctx context.Context, arg db.UpdateFlowerParams) (db.Flower, error)
	DeleteFlower(ctx context.Context, id uuid.UUID) (int64, error)
	CountBouquetsWithFlower(ctx context.Context, flowerID uuid.UUID) (int64, error)

	ListActiveWrappings(ctx context.Context) ([]db.Wrapping, error)
	ListAllWrappings(ctx context.Context) ([]db.Wrapping, error)
	GetWrappingByID(ctx context.Context, id uuid.UUID) (db.Wrapping, error)
	WrappingSlugExists(ctx context.Context, arg db.WrappingSlugExistsParams) (bool, error)
	CreateWrapping(ctx context.Context, arg db.CreateWrappingParams) (db.Wrapping, error)
	UpdateWrapping(ctx context.Context, arg db.UpdateWrappingParams) (db.Wrapping, error)
	DeleteWrapping(ctx context.Context, id uuid.UUID) (int64, error)
	CountBouquetsWithWrapping(ctx context.Context, wrappingID uuid.UUID) (int64, error)
}

type txRunner interface {
	ExecTx(ctx context.Context, fn func(*db.Queries) error) error
}

type Service struct {
	repo Repository
	tx   txRunner
	urls urlBuilder
}

func NewService(repo Repository, tx txRunner, urls urlBuilder) *Service {
	return &Service{repo: repo, tx: tx, urls: urls}
}

// Options returns the palette and the wrapping choices.
func (s *Service) Options(ctx context.Context, lang locale.Locale) (Options, error) {
	flowers, err := s.repo.ListActiveFlowers(ctx)
	if err != nil {
		return Options{}, apperr.Internal(fmt.Errorf("list flowers: %w", err))
	}

	wrappings, err := s.repo.ListActiveWrappings(ctx)
	if err != nil {
		return Options{}, apperr.Internal(fmt.Errorf("list wrappings: %w", err))
	}

	out := Options{
		Flowers:   make([]FlowerOption, 0, len(flowers)),
		Wrappings: make([]WrappingOption, 0, len(wrappings)),
		MinStems:  minStemsPerBouquet,
		MaxStems:  maxStemsPerBouquet,
		MaxTypes:  maxFlowerTypes,
	}

	for _, flower := range flowers {
		// A flower with nothing left is left out entirely rather than shown
		// greyed out: the palette should be what can be built today.
		if flower.StockQuantity <= 0 {
			continue
		}
		out.Flowers = append(out.Flowers, toFlowerOption(flower, lang, s.urls))
	}

	for _, wrapping := range wrappings {
		out.Wrappings = append(out.Wrappings, toWrappingOption(wrapping, lang, s.urls))
	}
	return out, nil
}

// Assemble validates a bouquet and stores it with its price and composition
// frozen.
//
// Nothing is reserved here: stock is only decremented at checkout, under the
// conditional update that makes overselling impossible. Holding stock from the
// moment someone plays with the constructor would let an idle tab empty the
// shop.
func (s *Service) Assemble(ctx context.Context, req AssembleRequest) (AssembledBouquet, error) {
	// No wrapping is a valid choice: the customer takes the stems as they are.
	// Everything downstream then works from these zero values rather than
	// from a wrapping row.
	var (
		wrappingID     *uuid.UUID
		wrappingNameRu string
		wrappingNameKk string
		wrappingPrice  int64
	)

	if req.WrappingID != nil {
		wrapping, err := s.repo.GetWrappingByID(ctx, *req.WrappingID)
		if err != nil {
			if database.IsNoRows(err) {
				return AssembledBouquet{}, apperr.ValidationFields("unknown wrapping",
					map[string]string{"wrapping_id": "no such wrapping"})
			}
			return AssembledBouquet{}, apperr.Internal(fmt.Errorf("get wrapping: %w", err))
		}
		if !wrapping.IsActive {
			return AssembledBouquet{}, apperr.ValidationFields("unavailable wrapping",
				map[string]string{"wrapping_id": "this wrapping is no longer offered"})
		}

		wrappingID = &wrapping.ID
		wrappingNameRu = wrapping.NameRu
		wrappingNameKk = wrapping.NameKk
		wrappingPrice = wrapping.Price
	}

	// Merging duplicates first means a UI that sends the same flower twice
	// produces one line rather than violating the unique constraint.
	merged := make(map[uuid.UUID]int32, len(req.Items))
	order := make([]uuid.UUID, 0, len(req.Items))
	for _, item := range req.Items {
		if _, seen := merged[item.FlowerID]; !seen {
			order = append(order, item.FlowerID)
		}
		merged[item.FlowerID] += item.Quantity
	}

	if len(order) > maxFlowerTypes {
		return AssembledBouquet{}, apperr.ValidationFields("too many flower types",
			map[string]string{"items": fmt.Sprintf("at most %d different flowers", maxFlowerTypes)})
	}

	flowers, err := s.repo.GetFlowersByIDs(ctx, order)
	if err != nil {
		return AssembledBouquet{}, apperr.Internal(fmt.Errorf("get flowers: %w", err))
	}

	byID := make(map[uuid.UUID]db.Flower, len(flowers))
	for _, flower := range flowers {
		byID[flower.ID] = flower
	}

	var (
		lines     = make([]CompositionLine, 0, len(order))
		total     int64
		stemCount int32
	)

	for _, flowerID := range order {
		quantity := merged[flowerID]

		flower, ok := byID[flowerID]
		if !ok || !flower.IsActive {
			return AssembledBouquet{}, apperr.ValidationFields("unknown flower",
				map[string]string{"items": "one of the flowers is no longer available"})
		}

		if quantity < flower.MinPerBouquet {
			return AssembledBouquet{}, apperr.ValidationFields("too few stems",
				map[string]string{"items": fmt.Sprintf(
					"%s: at least %d stems", flower.NameRu, flower.MinPerBouquet)})
		}
		if quantity > flower.MaxPerBouquet {
			return AssembledBouquet{}, apperr.ValidationFields("too many stems",
				map[string]string{"items": fmt.Sprintf(
					"%s: at most %d stems", flower.NameRu, flower.MaxPerBouquet)})
		}
		// Checked here for a clear message; the conditional decrement at
		// checkout is what actually guarantees it.
		if quantity > flower.StockQuantity {
			return AssembledBouquet{}, apperr.ValidationFields("not enough stems",
				map[string]string{"items": fmt.Sprintf(
					"%s: only %d left", flower.NameRu, flower.StockQuantity)})
		}

		lineTotal := flower.Price * int64(quantity)
		total += lineTotal
		stemCount += quantity

		lines = append(lines, CompositionLine{
			FlowerID: flower.ID,
			NameRu:   flower.NameRu,
			NameKk:   flower.NameKk,
			Quantity: quantity,
			Price:    flower.Price,
			Total:    lineTotal,
		})
	}

	if stemCount < minStemsPerBouquet {
		return AssembledBouquet{}, apperr.ValidationFields("bouquet is too small",
			map[string]string{"items": fmt.Sprintf("at least %d stems in total", minStemsPerBouquet)})
	}
	if stemCount > maxStemsPerBouquet {
		return AssembledBouquet{}, apperr.ValidationFields("bouquet is too large",
			map[string]string{"items": fmt.Sprintf("at most %d stems in total", maxStemsPerBouquet)})
	}

	composition, err := json.Marshal(Composition{
		Flowers:        lines,
		WrappingNameRu: wrappingNameRu,
		WrappingNameKk: wrappingNameKk,
		WrappingPrice:  wrappingPrice,
	})
	if err != nil {
		return AssembledBouquet{}, apperr.Internal(fmt.Errorf("encode composition: %w", err))
	}

	var created db.CustomBouquet

	// The bouquet and its lines are written together: a bouquet row with no
	// stems would price at zero and be impossible to assemble.
	err = s.tx.ExecTx(ctx, func(queries *db.Queries) error {
		bouquet, err := queries.CreateCustomBouquet(ctx, db.CreateCustomBouquetParams{
			WrappingID:    wrappingID,
			FlowersTotal:  total,
			WrappingPrice: wrappingPrice,
			Total:         total + wrappingPrice,
			Composition:   composition,
		})
		if err != nil {
			return fmt.Errorf("create bouquet: %w", err)
		}
		created = bouquet

		for _, line := range lines {
			if _, err := queries.CreateCustomBouquetItem(ctx, db.CreateCustomBouquetItemParams{
				BouquetID: bouquet.ID,
				FlowerID:  line.FlowerID,
				Quantity:  line.Quantity,
				UnitPrice: line.Price,
			}); err != nil {
				return fmt.Errorf("create bouquet item: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return AssembledBouquet{}, apperr.Internal(err)
	}

	return AssembledBouquet{
		ID:            created.ID,
		FlowersTotal:  created.FlowersTotal,
		WrappingPrice: created.WrappingPrice,
		Total:         created.Total,
		StemCount:     stemCount,
	}, nil
}

// --- admin: flowers ----------------------------------------------------------

func (s *Service) ListFlowersAdmin(ctx context.Context) ([]AdminFlower, error) {
	rows, err := s.repo.ListAllFlowers(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list flowers: %w", err))
	}

	out := make([]AdminFlower, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAdminFlower(row, s.urls))
	}
	return out, nil
}

func (s *Service) CreateFlower(ctx context.Context, req SaveFlowerRequest) (AdminFlower, error) {
	if err := s.checkFlowerSlug(ctx, req.Slug, uuid.Nil); err != nil {
		return AdminFlower{}, err
	}
	if req.MaxPerBouquet < req.MinPerBouquet {
		return AdminFlower{}, boundsError()
	}

	row, err := s.repo.CreateFlower(ctx, db.CreateFlowerParams{
		Slug:          strings.TrimSpace(req.Slug),
		NameRu:        strings.TrimSpace(req.NameRu),
		NameKk:        strings.TrimSpace(req.NameKk),
		Price:         req.Price,
		StockQuantity: req.StockQuantity,
		ImagePath:     req.ImagePath,
		ColorHex:      req.ColorHex,
		MinPerBouquet: req.MinPerBouquet,
		MaxPerBouquet: req.MaxPerBouquet,
		IsActive:      req.IsActive,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return AdminFlower{}, flowerSlugTaken()
		}
		return AdminFlower{}, apperr.Internal(fmt.Errorf("create flower: %w", err))
	}
	return toAdminFlower(row, s.urls), nil
}

func (s *Service) UpdateFlower(ctx context.Context, id uuid.UUID, req SaveFlowerRequest) (AdminFlower, error) {
	if err := s.checkFlowerSlug(ctx, req.Slug, id); err != nil {
		return AdminFlower{}, err
	}
	if req.MaxPerBouquet < req.MinPerBouquet {
		return AdminFlower{}, boundsError()
	}

	row, err := s.repo.UpdateFlower(ctx, db.UpdateFlowerParams{
		ID:            id,
		Slug:          strings.TrimSpace(req.Slug),
		NameRu:        strings.TrimSpace(req.NameRu),
		NameKk:        strings.TrimSpace(req.NameKk),
		Price:         req.Price,
		StockQuantity: req.StockQuantity,
		ImagePath:     req.ImagePath,
		ColorHex:      req.ColorHex,
		MinPerBouquet: req.MinPerBouquet,
		MaxPerBouquet: req.MaxPerBouquet,
		IsActive:      req.IsActive,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		if database.IsNoRows(err) {
			return AdminFlower{}, apperr.NotFound("flower")
		}
		if database.IsUniqueViolation(err) {
			return AdminFlower{}, flowerSlugTaken()
		}
		return AdminFlower{}, apperr.Internal(fmt.Errorf("update flower: %w", err))
	}
	return toAdminFlower(row, s.urls), nil
}

// DeleteFlower refuses while assembled bouquets still reference it.
//
// Those bouquets sit in carts and orders; the foreign key is RESTRICT, so
// checking first turns an opaque 500 into a message naming the obstacle.
// Hiding the flower is the usual intent anyway.
func (s *Service) DeleteFlower(ctx context.Context, id uuid.UUID) error {
	used, err := s.repo.CountBouquetsWithFlower(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("count bouquets with flower: %w", err))
	}
	if used > 0 {
		return apperr.Conflict(fmt.Sprintf(
			"this flower is used in %d assembled bouquet(s); hide it instead of deleting", used))
	}

	deleted, err := s.repo.DeleteFlower(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("delete flower: %w", err))
	}
	if deleted == 0 {
		return apperr.NotFound("flower")
	}
	return nil
}

// --- admin: wrappings --------------------------------------------------------

func (s *Service) ListWrappingsAdmin(ctx context.Context) ([]AdminWrapping, error) {
	rows, err := s.repo.ListAllWrappings(ctx)
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("list wrappings: %w", err))
	}

	out := make([]AdminWrapping, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAdminWrapping(row, s.urls))
	}
	return out, nil
}

func (s *Service) CreateWrapping(ctx context.Context, req SaveWrappingRequest) (AdminWrapping, error) {
	if err := s.checkWrappingSlug(ctx, req.Slug, uuid.Nil); err != nil {
		return AdminWrapping{}, err
	}

	row, err := s.repo.CreateWrapping(ctx, db.CreateWrappingParams{
		Slug:          strings.TrimSpace(req.Slug),
		NameRu:        strings.TrimSpace(req.NameRu),
		NameKk:        strings.TrimSpace(req.NameKk),
		DescriptionRu: strings.TrimSpace(req.DescriptionRu),
		DescriptionKk: strings.TrimSpace(req.DescriptionKk),
		Price:         req.Price,
		ImagePath:     req.ImagePath,
		IsActive:      req.IsActive,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return AdminWrapping{}, wrappingSlugTaken()
		}
		return AdminWrapping{}, apperr.Internal(fmt.Errorf("create wrapping: %w", err))
	}
	return toAdminWrapping(row, s.urls), nil
}

func (s *Service) UpdateWrapping(ctx context.Context, id uuid.UUID, req SaveWrappingRequest) (AdminWrapping, error) {
	if err := s.checkWrappingSlug(ctx, req.Slug, id); err != nil {
		return AdminWrapping{}, err
	}

	row, err := s.repo.UpdateWrapping(ctx, db.UpdateWrappingParams{
		ID:            id,
		Slug:          strings.TrimSpace(req.Slug),
		NameRu:        strings.TrimSpace(req.NameRu),
		NameKk:        strings.TrimSpace(req.NameKk),
		DescriptionRu: strings.TrimSpace(req.DescriptionRu),
		DescriptionKk: strings.TrimSpace(req.DescriptionKk),
		Price:         req.Price,
		ImagePath:     req.ImagePath,
		IsActive:      req.IsActive,
		SortOrder:     req.SortOrder,
	})
	if err != nil {
		if database.IsNoRows(err) {
			return AdminWrapping{}, apperr.NotFound("wrapping")
		}
		if database.IsUniqueViolation(err) {
			return AdminWrapping{}, wrappingSlugTaken()
		}
		return AdminWrapping{}, apperr.Internal(fmt.Errorf("update wrapping: %w", err))
	}
	return toAdminWrapping(row, s.urls), nil
}

func (s *Service) DeleteWrapping(ctx context.Context, id uuid.UUID) error {
	used, err := s.repo.CountBouquetsWithWrapping(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("count bouquets with wrapping: %w", err))
	}
	if used > 0 {
		return apperr.Conflict(fmt.Sprintf(
			"this wrapping is used in %d assembled bouquet(s); hide it instead of deleting", used))
	}

	deleted, err := s.repo.DeleteWrapping(ctx, id)
	if err != nil {
		return apperr.Internal(fmt.Errorf("delete wrapping: %w", err))
	}
	if deleted == 0 {
		return apperr.NotFound("wrapping")
	}
	return nil
}

func (s *Service) checkFlowerSlug(ctx context.Context, slug string, excludeID uuid.UUID) error {
	exists, err := s.repo.FlowerSlugExists(ctx, db.FlowerSlugExistsParams{
		Slug:      strings.TrimSpace(slug),
		ExcludeID: excludeID,
	})
	if err != nil {
		return apperr.Internal(fmt.Errorf("check flower slug: %w", err))
	}
	if exists {
		return flowerSlugTaken()
	}
	return nil
}

func (s *Service) checkWrappingSlug(ctx context.Context, slug string, excludeID uuid.UUID) error {
	exists, err := s.repo.WrappingSlugExists(ctx, db.WrappingSlugExistsParams{
		Slug:      strings.TrimSpace(slug),
		ExcludeID: excludeID,
	})
	if err != nil {
		return apperr.Internal(fmt.Errorf("check wrapping slug: %w", err))
	}
	if exists {
		return wrappingSlugTaken()
	}
	return nil
}

func boundsError() error {
	return apperr.ValidationFields("invalid bouquet bounds", map[string]string{
		"max_per_bouquet": "must not be less than the minimum",
	})
}

func flowerSlugTaken() error {
	return apperr.ValidationFields("slug is already in use", map[string]string{
		"slug": "another flower already uses this slug",
	})
}

func wrappingSlugTaken() error {
	return apperr.ValidationFields("slug is already in use", map[string]string{
		"slug": "another wrapping already uses this slug",
	})
}
