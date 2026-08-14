package upload

import (
	"net/http"

	"github.com/google/uuid"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
)

// multipartMemory is how much of a form is buffered in RAM; the remainder
// spills to a temporary file. Kept small so many concurrent uploads cannot
// exhaust memory.
const multipartMemory = 1 << 20 // 1 MiB

type Handler struct {
	service *Service
	// maxBody is the ceiling for the whole multipart request: the file limit
	// plus room for the form's own overhead.
	maxBody int64
}

func NewHandler(service *Service, cfg config.Storage) *Handler {
	return &Handler{
		service: service,
		maxBody: cfg.MaxFileSize + (1 << 20),
	}
}

// MaxBody exposes the limit so routing can install a body-size middleware
// wide enough for uploads without raising it for the rest of the API.
func (h *Handler) MaxBody() int64 { return h.maxBody }

// Upload godoc
//
//	@Summary		Upload an image
//	@Description	multipart/form-data with a "file" part and a "folder" field. Returns the stored path to attach to a product, category or the homepage hero.
//	@Tags			admin-uploads
//	@Accept			mpfd
//	@Produce		json
//	@Security		BearerAuth
//	@Param			file	formData	file	true	"Image file"
//	@Param			folder	formData	string	true	"Target folder"	Enums(products, categories, hero, avatars, flowers, wrappings)
//	@Success		201		{object}	response.Envelope{data=Response}
//	@Failure		400		{object}	response.ErrorEnvelope
//	@Failure		413		{object}	response.ErrorEnvelope
//	@Failure		415		{object}	response.ErrorEnvelope
//	@Router			/admin/uploads [post]
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	// Enforce the ceiling here as well as in the routing middleware: the
	// middleware is what stops the body being read at all, this guards the
	// multipart parse so a miswired router cannot let an unbounded form
	// through.
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBody)
	if err := r.ParseMultipartForm(multipartMemory); err != nil {
		// MaxBytesReader from the body-limit middleware surfaces here when
		// the request exceeds the ceiling.
		response.Error(w, r, apperr.TooLarge("the uploaded file is too large"))
		return
	}
	// Multipart parsing may have written a spill file to the temp directory.
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, r, apperr.ValidationFields("missing file", map[string]string{
			"file": "a file part is required",
		}))
		return
	}
	defer file.Close()

	folder := r.FormValue("folder")
	if folder == "" {
		response.Error(w, r, apperr.ValidationFields("missing folder", map[string]string{
			"folder": "is required",
		}))
		return
	}

	// Recording who uploaded what makes an unexpected file traceable.
	var uploadedBy *uuid.UUID
	if identity, ok := authcore.IdentityFromContext(r.Context()); ok {
		id := identity.UserID
		uploadedBy = &id
	}

	saved, err := h.service.Save(r.Context(), file, header, folder, uploadedBy)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, saved)
}

// List godoc
//
//	@Summary	Browse uploaded files
//	@Tags		admin-uploads
//	@Produce	json
//	@Security	BearerAuth
//	@Param		folder	query		string	false	"Filter by folder"
//	@Success	200		{object}	response.Envelope{data=[]Response,meta=pagination.Meta}
//	@Router		/admin/uploads [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page := pagination.FromRequest(r, 24)

	items, meta, err := h.service.List(r.Context(), httpx.QueryString(r, "folder"), page)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// Delete godoc
//
//	@Summary	Delete an uploaded file
//	@Tags		admin-uploads
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Upload id"
//	@Success	204
//	@Failure	404	{object}	response.ErrorEnvelope
//	@Router		/admin/uploads/{id} [delete]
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
