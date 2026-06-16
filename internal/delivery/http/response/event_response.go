package response

import (
	"time"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type CategoryResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CategoryListItem struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewCategoryListItem(c entity.Category) CategoryListItem {
	return CategoryListItem{
		ID:        c.ID,
		Name:      c.Name,
		Slug:      c.Slug,
		CreatedAt: c.CreatedAt.UTC(),
		UpdatedAt: c.UpdatedAt.UTC(),
	}
}

type VenueListItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

type VenueDetailResponse struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	City    string `json:"city"`
}

type EventListItem struct {
	ID          int64            `json:"id"`
	Title       string           `json:"title"`
	Slug        string           `json:"slug"`
	PosterURL   *string          `json:"poster_url"`
	Category    CategoryResponse `json:"category"`
	Venue       VenueListItem    `json:"venue"`
	EventAt     time.Time        `json:"event_at"`
	MinPrice    *float64         `json:"min_price"`
	IsAvailable bool             `json:"is_available"`
}

func NewEventListItem(e entity.Event, now time.Time) EventListItem {
	item := EventListItem{
		ID:        e.ID,
		Title:     e.Title,
		Slug:      e.Slug,
		PosterURL: e.PosterURL,
		EventAt:   e.EventAt.UTC(),
		MinPrice:  e.MinPrice,
	}
	if e.Category != nil {
		item.Category = CategoryResponse{ID: e.Category.ID, Name: e.Category.Name}
	}
	if e.Venue != nil {
		item.Venue = VenueListItem{ID: e.Venue.ID, Name: e.Venue.Name, City: e.Venue.City}
	}
	item.IsAvailable = e.Status == entity.EventStatusPublished &&
		!now.Before(e.SalesStartAt) && !now.After(e.SalesEndAt)
	return item
}

type TicketTypeResponse struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	Price             float64 `json:"price"`
	Quota             int     `json:"quota"`
	SoldQuantity      int     `json:"sold_quantity"`
	RemainingQuantity int     `json:"remaining_quantity"`
}

type EventDetailResponse struct {
	ID           int64                `json:"id"`
	Title        string               `json:"title"`
	Slug         string               `json:"slug"`
	Description  string               `json:"description"`
	PosterURL    *string              `json:"poster_url"`
	Category     CategoryResponse     `json:"category"`
	Venue        VenueDetailResponse  `json:"venue"`
	EventAt      time.Time            `json:"event_at"`
	SalesStartAt time.Time            `json:"sales_start_at"`
	SalesEndAt   time.Time            `json:"sales_end_at"`
	Status       string               `json:"status"`
	TicketTypes  []TicketTypeResponse `json:"ticket_types"`
}

func NewEventDetailResponse(e *entity.Event) EventDetailResponse {
	resp := EventDetailResponse{
		ID:           e.ID,
		Title:        e.Title,
		Slug:         e.Slug,
		Description:  e.Description,
		PosterURL:    e.PosterURL,
		EventAt:      e.EventAt.UTC(),
		SalesStartAt: e.SalesStartAt.UTC(),
		SalesEndAt:   e.SalesEndAt.UTC(),
		Status:       string(e.Status),
		TicketTypes:  make([]TicketTypeResponse, 0, len(e.TicketTypes)),
	}
	if e.Category != nil {
		resp.Category = CategoryResponse{ID: e.Category.ID, Name: e.Category.Name}
	}
	if e.Venue != nil {
		resp.Venue = VenueDetailResponse{
			ID:      e.Venue.ID,
			Name:    e.Venue.Name,
			Address: e.Venue.Address,
			City:    e.Venue.City,
		}
	}
	for _, t := range e.TicketTypes {
		resp.TicketTypes = append(resp.TicketTypes, TicketTypeResponse{
			ID:                t.ID,
			Name:              t.Name,
			Price:             t.Price,
			Quota:             t.Quota,
			SoldQuantity:      t.SoldQuantity,
			RemainingQuantity: t.Remaining(),
		})
	}
	return resp
}
