package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
	"github.com/harisoche/ticketing-api/internal/infrastructure/codegen"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) repository.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) CreateOrder(ctx context.Context, in repository.CreateOrderInput) (*entity.Order, error) {
	if in.Quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be positive", domain.ErrInvalidInput)
	}

	var resultOrder *entity.Order

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tt ticketTypeModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", in.TicketTypeID).
			First(&tt).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("%w: ticket type", domain.ErrNotFound)
			}
			return err
		}

		var ev eventModel
		if err := tx.First(&ev, tt.EventID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("%w: event", domain.ErrNotFound)
			}
			return err
		}
		if ev.Status != string(entity.EventStatusPublished) {
			return fmt.Errorf("%w: event is not on sale", domain.ErrInvalidInput)
		}
		now := time.Now().UTC()
		if now.Before(ev.SalesStartAt) {
			return fmt.Errorf("%w: ticket sales have not started", domain.ErrInvalidInput)
		}
		if now.After(ev.SalesEndAt) {
			return fmt.Errorf("%w: ticket sales have ended", domain.ErrInvalidInput)
		}

		if tt.SoldQuantity+in.Quantity > tt.Quota {
			return fmt.Errorf("%w: not enough tickets remaining", domain.ErrConflict)
		}

		expirationMinutes := in.ExpirationMinutes
		if expirationMinutes <= 0 {
			expirationMinutes = 30
		}
		expiresAt := now.Add(time.Duration(expirationMinutes) * time.Minute)
		total := tt.Price * float64(in.Quantity)

		om := orderModel{
			UserID:      in.UserID,
			OrderCode:   "pending-" + fmt.Sprintf("%d-%d", in.UserID, now.UnixNano()),
			Status:      string(entity.OrderStatusPending),
			TotalAmount: total,
			ExpiredAt:   expiresAt,
		}
		if err := tx.Create(&om).Error; err != nil {
			return err
		}

		finalCode := codegen.OrderCode(now, om.ID)
		if err := tx.Model(&orderModel{}).
			Where("id = ?", om.ID).
			Updates(map[string]any{
				"order_code": finalCode,
				"updated_at": gorm.Expr("CURRENT_TIMESTAMP"),
			}).Error; err != nil {
			return err
		}
		om.OrderCode = finalCode

		item := orderItemModel{
			OrderID:        om.ID,
			TicketTypeID:   tt.ID,
			Quantity:       in.Quantity,
			PricePerTicket: tt.Price,
			Subtotal:       total,
		}
		if err := tx.Create(&item).Error; err != nil {
			return err
		}

		if err := tx.Model(&ticketTypeModel{}).
			Where("id = ?", tt.ID).
			Updates(map[string]any{
				"sold_quantity": gorm.Expr("sold_quantity + ?", in.Quantity),
				"updated_at":    gorm.Expr("CURRENT_TIMESTAMP"),
			}).Error; err != nil {
			return err
		}

		resultOrder = &entity.Order{
			ID:          om.ID,
			UserID:      om.UserID,
			OrderCode:   om.OrderCode,
			Status:      entity.OrderStatus(om.Status),
			TotalAmount: om.TotalAmount,
			ExpiredAt:   om.ExpiredAt,
			CreatedAt:   om.CreatedAt,
			UpdatedAt:   om.UpdatedAt,
			Items: []entity.OrderItem{{
				ID:             item.ID,
				OrderID:        item.OrderID,
				TicketTypeID:   item.TicketTypeID,
				Quantity:       item.Quantity,
				PricePerTicket: item.PricePerTicket,
				Subtotal:       item.Subtotal,
				CreatedAt:      item.CreatedAt,
				UpdatedAt:      item.UpdatedAt,
				TicketTypeName: tt.Name,
				EventTitle:     ev.Title,
			}},
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resultOrder, nil
}

func (r *orderRepository) ListUserOrders(ctx context.Context, userID int64, page, perPage int) ([]entity.Order, repository.PaginationMeta, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 50 {
		perPage = 50
	}

	var total int64
	if err := r.db.WithContext(ctx).Model(&orderModel{}).
		Where("user_id = ?", userID).
		Count(&total).Error; err != nil {
		return nil, repository.PaginationMeta{}, err
	}

	var rows []orderModel
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC, id DESC").
		Offset((page - 1) * perPage).
		Limit(perPage).
		Find(&rows).Error; err != nil {
		return nil, repository.PaginationMeta{}, err
	}

	orders := make([]entity.Order, 0, len(rows))
	for _, m := range rows {
		o, err := r.loadOrderItems(ctx, m)
		if err != nil {
			return nil, repository.PaginationMeta{}, err
		}
		orders = append(orders, *o)
	}

	totalPages := int((total + int64(perPage) - 1) / int64(perPage))
	return orders, repository.PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (r *orderRepository) FindUserOrderByID(ctx context.Context, userID, orderID int64) (*entity.Order, error) {
	var m orderModel
	if err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return r.loadOrderItems(ctx, m)
}

func (r *orderRepository) CancelPendingOrder(ctx context.Context, userID, orderID int64) (*entity.Order, error) {
	var result *entity.Order
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var om orderModel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", orderID, userID).
			First(&om).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if om.Status != string(entity.OrderStatusPending) {
			return fmt.Errorf("%w: order is not pending", domain.ErrInvalidInput)
		}

		var items []orderItemModel
		if err := tx.Where("order_id = ?", om.ID).Find(&items).Error; err != nil {
			return err
		}

		for _, it := range items {
			if err := tx.Model(&ticketTypeModel{}).
				Where("id = ?", it.TicketTypeID).
				Updates(map[string]any{
					"sold_quantity": gorm.Expr("sold_quantity - ?", it.Quantity),
					"updated_at":    gorm.Expr("CURRENT_TIMESTAMP"),
				}).Error; err != nil {
				return err
			}
		}

		now := time.Now().UTC()
		if err := tx.Model(&orderModel{}).
			Where("id = ?", om.ID).
			Updates(map[string]any{
				"status":       string(entity.OrderStatusCancelled),
				"cancelled_at": now,
				"updated_at":   gorm.Expr("CURRENT_TIMESTAMP"),
			}).Error; err != nil {
			return err
		}

		om.Status = string(entity.OrderStatusCancelled)
		om.CancelledAt = &now
		built, err := r.loadOrderItemsTx(ctx, tx, om)
		if err != nil {
			return err
		}
		result = built
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *orderRepository) loadOrderItems(ctx context.Context, m orderModel) (*entity.Order, error) {
	return r.loadOrderItemsTx(ctx, r.db.WithContext(ctx), m)
}

type orderItemJoinRow struct {
	ID             int64     `gorm:"column:id"`
	OrderID        int64     `gorm:"column:order_id"`
	TicketTypeID   int64     `gorm:"column:ticket_type_id"`
	Quantity       int       `gorm:"column:quantity"`
	PricePerTicket float64   `gorm:"column:price_per_ticket"`
	Subtotal       float64   `gorm:"column:subtotal"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
	TicketTypeName string    `gorm:"column:ticket_type_name"`
	EventTitle     string    `gorm:"column:event_title"`
}

func (r *orderRepository) loadOrderItemsTx(_ context.Context, tx *gorm.DB, m orderModel) (*entity.Order, error) {
	var rows []orderItemJoinRow
	if err := tx.Table("order_items AS oi").
		Select("oi.*, tt.name AS ticket_type_name, e.title AS event_title").
		Joins("JOIN ticket_types tt ON tt.id = oi.ticket_type_id").
		Joins("JOIN events e ON e.id = tt.event_id").
		Where("oi.order_id = ?", m.ID).
		Order("oi.id ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]entity.OrderItem, len(rows))
	for i, r := range rows {
		items[i] = entity.OrderItem{
			ID:             r.ID,
			OrderID:        r.OrderID,
			TicketTypeID:   r.TicketTypeID,
			Quantity:       r.Quantity,
			PricePerTicket: r.PricePerTicket,
			Subtotal:       r.Subtotal,
			CreatedAt:      r.CreatedAt,
			UpdatedAt:      r.UpdatedAt,
			TicketTypeName: r.TicketTypeName,
			EventTitle:     r.EventTitle,
		}
	}
	return &entity.Order{
		ID:          m.ID,
		UserID:      m.UserID,
		OrderCode:   m.OrderCode,
		Status:      entity.OrderStatus(m.Status),
		TotalAmount: m.TotalAmount,
		ExpiredAt:   m.ExpiredAt,
		PaidAt:      m.PaidAt,
		CancelledAt: m.CancelledAt,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		Items:       items,
	}, nil
}
