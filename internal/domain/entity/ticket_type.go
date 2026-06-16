package entity

import "time"

type TicketType struct {
	ID           int64
	EventID      int64
	Name         string
	Price        float64
	Quota        int
	SoldQuantity int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (t TicketType) Remaining() int {
	r := t.Quota - t.SoldQuantity
	if r < 0 {
		return 0
	}
	return r
}
