package order

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Madoha/gulder.kz/backend/internal/cart"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	apperr "github.com/Madoha/gulder.kz/backend/internal/common/errors"
	"github.com/Madoha/gulder.kz/backend/internal/common/locale"
	"github.com/Madoha/gulder.kz/backend/internal/common/pagination"
	"github.com/Madoha/gulder.kz/backend/internal/notification"
	"github.com/Madoha/gulder.kz/backend/internal/settings"
)

type Repository interface {
	GetOrderByID(ctx context.Context, id uuid.UUID) (db.Order, error)
	GetOrderByNumberAndPhone(ctx context.Context, arg db.GetOrderByNumberAndPhoneParams) (db.Order, error)
	ListOrderItems(ctx context.Context, orderID uuid.UUID) ([]db.OrderItem, error)
	ListOrders(ctx context.Context, arg db.ListOrdersParams) ([]db.ListOrdersRow, error)
	GetOrderStats(ctx context.Context) (db.GetOrderStatsRow, error)
	GetDailyRevenue(ctx context.Context, days int32) ([]db.GetDailyRevenueRow, error)
	GetTopProducts(ctx context.Context, arg db.GetTopProductsParams) ([]db.GetTopProductsRow, error)
	CountPendingReviews(ctx context.Context) (int64, error)
}

type txRunner interface {
	ExecTx(ctx context.Context, fn func(*db.Queries) error) error
}

// cartReader is the slice of the cart feature checkout needs.
type cartReader interface {
	LinesFor(ctx context.Context, owner cart.Owner) (cart.Lines, error)
}

// deliveryPolicy supplies pricing and scheduling rules.
type deliveryPolicy interface {
	Delivery(ctx context.Context) (settings.Delivery, error)
}

type Service struct {
	repo     Repository
	tx       txRunner
	carts    cartReader
	settings deliveryPolicy
	urls     urlBuilder
	adminURL string
}

func NewService(
	repo Repository,
	tx txRunner,
	carts cartReader,
	deliverySettings deliveryPolicy,
	urls urlBuilder,
	adminURL string,
) *Service {
	return &Service{
		repo:     repo,
		tx:       tx,
		carts:    carts,
		settings: deliverySettings,
		urls:     urls,
		adminURL: strings.TrimRight(adminURL, "/"),
	}
}

// Checkout converts the caller's cart into an order.
//
// Stock is decremented, the order and its lines are written, and the cart is
// emptied — all inside one transaction. Anything less risks charging for
// stock that was never reserved, or emptying a cart for an order that failed
// to save.
func (s *Service) Checkout(
	ctx context.Context, owner cart.Owner, userID *uuid.UUID, req CheckoutRequest, lang locale.Locale,
) (Response, error) {
	lines, err := s.carts.LinesFor(ctx, owner)
	if err != nil {
		return Response{}, err
	}

	policy, err := s.settings.Delivery(ctx)
	if err != nil {
		return Response{}, err
	}

	deliveryDate, err := parseDeliveryDate(req.DeliveryDate, req.DeliveryTimeSlot, policy)
	if err != nil {
		return Response{}, err
	}

	if !policy.HasSlot(req.DeliveryTimeSlot) {
		return Response{}, apperr.ValidationFields("invalid delivery time", map[string]string{
			"delivery_time_slot": "is not one of the offered time slots",
		})
	}

	// Availability is checked before the transaction to produce a helpful
	// message naming the item. The conditional stock decrement below is what
	// actually prevents overselling under concurrency.
	subtotal := int64(0)
	for _, line := range lines.Products {
		if !line.ProductIsActive {
			return Response{}, apperr.Conflict(fmt.Sprintf(
				"%q is no longer available; please remove it from your cart", line.ProductNameRu))
		}
		if line.ProductStock < line.Quantity {
			return Response{}, apperr.Conflict(fmt.Sprintf(
				"only %d of %q left in stock", line.ProductStock, line.ProductNameRu))
		}
		subtotal += line.ProductPrice * int64(line.Quantity)
	}

	// A bouquet's price was frozen when it was assembled, so it is taken as
	// agreed. Whether its stems are still in stock is settled inside the
	// transaction, where the conditional decrement can be trusted.
	for _, line := range lines.Bouquets {
		subtotal += line.Total * int64(line.Quantity)
	}

	deliveryFee := policy.FeeFor(subtotal)

	var created db.Order
	var createdItems []db.OrderItem

	err = s.tx.ExecTx(ctx, func(queries *db.Queries) error {
		for _, line := range lines.Products {
			// ListCartItems only returns product lines, so this is never nil;
			// the pointer exists because the column became nullable when cart
			// lines gained the option of holding an assembled bouquet.
			if line.ProductID == nil {
				continue
			}

			affected, err := queries.DecrementStock(ctx, db.DecrementStockParams{
				ID:       *line.ProductID,
				Quantity: line.Quantity,
			})
			if err != nil {
				return fmt.Errorf("decrement stock: %w", err)
			}
			// Zero rows means the guard rejected it: someone else bought the
			// last one between the check above and this statement.
			if affected == 0 {
				return apperr.Conflict(fmt.Sprintf(
					"%q sold out while you were checking out", line.ProductNameRu))
			}
		}

		// Stems come out of stock the same way, multiplied by how many copies
		// of the bouquet were ordered. Without this an assembled bouquet would
		// be sold from stock that was never reserved or decremented.
		for _, line := range lines.Bouquets {
			if line.BouquetID == nil {
				continue
			}

			stems, err := queries.ListCustomBouquetItems(ctx, *line.BouquetID)
			if err != nil {
				return fmt.Errorf("list bouquet stems: %w", err)
			}

			for _, stem := range stems {
				needed := stem.Quantity * line.Quantity

				affected, err := queries.DecrementFlowerStock(ctx, db.DecrementFlowerStockParams{
					ID:       stem.FlowerID,
					Quantity: needed,
				})
				if err != nil {
					return fmt.Errorf("decrement flower stock: %w", err)
				}
				if affected == 0 {
					// Named generically: the flower's name lives in the
					// snapshot rather than on this row, and fetching it just
					// to phrase an error would cost another query inside the
					// transaction.
					return apperr.Conflict(
						"some flowers in your custom bouquet ran out while you were checking out")
				}
			}
		}

		order, err := queries.CreateOrder(ctx, db.CreateOrderParams{
			UserID:           userID,
			CustomerName:     strings.TrimSpace(req.CustomerName),
			CustomerPhone:    strings.TrimSpace(req.CustomerPhone),
			CustomerEmail:    normaliseEmail(req.CustomerEmail),
			DeliveryAddress:  strings.TrimSpace(req.DeliveryAddress),
			DeliveryDate:     deliveryDate,
			DeliveryTimeSlot: req.DeliveryTimeSlot,
			Comment:          strings.TrimSpace(req.Comment),
			PaymentMethod:    req.PaymentMethod,
			Subtotal:         subtotal,
			DeliveryFee:      deliveryFee,
			Total:            subtotal + deliveryFee,
			IsGift:           req.IsGift,
			RecipientName:    strings.TrimSpace(req.RecipientName),
			RecipientPhone:   strings.TrimSpace(req.RecipientPhone),
		})
		if err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		created = order

		for _, line := range lines.Products {
			var image *string
			if line.ProductImage != "" {
				path := line.ProductImage
				image = &path
			}

			item, err := queries.CreateOrderItem(ctx, db.CreateOrderItemParams{
				OrderID:   order.ID,
				ProductID: line.ProductID,
				// Snapshotted so a later rename or price change cannot
				// rewrite what the customer agreed to.
				ProductNameRu: line.ProductNameRu,
				ProductNameKk: line.ProductNameKk,
				ProductSlug:   line.ProductSlug,
				ProductImage:  image,
				UnitPrice:     line.ProductPrice,
				Quantity:      line.Quantity,
				Total:         line.ProductPrice * int64(line.Quantity),
			})
			if err != nil {
				return fmt.Errorf("create order item: %w", err)
			}
			createdItems = append(createdItems, item)
		}

		for _, line := range lines.Bouquets {
			var image *string
			if line.WrappingImage != "" {
				path := line.WrappingImage
				image = &path
			}

			// product_id stays NULL: a custom bouquet is not a catalog item.
			// The composition snapshot travels with the order so the florist
			// can assemble it, and stays readable after the bouquet row and
			// the flowers behind it are gone.
			item, err := queries.CreateOrderItem(ctx, db.CreateOrderItemParams{
				OrderID:            order.ID,
				ProductID:          nil,
				ProductNameRu:      "Букет ручной сборки",
				ProductNameKk:      "Қолмен жиналған шоқ",
				ProductSlug:        "custom-bouquet",
				ProductImage:       image,
				UnitPrice:          line.Total,
				Quantity:           line.Quantity,
				Total:              line.Total * int64(line.Quantity),
				BouquetComposition: line.Composition,
			})
			if err != nil {
				return fmt.Errorf("create bouquet order item: %w", err)
			}
			createdItems = append(createdItems, item)
		}

		if _, err := queries.ClearCart(ctx, lines.CartID); err != nil {
			return fmt.Errorf("clear cart: %w", err)
		}

		// Announcement travels with the order: writing the event and the
		// order in the same transaction means an order can never exist
		// without the event that tells the staff about it. The notification
		// trigger wakes the bot on insert, so no separate dispatch call is
		// needed here.
		payload, err := json.Marshal(s.buildNotification(order, createdItems))
		if err != nil {
			return fmt.Errorf("encode order notification: %w", err)
		}
		if _, err := queries.InsertNotificationOutbox(ctx, db.InsertNotificationOutboxParams{
			EventType: notification.EventNewOrder,
			Payload:   payload,
		}); err != nil {
			return fmt.Errorf("enqueue order notification: %w", err)
		}
		return nil
	})
	if err != nil {
		// Conflicts raised inside the transaction are already domain errors
		// and must keep their status rather than becoming a 500.
		if apperr.IsKind(err, apperr.KindConflict) {
			return Response{}, err
		}
		return Response{}, apperr.Internal(fmt.Errorf("checkout: %w", err))
	}

	return toResponse(created, createdItems, lang, s.urls), nil
}

func (s *Service) buildNotification(order db.Order, items []db.OrderItem) notification.NewOrder {
	lines := make([]notification.OrderLine, 0, len(items))
	for _, item := range items {
		lines = append(lines, notification.OrderLine{
			Name:     item.ProductNameRu,
			Quantity: item.Quantity,
			Total:    item.Total,
		})
	}

	email := ""
	if order.CustomerEmail != nil {
		email = *order.CustomerEmail
	}

	adminURL := ""
	if s.adminURL != "" {
		adminURL = s.adminURL + "/admin/orders/" + order.ID.String()
	}

	return notification.NewOrder{
		OrderID:       order.ID.String(),
		OrderNumber:   order.OrderNumber,
		CustomerName:  order.CustomerName,
		Phone:         order.CustomerPhone,
		Email:         email,
		Address:       order.DeliveryAddress,
		DeliveryDate:  order.DeliveryDate,
		TimeSlot:      order.DeliveryTimeSlot,
		PaymentMethod: order.PaymentMethod,
		Comment:       order.Comment,
		IsGift:        order.IsGift,
		RecipientName: order.RecipientName,
		RecipientPhone: order.RecipientPhone,
		Subtotal:      order.Subtotal,
		DeliveryFee:   order.DeliveryFee,
		Total:         order.Total,
		Items:         lines,
		AdminURL:      adminURL,
	}
}

// TrackByNumber lets a guest look up their order with the number and the
// phone they gave. Requiring both keeps order numbers from being enumerable.
func (s *Service) TrackByNumber(ctx context.Context, number, phone string, lang locale.Locale) (Response, error) {
	row, err := s.repo.GetOrderByNumberAndPhone(ctx, db.GetOrderByNumberAndPhoneParams{
		OrderNumber:   strings.ToUpper(strings.TrimSpace(number)),
		CustomerPhone: strings.TrimSpace(phone),
	})
	if err != nil {
		if database.IsNoRows(err) {
			return Response{}, apperr.NotFound("order")
		}
		return Response{}, apperr.Internal(fmt.Errorf("get order: %w", err))
	}
	return s.withItems(ctx, row, lang)
}

// GetByID returns one order for the admin panel.
func (s *Service) GetByID(ctx context.Context, id uuid.UUID, lang locale.Locale) (Response, error) {
	row, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		if database.IsNoRows(err) {
			return Response{}, apperr.NotFound("order")
		}
		return Response{}, apperr.Internal(fmt.Errorf("get order: %w", err))
	}
	return s.withItems(ctx, row, lang)
}

func (s *Service) withItems(ctx context.Context, row db.Order, lang locale.Locale) (Response, error) {
	items, err := s.repo.ListOrderItems(ctx, row.ID)
	if err != nil {
		return Response{}, apperr.Internal(fmt.Errorf("list order items: %w", err))
	}
	return toResponse(row, items, lang, s.urls), nil
}

// ListFilter narrows the admin order list.
type ListFilter struct {
	Status   *string
	DateFrom *time.Time
	DateTo   *time.Time
	Search   *string
}

func (s *Service) List(
	ctx context.Context, filter ListFilter, page pagination.Params,
) ([]ListItem, pagination.Meta, error) {
	if filter.Status != nil && !validStatus(*filter.Status) {
		return nil, pagination.Meta{}, apperr.ValidationFields("invalid status filter",
			map[string]string{"status": "is not a known order status"})
	}

	rows, err := s.repo.ListOrders(ctx, db.ListOrdersParams{
		Status:   filter.Status,
		DateFrom: filter.DateFrom,
		DateTo:   filter.DateTo,
		Search:   filter.Search,
		Lim:      page.Limit(),
		Off:      page.Offset(),
	})
	if err != nil {
		return nil, pagination.Meta{}, apperr.Internal(fmt.Errorf("list orders: %w", err))
	}

	items := make([]ListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toListItem(row))
	}

	total := int64(0)
	if len(rows) > 0 {
		total = rows[0].TotalCount
	}
	return items, pagination.NewMeta(page, total), nil
}

// UpdateStatus moves an order through the fulfilment workflow.
//
// The status change and its outbox event commit together, so a status the
// staff never learned about is as impossible as an order without its
// announcement.
func (s *Service) UpdateStatus(
	ctx context.Context, id uuid.UUID, status string, lang locale.Locale,
) (Response, error) {
	updated, err := s.updateStatusTx(ctx, id, status)
	if err != nil {
		// Conflicts raised inside the transaction are already domain errors
		// and must keep their status rather than becoming a 500.
		if apperr.IsKind(err, apperr.KindConflict) {
			return Response{}, err
		}
		return Response{}, err
	}
	return s.withItems(ctx, updated, lang)
}

func (s *Service) updateStatusTx(ctx context.Context, id uuid.UUID, status string) (db.Order, error) {
	var updated db.Order

	err := s.tx.ExecTx(ctx, func(queries *db.Queries) error {
		current, err := queries.GetOrderByID(ctx, id)
		if err != nil {
			if database.IsNoRows(err) {
				return apperr.NotFound("order")
			}
			return apperr.Internal(fmt.Errorf("read order before status change: %w", err))
		}

		// A no-op change (e.g. a double tap on the bot's button) must neither
		// rewrite the row nor fan out a second, identical notification.
		if current.Status == status {
			updated = current
			return nil
		}

		row, err := queries.UpdateOrderStatus(ctx, db.UpdateOrderStatusParams{ID: id, Status: status})
		if err != nil {
			if database.IsCheckViolation(err) {
				return apperr.ValidationFields("invalid status",
					map[string]string{"status": "is not a known order status"})
			}
			return apperr.Internal(fmt.Errorf("update order status: %w", err))
		}
		updated = row

		payload, err := json.Marshal(notification.StatusChanged{
			OrderID:     row.ID.String(),
			OrderNumber: row.OrderNumber,
			Status:      row.Status,
		})
		if err != nil {
			return apperr.Internal(fmt.Errorf("encode order status event: %w", err))
		}
		if _, err := queries.InsertNotificationOutbox(ctx, db.InsertNotificationOutboxParams{
			EventType: notification.EventStatusChange,
			Payload:   payload,
		}); err != nil {
			return apperr.Internal(fmt.Errorf("enqueue order status event: %w", err))
		}
		return nil
	})
	if err != nil {
		return db.Order{}, err
	}
	return updated, nil
}

// Stats backs the dashboard tiles.
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	row, err := s.repo.GetOrderStats(ctx)
	if err != nil {
		return Stats{}, apperr.Internal(fmt.Errorf("get order stats: %w", err))
	}

	pendingReviews, err := s.repo.CountPendingReviews(ctx)
	if err != nil {
		return Stats{}, apperr.Internal(fmt.Errorf("count pending reviews: %w", err))
	}

	return Stats{
		NewOrders:        row.NewOrders,
		OrdersToday:      row.OrdersToday,
		TotalOrders:      row.TotalOrders,
		RevenueThisMonth: row.RevenueThisMonth,
		RevenueTotal:     row.RevenueTotal,
		AverageOrder:     row.AverageOrder,
		PendingReviews:   pendingReviews,
	}, nil
}

func (s *Service) Revenue(ctx context.Context, days int) ([]RevenuePoint, error) {
	rows, err := s.repo.GetDailyRevenue(ctx, int32(days))
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("get daily revenue: %w", err))
	}

	points := make([]RevenuePoint, 0, len(rows))
	for _, row := range rows {
		points = append(points, RevenuePoint{
			Day:     row.Day.Format(deliveryDateLayout),
			Orders:  row.Orders,
			Revenue: row.Revenue,
		})
	}
	return points, nil
}

func (s *Service) TopProducts(ctx context.Context, days, limit int) ([]TopProduct, error) {
	rows, err := s.repo.GetTopProducts(ctx, db.GetTopProductsParams{
		Days: int32(days),
		Lim:  int32(limit),
	})
	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("get top products: %w", err))
	}

	products := make([]TopProduct, 0, len(rows))
	for _, row := range rows {
		products = append(products, TopProduct{
			ProductID: row.ProductID,
			Name:      row.ProductNameRu,
			Slug:      row.ProductSlug,
			UnitsSold: row.UnitsSold,
			Revenue:   row.Revenue,
		})
	}
	return products, nil
}

// parseDeliveryDate validates the requested slot against the shop's policy.
//
// All comparisons happen in Almaty time: a server running in UTC would
// otherwise reject a same-day evening order placed after 19:00 local.
func parseDeliveryDate(value, slot string, policy settings.Delivery) (time.Time, error) {
	parsed, err := time.ParseInLocation(deliveryDateLayout, value, almaty)
	if err != nil {
		return time.Time{}, apperr.ValidationFields("invalid delivery date", map[string]string{
			"delivery_date": "must be a date in YYYY-MM-DD format",
		})
	}

	now := time.Now().In(almaty)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, almaty)

	if parsed.Before(today) {
		return time.Time{}, apperr.ValidationFields("invalid delivery date", map[string]string{
			"delivery_date": "must not be in the past",
		})
	}

	if policy.MaxDaysAhead > 0 && parsed.After(today.AddDate(0, 0, policy.MaxDaysAhead)) {
		return time.Time{}, apperr.ValidationFields("invalid delivery date", map[string]string{
			"delivery_date": fmt.Sprintf("must be within %d days", policy.MaxDaysAhead),
		})
	}

	// Same-day orders must still leave the shop enough time to assemble and
	// dispatch before the slot begins.
	if parsed.Equal(today) && policy.MinLeadHours > 0 {
		startHour, ok := slotStartHour(slot)
		if ok {
			slotStart := today.Add(time.Duration(startHour) * time.Hour)
			if now.Add(time.Duration(policy.MinLeadHours) * time.Hour).After(slotStart) {
				return time.Time{}, apperr.ValidationFields("delivery slot is too soon",
					map[string]string{
						"delivery_time_slot": fmt.Sprintf(
							"orders need at least %d hours' notice; please pick a later slot",
							policy.MinLeadHours),
					})
			}
		}
	}

	return parsed, nil
}

// slotStartHour reads the opening hour out of a "09:00-12:00" label. The
// boolean is false for a slot with an unexpected shape, in which case the
// lead-time rule is skipped rather than guessed at.
func slotStartHour(slot string) (int, bool) {
	start, _, found := strings.Cut(slot, "-")
	if !found {
		return 0, false
	}

	hourText, _, found := strings.Cut(strings.TrimSpace(start), ":")
	if !found {
		return 0, false
	}

	hour, err := strconv.Atoi(hourText)
	if err != nil || hour < 0 || hour > 23 {
		return 0, false
	}
	return hour, true
}

func normaliseEmail(email *string) *string {
	if email == nil {
		return nil
	}
	trimmed := strings.ToLower(strings.TrimSpace(*email))
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
