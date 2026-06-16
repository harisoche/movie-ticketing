package usecase

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type OrderUseCase interface {
	Create(ctx context.Context, userID, ticketTypeID int64, quantity int) (*entity.Order, error)
	List(ctx context.Context, userID int64, page, perPage int) ([]entity.Order, repository.PaginationMeta, error)
	Get(ctx context.Context, userID, orderID int64) (*entity.Order, error)
	Cancel(ctx context.Context, userID, orderID int64) (*entity.Order, error)
}

type orderUseCase struct {
	orders            repository.OrderRepository
	expirationMinutes int
}

func NewOrderUseCase(orders repository.OrderRepository, expirationMinutes int) OrderUseCase {
	return &orderUseCase{orders: orders, expirationMinutes: expirationMinutes}
}

func (u *orderUseCase) Create(ctx context.Context, userID, ticketTypeID int64, quantity int) (*entity.Order, error) {
	return u.orders.CreateOrder(ctx, repository.CreateOrderInput{
		UserID:            userID,
		TicketTypeID:      ticketTypeID,
		Quantity:          quantity,
		ExpirationMinutes: u.expirationMinutes,
	})
}

func (u *orderUseCase) List(ctx context.Context, userID int64, page, perPage int) ([]entity.Order, repository.PaginationMeta, error) {
	return u.orders.ListUserOrders(ctx, userID, page, perPage)
}

func (u *orderUseCase) Get(ctx context.Context, userID, orderID int64) (*entity.Order, error) {
	return u.orders.FindUserOrderByID(ctx, userID, orderID)
}

func (u *orderUseCase) Cancel(ctx context.Context, userID, orderID int64) (*entity.Order, error) {
	return u.orders.CancelPendingOrder(ctx, userID, orderID)
}
