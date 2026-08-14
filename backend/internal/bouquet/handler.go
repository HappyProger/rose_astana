package bouquet

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/cart"
	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

// cartWriter is the slice of the cart feature this handler needs.
//
// Assembling and adding to the cart are one action from the customer's point
// of view, so they are one request. The single method takes the writer because
// a guest may need a cart cookie minted, and the cookie's name and flags are
// the cart's business, not this feature's.
type cartWriter interface {
	AddAssembledBouquet(
		w http.ResponseWriter,
		r *http.Request,
		bouquetID uuid.UUID,
		quantity int32,
		lang locale.Locale,
	) (cart.Response, error)
}

type Handler struct {
	service   *Service
	carts     cartWriter
	validator *validator.Validator
}

func NewHandler(service *Service, carts cartWriter, v *validator.Validator) *Handler {
	return &Handler{service: service, carts: carts, validator: v}
}

// Options godoc
//
//	@Summary		Flowers and wrappings for the constructor
//	@Description	Everything the bouquet builder needs, including stems in stock per flower.
//	@Tags			bouquet
//	@Produce		json
//	@Param			lang	query		string	false	"Language"	Enums(ru, kk)
//	@Success		200		{object}	response.Envelope{data=Options}
//	@Router			/bouquet/options [get]
func (h *Handler) Options(w http.ResponseWriter, r *http.Request) {
	options, err := h.service.Options(r.Context(), locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, options)
}

// Assemble godoc
//
//	@Summary		Assemble a bouquet and put it in the cart
//	@Description	Validates the composition against stock and per-flower limits, freezes the price, and adds it to the cart.
//	@Tags			bouquet
//	@Accept			json
//	@Produce		json
//	@Param			request	body		AssembleRequest	true	"Composition"
//	@Success		201		{object}	response.Envelope{data=cart.Response}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Router			/bouquet [post]
func (h *Handler) Assemble(w http.ResponseWriter, r *http.Request) {
	var req AssembleRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	assembled, err := h.service.Assemble(r.Context(), req)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	updated, err := h.carts.AddAssembledBouquet(
		w, r, assembled.ID, 1, locale.FromRequest(r),
	)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	response.Created(w, r, updated)
}

// --- admin: flowers ----------------------------------------------------------

// ListFlowers godoc
//
//	@Summary	List flowers
//	@Tags		admin-bouquet
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=[]AdminFlower}
//	@Router		/admin/flowers [get]
func (h *Handler) ListFlowers(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListFlowersAdmin(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// CreateFlower godoc
//
//	@Summary	Add a flower to the palette
//	@Tags		admin-bouquet
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		SaveFlowerRequest	true	"Flower"
//	@Success	201		{object}	response.Envelope{data=AdminFlower}
//	@Router		/admin/flowers [post]
func (h *Handler) CreateFlower(w http.ResponseWriter, r *http.Request) {
	var req SaveFlowerRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	created, err := h.service.CreateFlower(r.Context(), req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, created)
}

// UpdateFlower godoc
//
//	@Summary	Update a flower
//	@Tags		admin-bouquet
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string				true	"Flower id"
//	@Param		request	body		SaveFlowerRequest	true	"Flower"
//	@Success	200		{object}	response.Envelope{data=AdminFlower}
//	@Router		/admin/flowers/{id} [put]
func (h *Handler) UpdateFlower(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req SaveFlowerRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	updated, err := h.service.UpdateFlower(r.Context(), id, req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// DeleteFlower godoc
//
//	@Summary		Delete a flower
//	@Description	Fails with 409 while assembled bouquets still use it.
//	@Tags			admin-bouquet
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Flower id"
//	@Success		204
//	@Failure		409	{object}	response.ErrorEnvelope
//	@Router			/admin/flowers/{id} [delete]
func (h *Handler) DeleteFlower(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.DeleteFlower(r.Context(), id); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}

// --- admin: wrappings --------------------------------------------------------

// ListWrappings godoc
//
//	@Summary	List wrappings
//	@Tags		admin-bouquet
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=[]AdminWrapping}
//	@Router		/admin/wrappings [get]
func (h *Handler) ListWrappings(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListWrappingsAdmin(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// CreateWrapping godoc
//
//	@Summary	Add a wrapping option
//	@Tags		admin-bouquet
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		SaveWrappingRequest	true	"Wrapping"
//	@Success	201		{object}	response.Envelope{data=AdminWrapping}
//	@Router		/admin/wrappings [post]
func (h *Handler) CreateWrapping(w http.ResponseWriter, r *http.Request) {
	var req SaveWrappingRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	created, err := h.service.CreateWrapping(r.Context(), req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, created)
}

// UpdateWrapping godoc
//
//	@Summary	Update a wrapping option
//	@Tags		admin-bouquet
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string				true	"Wrapping id"
//	@Param		request	body		SaveWrappingRequest	true	"Wrapping"
//	@Success	200		{object}	response.Envelope{data=AdminWrapping}
//	@Router		/admin/wrappings/{id} [put]
func (h *Handler) UpdateWrapping(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req SaveWrappingRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	updated, err := h.service.UpdateWrapping(r.Context(), id, req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, updated)
}

// DeleteWrapping godoc
//
//	@Summary		Delete a wrapping option
//	@Description	Fails with 409 while assembled bouquets still use it.
//	@Tags			admin-bouquet
//	@Security		BearerAuth
//	@Param			id	path	string	true	"Wrapping id"
//	@Success		204
//	@Failure		409	{object}	response.ErrorEnvelope
//	@Router			/admin/wrappings/{id} [delete]
func (h *Handler) DeleteWrapping(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.DeleteWrapping(r.Context(), id); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}
