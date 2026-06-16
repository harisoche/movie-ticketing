package entity

import "time"

type Venue struct {
	ID        int64
	Name      string
	Address   string
	City      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
