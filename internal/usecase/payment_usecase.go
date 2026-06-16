package usecase

import (
	"context"
	"fmt"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type PaymentUseCase interface {
	Pay(ctx context.Context, userID, orderID int64, method string) (*repository.PayOrderResult, error)
}

type paymentUseCase struct {
	payments repository.PaymentRepository
}

func NewPaymentUseCase(payments repository.PaymentRepository) PaymentUseCase {
	return &paymentUseCase{payments: payments}
}

func (u *paymentUseCase) Pay(ctx context.Context, userID, orderID int64, method string) (*repository.PayOrderResult, error) {
	pm := entity.PaymentMethod(method)
	switch pm {
	case entity.PaymentMethodBankTransfer,
		entity.PaymentMethodEWallet,
		entity.PaymentMethodVirtualAccount:
		// ok
	default:
		return nil, fmt.Errorf("%w: invalid payment method", domain.ErrInvalidInput)
	}
	return u.payments.PayOrder(ctx, repository.PayOrderInput{
		UserID:        userID,
		OrderID:       orderID,
		PaymentMethod: pm,
	})
}
