package entity

import "time"

type EventStatus string

const (
	EventStatusDraft     EventStatus = "draft"
	EventStatusPublished EventStatus = "published"
	EventStatusCancelled EventStatus = "cancelled"
	EventStatusCompleted EventStatus = "completed"
)

type Event struct {
	ID            int64
	CategoryID    int64
	VenueID       int64
	Title         string
	Slug          string
	Description   string
	PosterURL     *string
	EventAt       time.Time
	SalesStartAt  time.Time
	SalesEndAt    time.Time
	Status        EventStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time

	Category    *Category
	Venue       *Venue
	TicketTypes []TicketType
	MinPrice    *float64
}
