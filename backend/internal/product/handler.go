package product

import (
	"net/http"

	"github.com/Madoha/gulder.kz/backend/internal/common/httpx"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
	"github.com/Madoha/gulder.kz/backend/internal/common/response"
	"github.com/Madoha/gulder.kz/backend/internal/common/validator"
)

// Bounds for the homepage and product-page blocks. They are capped so a
// crafted query cannot turn a decorative carousel into a full table scan.
const (
	defaultFeaturedLimit = 8
	defaultRelatedLimit  = 4
	maxBlockLimit        = 24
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
//	@Summary		Browse the catalog
//	@Description	Filtering, search, sorting and pagination. All filters are optional.
//	@Tags			products
//	@Produce		json
//	@Param			lang		query		string	false	"Language"	Enums(ru, kk)
//	@Param			category_id	query		string	false	"Category id (includes its child categories)"
//	@Param			min_price	query		int		false	"Minimum price, tenge"
//	@Param			max_price	query		int		false	"Maximum price, tenge"
//	@Param			in_stock	query		bool	false	"Only items in stock"
//	@Param			featured	query		bool	false	"Only featured items"
//	@Param			search		query		string	false	"Full-text search"
//	@Param			sort		query		string	false	"Sort order"	Enums(newest, price_asc, price_desc, rating, popular, name)
//	@Param			page		query		int		false	"Page number"
//	@Param			per_page	query		int		false	"Items per page"
//	@Success		200			{object}	response.Envelope{data=[]ListItem,meta=pagination.Meta}
//	@Router			/products [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromRequest(r)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	page := pagination.FromRequest(r, pagination.DefaultPerPage)

	items, meta, err := h.service.List(r.Context(), filter, page, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// GetBySlug godoc
//
//	@Summary	Get a product page
//	@Tags		products
//	@Produce	json
//	@Param		slug	path		string	true	"Product slug"
//	@Param		lang	query		string	false	"Language"	Enums(ru, kk)
//	@Success	200		{object}	response.Envelope{data=Detail}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/products/{slug} [get]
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

// Related godoc
//
//	@Summary	Products related to the given one
//	@Tags		products
//	@Produce	json
//	@Param		slug	path		string	true	"Product slug"
//	@Param		limit	query		int		false	"How many to return"
//	@Success	200		{object}	response.Envelope{data=[]ListItem}
//	@Router		/products/{slug}/related [get]
func (h *Handler) Related(w http.ResponseWriter, r *http.Request) {
	slug, err := httpx.SlugParam(r, "slug")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	limit := httpx.QueryInt(r, "limit", defaultRelatedLimit, 1, maxBlockLimit)

	items, err := h.service.Related(r.Context(), slug, limit, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// Featured godoc
//
//	@Summary	Featured products for the homepage
//	@Tags		products
//	@Produce	json
//	@Param		limit	query		int	false	"How many to return"
//	@Success	200		{object}	response.Envelope{data=[]ListItem}
//	@Router		/products/featured [get]
func (h *Handler) Featured(w http.ResponseWriter, r *http.Request) {
	limit := httpx.QueryInt(r, "limit", defaultFeaturedLimit, 1, maxBlockLimit)

	items, err := h.service.Featured(r.Context(), limit, locale.FromRequest(r))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, items)
}

// PriceRange godoc
//
//	@Summary	Minimum and maximum catalog price
//	@Tags		products
//	@Produce	json
//	@Success	200	{object}	response.Envelope{data=PriceRange}
//	@Router		/products/price-range [get]
func (h *Handler) PriceRange(w http.ResponseWriter, r *http.Request) {
	priceRange, err := h.service.PriceRange(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, priceRange)
}

// ListAdmin godoc
//
//	@Summary	List products for the admin table
//	@Tags		admin-products
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	response.Envelope{data=[]AdminListItem,meta=pagination.Meta}
//	@Router		/admin/products [get]
func (h *Handler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	filter, err := filterFromRequest(r)
	if err != nil {
		response.Error(w, r, err)
		return
	}

	page := pagination.FromRequest(r, 20)

	items, meta, err := h.service.ListAdmin(r.Context(), filter, page)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Paginated(w, r, items, meta)
}

// GetAdmin godoc
//
//	@Summary	Get a product for editing
//	@Tags		admin-products
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path		string	true	"Product id"
//	@Success	200	{object}	response.Envelope{data=AdminDetail}
//	@Failure	404	{object}	response.ErrorEnvelope
//	@Router		/admin/products/{id} [get]
func (h *Handler) GetAdmin(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	item, err := h.service.GetAdmin(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, r, item)
}

// Create godoc
//
//	@Summary	Create a product
//	@Tags		admin-products
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request	body		SaveRequest	true	"Product"
//	@Success	201		{object}	response.Envelope{data=AdminDetail}
//	@Failure	400		{object}	response.ErrorEnvelope
//	@Router		/admin/products [post]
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
//	@Summary	Update a product
//	@Tags		admin-products
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id		path		string		true	"Product id"
//	@Param		request	body		SaveRequest	true	"Product"
//	@Success	200		{object}	response.Envelope{data=AdminDetail}
//	@Failure	404		{object}	response.ErrorEnvelope
//	@Router		/admin/products/{id} [put]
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
//	@Summary	Delete a product and its images
//	@Tags		admin-products
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Product id"
//	@Success	204
//	@Failure	404	{object}	response.ErrorEnvelope
//	@Router		/admin/products/{id} [delete]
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

// AddImage godoc
//
//	@Summary		Attach an uploaded image to a product
//	@Description	The path comes from a prior POST to /admin/uploads.
//	@Tags			admin-products
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		string			true	"Product id"
//	@Param			request	body		AddImageRequest	true	"Image"
//	@Success		201		{object}	response.Envelope{data=ImageAdminView}
//	@Router			/admin/products/{id}/images [post]
func (h *Handler) AddImage(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req AddImageRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	image, err := h.service.AddImage(r.Context(), id, req)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, r, image)
}

// DeleteImage godoc
//
//	@Summary	Detach and delete a product image
//	@Tags		admin-products
//	@Security	BearerAuth
//	@Param		id			path	string	true	"Product id"
//	@Param		image_id	path	string	true	"Image id"
//	@Success	204
//	@Router		/admin/products/{id}/images/{image_id} [delete]
func (h *Handler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	imageID, err := httpx.UUIDParam(r, "image_id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.DeleteImage(r.Context(), imageID); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}

// ReorderImages godoc
//
//	@Summary		Reorder a product gallery
//	@Description	The first id becomes the primary image.
//	@Tags			admin-products
//	@Accept			json
//	@Security		BearerAuth
//	@Param			id		path	string					true	"Product id"
//	@Param			request	body	ReorderImagesRequest	true	"New order"
//	@Success		204
//	@Router			/admin/products/{id}/images/order [put]
func (h *Handler) ReorderImages(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.UUIDParam(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}

	var req ReorderImagesRequest
	if err := h.validator.BindJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	if err := h.service.ReorderImages(r.Context(), id, req); err != nil {
		response.Error(w, r, err)
		return
	}
	response.NoContent(w)
}

// filterFromRequest reads the catalog filters off the query string. A
// malformed filter is an error rather than being dropped, so the user is not
// shown unfiltered results that look like the filter silently failed.
func filterFromRequest(r *http.Request) (Filter, error) {
	categoryID, err := httpx.QueryUUID(r, "category_id")
	if err != nil {
		return Filter{}, err
	}

	minPrice, err := httpx.QueryInt64(r, "min_price")
	if err != nil {
		return Filter{}, err
	}

	maxPrice, err := httpx.QueryInt64(r, "max_price")
	if err != nil {
		return Filter{}, err
	}

	inStock, err := httpx.QueryBool(r, "in_stock")
	if err != nil {
		return Filter{}, err
	}

	featured, err := httpx.QueryBool(r, "featured")
	if err != nil {
		return Filter{}, err
	}

	sort := SortNewest
	if requested := httpx.QueryString(r, "sort"); requested != nil {
		sort = *requested
	}

	return Filter{
		CategoryID: categoryID,
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		InStock:    inStock,
		Featured:   featured,
		Search:     httpx.QueryString(r, "search"),
		Sort:       sort,
	}, nil
}
