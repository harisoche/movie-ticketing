package repository

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
)

type EventSort string

const (
	EventSortEventAtAsc  EventSort = "event_at_asc"
	EventSortEventAtDesc EventSort = "event_at_desc"
	EventSortPriceAsc    EventSort = "price_asc"
	EventSortPriceDesc   EventSort = "price_desc"
)

type EventFilter struct {
	Page       int
	PerPage    int
	Search     string
	CategoryID *int64
	City       string
	Sort       EventSort
}

type PaginationMeta struct {
	Page       int
	PerPage    int
	Total      int64
	TotalPages int
}

type EventRepository interface {
	ListCategories(ctx context.Context) ([]entity.Category, error)
	ListPublishedEvents(ctx context.Context, filter EventFilter) ([]entity.Event, PaginationMeta, error)
	FindPublishedEventByID(ctx context.Context, id int64) (*entity.Event, error)
}
