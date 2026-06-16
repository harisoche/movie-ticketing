package usecase

import (
	"context"

	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type EventUseCase interface {
	ListCategories(ctx context.Context) ([]entity.Category, error)
	ListEvents(ctx context.Context, filter repository.EventFilter) ([]entity.Event, repository.PaginationMeta, error)
	GetEvent(ctx context.Context, id int64) (*entity.Event, error)
}

type eventUseCase struct {
	events repository.EventRepository
}

func NewEventUseCase(events repository.EventRepository) EventUseCase {
	return &eventUseCase{events: events}
}

func (u *eventUseCase) ListCategories(ctx context.Context) ([]entity.Category, error) {
	return u.events.ListCategories(ctx)
}

func (u *eventUseCase) ListEvents(ctx context.Context, filter repository.EventFilter) ([]entity.Event, repository.PaginationMeta, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 {
		filter.PerPage = 10
	}
	if filter.PerPage > 50 {
		filter.PerPage = 50
	}
	switch filter.Sort {
	case repository.EventSortEventAtAsc,
		repository.EventSortEventAtDesc,
		repository.EventSortPriceAsc,
		repository.EventSortPriceDesc:
		// ok
	default:
		filter.Sort = repository.EventSortEventAtAsc
	}
	return u.events.ListPublishedEvents(ctx, filter)
}

func (u *eventUseCase) GetEvent(ctx context.Context, id int64) (*entity.Event, error) {
	return u.events.FindPublishedEventByID(ctx, id)
}
