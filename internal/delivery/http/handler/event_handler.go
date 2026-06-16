package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/harisoche/ticketing-api/internal/delivery/http/request"
	"github.com/harisoche/ticketing-api/internal/delivery/http/response"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
	"github.com/harisoche/ticketing-api/internal/usecase"
)

type EventHandler struct {
	events usecase.EventUseCase
}

func NewEventHandler(events usecase.EventUseCase) *EventHandler {
	return &EventHandler{events: events}
}

func (h *EventHandler) ListCategories(c echo.Context) error {
	cats, err := h.events.ListCategories(c.Request().Context())
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	items := make([]response.CategoryListItem, len(cats))
	for i, cat := range cats {
		items[i] = response.NewCategoryListItem(cat)
	}
	return response.OK(c, items, "success")
}

func (h *EventHandler) ListEvents(c echo.Context) error {
	var q request.ListEventsQuery
	if err := c.Bind(&q); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid query parameters")
	}

	filter := repository.EventFilter{
		Page:    q.Page,
		PerPage: q.PerPage,
		Search:  q.Search,
		City:    q.City,
		Sort:    repository.EventSort(q.Sort),
	}
	if q.CategoryID > 0 {
		id := q.CategoryID
		filter.CategoryID = &id
	}

	events, meta, err := h.events.ListEvents(c.Request().Context(), filter)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}

	now := time.Now().UTC()
	items := make([]response.EventListItem, len(events))
	for i, e := range events {
		items[i] = response.NewEventListItem(e, now)
	}
	return response.List(c, items, response.PaginationMeta{
		Page:       meta.Page,
		PerPage:    meta.PerPage,
		Total:      meta.Total,
		TotalPages: meta.TotalPages,
	}, "success")
}

func (h *EventHandler) GetEvent(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return response.Error(c, http.StatusNotFound, "event not found")
	}
	event, err := h.events.GetEvent(c.Request().Context(), id)
	if err != nil {
		status, msg := response.MapDomainError(err)
		return response.Error(c, status, msg)
	}
	return response.OK(c, response.NewEventDetailResponse(event), "success")
}
