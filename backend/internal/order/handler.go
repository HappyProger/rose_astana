package order

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/cart"
	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

// Dashboard window bounds.
const (
	defaultRevenueDays = 30
	maxRevenueDays     = 365
	defaultTopProducts = 10
	maxTopProducts     = 50
)

type Handler struct {
	service   *Service
	validator *validator.Validator
}

func NewHandler(service *Service, v *validator.Validator) *Handler {
	return &Handler{service: service, validator: v}
}

// Checkout godoc
//
//	@Summary		Place an order from the current cart
//	@Description	Works for guests and signed-in customers. Empties the cart on success.
//	@Tags			orders
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CheckoutRequest	true	"Checkout details"
//	@Success		201		{object}	response.Envelope{data=Response}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Failure		409		{object}	response.ErrorEnvelope
//	@Router			/orders [post]
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	var req CheckoutRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	owner, ok := cart.OwnerFromRequest(r)
	if !ok {
		response.Error(w, r, apperr.Validation("your cart is empty"))
		return
	}

	// Attaching the order to an account when one is signed in is what makes
	// order history possible; guests simply get a nil user id.
	var userID *uuid.UUID
	if identity, authed := authcore.IdentityFromContext(r.Context()); authed {
		id := identity.UserID
		userID = &id
	}

	created, err := h.service.Checkout(r.Context(), owner, userID, req, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, created)
}

// Track godoc
//
//	@Summary		Look up an order by number and phone
//	@Description	Both values are required so order numbers cannot be enumerated.
//	@Tags			orders
//	@Produce		json
//	@Param			number	query		string	true	"Order number"
//	@Param			phone	query		string	true	"Phone used at checkout"
//	@Success		200		{object}	response.Envelope{data=Response}
//	@Failure		404		{object}	response.ErrorEnvelope
//	@Router			/orders/track [get]
func (h *Handler) Track(w http.ResponseWriter, r *http.Request) {
	number := httpx.QueryString(r, "number")
	phone := httpx.QueryString(r, "phone")

	if number == nil || phone == nil {
		response.Error(w, r, apperr.ValidationFields("missing query parameters", map[string]string{
			"number": "is required",
			"phone":  "is required",
		}))
		return
	}

	found, err := h.service.TrackByNumber(r.Context(), *number, *phone, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, found)
}

// List godoc
//
//	@Summary	List orders
//	@Tags		admin-orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		status		query		string	false	"Filter by status"	Enums(new, confirmed, assembling, delivering, completed, cancelled)
//	@Param		date_from	query		string	false	"Delivery date from, YYYY-MM-DD"
//	@Param		date_to		query		string	false	"Delivery date to, YYYY-MM-DD"
//	@Param		search		query		string	false	"Order number, phone or customer name"
//	@Success	200			{object}	response.Envelope{data=[]ListItem,meta=pagination.Meta}
//	@Router		/admin/orders [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	dateFrom, err := queryDate(r, "date_from")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	dateTo, err := queryDate(r, "date_to")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	filter := ListFilter{
		Status:   httpx.QueryString(r, "status"),
		DateFrom: dateFrom,
		DateTo:   dateTo,
		Search:   httpx.QueryString(r, "search"),
	}

	page := pagination.FromRequest(r, 20)

	items, meta, err := h.service.List(r.Context(), filter, page)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// Get godoc
//
//	@Summary	Get one order with its line items
//	@Tags		admin-orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"Order id"
//	@Success	200	{object}	response.Envelope{data=Response}
//	@Failure	404	{object}	response.ErrorEnvelope
//	@Router		/admin/orders/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	found, err := h.service.GetByID(r.Context(), id, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, found)
}

// UpdateStatus godoc
//
//	@Summary	Move an order to another status
//	@Tags		admin-orders
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string				true	"Order id"
//	@Param		request	body		UpdateStatusRequest	true	"Status"
//	@Success	200		{object}	response.Envelope{data=Response}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/admin/orders/{id}/status [patch]
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req UpdateStatusRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	updated, err := h.service.UpdateStatus(r.Context(), id, req.Status, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// Stats godoc
//
//	@Summary	Dashboard summary tiles
//	@Tags		admin-dashboard
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=Stats}
//	@Router		/admin/dashboard/stats [get]
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.Stats(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, stats)
}

// Revenue godoc
//
//	@Summary	Daily revenue series
//	@Tags		admin-dashboard
//	@Produce	json
//	@Security	BearerAuth
//	@Param		days	query		int	false	"Window in days"
//	@Success	200		{object}	response.Envelope{data=[]RevenuePoint}
//	@Router		/admin/dashboard/revenue [get]
func (h *Handler) Revenue(w http.ResponseWriter, r *http.Request) {
	days := httpx.QueryInt(r, "days", defaultRevenueDays, 1, maxRevenueDays)

	points, err := h.service.Revenue(r.Context(), days)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, points)
}

// TopProducts godoc
//
//	@Summary	Best selling products
//	@Tags		admin-dashboard
//	@Produce	json
//	@Security	BearerAuth
//	@Param		days	query		int	false	"Window in days"
//	@Param		limit	query		int	false	"How many to return"
//	@Success	200		{object}	response.Envelope{data=[]TopProduct}
//	@Router		/admin/dashboard/top-products [get]
func (h *Handler) TopProducts(w http.ResponseWriter, r *http.Request) {
	days := httpx.QueryInt(r, "days", defaultRevenueDays, 1, maxRevenueDays)
	limit := httpx.QueryInt(r, "limit", defaultTopProducts, 1, maxTopProducts)

	products, err := h.service.TopProducts(r.Context(), days, limit)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, products)
}

func queryDate(r *http.Request, name string) (*time.Time, error) {
	raw := httpx.QueryString(r, name)
	if raw == nil {
		return nil, nil
	}

	parsed, err := time.ParseInLocation(deliveryDateLayout, *raw, almaty)
	if err != nil {
		return nil, apperr.ValidationFields("invalid query parameter", map[string]string{
			name: "must be a date in YYYY-MM-DD format",
		})
	}
	return &parsed, nil
}
