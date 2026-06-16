package response

import (
	"time"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type OrderItemResponse struct {
	ID             int64   `json:"id"`
	TicketTypeID   int64   `json:"ticket_type_id"`
	TicketTypeName string  `json:"ticket_type_name"`
	EventTitle     string  `json:"event_title"`
	Quantity       int     `json:"quantity"`
	PricePerTicket float64 `json:"price_per_ticket"`
	Subtotal       float64 `json:"subtotal"`
}

type OrderResponse struct {
	ID          int64               `json:"id"`
	OrderCode   string              `json:"order_code"`
	Status      string              `json:"status"`
	TotalAmount float64             `json:"total_amount"`
	ExpiredAt   time.Time           `json:"expired_at"`
	PaidAt      *time.Time          `json:"paid_at,omitempty"`
	CancelledAt *time.Time          `json:"cancelled_at,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	Items       []OrderItemResponse `json:"items"`
}

func NewOrderResponse(o *entity.Order) OrderResponse {
	items := make([]OrderItemResponse, len(o.Items))
	for i, it := range o.Items {
		items[i] = OrderItemResponse{
			ID:             it.ID,
			TicketTypeID:   it.TicketTypeID,
			TicketTypeName: it.TicketTypeName,
			EventTitle:     it.EventTitle,
			Quantity:       it.Quantity,
			PricePerTicket: it.PricePerTicket,
			Subtotal:       it.Subtotal,
		}
	}
	return OrderResponse{
		ID:          o.ID,
		OrderCode:   o.OrderCode,
		Status:      string(o.Status),
		TotalAmount: o.TotalAmount,
		ExpiredAt:   o.ExpiredAt.UTC(),
		PaidAt:      utcPtr(o.PaidAt),
		CancelledAt: utcPtr(o.CancelledAt),
		CreatedAt:   o.CreatedAt.UTC(),
		Items:       items,
	}
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}
