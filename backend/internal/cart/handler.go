package cart

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/google/uuid"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

// The guest cart cookie. It is httpOnly so that an XSS cannot read or forge
// it, and SameSite=Lax so a cross-site POST cannot add items to a stranger's
// cart. The token identifies a cart and nothing else — it grants no account
// access — so the blast radius if one leaked is limited to that cart.
const (
	cartCookieName = "gulder_cart"
	cartCookieTTL  = 30 * 24 * time.Hour
)

type Handler struct {
	service       *Service
	validator     *validator.Validator
	secureCookies bool
}

func NewHandler(service *Service, v *validator.Validator, cfg *config.Config) *Handler {
	return &Handler{
		service:       service,
		validator:     v,
		secureCookies: cfg.App.Env.IsProduction(),
	}
}

// Get godoc
//
//	@Summary		Get the current cart
//	@Description	Uses the signed-in user's cart, or the guest cart cookie.
//	@Tags			cart
//	@Produce		json
//	@Param			lang	query		string	false	"Language"	Enums(ru, kk)
//	@Success		200		{object}	response.Envelope{data=Response}
//	@Router			/cart [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	// Reading must not mint a cookie: a crawler fetching the cart endpoint
	// would otherwise create a session per request.
	owner, ok := h.existingOwner(r)
	if !ok {
		response.OK(w, r, Response{Items: []Item{}})
		return
	}

	cart, err := h.service.Get(r.Context(), owner, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, cart)
}

// AddItem godoc
//
//	@Summary	Add a product to the cart
//	@Tags		cart
//	@Accept		json
//	@Produce	json
//	@Param		request	body		AddItemRequest	true	"Item"
//	@Success	200		{object}	response.Envelope{data=Response}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Failure	409		{object}	response.ErrorEnvelope
//	@Router		/cart/items [post]
func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	var req AddItemRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	owner := h.ownerOrIssue(w, r)

	cart, err := h.service.AddItem(r.Context(), owner, req, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, cart)
}

// UpdateItem godoc
//
//	@Summary	Set the quantity of a cart line
//	@Tags		cart
//	@Accept		json
//	@Produce	json
//	@Param		product_id	path		string				true	"Product id"
//	@Param		request		body		UpdateItemRequest	true	"Quantity"
//	@Success	200			{object}	response.Envelope{data=Response}
//	@Failure	404			{object}	response.ErrorEnvelope
//	@Router		/cart/items/{product_id} [put]
func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	productID, err := httpx.UUIDParam(r, "product_id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req UpdateItemRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	owner, ok := h.existingOwner(r)
	if !ok {
		response.Error(w, r, apperr.NotFound("cart"))
		return
	}

	cart, err := h.service.UpdateItem(r.Context(), owner, productID, req, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, cart)
}

// RemoveItem godoc
//
//	@Summary	Remove a product from the cart
//	@Tags		cart
//	@Produce	json
//	@Param		product_id	path		string	true	"Product id"
//	@Success	200			{object}	response.Envelope{data=Response}
//	@Failure	404			{object}	response.ErrorEnvelope
//	@Router		/cart/items/{product_id} [delete]
func (h *Handler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	productID, err := httpx.UUIDParam(r, "product_id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	owner, ok := h.existingOwner(r)
	if !ok {
		response.Error(w, r, apperr.NotFound("cart"))
		return
	}

	cart, err := h.service.RemoveItem(r.Context(), owner, productID, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, cart)
}

// Clear godoc
//
//	@Summary	Empty the cart
//	@Tags		cart
//	@Success	204
//	@Router		/cart [delete]
func (h *Handler) Clear(w http.ResponseWriter, r *http.Request) {
	owner, ok := h.existingOwner(r)
	if !ok {
		response.NoContent(w)
		return
	}

	if err := h.service.Clear(r.Context(), owner); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}

// Merge godoc
//
//	@Summary		Merge the guest cart into the signed-in user's cart
//	@Description	Called by the frontend right after sign-in.
//	@Tags			cart
//	@Security		BearerAuth
//	@Success		204
//	@Failure		401	{object}	response.ErrorEnvelope
//	@Router			/cart/merge [post]
func (h *Handler) Merge(w http.ResponseWriter, r *http.Request) {
	identity, err := authcore.MustIdentityFromContext(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.Merge(r.Context(), sessionTokenFromRequest(r), identity.UserID); err != nil {
		response.Error(w, r, err)
		return
	}

	// The guest cart is gone, so its cookie must not linger and resurrect an
	// empty cart on the next request.
	h.clearCartCookie(w)
	response.NoContent(w)
}

// OwnerFromRequest resolves whose cart a request refers to, without creating
// anything. The boolean is false when there is neither a signed-in user nor a
// cart cookie.
//
// It is exported because checkout needs the identical resolution: the cookie
// name and precedence rules belong to this feature, and duplicating them in
// the order package is how the two would drift apart.
func OwnerFromRequest(r *http.Request) (Owner, bool) {
	if identity, ok := authcore.IdentityFromContext(r.Context()); ok {
		userID := identity.UserID
		return Owner{UserID: &userID}, true
	}

	if token := sessionTokenFromRequest(r); token != "" {
		return Owner{SessionToken: token}, true
	}
	return Owner{}, false
}

func (h *Handler) existingOwner(r *http.Request) (Owner, bool) {
	return OwnerFromRequest(r)
}

// AddAssembledBouquet is the bouquet constructor's way into the cart.
//
// It lives here rather than in the bouquet feature because minting the guest
// cookie is this handler's job: the cookie name, its flags and the decision to
// create a cart only on a write all belong to the cart.
func (h *Handler) AddAssembledBouquet(
	w http.ResponseWriter,
	r *http.Request,
	bouquetID uuid.UUID,
	quantity int32,
	lang locale.Locale,
) (Response, error) {
	owner := h.ownerOrIssue(w, r)

	return h.service.AddBouquet(
		r.Context(), owner, AddBouquetRequest{BouquetID: bouquetID, Quantity: quantity}, lang,
	)
}

// UpdateBouquet godoc
//
//	@Summary	Set how many copies of an assembled bouquet to make
//	@Tags		cart
//	@Accept		json
//	@Produce	json
//	@Param		bouquet_id	path		string				true	"Bouquet id"
//	@Param		request		body		UpdateItemRequest	true	"Quantity"
//	@Success	200			{object}	response.Envelope{data=Response}
//	@Router		/cart/bouquets/{bouquet_id} [put]
func (h *Handler) UpdateBouquet(w http.ResponseWriter, r *http.Request) {
	bouquetID, err := httpx.UUIDParam(r, "bouquet_id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req UpdateItemRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	owner, ok := h.existingOwner(r)
	if !ok {
		response.Error(w, r, apperr.NotFound("cart"))
		return
	}

	updated, err := h.service.UpdateBouquetQuantity(
		r.Context(), owner, bouquetID, req, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// RemoveBouquet godoc
//
//	@Summary	Remove an assembled bouquet from the cart
//	@Tags		cart
//	@Produce	json
//	@Param		bouquet_id	path		string	true	"Bouquet id"
//	@Success	200			{object}	response.Envelope{data=Response}
//	@Router		/cart/bouquets/{bouquet_id} [delete]
func (h *Handler) RemoveBouquet(w http.ResponseWriter, r *http.Request) {
	bouquetID, err := httpx.UUIDParam(r, "bouquet_id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	owner, ok := h.existingOwner(r)
	if !ok {
		response.Error(w, r, apperr.NotFound("cart"))
		return
	}

	updated, err := h.service.RemoveBouquet(r.Context(), owner, bouquetID, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// ownerOrIssue resolves the caller, minting a guest cookie when needed. Only
// write endpoints use it, so a cart is created exactly when the visitor
// actually adds something.
func (h *Handler) ownerOrIssue(w http.ResponseWriter, r *http.Request) Owner {
	if owner, ok := h.existingOwner(r); ok {
		return owner
	}

	token := newSessionToken()
	h.setCartCookie(w, token)
	return Owner{SessionToken: token}
}

func (h *Handler) setCartCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cartCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(cartCookieTTL),
	})
}

func (h *Handler) clearCartCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cartCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func sessionTokenFromRequest(r *http.Request) string {
	cookie, err := r.Cookie(cartCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// newSessionToken generates an unguessable cart identifier. It must not be
// enumerable, or one visitor could read and edit another's cart.
func newSessionToken() string {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		// crypto/rand failing means the system entropy source is broken.
		// Continuing with a predictable token would be worse than a crash,
		// which the recovery middleware turns into a 500.
		panic("cart: cannot generate session token: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}
