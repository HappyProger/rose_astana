package cart

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
)

type Repository interface {
	GetCartByUserID(ctx context.Context, userID *uuid.UUID) (db.Cart, error)
	GetCartBySessionToken(ctx context.Context, sessionToken *string) (db.Cart, error)
	CreateCart(ctx context.Context, arg db.CreateCartParams) (db.Cart, error)
	ListCartItems(ctx context.Context, cartID uuid.UUID) ([]db.ListCartItemsRow, error)
	ListCartBouquets(ctx context.Context, cartID uuid.UUID) ([]db.ListCartBouquetsRow, error)
	AddBouquetToCart(ctx context.Context, arg db.AddBouquetToCartParams) (db.CartItem, error)
	SetBouquetQuantity(ctx context.Context, arg db.SetBouquetQuantityParams) (db.CartItem, error)
	DeleteBouquetCartItem(ctx context.Context, arg db.DeleteBouquetCartItemParams) (int64, error)
	GetCustomBouquet(ctx context.Context, id uuid.UUID) (db.CustomBouquet, error)
	AddCartItem(ctx context.Context, arg db.AddCartItemParams) (db.CartItem, error)
	SetCartItemQuantity(ctx context.Context, arg db.SetCartItemQuantityParams) (db.CartItem, error)
	DeleteCartItem(ctx context.Context, arg db.DeleteCartItemParams) (int64, error)
	ClearCart(ctx context.Context, cartID uuid.UUID) (int64, error)
	DeleteCart(ctx context.Context, id uuid.UUID) (int64, error)
	MergeCartItems(ctx context.Context, arg db.MergeCartItemsParams) (int64, error)
	TouchCart(ctx context.Context, id uuid.UUID) (int64, error)
	GetProductsByIDs(ctx context.Context, dollar_1 []uuid.UUID) ([]db.GetProductsByIDsRow, error)
}

// Owner identifies whose cart to operate on. A signed-in user is addressed by
// id; a guest by the opaque token in their cookie.
type Owner struct {
	UserID       *uuid.UUID
	SessionToken string
}

func (o Owner) isGuest() bool { return o.UserID == nil }

// valid rejects a request that identifies nobody, which would otherwise
// create an unreachable orphan cart on every call.
func (o Owner) valid() bool {
	return o.UserID != nil || o.SessionToken != ""
}

type Service struct {
	repo Repository
	urls urlBuilder
}

func NewService(repo Repository, urls urlBuilder) *Service {
	return &Service{repo: repo, urls: urls}
}

// Get returns the cart, or an empty one when nothing has been added yet.
//
// Reading never creates a row: a crawler hitting the storefront must not fill
// the carts table.
func (s *Service) Get(ctx context.Context, owner Owner, lang locale.Locale) (Response, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}
	if cart == nil {
		return Response{Items: []Item{}}, nil
	}
	return s.render(ctx, cart.ID, lang)
}

// AddItem puts a product in the cart, creating the cart on first use.
func (s *Service) AddItem(ctx context.Context, owner Owner, req AddItemRequest, lang locale.Locale) (Response, error) {
	product, err := s.loadPurchasable(ctx, req.ProductID)
	if err != nil {
		return Response{}, err
	}

	cart, err := s.findOrCreateCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}

	// The quantity already in the cart counts towards the stock limit,
	// otherwise repeated adds could walk past it one request at a time.
	existing, err := s.currentQuantity(ctx, cart.ID, req.ProductID)
	if err != nil {
		return Response{}, err
	}

	requested := existing + req.Quantity
	if requested > product.StockQuantity {
		return Response{}, outOfStock(product.StockQuantity)
	}
	if requested > maxItemQuantity {
		return Response{}, apperr.ValidationFields("quantity is too high", map[string]string{
			"quantity": fmt.Sprintf("at most %d of one item per order", maxItemQuantity),
		})
	}

	if _, err := s.repo.AddCartItem(ctx, db.AddCartItemParams{
		CartID:    cart.ID,
		ProductID: &req.ProductID,
		Quantity:  req.Quantity,
	}); err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("add cart item: %w", err))
	}

	s.touch(ctx, cart.ID)
	return s.render(ctx, cart.ID, lang)
}

// UpdateItem sets an absolute quantity for a line already in the cart.
func (s *Service) UpdateItem(
	ctx context.Context, owner Owner, productID uuid.UUID, req UpdateItemRequest, lang locale.Locale,
) (Response, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}
	if cart == nil {
		return Response{}, apperr.NotFound("cart")
	}

	product, err := s.loadPurchasable(ctx, productID)
	if err != nil {
		return Response{}, err
	}
	if req.Quantity > product.StockQuantity {
		return Response{}, outOfStock(product.StockQuantity)
	}

	if _, err := s.repo.SetCartItemQuantity(ctx, db.SetCartItemQuantityParams{
		CartID:    cart.ID,
		ProductID: &productID,
		Quantity:  req.Quantity,
	}); err != nil {
		if database.IsNoRows(err) {
			return Response{}, apperr.NotFound("cart item")
		}
		return Response{}, apperr.Internal(fmt.Errorf("update cart item: %w", err))
	}

	s.touch(ctx, cart.ID)
	return s.render(ctx, cart.ID, lang)
}

// RemoveItem drops a line from the cart.
func (s *Service) RemoveItem(
	ctx context.Context, owner Owner, productID uuid.UUID, lang locale.Locale,
) (Response, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}
	if cart == nil {
		return Response{}, apperr.NotFound("cart")
	}

	deleted, err := s.repo.DeleteCartItem(ctx, db.DeleteCartItemParams{
		CartID:    cart.ID,
		ProductID: &productID,
	})
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("delete cart item: %w", err))
	}
	if deleted == 0 {
		return Response{}, apperr.NotFound("cart item")
	}

	s.touch(ctx, cart.ID)
	return s.render(ctx, cart.ID, lang)
}

// Clear empties the cart. An already-empty cart is a success, so the button
// is safe to press twice.
func (s *Service) Clear(ctx context.Context, owner Owner) error {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return err
	}
	if cart == nil {
		return nil
	}

	if _, err := s.repo.ClearCart(ctx, cart.ID); err != nil {
		return apperr.Internal(fmt.Errorf("clear cart: %w", err))
	}
	return nil
}

// Merge folds a guest cart into the signed-in user's cart at sign-in, then
// discards the guest cart so the session token cannot be reused.
func (s *Service) Merge(ctx context.Context, sessionToken string, userID uuid.UUID) error {
	if sessionToken == "" {
		return nil
	}

	guestCart, err := s.repo.GetCartBySessionToken(ctx, &sessionToken)
	if err != nil {
		if database.IsNoRows(err) {
			return nil
		}
		return apperr.Internal(fmt.Errorf("get guest cart: %w", err))
	}

	userCart, err := s.findOrCreateCart(ctx, Owner{UserID: &userID})
	if err != nil {
		return err
	}

	// Nothing to do when the guest cart is already the user's cart.
	if userCart.ID == guestCart.ID {
		return nil
	}

	if _, err := s.repo.MergeCartItems(ctx, db.MergeCartItemsParams{
		TargetCartID: userCart.ID,
		SourceCartID: guestCart.ID,
	}); err != nil {
		return apperr.Internal(fmt.Errorf("merge cart items: %w", err))
	}

	if _, err := s.repo.DeleteCart(ctx, guestCart.ID); err != nil {
		return apperr.Internal(fmt.Errorf("delete guest cart: %w", err))
	}
	return nil
}

// Lines is the cart contents for checkout, which needs the raw rows rather
// than the rendered response.
type Lines struct {
	CartID   uuid.UUID
	Products []db.ListCartItemsRow
	Bouquets []db.ListCartBouquetsRow
}

// LinesFor returns everything in the cart, of both kinds.
func (s *Service) LinesFor(ctx context.Context, owner Owner) (Lines, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return Lines{}, err
	}
	if cart == nil {
		return Lines{}, apperr.Validation("your cart is empty")
	}

	products, err := s.repo.ListCartItems(ctx, cart.ID)
	if err != nil {
		return Lines{}, apperr.Internal(fmt.Errorf("list cart items: %w", err))
	}

	bouquets, err := s.repo.ListCartBouquets(ctx, cart.ID)
	if err != nil {
		return Lines{}, apperr.Internal(fmt.Errorf("list cart bouquets: %w", err))
	}

	if len(products) == 0 && len(bouquets) == 0 {
		return Lines{}, apperr.Validation("your cart is empty")
	}

	return Lines{CartID: cart.ID, Products: products, Bouquets: bouquets}, nil
}

// AddBouquet puts an already-assembled bouquet in the cart.
//
// The bouquet was priced and frozen when it was assembled, so nothing is
// recalculated here — re-pricing it now would let a flower's price change
// between the constructor and the cart.
func (s *Service) AddBouquet(
	ctx context.Context, owner Owner, req AddBouquetRequest, lang locale.Locale,
) (Response, error) {
	if _, err := s.repo.GetCustomBouquet(ctx, req.BouquetID); err != nil {
		if database.IsNoRows(err) {
			return Response{}, apperr.NotFound("bouquet")
		}
		return Response{}, apperr.Internal(fmt.Errorf("get bouquet: %w", err))
	}

	cart, err := s.findOrCreateCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}

	if _, err := s.repo.AddBouquetToCart(ctx, db.AddBouquetToCartParams{
		CartID:    cart.ID,
		BouquetID: &req.BouquetID,
		Quantity:  req.Quantity,
	}); err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("add bouquet to cart: %w", err))
	}

	s.touch(ctx, cart.ID)
	return s.render(ctx, cart.ID, lang)
}

// UpdateBouquetQuantity sets how many copies of one assembled bouquet to make.
func (s *Service) UpdateBouquetQuantity(
	ctx context.Context, owner Owner, bouquetID uuid.UUID, req UpdateItemRequest, lang locale.Locale,
) (Response, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}
	if cart == nil {
		return Response{}, apperr.NotFound("cart")
	}

	if _, err := s.repo.SetBouquetQuantity(ctx, db.SetBouquetQuantityParams{
		CartID:    cart.ID,
		BouquetID: &bouquetID,
		Quantity:  req.Quantity,
	}); err != nil {
		if database.IsNoRows(err) {
			return Response{}, apperr.NotFound("cart item")
		}
		return Response{}, apperr.Internal(fmt.Errorf("update bouquet quantity: %w", err))
	}

	s.touch(ctx, cart.ID)
	return s.render(ctx, cart.ID, lang)
}

// RemoveBouquet drops an assembled bouquet from the cart.
func (s *Service) RemoveBouquet(
	ctx context.Context, owner Owner, bouquetID uuid.UUID, lang locale.Locale,
) (Response, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return Response{}, err
	}
	if cart == nil {
		return Response{}, apperr.NotFound("cart")
	}

	deleted, err := s.repo.DeleteBouquetCartItem(ctx, db.DeleteBouquetCartItemParams{
		CartID:    cart.ID,
		BouquetID: &bouquetID,
	})
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("delete bouquet from cart: %w", err))
	}
	if deleted == 0 {
		return Response{}, apperr.NotFound("cart item")
	}

	s.touch(ctx, cart.ID)
	return s.render(ctx, cart.ID, lang)
}

func (s *Service) render(ctx context.Context, cartID uuid.UUID, lang locale.Locale) (Response, error) {
	products, err := s.repo.ListCartItems(ctx, cartID)
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("list cart items: %w", err))
	}

	bouquets, err := s.repo.ListCartBouquets(ctx, cartID)
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("list cart bouquets: %w", err))
	}

	return toResponse(products, bouquets, lang, s.urls), nil
}

// findCart returns the owner's cart, or nil when they have none yet.
func (s *Service) findCart(ctx context.Context, owner Owner) (*db.Cart, error) {
	if !owner.valid() {
		return nil, apperr.Internal(fmt.Errorf("cart owner is not identified"))
	}

	var (
		cart db.Cart
		err  error
	)
	if owner.isGuest() {
		cart, err = s.repo.GetCartBySessionToken(ctx, &owner.SessionToken)
	} else {
		cart, err = s.repo.GetCartByUserID(ctx, owner.UserID)
	}

	if err != nil {
		if database.IsNoRows(err) {
			return nil, nil
		}
		return nil, apperr.Internal(fmt.Errorf("get cart: %w", err))
	}
	return &cart, nil
}

func (s *Service) findOrCreateCart(ctx context.Context, owner Owner) (db.Cart, error) {
	cart, err := s.findCart(ctx, owner)
	if err != nil {
		return db.Cart{}, err
	}
	if cart != nil {
		return *cart, nil
	}

	params := db.CreateCartParams{}
	if owner.isGuest() {
		token := owner.SessionToken
		params.SessionToken = &token
	} else {
		params.UserID = owner.UserID
	}

	created, err := s.repo.CreateCart(ctx, params)
	if err != nil {
		// Two concurrent adds can both find no cart and both try to create
		// one; the unique index lets exactly one win and the loser re-reads.
		if database.IsUniqueViolation(err) {
			existing, findErr := s.findCart(ctx, owner)
			if findErr == nil && existing != nil {
				return *existing, nil
			}
		}
		return db.Cart{}, apperr.Internal(fmt.Errorf("create cart: %w", err))
	}
	return created, nil
}

func (s *Service) currentQuantity(ctx context.Context, cartID, productID uuid.UUID) (int32, error) {
	rows, err := s.repo.ListCartItems(ctx, cartID)
	if err != nil {
		return 0, apperr.Internal(fmt.Errorf("list cart items: %w", err))
	}

	for _, row := range rows {
		if row.ProductID != nil && *row.ProductID == productID {
			return row.Quantity, nil
		}
	}
	return 0, nil
}

// loadPurchasable fetches a product and refuses anything a customer must not
// be able to add.
func (s *Service) loadPurchasable(ctx context.Context, productID uuid.UUID) (db.GetProductsByIDsRow, error) {
	rows, err := s.repo.GetProductsByIDs(ctx, []uuid.UUID{productID})
	if err != nil {
		return db.GetProductsByIDsRow{}, apperr.Internal(fmt.Errorf("get product: %w", err))
	}
	if len(rows) == 0 {
		return db.GetProductsByIDsRow{}, apperr.NotFound("product")
	}

	product := rows[0]
	// A hidden product is reported as missing, matching how the catalog
	// treats it, so the cart cannot be used to probe for unpublished items.
	if !product.IsActive {
		return db.GetProductsByIDsRow{}, apperr.NotFound("product")
	}
	if product.StockQuantity <= 0 {
		return db.GetProductsByIDsRow{}, apperr.Conflict("this item is out of stock")
	}
	return product, nil
}

// touch is best-effort: failing to bump the timestamp must not fail the
// customer's action, it only affects when an abandoned cart is swept.
func (s *Service) touch(ctx context.Context, cartID uuid.UUID) {
	_, _ = s.repo.TouchCart(ctx, cartID)
}

func outOfStock(available int32) error {
	return apperr.ValidationFields("not enough stock", map[string]string{
		"quantity": fmt.Sprintf("only %d left in stock", available),
	})
}
