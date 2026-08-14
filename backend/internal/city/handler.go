package city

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
//	@Summary		List selectable cities
//	@Description	Returns the active cities the storefront picker offers, in the requested language.
//	@Tags			cities
//	@Produce		json
//	@Param			lang	query		string	false	"Language"	Enums(ru, kk)
//	@Success		200		{object}	response.Envelope{data=[]Response}
//	@Router			/cities [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context(), locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// ListAdmin godoc
//
//	@Summary	List all cities including hidden ones
//	@Tags		admin-cities
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=[]AdminResponse}
//	@Failure	403	{object}	response.ErrorEnvelope
//	@Router		/admin/cities [get]
func (h *Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListAll(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// Update godoc
//
//	@Summary		Update a city's visibility and order
//	@Description	The name and slug come from the cities reference and cannot be changed.
//	@Tags			admin-cities
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string			true	"City id"
//	@Param			request	body		UpdateRequest	true	"Visibility and order"
//	@Success		200		{object}	response.Envelope{data=AdminResponse}
//	@Failure		404		{object}	response.ErrorEnvelope
//	@Router			/admin/cities/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req UpdateRequest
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
