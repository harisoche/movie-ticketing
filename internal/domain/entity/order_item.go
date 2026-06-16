package entity

import "time"

type OrderItem struct {
	ID             int64
	OrderID        int64
	TicketTypeID   int64
	Quantity       int
	PricePerTicket float64
	Subtotal       float64
	CreatedAt      time.Time
	UpdatedAt      time.Time

	TicketTypeName string
	EventTitle     string
}
