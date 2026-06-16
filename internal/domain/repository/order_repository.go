package repository

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type CreateOrderInput struct {
	UserID            int64
	TicketTypeID      int64
	Quantity          int
	ExpirationMinutes int
}

type OrderRepository interface {
	CreateOrder(ctx context.Context, input CreateOrderInput) (*entity.Order, error)
	ListUserOrders(ctx context.Context, userID int64, page, perPage int) ([]entity.Order, PaginationMeta, error)
	FindUserOrderByID(ctx context.Context, userID, orderID int64) (*entity.Order, error)
	CancelPendingOrder(ctx context.Context, userID, orderID int64) (*entity.Order, error)
}
