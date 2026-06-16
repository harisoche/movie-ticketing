package repository

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type PayOrderInput struct {
	UserID        int64
	OrderID       int64
	PaymentMethod entity.PaymentMethod
}

type PayOrderResult struct {
	Order                *entity.Order
	Payment              *entity.Payment
	GeneratedTicketCount int
}

type PaymentRepository interface {
	PayOrder(ctx context.Context, input PayOrderInput) (*PayOrderResult, error)
}
