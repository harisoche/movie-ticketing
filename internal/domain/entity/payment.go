package entity

import "time"

type PaymentMethod string

const (
	PaymentMethodBankTransfer   PaymentMethod = "bank_transfer"
	PaymentMethodEWallet        PaymentMethod = "e_wallet"
	PaymentMethodVirtualAccount PaymentMethod = "virtual_account"
)

type PaymentStatus string

const (
	PaymentStatusSuccess PaymentStatus = "success"
	PaymentStatusFailed  PaymentStatus = "failed"
)

type Payment struct {
	ID            int64
	OrderID       int64
	PaymentCode   string
	PaymentMethod PaymentMethod
	Status        PaymentStatus
	Amount        float64
	PaidAt        time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
