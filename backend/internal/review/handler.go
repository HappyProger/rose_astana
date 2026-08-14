package review

import (
	"net/http"

	"github.com/google/uuid"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

type Handler struct {
	service   *Service
	validator *validator.Validator
}

func NewHandler(service *Service, v *validator.Validator) *Handler {
	return &Handler{service: service, validator: v}
}

// Create godoc
//
//	@Summary		Submit a review
//	@Description	The review is held for moderation and does not appear immediately.
//	@Tags			reviews
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateRequest	true	"Review"
//	@Success		201		{object}	response.Envelope{data=Response}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Router			/reviews [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	var userID *uuid.UUID
	if identity, ok := authcore.IdentityFromContext(r.Context()); ok {
		id := identity.UserID
		userID = &id
	}

	created, err := h.service.Create(r.Context(), req, userID)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, created)
}

// List godoc
//
//	@Summary	Approved reviews
//	@Tags		reviews
//	@Produce	json
//	@Param		only_shop	query		bool	false	"Only shop-wide reviews"
//	@Success	200			{object}	response.Envelope{data=[]Response,meta=pagination.Meta}
//	@Router		/reviews [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	onlyShop, err := httpx.QueryBool(r, "only_shop")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	page := pagination.FromRequest(r, 10)

	items, meta, err := h.service.List(r.Context(), onlyShop, page, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// ListForProduct godoc
//
//	@Summary	Approved reviews of one product
//	@Tags		reviews
//	@Produce	json
//	@Param		slug	path		string	true	"Product slug"
//	@Success	200		{object}	response.Envelope{data=[]Response,meta=pagination.Meta}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/products/{slug}/reviews [get]
func (h *Handler) ListForProduct(w http.ResponseWriter, r *http.Request) {
	slug, err := httpx.SlugParam(r, "slug")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	page := pagination.FromRequest(r, 10)

	items, meta, err := h.service.ListForProduct(r.Context(), slug, page)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// Breakdown godoc
//
//	@Summary	Star histogram for a product
//	@Tags		reviews
//	@Produce	json
//	@Param		slug	path		string	true	"Product slug"
//	@Success	200		{object}	response.Envelope{data=[]RatingBreakdown}
//	@Router		/products/{slug}/reviews/breakdown [get]
func (h *Handler) Breakdown(w http.ResponseWriter, r *http.Request) {
	slug, err := httpx.SlugParam(r, "slug")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	breakdown, err := h.service.Breakdown(r.Context(), slug)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, breakdown)
}

// ListAdmin godoc
//
//	@Summary	Moderation queue
//	@Tags		admin-reviews
//	@Produce	json
//	@Security	BearerAuth
//	@Param		approved	query		bool	false	"Filter by approval state; omit for all"
//	@Param		product_id	query		string	false	"Filter by product"
//	@Success	200			{object}	response.Envelope{data=[]AdminResponse,meta=pagination.Meta}
//	@Router		/admin/reviews [get]
func (h *Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	approved, err := httpx.QueryBool(r, "approved")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	productID, err := httpx.QueryUUID(r, "product_id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	page := pagination.FromRequest(r, 20)

	items, meta, err := h.service.ListAdmin(r.Context(), approved, productID, page)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// SetApproved godoc
//
//	@Summary	Approve or hide a review
//	@Tags		admin-reviews
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string			true	"Review id"
//	@Param		request	body		ApproveRequest	true	"Approval"
//	@Success	200		{object}	response.Envelope{data=AdminResponse}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/admin/reviews/{id}/approve [patch]
func (h *Handler) SetApproved(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req ApproveRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	updated, err := h.service.SetApproved(r.Context(), id, req.IsApproved)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// Delete godoc
//
//	@Summary	Delete a review
//	@Tags		admin-reviews
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Review id"
//	@Success	204
//	@Failure	404	{object}	response.ErrorEnvelope
//	@Router		/admin/reviews/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}
