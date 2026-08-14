package bot

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

type Handler struct {
	service   *SubscriberService
	validator *validator.Validator
}

func NewHandler(service *SubscriberService, v *validator.Validator) *Handler {
	return &Handler{service: service, validator: v}
}

// List godoc
//
//	@Summary		List Telegram subscribers
//	@Description	Everyone the bot may notify, with the events they receive.
//	@Tags			admin-bot
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	response.Envelope{data=[]Subscriber}
//	@Router			/admin/bot-subscribers [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.List(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// Create godoc
//
//	@Summary		Subscribe a Telegram chat to notifications
//	@Description	A group chat id, or a user id the bots has already spoken to.
//	@Tags			admin-bot
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		SubscriberRequest	true	"Subscriber"
//	@Success		201		{object}	response.Envelope{data=Subscriber}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Router			/admin/bot-subscribers [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req SubscriberRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	created, err := h.service.Create(r.Context(), req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, created)
}

// Update godoc
//
//	@Summary		Edit a subscription
//	@Tags			admin-bot
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int					true	"Subscriber id"
//	@Param			request	body		SubscriberRequest	true	"Changes"
//	@Success		200		{object}	response.Envelope{data=Subscriber}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Failure		404		{object}	response.ErrorEnvelope
//	@Router			/admin/bot-subscribers/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req SubscriberRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	updated, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// Delete godoc
//
//	@Summary		Unsubscribe a chat
//	@Tags			admin-bot
//	@Security		BearerAuth
//	@Param			id	path	int	true	"Subscriber id"
//	@Success		204
//	@Failure		404	{object}	response.ErrorEnvelope
//	@Router			/admin/bot-subscribers/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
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

func pathID(r *http.Request) (int64, error) {
	raw := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.ValidationFields("invalid path parameter", map[string]string{
			"id": "must be a positive integer",
		})
	}
	return id, nil
}
