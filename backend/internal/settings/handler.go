package settings

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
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

// Public godoc
//
//	@Summary		Site settings for the storefront
//	@Description	Contacts, delivery policy, social links and SEO defaults in one response.
//	@Tags			settings
//	@Produce		json
//	@Success		200	{object}	response.Envelope{data=PublicResponse}
//	@Router			/settings [get]
func (h *Handler) Public(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.Public(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, data)
}

// List godoc
//
//	@Summary	List every stored setting
//	@Tags		admin-settings
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=[]Entry}
//	@Router		/admin/settings [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	entries, err := h.service.List(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, entries)
}

// Update godoc
//
//	@Summary	Write one setting
//	@Tags		admin-settings
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		key		path		string			true	"Setting key"
//	@Param		request	body		UpdateRequest	true	"Value"
//	@Success	200		{object}	response.Envelope{data=Entry}
//	@Failure	400		{object}	response.ErrorEnvelope
//	@Router		/admin/settings/{key} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(chi.URLParam(r, "key"))
	if key == "" {
		response.Error(w, r, apperr.ValidationFields("missing path parameter", map[string]string{
			"key": "is required",
		}))
		return
	}

	var req UpdateRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	entry, err := h.service.Update(r.Context(), key, req.Value)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, entry)
}
