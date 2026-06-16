package entity

import "time"

type TicketStatus string

const (
	TicketStatusActive    TicketStatus = "active"
	TicketStatusUsed      TicketStatus = "used"
	TicketStatusCancelled TicketStatus = "cancelled"
)

type Ticket struct {
	ID           int64
	OrderItemID  int64
	UserID       int64
	TicketCode   string
	QRCodeValue  string
	Status       TicketStatus
	CheckedInAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time

	HolderName    string
	HolderEmail   string
	EventID       int64
	EventTitle    string
	EventAt       time.Time
	VenueName     string
	VenueAddress  string
	VenueCity     string
	TicketTypeID  int64
	TicketTypeName string
	TicketTypePrice float64
}
