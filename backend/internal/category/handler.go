package category

import (
	"net/http"

	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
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

// List godoc
//
//	@Summary		List visible categories
//	@Description	Returns active categories with the number of products in each, in the requested language.
//	@Tags			categories
//	@Produce		json
//	@Param			lang	query		string	false	"Language"	Enums(ru, kk)
//	@Success		200		{object}	response.Envelope{data=[]Response}
//	@Router			/categories [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context(), locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// GetBySlug godoc
//
//	@Summary	Get a category by slug
//	@Tags		categories
//	@Produce	json
//	@Param		slug	path		string	true	"Category slug"
//	@Param		lang	query		string	false	"Language"	Enums(ru, kk)
//	@Success	200		{object}	response.Envelope{data=Response}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/categories/{slug} [get]
func (h *Handler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug, err := httpx.SlugParam(r, "slug")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	item, err := h.service.GetBySlug(r.Context(), slug, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, item)
}

// ListAdmin godoc
//
//	@Summary	List all categories including hidden ones
//	@Tags		admin-categories
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=[]AdminResponse}
//	@Failure	403	{object}	response.ErrorEnvelope
//	@Router		/admin/categories [get]
func (h *Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListAll(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// GetAdmin godoc
//
//	@Summary	Get a category for editing
//	@Tags		admin-categories
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"Category id"
//	@Success	200	{object}	response.Envelope{data=AdminResponse}
//	@Failure	404	{object}	response.ErrorEnvelope
//	@Router		/admin/categories/{id} [get]
func (h *Handler) GetAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	item, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, item)
}

// Create godoc
//
//	@Summary	Create a category
//	@Tags		admin-categories
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		SaveRequest	true	"Category"
//	@Success	201		{object}	response.Envelope{data=AdminResponse}
//	@Failure	400		{object}	response.ErrorEnvelope
//	@Router		/admin/categories [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req SaveRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	item, err := h.service.Create(r.Context(), req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, item)
}

// Update godoc
//
//	@Summary	Update a category
//	@Tags		admin-categories
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string		true	"Category id"
//	@Param		request	body		SaveRequest	true	"Category"
//	@Success	200		{object}	response.Envelope{data=AdminResponse}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/admin/categories/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req SaveRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	item, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, item)
}

// Delete godoc
//
//	@Summary		Delete a category
//	@Description	Fails with 409 while the category still contains products.
//	@Tags			admin-categories
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Category id"
//	@Success		204
//	@Failure		409	{object}	response.ErrorEnvelope
//	@Router			/admin/categories/{id} [delete]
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
