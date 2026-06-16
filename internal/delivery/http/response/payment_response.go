package response

import (
	"time"

	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type PayOrderResponse struct {
	OrderID              int64     `json:"order_id"`
	OrderCode            string    `json:"order_code"`
	PaymentStatus        string    `json:"payment_status"`
	OrderStatus          string    `json:"order_status"`
	PaymentMethod        string    `json:"payment_method"`
	PaymentCode          string    `json:"payment_code"`
	Amount               float64   `json:"amount"`
	PaidAt               time.Time `json:"paid_at"`
	GeneratedTicketCount int       `json:"generated_ticket_count"`
}

func NewPayOrderResponse(r *repository.PayOrderResult) PayOrderResponse {
	return PayOrderResponse{
		OrderID:              r.Order.ID,
		OrderCode:            r.Order.OrderCode,
		PaymentStatus:        string(r.Payment.Status),
		OrderStatus:          string(r.Order.Status),
		PaymentMethod:        string(r.Payment.PaymentMethod),
		PaymentCode:          r.Payment.PaymentCode,
		Amount:               r.Payment.Amount,
		PaidAt:               r.Payment.PaidAt.UTC(),
		GeneratedTicketCount: r.GeneratedTicketCount,
	}
}
